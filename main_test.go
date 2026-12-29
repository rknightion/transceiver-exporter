package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rknightion/transceiver-exporter/internal/health"
	log "github.com/sirupsen/logrus"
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

type rootListenHook chan string

func (rootListenHook) Levels() []log.Level { return []log.Level{log.InfoLevel} }

func (hook rootListenHook) Fire(entry *log.Entry) error {
	if addr, ok := strings.CutPrefix(entry.Message, "Listening on "); ok {
		select {
		case hook <- addr:
		default:
		}
	}
	return nil
}

func TestRootPage(t *testing.T) {
	const fixtureVersion = "build<&>"
	const telemetryPath = "/custom"
	previousVersion := version
	version = fixtureVersion
	// Read the address chosen by the OS without reserving and reopening a port.
	ready := make(rootListenHook, 1)
	logger := log.StandardLogger()
	previousHooks := logger.ReplaceHooks(log.LevelHooks{log.InfoLevel: {ready}})
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	stopped := make(chan struct{})
	// Exclude all interfaces so a scrape does not read optics.
	excludeRe := regexp.MustCompile(".*")
	go func() {
		defer close(stopped)
		if err := serve(ctx, cliOptions{
			listenAddress: "127.0.0.1:0", healthListenAddress: "127.0.0.1:0", metricsPath: telemetryPath,
		}, excludeRe, nil); err != nil {
			t.Errorf("serve: %v", err)
		}
	}()
	t.Cleanup(func() {
		cancel()
		<-stopped
		logger.ReplaceHooks(previousHooks)
		version = previousVersion
	})

	var addr string
	select {
	case addr = <-ready:
	case <-stopped:
		t.Fatal("exporter stopped before announcing its HTTP address")
	case <-ctx.Done():
		t.Fatalf("waiting for exporter's HTTP address: %v", ctx.Err())
	}
	client := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{}}
	defer client.CloseIdleConnections()
	response, err := client.Get("http://" + addr + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("GET / status = %d, want %d", response.StatusCode, http.StatusOK)
	}
	if got := response.Header.Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("GET / Content-Type = %q, want text/html; charset=utf-8", got)
	}
	data, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	body := string(data)
	if !strings.HasPrefix(strings.TrimSpace(body), "<!DOCTYPE html>") {
		t.Error("root page lacks an HTML5 doctype")
	}
	if !strings.Contains(body, `<html lang="en">`) {
		t.Error(`root page lacks lang="en" on the html element`)
	}
	_, mainContent, hasMain := strings.Cut(body, "<main>")
	mainContent, _, closedMain := strings.Cut(mainContent, "</main>")
	if !hasMain || !closedMain || !strings.Contains(mainContent, "<h1>") {
		t.Error("root page lacks a main landmark around its heading")
	}
	_, title, hasTitle := strings.Cut(body, "<title>")
	title, _, closedTitle := strings.Cut(title, "</title>")
	if !hasTitle || !closedTitle || !strings.Contains(title, "build&lt;&amp;&gt;") || strings.Contains(body, fixtureVersion) {
		t.Errorf("root page title does not escape the version; got %q", title)
	}

	for _, tc := range []struct {
		path   string
		status int
	}{
		{telemetryPath, http.StatusOK},
		{"/metrics", http.StatusNotFound},
		{"/metricz", http.StatusNotFound},
	} {
		t.Run(tc.path, func(t *testing.T) {
			response, err := client.Get("http://" + addr + tc.path)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			if response.StatusCode != tc.status {
				t.Fatalf("GET %s status = %d, want %d", tc.path, response.StatusCode, tc.status)
			}
			if tc.path == telemetryPath {
				contentType := response.Header.Get("Content-Type")
				if mediaType, _, _ := strings.Cut(contentType, ";"); mediaType != "text/plain" {
					t.Errorf("GET %s Content-Type = %q, want text/plain metrics", tc.path, contentType)
				}
			}
		})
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

type collectionLogHook func()

func (collectionLogHook) Levels() []log.Level { return []log.Level{log.ErrorLevel} }

func (hook collectionLogHook) Fire(*log.Entry) error {
	hook()
	return nil
}

func TestMetricsHandlerResponses(t *testing.T) {
	const admitted = 4
	const errorsTotal = `io_m7kni_exporter_collector_errors_total{error_type="_OTHER",io_m7kni_exporter_collector_name="transceiver"}`
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	collecting, resume := make(chan struct{}), make(chan struct{})
	var collections atomic.Int32

	// The error log hook pauses collection before the outcome is recorded.
	hook := collectionLogHook(func() {
		if collections.Add(1) > admitted {
			return
		}
		select {
		case collecting <- struct{}{}:
		case <-ctx.Done():
			return
		}
		select {
		case <-resume:
		case <-ctx.Done():
		}
	})
	logger := log.StandardLogger()
	previous := logger.ReplaceHooks(log.LevelHooks{log.ErrorLevel: {hook}})
	var requests sync.WaitGroup
	defer func() {
		cancel()
		requests.Wait()
		logger.ReplaceHooks(previous)
	}()

	// Conflicting filters give a repeatable collection error without reading an optic.
	handler := newMetricsHandler(cliOptions{includeInterfaces: "absent0", excludeInterfaces: "absent1"}, nil, nil)
	responses := make(chan *httptest.ResponseRecorder, admitted+1)
	scrape := func() {
		requests.Go(func() {
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, httptest.NewRequestWithContext(ctx, http.MethodGet, "/metrics", nil))
			responses <- recorder
		})
	}
	awaitResponse := func() *httptest.ResponseRecorder {
		t.Helper()
		select {
		case response := <-responses:
			return response
		case <-ctx.Done():
			t.Fatalf("waiting for metrics response: %v", ctx.Err())
			return nil
		}
	}
	checkFresh := func(response *httptest.ResponseRecorder, count int) {
		t.Helper()
		if response.Code != http.StatusOK {
			t.Fatalf("metrics response = %d, want %d", response.Code, http.StatusOK)
		}
		if want := fmt.Sprintf("%s %d\n", errorsTotal, count); !strings.Contains(response.Body.String(), want) {
			t.Errorf("metrics response lacks fresh sample %q; got:\n%s", want, response.Body.String())
		}
	}

	for i := range admitted {
		scrape()
		select {
		case <-collecting:
		case response := <-responses:
			t.Fatalf("scrape %d returned HTTP %d before collection completed", i+1, response.Code)
		case <-ctx.Done():
			t.Fatalf("waiting for collection %d: %v", i+1, ctx.Err())
		}
	}
	scrape()
	if response := awaitResponse(); response.Code != http.StatusServiceUnavailable {
		t.Fatalf("metrics response while collections are busy = %d, want %d", response.Code, http.StatusServiceUnavailable)
	}
	for i := range admitted {
		select {
		case resume <- struct{}{}:
		case <-ctx.Done():
			t.Fatalf("resuming collection %d: %v", i+1, ctx.Err())
		}
		checkFresh(awaitResponse(), i+1)
	}

	scrape()
	checkFresh(awaitResponse(), admitted+1)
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
