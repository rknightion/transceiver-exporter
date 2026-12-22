package main

import (
	"bytes"
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/rknightion/transceiver-exporter/internal/health"
)

func TestCompileRegexes(t *testing.T) {
	t.Run("valid regexes compile", func(t *testing.T) {
		excludeRe, includeRe, err := compileRegexes("^eth[0-9]+$", "^swp")
		if err != nil {
			t.Fatalf("compileRegexes() unexpected error: %v", err)
		}
		if !excludeRe.MatchString("eth0") {
			t.Error("compiled exclude regex should match eth0")
		}
		if !includeRe.MatchString("swp1") {
			t.Error("compiled include regex should match swp1")
		}
	})

	t.Run("empty regexes are allowed", func(t *testing.T) {
		if _, _, err := compileRegexes("", ""); err != nil {
			t.Fatalf("compileRegexes() with empty regexes: %v", err)
		}
	})

	t.Run("invalid exclude regex errors", func(t *testing.T) {
		if _, _, err := compileRegexes("eth[", ""); err == nil {
			t.Error("compileRegexes() should error on invalid exclude regex")
		}
	})

	t.Run("invalid include regex errors", func(t *testing.T) {
		if _, _, err := compileRegexes("", "swp("); err == nil {
			t.Error("compileRegexes() should error on invalid include regex")
		}
	})
}

func TestNewMetricsServerConfiguresHTTPTimeouts(t *testing.T) {
	server := newMetricsServer("127.0.0.1:0", nil)
	if got, want := server.Addr, "127.0.0.1:0"; got != want {
		t.Errorf("server address = %q, want %q", got, want)
	}
	if got, want := server.ReadHeaderTimeout, 5*time.Second; got != want {
		t.Errorf("server ReadHeaderTimeout = %s, want %s", got, want)
	}
	if got, want := server.ReadTimeout, 10*time.Second; got != want {
		t.Errorf("server ReadTimeout = %s, want %s", got, want)
	}
	if got, want := server.IdleTimeout, time.Minute; got != want {
		t.Errorf("server IdleTimeout = %s, want %s", got, want)
	}
}

func TestRunHealthcheck(t *testing.T) {
	t.Run("returns zero when /healthz is healthy", func(t *testing.T) {
		l, err := health.Listen("127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		addr := l.Addr().String()

		srvCtx, cancelSrv := context.WithCancel(context.Background())
		defer cancelSrv()
		errCh := make(chan error, 1)
		go func() {
			errCh <- health.Serve(srvCtx, l)
		}()

		var stdout, stderr bytes.Buffer
		code := run(context.Background(), []string{"-healthcheck", "-web.health-listen-address", addr}, &stdout, &stderr)
		cancelSrv()
		if err := <-errCh; err != nil {
			t.Fatalf("health.Serve() error: %v", err)
		}

		if code != 0 {
			t.Fatalf("run(-healthcheck) exit = %d, want 0 (stderr=%q)", code, stderr.String())
		}
	})

	t.Run("returns non-zero when /healthz returns non-200", func(t *testing.T) {
		unhealthy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "unhealthy", http.StatusServiceUnavailable)
		}))
		defer unhealthy.Close()

		addr := strings.TrimPrefix(unhealthy.URL, "http://")
		var stdout, stderr bytes.Buffer
		code := run(context.Background(), []string{"-healthcheck", "-web.health-listen-address", addr}, &stdout, &stderr)
		if code == 0 {
			t.Fatalf("run(-healthcheck) exit = 0 on 503 response, want non-zero")
		}
		if !strings.Contains(stderr.String(), "503") {
			t.Errorf("stderr = %q, want 503 status mention", stderr.String())
		}
	})

	t.Run("returns non-zero when /healthz is unreachable", func(t *testing.T) {
		closed, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		addr := closed.Addr().String()
		_ = closed.Close()

		var stdout, stderr bytes.Buffer
		code := run(context.Background(), []string{"-healthcheck", "-web.health-listen-address", addr}, &stdout, &stderr)
		if code == 0 {
			t.Fatalf("run(-healthcheck) exit = 0 on closed port, want non-zero")
		}
		if !strings.Contains(stderr.String(), "healthcheck:") {
			t.Errorf("stderr = %q, want healthcheck error prefix", stderr.String())
		}
	})

	t.Run("rejects non-loopback healthcheck address", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run(context.Background(), []string{"-healthcheck", "-web.health-listen-address", "0.0.0.0:9459"}, &stdout, &stderr)
		if code == 0 {
			t.Fatalf("run(-healthcheck) exit = 0 for non-loopback address, want non-zero")
		}
	})
}

func TestMetricsHandlerReportsOnItsCollector(t *testing.T) {
	scrape := func(handler http.HandlerFunc) string {
		recorder := httptest.NewRecorder()
		handler(recorder, httptest.NewRequest(http.MethodGet, "/metrics", nil))
		return recorder.Body.String()
	}
	const (
		lastSuccess = `io_m7kni_exporter_collector_last_success_timestamp_seconds{io_m7kni_exporter_collector_name="transceiver"}`
		errorsTotal = `io_m7kni_exporter_collector_errors_total{error_type="_OTHER",io_m7kni_exporter_collector_name="transceiver"}`
	)
	excludeRe, includeRe, err := compileRegexes("", "")
	if err != nil {
		t.Fatal(err)
	}

	// No interface has this name, so the collection finds nothing, which is a success.
	healthy := newMetricsHandler(cliOptions{includeInterfaces: "absent0"}, excludeRe, includeRe)
	body := scrape(healthy)
	if !strings.Contains(body, lastSuccess) || strings.Contains(body, "io_m7kni_exporter_collector_errors_total") {
		t.Errorf("successful collection, got:\n%s", body)
	}

	// Including and excluding at once fails every collection. The counts outlive a scrape.
	broken := newMetricsHandler(cliOptions{includeInterfaces: "absent0", excludeInterfaces: "absent1"}, excludeRe, includeRe)
	scrape(broken)
	body = scrape(broken)
	if strings.Contains(body, lastSuccess) || !strings.Contains(body, errorsTotal+" 2\n") {
		t.Errorf("failed collections, got:\n%s", body)
	}
}

func TestRunVersion(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run(context.Background(), []string{"-version"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run(-version) exit = %d, want 0 (stderr=%q)", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "transceiver-exporter") {
		t.Errorf("stdout = %q, want binary name", stdout.String())
	}
}

func TestRunHelp(t *testing.T) {
	for _, flagArg := range []string{"-h", "-help"} {
		t.Run(flagArg, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(context.Background(), []string{flagArg}, &stdout, &stderr)
			if code != 0 {
				t.Fatalf("run(%s) exit = %d, want 0 (stderr=%q)", flagArg, code, stderr.String())
			}
			if !strings.Contains(stderr.String(), "-healthcheck") {
				t.Errorf("stderr = %q, want usage listing -healthcheck", stderr.String())
			}
		})
	}
}
