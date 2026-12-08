package example_test

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"braid.services/proc"

	counterv1 "github.com/braid-services/example/gen/counter/v1"
	"github.com/braid-services/example/internal/api"
	"github.com/braid-services/example/internal/counter"
	"github.com/braid-services/example/internal/node"
)

// stopped stops a node of the test when the test ends.
func stopped(t *testing.T, name string, stop func(context.Context) error) {
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := stop(ctx); err != nil {
			t.Errorf("stopping %s: %v", name, err)
		}
	})
}

// The README's walk-through on two nodes over gRPC on loopback, as
// cmd/worker and cmd/web start them.
func TestCounterAcrossNodes(t *testing.T) {
	listeners, addrs := map[string]net.Listener{}, proc.StaticResolver{}
	for _, name := range []string{"worker", "web"} {
		lis, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		listeners[name], addrs[name] = lis, lis.Addr().String()
	}
	start := func(name string) *proc.Node {
		n, stop, err := node.Start(t.Context(), name, listeners[name], addrs)
		if err != nil {
			t.Fatal(err)
		}
		stopped(t, name, stop)
		return n
	}
	worker, web := start("worker"), start("web")
	if err := counter.Start(worker); err != nil {
		t.Fatal(err)
	}
	walk(t, api.Handler(counterv1.CounterAt("worker").From(web)))
}

// The same walk-through on one node, as cmd/app starts it: the counter and
// its front are the code of the two-node test, and only the address differs.
func TestCounterInOneProgram(t *testing.T) {
	app, stop, err := node.Alone(t.Context(), "app")
	if err != nil {
		t.Fatal(err)
	}
	stopped(t, "app", stop)
	if err := counter.Start(app); err != nil {
		t.Fatal(err)
	}
	walk(t, api.Handler(counterv1.CounterAt("app").From(app)))
}

// walk takes the README's curl steps against the HTTP front h.
func walk(t *testing.T, h http.Handler) {
	t.Helper()
	front := httptest.NewServer(h)
	t.Cleanup(front.Close)

	post := func(path, n string) (int, string) {
		t.Helper()
		resp, err := http.PostForm(front.URL+path, url.Values{"n": {n}})
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(resp.Body)
		if err := errors.Join(err, resp.Body.Close()); err != nil {
			t.Fatal(err)
		}
		return resp.StatusCode, string(body)
	}
	want := func(path, n string, code int, body string) {
		t.Helper()
		if gotCode, gotBody := post(path, n); gotCode != code || gotBody != body {
			t.Errorf("POST %s n=%s: %d %q, want %d %q", path, n, gotCode, gotBody, code, body)
		}
	}

	want("/add", "2", http.StatusAccepted, "")
	want("/sum", "3", http.StatusOK, "5\n")
	want("/sum", "x", http.StatusBadRequest, "n: strconv.ParseInt: parsing \"x\": invalid syntax\n")

	// -1 fails the counter, and its supervisor starts a fresh one under the
	// same name. A call meanwhile may reach the one failing, or none.
	want("/add", "-1", http.StatusAccepted, "")
	deadline := time.Now().Add(5 * time.Second)
	for {
		code, body := post("/sum", "0")
		if code == http.StatusOK {
			if total, err := strconv.Atoi(strings.TrimSpace(body)); err != nil || total != 0 {
				t.Fatalf("%q after a restart, want 0", body)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("no counter answered after -1: %d %q", code, body)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
