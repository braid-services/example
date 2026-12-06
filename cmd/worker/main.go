// Command worker runs the worker node: the counter, under a supervisor,
// until it is interrupted.
//
//	go run ./cmd/worker [-worker 127.0.0.1:7001] [-web 127.0.0.1:7002]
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

	"github.com/braid-services/example/internal/counter"
	"github.com/braid-services/example/internal/node"
)

func main() {
	addrs := node.Addrs()
	flag.Parse()
	if err := run(addrs()); err != nil {
		log.Fatal(err)
	}
}

func run(addrs proc.StaticResolver) error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	// A second signal ends the program at once.
	context.AfterFunc(ctx, cancel)
	lis, err := net.Listen("tcp", addrs["worker"])
	if err != nil {
		return err
	}
	worker, stop, err := node.Start(ctx, "worker", lis, addrs)
	if err != nil {
		return err
	}
	if err := counter.Start(worker); err != nil {
		return errors.Join(err, stop(context.Background()))
	}
	slog.Info("worker: the counter runs", "grpc", lis.Addr().String())
	<-ctx.Done()
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return stop(ctx)
}
