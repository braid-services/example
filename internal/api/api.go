// Package api is the web node's HTTP front for the counter on worker.
package api

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"braid.services/proc"

	counterv1 "github.com/braid-services/example/gen/counter/v1"
)

// Handler serves the counter on the worker node from the node web: POST
// /add sends it the form value n, and POST /sum calls it with n and writes
// the total it answers. What the counter or the link to worker fails with
// is answered 502, and a request that takes over 5s 503.
func Handler(web *proc.Node) http.Handler {
	counter := counterv1.CounterAt("worker")
	mux := http.NewServeMux()
	mux.HandleFunc("POST /add", func(w http.ResponseWriter, r *http.Request) {
		n, ok := number(w, r)
		if !ok {
			return
		}
		if err := counter.Add(r.Context(), web, n); err != nil {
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
		total, err := counter.Sum(r.Context(), web, n)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		_, _ = fmt.Fprintln(w, total.GetN())
	})
	return http.TimeoutHandler(mux, 5*time.Second, "the counter did not answer in time\n")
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
