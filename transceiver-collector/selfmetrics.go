package transceivercollector

import (
	"errors"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/rknightion/transceiver-exporter/internal/telemetry/semconv"
	log "github.com/sirupsen/logrus"
	otelsemconv "go.opentelemetry.io/otel/semconv/v1.43.0"
	"golang.org/x/sys/unix"
)

// collectorName is the io.m7kni.exporter.collector.name of the only collector.
const collectorName = "transceiver"

// SelfMetrics reports on the collector itself, under the names every exporter shares. It keeps
// state between scrapes, so create one for the life of the process.
type SelfMetrics struct {
	lastSuccess *prometheus.GaugeVec
	duration    *prometheus.HistogramVec
	errors      *prometheus.CounterVec

	// eepromLogged holds the interfaces whose EEPROM failure has been logged.
	eepromLogged sync.Map
}

// NewSelfMetrics returns metrics with no series: nothing is reported before the first collection,
// and no last success before the first successful one.
func NewSelfMetrics() *SelfMetrics {
	name := promName(string(semconv.IoM7kniExporterCollectorNameKey))
	nameAndError := []string{name, promName(string(otelsemconv.ErrorTypeKey))}

	return &SelfMetrics{
		lastSuccess: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: promName(semconv.IoM7kniExporterCollectorLastSuccessTimestampName) + "_seconds",
			Help: semconv.IoM7kniExporterCollectorLastSuccessTimestampDescription,
		}, []string{name}),
		duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name: promName(semconv.IoM7kniExporterCollectorDurationName) + "_seconds",
			Help: semconv.IoM7kniExporterCollectorDurationDescription,
		}, nameAndError),
		errors: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: promName(semconv.IoM7kniExporterCollectorErrorsName) + "_total",
			Help: semconv.IoM7kniExporterCollectorErrorsDescription,
		}, nameAndError),
	}
}

// LogError logs an error met while collecting. An unreadable EEPROM stays unreadable scrape after
// scrape, so it is logged once for each interface; Record still counts it every time.
func (s *SelfMetrics) LogError(err error) {
	var eepromErr *EEPROMError
	if errors.As(err, &eepromErr) {
		if _, logged := s.eepromLogged.LoadOrStore(eepromErr.Interface, true); logged {
			return
		}
	}
	log.Errorf("Error while collecting metrics: %v", err)
}

// Record stores the outcome of one collection. errs holds every error it met; failure is nil
// unless the collection as a whole failed.
func (s *SelfMetrics) Record(elapsed time.Duration, errs []error, failure error) {
	for _, err := range errs {
		s.errors.WithLabelValues(collectorName, errorType(err)).Inc()
	}

	// An empty label value is the same as an absent label to Prometheus.
	failureType := ""
	if failure != nil {
		failureType = errorType(failure)
	} else {
		s.lastSuccess.WithLabelValues(collectorName).SetToCurrentTime()
	}
	s.duration.WithLabelValues(collectorName, failureType).Observe(elapsed.Seconds())
}

// Describe implements prometheus.Collector.
func (s *SelfMetrics) Describe(ch chan<- *prometheus.Desc) {
	s.lastSuccess.Describe(ch)
	s.duration.Describe(ch)
	s.errors.Describe(ch)
}

// Collect implements prometheus.Collector.
func (s *SelfMetrics) Collect(ch chan<- prometheus.Metric) {
	s.lastSuccess.Collect(ch)
	s.duration.Collect(ch)
	s.errors.Collect(ch)
}

func promName(name string) string {
	return strings.ReplaceAll(name, ".", "_")
}

// errorType keeps error.type to a small fixed set: the errno name when the kernel returned one.
func errorType(err error) string {
	var errno syscall.Errno
	if errors.As(err, &errno) {
		if name := unix.ErrnoName(errno); name != "" {
			return name
		}
	}
	return otelsemconv.ErrorTypeOther.Value.AsString()
}

// interfaceFailure returns the error that failed a whole collection, which is the case when there
// were interfaces to read and none of them could be read.
func interfaceFailure(monitored, failed int, last error) error {
	if monitored > 0 && failed == monitored {
		return last
	}
	return nil
}
