package transceivercollector

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"go.yaml.in/yaml/v4"
)

func gatherSelfMetrics(t *testing.T, s *SelfMetrics) map[string]*dto.MetricFamily {
	t.Helper()
	registry := prometheus.NewPedanticRegistry()
	registry.MustRegister(s)
	families, err := registry.Gather()
	if err != nil {
		t.Fatalf("Gather: %v", err)
	}
	out := make(map[string]*dto.MetricFamily)
	for _, f := range families {
		out[f.GetName()] = f
	}
	return out
}

func labelsOf(m *dto.Metric) map[string]string {
	out := make(map[string]string)
	for _, l := range m.GetLabel() {
		out[l.GetName()] = l.GetValue()
	}
	return out
}

// TestRegistryMatchesSelfMetrics compares the shared metrics imported in shared.yaml, with the
// instrument, unit and attributes of the resolved registry as generated into docs/telemetry.md,
// against what SelfMetrics exposes.
func TestRegistryMatchesSelfMetrics(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "telemetry", "registry", "shared.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var shared struct {
		Imports struct {
			Metrics []string `yaml:"metrics"`
		} `yaml:"imports"`
	}
	if err := yaml.Unmarshal(data, &shared); err != nil {
		t.Fatal(err)
	}
	doc, err := os.ReadFile(filepath.Join("..", "docs", "telemetry.md"))
	if err != nil {
		t.Fatal(err)
	}

	s := NewSelfMetrics()
	s.Record(time.Second, []error{errors.New("boom")}, errors.New("boom"))
	s.Record(time.Second, nil, nil)
	families := gatherSelfMetrics(t, s)

	row := regexp.MustCompile("(?m)^\\| `(io\\.m7kni\\.[^`]+)` \\| (\\w+) \\| `([^`]+)` \\| ([^|]*) \\|")
	rows := row.FindAllStringSubmatch(string(doc), -1)
	var documented []string
	for _, r := range rows {
		name, instrument, unit := r[1], r[2], r[3]
		documented = append(documented, name)

		var labels []string
		for _, attr := range strings.Split(r[4], ",") {
			labels = append(labels, promName(strings.Trim(attr, " `")))
		}
		slices.Sort(labels)

		prom := promName(name)
		if unit == "s" {
			prom += "_seconds"
		}
		kind := dto.MetricType_GAUGE
		switch instrument {
		case "counter":
			prom += "_total"
			kind = dto.MetricType_COUNTER
		case "histogram":
			kind = dto.MetricType_HISTOGRAM
		}

		family, ok := families[prom]
		if !ok {
			t.Errorf("registry metric %s is not exposed as %s", name, prom)
			continue
		}
		if family.GetType() != kind {
			t.Errorf("%s type = %s, want %s", prom, family.GetType(), kind)
		}
		for _, m := range family.GetMetric() {
			var got []string
			for label := range labelsOf(m) {
				got = append(got, label)
			}
			slices.Sort(got)
			if !slices.Equal(got, labels) {
				t.Errorf("%s labels = %v, want %v", prom, got, labels)
			}
		}
	}

	imported := slices.Clone(shared.Imports.Metrics)
	slices.Sort(imported)
	slices.Sort(documented)
	if !slices.Equal(imported, documented) {
		t.Errorf("imported metrics %v, documented metrics %v", imported, documented)
	}
	if len(families) != len(documented) {
		t.Errorf("exposed %d metric families, registry has %d", len(families), len(documented))
	}
}

func TestSelfMetricsRecord(t *testing.T) {
	const (
		lastSuccess = "io_m7kni_exporter_collector_last_success_timestamp_seconds"
		duration    = "io_m7kni_exporter_collector_duration_seconds"
		errorsTotal = "io_m7kni_exporter_collector_errors_total"
	)
	s := NewSelfMetrics()
	if got := gatherSelfMetrics(t, s); len(got) != 0 {
		t.Fatalf("metrics before the first collection: %v", got)
	}

	denied := fmt.Errorf("interface eth0: %w", syscall.EPERM)
	s.Record(time.Second, []error{denied}, denied)
	families := gatherSelfMetrics(t, s)
	if _, ok := families[lastSuccess]; ok {
		t.Error("a failed collection reported a last success")
	}
	if got := labelsOf(families[duration].GetMetric()[0])["error_type"]; got != "EPERM" {
		t.Errorf("duration error_type = %q, want EPERM", got)
	}

	// An error that did not fail the collection counts, and the collection still succeeds.
	before := float64(time.Now().Unix())
	s.Record(time.Second, []error{denied}, nil)
	families = gatherSelfMetrics(t, s)
	if got := families[lastSuccess].GetMetric()[0].GetGauge().GetValue(); got < before {
		t.Errorf("last success = %v, want at least %v", got, before)
	}
	if got := families[errorsTotal].GetMetric()[0].GetCounter().GetValue(); got != 2 {
		t.Errorf("errors = %v, want 2", got)
	}
}

func TestInterfaceFailure(t *testing.T) {
	last := errors.New("boom")
	for _, tc := range []struct {
		monitored, failed int
		want              error
	}{
		{0, 0, nil},
		{2, 0, nil},
		{2, 1, nil},
		{2, 2, last},
	} {
		if got := interfaceFailure(tc.monitored, tc.failed, last); !errors.Is(got, tc.want) {
			t.Errorf("interfaceFailure(%d, %d) = %v, want %v", tc.monitored, tc.failed, got, tc.want)
		}
	}
}
