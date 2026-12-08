// Command web runs the web node, and serves the counter on worker over
// HTTP until it is interrupted.
//
//	go run ./cmd/web [-http 127.0.0.1:8080] [-worker 127.0.0.1:7001] [-web 127.0.0.1:7002]
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"braid.services/proc"

	counterv1 "github.com/braid-services/example/gen/counter/v1"
	"github.com/braid-services/example/internal/api"
	"github.com/braid-services/example/internal/node"
)

func main() {
	addrs := node.Addrs()
	httpAddr := flag.String("http", "127.0.0.1:8080", "the address the HTTP front listens on")
	flag.Parse()
	if err := run(addrs(), *httpAddr); err != nil {
		log.Fatal(err)
	}
}

func run(addrs proc.StaticResolver, httpAddr string) error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	// A second signal ends the program at once.
	context.AfterFunc(ctx, cancel)
	lis, err := net.Listen("tcp", addrs["web"])
	if err != nil {
		return err
	}
	httpLis, err := net.Listen("tcp", httpAddr)
	if err != nil {
		return err
	}
	web, stop, err := node.Start(ctx, "web", lis, addrs)
	if err != nil {
		return err
	}
	slog.Info("web: serving the counter", "http", httpLis.Addr().String(), "grpc", lis.Addr().String())
	// The counter is on another node: its address names worker.
	err = api.Serve(ctx, httpLis, api.Handler(counterv1.CounterAt("worker").From(web)))
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return errors.Join(err, stop(ctx))
}
