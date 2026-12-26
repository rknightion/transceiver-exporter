package transceivercollector

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/wobcom/go-ethtool"
	"github.com/wobcom/go-ethtool/eeprom"
	"github.com/wobcom/go-ethtool/eeprom/sff8472"
	"github.com/wobcom/go-ethtool/eeprom/sff8636"
)

// collectDescs runs Describe and returns the emitted descriptor strings.
func collectDescs(t *testing.T, powerUnitdBm bool) []string {
	t.Helper()
	c := NewCollector(nil, nil, regexp.MustCompile(""), regexp.MustCompile(""), false, true, powerUnitdBm)

	ch := make(chan *prometheus.Desc, 128)
	c.Describe(ch)
	close(ch)

	var descs []string
	for d := range ch {
		descs = append(descs, d.String())
	}
	return descs
}

func TestDescribeUsesExporterPrefix(t *testing.T) {
	descs := collectDescs(t, false)
	if len(descs) == 0 {
		t.Fatal("Describe emitted no descriptors")
	}
	for _, d := range descs {
		if !strings.Contains(d, `fqName: "transceiver_exporter_`) {
			t.Errorf("descriptor does not use the transceiver_exporter_ prefix: %s", d)
		}
	}
}

func TestDescribePowerUnitSelection(t *testing.T) {
	mwDescs := strings.Join(collectDescs(t, false), "\n")
	if !strings.Contains(mwDescs, "laser_tx_power_milliwatts") {
		t.Error("milliwatt mode should describe laser_tx_power_milliwatts")
	}
	if strings.Contains(mwDescs, "laser_tx_power_dbm") {
		t.Error("milliwatt mode should not describe laser_tx_power_dbm")
	}

	dbmDescs := strings.Join(collectDescs(t, true), "\n")
	if !strings.Contains(dbmDescs, "laser_tx_power_dbm") {
		t.Error("dBm mode should describe laser_tx_power_dbm")
	}
	if strings.Contains(dbmDescs, "laser_tx_power_milliwatts") {
		t.Error("dBm mode should not describe laser_tx_power_milliwatts")
	}
}

// TestDescribeConcurrent exercises the path that previously raced on package-global
// descriptors. Run with -race to detect regressions.
func TestDescribeConcurrent(t *testing.T) {
	const goroutines = 16
	done := make(chan struct{})
	for i := 0; i < goroutines; i++ {
		dbm := i%2 == 0
		go func() {
			defer func() { done <- struct{}{} }()
			c := NewCollector(nil, nil, regexp.MustCompile(""), regexp.MustCompile(""), false, true, dbm)
			ch := make(chan *prometheus.Desc, 128)
			c.Describe(ch)
			close(ch)
			for range ch {
			}
		}()
	}
	for i := 0; i < goroutines; i++ {
		<-done
	}
}

type fakeLaserEEPROM struct {
	eeprom.EEPROM
	monitoring bool
	lasers     []eeprom.Laser
}

func (rom fakeLaserEEPROM) SupportsMonitoring() bool  { return rom.monitoring }
func (rom fakeLaserEEPROM) GetLasers() []eeprom.Laser { return rom.lasers }

// eepromScrapeCollector replaces hardware discovery with synthetic interfaces.
type eepromScrapeCollector struct {
	*TransceiverCollector
	roms map[string]eeprom.EEPROM
}

func (c eepromScrapeCollector) Collect(ch chan<- prometheus.Metric) {
	for name, rom := range c.roms {
		c.exportMetricsForInterface(&ethtool.Interface{Name: name, Eeprom: rom}, ch, nil)
	}
}

func TestScrapeLaserMonitoringSupport(t *testing.T) {
	lasers := []eeprom.Laser{
		&sff8636.Laser{
			Bias:    &sff8636.Measurement{Value: 2},
			TxPower: &sff8636.Measurement{Value: 1},
			RxPower: &sff8636.Measurement{Value: 1},
		},
		&sff8472.Laser{},
	}
	rom := &sff8636.EEPROM{
		ExtendedIdentifier: &sff8636.ExtendedIdentifier{},
		FreeSideMonitors:   &sff8636.FreeSideMonitors{},
	}
	registry := prometheus.NewPedanticRegistry()
	registry.MustRegister(eepromScrapeCollector{
		TransceiverCollector: &TransceiverCollector{},
		roms: map[string]eeprom.EEPROM{
			"optic-test": fakeLaserEEPROM{EEPROM: rom, monitoring: true, lasers: lasers},
			"no-dom":     fakeLaserEEPROM{EEPROM: rom, monitoring: false, lasers: lasers},
		},
	})
	recorder := httptest.NewRecorder()
	promhttp.HandlerFor(registry, promhttp.HandlerOpts{}).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("scrape returned HTTP %d: %s", recorder.Code, recorder.Body)
	}

	const metric = "transceiver_exporter_laser_supports_monitoring_bool"
	var got []string
	for line := range strings.SplitSeq(recorder.Body.String(), "\n") {
		if strings.HasPrefix(line, metric+"{") || strings.HasPrefix(line, "# TYPE "+metric+" ") {
			got = append(got, line)
		}
	}
	slices.Sort(got)
	want := []string{
		"# TYPE " + metric + " gauge",
		metric + `{interface="optic-test",laser_index="0"} 1`,
		metric + `{interface="optic-test",laser_index="1"} 0`,
	}
	if !slices.Equal(got, want) {
		t.Fatalf("laser monitoring exposition = %q, want %q", got, want)
	}
}

func TestName(t *testing.T) {
	c := NewCollector(nil, nil, regexp.MustCompile(""), regexp.MustCompile(""), false, true, false)
	if got := c.Name(); got != "transceiver-collector" {
		t.Errorf("Name() = %q, want %q", got, "transceiver-collector")
	}
}
