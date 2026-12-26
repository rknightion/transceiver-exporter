package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rknightion/transceiver-exporter/internal/health"
	transceivercollector "github.com/rknightion/transceiver-exporter/transceiver-collector"
	log "github.com/sirupsen/logrus"
)

// version is the fallback for un-injected builds. Official release and Docker
// builds override it via -ldflags "-X main.version=...". Keep it as "dev" so a
// plain `go build`/`go install` never reports a stale release number.
var version = "dev"

const (
	serverReadHeaderTimeout = 5 * time.Second
	serverReadTimeout       = 10 * time.Second
	serverIdleTimeout       = 60 * time.Second
	serverShutdownTimeout   = 5 * time.Second
)

type cliOptions struct {
	showHelp                 bool
	showVersion              bool
	healthcheck              bool
	listenAddress            string
	healthListenAddress      string
	metricsPath              string
	collectInterfaceFeatures bool
	excludeInterfaces        string
	includeInterfaces        string
	excludeInterfacesRegex   string
	includeInterfacesRegex   string
	excludeInterfacesDown    bool
	powerUnitdBm             bool
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	opts, code := parseOptions(args, stderr)
	if code != 0 {
		return code
	}

	if opts.showHelp {
		return 0
	}

	if opts.showVersion {
		printVersion(stdout)
		return 0
	}

	if opts.healthcheck {
		probeCtx, cancel := context.WithTimeout(ctx, health.DefaultProbeTimeout)
		defer cancel()
		if err := health.ProbeListen(probeCtx, opts.healthListenAddress); err != nil {
			fmt.Fprintf(stderr, "healthcheck: %v\n", err)
			return 1
		}
		return 0
	}

	excludeRe, includeRe, err := compileRegexes(opts.excludeInterfacesRegex, opts.includeInterfacesRegex)
	if err != nil {
		log.Error(err)
		return 1
	}

	if err := serve(ctx, opts, excludeRe, includeRe); err != nil {
		log.Error(err)
		return 1
	}
	return 0
}

func parseOptions(args []string, stderr io.Writer) (cliOptions, int) {
	var opts cliOptions
	fs := flag.NewFlagSet("transceiver-exporter", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.BoolVar(&opts.showVersion, "version", false, "Print version and exit")
	fs.BoolVar(&opts.healthcheck, "healthcheck", false, "Probe the loopback /healthz endpoint and exit")
	fs.StringVar(&opts.listenAddress, "web.listen-address", "[::]:9458", "Address to listen on")
	fs.StringVar(&opts.healthListenAddress, "web.health-listen-address", health.DefaultListenAddress, "Loopback address to listen on for /healthz")
	fs.StringVar(&opts.metricsPath, "web.telemetry-path", "/metrics", "Path under which to expose metrics")
	fs.BoolVar(&opts.collectInterfaceFeatures, "collector.interface-features.enable", true, "Collect interface features")
	fs.StringVar(&opts.excludeInterfaces, "exclude.interfaces", "", "Comma separated list of interfaces to exclude")
	fs.StringVar(&opts.includeInterfaces, "include.interfaces", "", "Comma separated list of interfaces to include")
	fs.StringVar(&opts.excludeInterfacesRegex, "exclude.interfaces-regex", "", "Regex of interfaces to exclude")
	fs.StringVar(&opts.includeInterfacesRegex, "include.interfaces-regex", "", "Regex of interfaces to include")
	fs.BoolVar(&opts.excludeInterfacesDown, "exclude.interfaces-down", false, "Don't report on interfaces being management DOWN")
	fs.BoolVar(&opts.powerUnitdBm, "collector.optical-power-in-dbm", false, "Report optical powers in dBm instead of mW (default false -> mW)")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			opts.showHelp = true
			return opts, 0
		}
		return opts, 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(stderr, "unexpected arguments: %s\n", strings.Join(fs.Args(), " "))
		return opts, 2
	}
	if opts.showVersion && opts.healthcheck {
		fmt.Fprintln(stderr, "-version and -healthcheck cannot be combined")
		return opts, 2
	}
	return opts, 0
}

func printVersion(w io.Writer) {
	fmt.Fprintln(w, "transceiver-exporter")
	fmt.Fprintf(w, "Version: %s\n", version)
	fmt.Fprintln(w, "Maintainer: @rknightion")
	fmt.Fprintln(w, "Original authors: @fluepke, @BarbarossaTM, @vidister (wobcom)")
	fmt.Fprintln(w, "Metrics Exporter for pluggable transceivers on Linux based hosts / switches")
}

// compileRegexes compiles the CLI regex flags and returns an error if either is invalid.
func compileRegexes(excludePattern, includePattern string) (*regexp.Regexp, *regexp.Regexp, error) {
	excludeRe, err := regexp.Compile(excludePattern)
	if err != nil {
		return nil, nil, fmt.Errorf("error compiling exclude.interfaces-regex: %w", err)
	}
	includeRe, err := regexp.Compile(includePattern)
	if err != nil {
		return nil, nil, fmt.Errorf("error compiling include.interfaces-regex: %w", err)
	}
	return excludeRe, includeRe, nil
}

