// Package api is the HTTP front for the counter, wherever it runs.
package api

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"time"

	"braid.services/proc"

	counterv1 "github.com/braid-services/example/gen/counter/v1"
)

// Handler serves counter from the node from: POST /add sends it the form
// value n, and POST /sum calls it with n and writes the total it answers.
// The address says where the counter runs: on from itself, or on another
// node, over gRPC. What the counter or the link to its node fails with is
// answered 502, and a request that takes over 5s 503.
func Handler(from *proc.Node, counter counterv1.CounterAddr) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /add", func(w http.ResponseWriter, r *http.Request) {
		n, ok := number(w, r)
		if !ok {
			return
		}
		if err := counter.Add(r.Context(), from, n); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	})
	mux.HandleFunc("POST /sum", func(w http.ResponseWriter, r *http.Request) {
		n, ok := number(w, r)
		if !ok {
			return
		}
		total, err := counter.Sum(r.Context(), from, n)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		_, _ = fmt.Fprintln(w, total.GetN())
	})
	return http.TimeoutHandler(mux, 5*time.Second, "the counter did not answer in time\n")
}

// Serve serves h on lis until ctx ends, then gives the requests in flight
// the 5s Handler allows them and closes what is left. A connection that
// sends no request in 2s is closed. A server that fails ends Serve early,
// with its error.
func Serve(ctx context.Context, lis net.Listener, h http.Handler) error {
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 2 * time.Second}
	served := make(chan error, 1)
	go func() { served <- srv.Serve(lis) }()
	select {
	case <-ctx.Done():
	case err := <-served:
		return err
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); !errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	return srv.Close()
}

// number reads the form value n, or answers 400 when it is not an integer.
func number(w http.ResponseWriter, r *http.Request) (*counterv1.Number, bool) {
	n, err := strconv.ParseInt(r.FormValue("n"), 10, 64)
	if err != nil {
		http.Error(w, "n: "+err.Error(), http.StatusBadRequest)
		return nil, false
	}
	return &counterv1.Number{N: n}, true
}
