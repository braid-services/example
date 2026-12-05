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

	"github.com/braid-services/example/internal/api"
	"github.com/braid-services/example/internal/counter"
	"github.com/braid-services/example/internal/node"
)

// The README's walk-through: two nodes over gRPC on loopback, as the
// commands start them, and the web node's HTTP front, as curl calls it.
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
		t.Cleanup(func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := stop(ctx); err != nil {
				t.Errorf("stopping %s: %v", name, err)
			}
		})
		return n
	}
	worker, web := start("worker"), start("web")
	if err := counter.Start(worker); err != nil {
		t.Fatal(err)
	}
	front := httptest.NewServer(api.Handler(web))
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