func serve(ctx context.Context, opts cliOptions, excludeRe, includeRe *regexp.Regexp) error {
	log.Infof("Starting transceiver-exporter (version: %s)\n", version)

	healthListener, err := health.Listen(opts.healthListenAddress)
	if err != nil {
		return fmt.Errorf("listen health endpoint: %w", err)
	}
	defer healthListener.Close()

	metricsListener, err := net.Listen("tcp", opts.listenAddress)
	if err != nil {
		return fmt.Errorf("listen metrics endpoint %q: %w", opts.listenAddress, err)
	}
	defer metricsListener.Close()

	mux := http.NewServeMux()
	escapedVersion := html.EscapeString(version)
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<html>
            <head><title>transceiver-exporter (Version ` + escapedVersion + `)</title></head>
            <body>
            <h1>transceiver-exporter</h1>
            </body>
            </html>`))
	})
	mux.HandleFunc(opts.metricsPath, newMetricsHandler(opts, excludeRe, includeRe))

	metricsServer := newMetricsServer(opts.listenAddress, mux)

	log.Infof("Listening on %s", metricsListener.Addr())
	log.Infof("Health endpoint listening on %s", healthListener.Addr())

	serveCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, 2)
	go func() {
		err := metricsServer.Serve(metricsListener)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		errCh <- err
	}()
	go func() {
		errCh <- health.Serve(serveCtx, healthListener)
	}()

	var firstErr error
	remaining := 2
	select {
	case <-serveCtx.Done():
	case err := <-errCh:
		firstErr = err
		remaining = 1
		cancel()
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), serverShutdownTimeout)
	defer shutdownCancel()
	_ = metricsServer.Shutdown(shutdownCtx)
	cancel()

	for range remaining {
		if err := <-errCh; err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// newMetricsServer applies bounded connection setup and keep-alive waits while leaving
// scraper response time under the handler's control.
func newMetricsServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: serverReadHeaderTimeout,
		ReadTimeout:       serverReadTimeout,
		IdleTimeout:       serverIdleTimeout,
	}
}

type transceiverCollectorWrapper struct {
	collector *transceivercollector.TransceiverCollector
	self      *transceivercollector.SelfMetrics
}

func (t transceiverCollectorWrapper) Collect(ch chan<- prometheus.Metric) {
	errs := make(chan error)
	done := make(chan error)
	var met []error
	start := time.Now()
	go t.collector.Collect(ch, errs, done)
	for {
		select {
		case err := <-errs:
			t.self.LogError(err)
			met = append(met, err)
		case failure := <-done:
			t.self.Record(time.Since(start), met, failure)
			// Sent from here, after Record, so a scrape reports its own collection.
			t.self.Collect(ch)
			return
		}
	}
}

func (t transceiverCollectorWrapper) Describe(ch chan<- *prometheus.Desc) {
	t.collector.Describe(ch)
	t.self.Describe(ch)
}

func splitTrimmedInterfaces(raw string) []string {
	if len(raw) == 0 {
		return nil
	}
	parts := strings.Split(raw, ",")
	for i, part := range parts {
		parts[i] = strings.Trim(part, " ")
	}
	return parts
}

func newMetricsHandler(opts cliOptions, excludeRe, includeRe *regexp.Regexp) http.HandlerFunc {
	excludedIfaceNames := splitTrimmedInterfaces(opts.excludeInterfaces)
	includedIfaceNames := splitTrimmedInterfaces(opts.includeInterfaces)
	selfMetrics := transceivercollector.NewSelfMetrics()
	inFlight := make(chan struct{}, 4)

	return func(w http.ResponseWriter, request *http.Request) {
		select {
		case inFlight <- struct{}{}:
			defer func() { <-inFlight }()
		default:
			http.Error(w, http.StatusText(http.StatusServiceUnavailable), http.StatusServiceUnavailable)
			return
		}

		registry := prometheus.NewRegistry()
		transceiverCollector := transceivercollector.NewCollector(
			excludedIfaceNames,
			includedIfaceNames,
			excludeRe,
			includeRe,
			opts.excludeInterfacesDown,
			opts.collectInterfaceFeatures,
			opts.powerUnitdBm,
		)
		wrapper := &transceiverCollectorWrapper{
			collector: transceiverCollector,
			self:      selfMetrics,
		}

		registry.MustRegister(wrapper)
		l := log.New()
		l.Level = log.ErrorLevel

		promhttp.HandlerFor(registry, promhttp.HandlerOpts{
			ErrorLog:      l,
			ErrorHandling: promhttp.ContinueOnError,
		}).ServeHTTP(w, request)
	}
}
