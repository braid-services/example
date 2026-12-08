// Command app runs the whole example as one program, until it is
// interrupted: the counter under its supervisor, and the HTTP front that
// calls it, both on the node app. The node is on no gRPC server, and what
// the front sends the counter is handed over in memory.
//
//	go run ./cmd/app [-http 127.0.0.1:8080]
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

	counterv1 "github.com/braid-services/example/gen/counter/v1"
	"github.com/braid-services/example/internal/api"
	"github.com/braid-services/example/internal/counter"
	"github.com/braid-services/example/internal/node"
)

func main() {
	httpAddr := flag.String("http", "127.0.0.1:8080", "the address the HTTP front listens on")
	flag.Parse()
	if err := run(*httpAddr); err != nil {
		log.Fatal(err)
	}
}

func run(httpAddr string) error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	// A second signal ends the program at once.
	context.AfterFunc(ctx, cancel)
	lis, err := net.Listen("tcp", httpAddr)
	if err != nil {
		return err
	}
	app, stop, err := node.Alone(ctx, "app")
	if err != nil {
		return err
	}
	if err := counter.Start(app); err != nil {
		return errors.Join(err, stop(context.Background()))
	}
	slog.Info("app: the counter runs, and is served", "http", lis.Addr().String())
	// The counter is on this node: its address names app.
	err = api.Serve(ctx, lis, api.Handler(counterv1.CounterAt("app").From(app)))
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return errors.Join(err, stop(ctx))
}
