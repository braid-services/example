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
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"braid.services/proc"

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
	lis, err := net.Listen("tcp", addrs["web"])
	if err != nil {
		return err
	}
	web, stop, err := node.Start(ctx, "web", lis, addrs)
	if err != nil {
		return err
	}
	srv := &http.Server{Addr: httpAddr, Handler: api.Handler(web), ReadHeaderTimeout: 5 * time.Second}
	served := make(chan error, 1)
	go func() { served <- srv.ListenAndServe() }()
	slog.Info("web: serving the counter", "http", httpAddr, "grpc", lis.Addr().String())
	select {
	case <-ctx.Done():
	case err := <-served:
		return errors.Join(err, stop(context.Background()))
	}
	return errors.Join(within(5*time.Second, srv.Shutdown), within(5*time.Second, stop))
}

// within runs f with a context that ends after d.
func within(d time.Duration, f func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(context.Background(), d)
	defer cancel()
	return f(ctx)
}
