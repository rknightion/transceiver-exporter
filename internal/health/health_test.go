package health

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHandlerHealthz(t *testing.T) {
	srv := httptest.NewServer(Handler())
	defer srv.Close()

	if err := Probe(context.Background(), srv.URL); err != nil {
		t.Fatalf("Probe() unexpected error: %v", err)
	}

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL+"/healthz", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /healthz status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(body)) != `{"status":"ok"}` {
		t.Fatalf("GET /healthz body = %q, want %q", strings.TrimSpace(string(body)), `{"status":"ok"}`)
	}

	postReq, err := http.NewRequestWithContext(context.Background(), http.MethodPost, srv.URL+"/healthz", nil)
	if err != nil {
		t.Fatal(err)
	}
	postResp, err := srv.Client().Do(postReq)
	if err != nil {
		t.Fatal(err)
	}
	defer postResp.Body.Close()

	if postResp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("POST /healthz status = %d, want %d", postResp.StatusCode, http.StatusMethodNotAllowed)
	}
}

func TestListenLoopbackPolicy(t *testing.T) {
	for _, invalid := range []string{"0.0.0.0:0", "[::]:0", "192.0.2.10:0", "example.com:9459", "127.0.0.1:", "not-a-host-port"} {
		if l, err := Listen(invalid); err == nil {
			_ = l.Close()
			t.Fatalf("Listen(%q) succeeded, expected loopback rejection", invalid)
		}
	}

	l, err := Listen("127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen(127.0.0.1:0) unexpected error: %v", err)
	}
	_ = l.Close()
}

func TestProbeFailures(t *testing.T) {
	unhealthy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer unhealthy.Close()

	if err := Probe(context.Background(), unhealthy.URL); err == nil {
		t.Fatal("Probe() on 503 response succeeded, expected error")
	}
	for _, badTarget := range []string{"https://127.0.0.1:9459", "http://127.0.0.1:9459/", "http://127.0.0.1:9459/healthz"} {
		if err := Probe(context.Background(), badTarget); err == nil {
			t.Fatalf("Probe(%q) succeeded, expected error", badTarget)
		}
	}
	if err := ProbeListen(context.Background(), "0.0.0.0:9459"); err == nil {
		t.Fatal("ProbeListen(0.0.0.0:9459) succeeded, expected loopback error")
	}
}

func TestServeAndProbeListen(t *testing.T) {
	l, err := Listen("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- Serve(ctx, l)
	}()

	if err := ProbeListen(context.Background(), addr); err != nil {
		cancel()
		t.Fatalf("ProbeListen(%q) unexpected error: %v", addr, err)
	}

	cancel()
	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("Serve() returned unexpected error on shutdown: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Serve() did not stop after context cancellation")
	}

	// Verify probing the closed port now fails.
	closedListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closedAddr := closedListener.Addr().String()
	_ = closedListener.Close()

	if err := ProbeListen(context.Background(), closedAddr); err == nil {
		t.Fatalf("ProbeListen(%q) succeeded on closed port", closedAddr)
	}
}
