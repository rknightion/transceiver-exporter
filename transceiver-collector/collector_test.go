package transceivercollector

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	log "github.com/sirupsen/logrus"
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

type featureFixtureCollector struct {
	*TransceiverCollector
}

func (c featureFixtureCollector) Collect(ch chan<- prometheus.Metric) {
	const iface = "feature-test"
	if !c.collectInterfaceFeatures {
		c.exportMetricsForInterface(&ethtool.Interface{Name: iface}, ch, nil)
		return
	}
	// Use the descriptors the collector emits, without querying a real NIC.
	ch <- prometheus.MustNewConstMetric(interfaceFeatureActiveDesc, prometheus.GaugeValue, 0, iface, "fixture-offload")
	ch <- prometheus.MustNewConstMetric(interfaceFeatureAvailableDesc, prometheus.GaugeValue, 1, iface, "fixture-offload")
}

func TestPedanticRegistryInterfaceFeatures(t *testing.T) {
	for _, tc := range []struct {
		name    string
		enabled bool
	}{
		{name: "enabled", enabled: true},
		{name: "disabled", enabled: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			registry := prometheus.NewPedanticRegistry()
			collector := NewCollector(nil, nil, nil, nil, false, tc.enabled, false)
			registry.MustRegister(featureFixtureCollector{collector})
			families, err := registry.Gather()
			if err != nil {
				t.Fatalf("gather interface feature metrics: %v", err)
			}
			var got []string
			for _, family := range families {
				got = append(got, family.GetName())
			}
			var want []string
			if tc.enabled {
				want = []string{
					"transceiver_exporter_interface_feature_active",
					"transceiver_exporter_interface_feature_available",
				}
			}
			if !slices.Equal(got, want) {
				t.Errorf("gathered metric families = %q, want %q", got, want)
			}
		})
	}
}

type fakeLaserEEPROM struct {
	eeprom.EEPROM
	monitoring bool
	lasers     []eeprom.Laser
}

func (rom fakeLaserEEPROM) SupportsMonitoring() bool  { return rom.monitoring }
func (rom fakeLaserEEPROM) GetLasers() []eeprom.Laser { return rom.lasers }

type fixtureEEPROMs map[string]eeprom.EEPROM

func (roms fixtureEEPROMs) NewInterface(name string, _ bool) (*ethtool.Interface, error) {
	return &ethtool.Interface{Name: name, Eeprom: roms[name]}, nil
}

// eepromScrapeCollector replaces hardware discovery with synthetic interfaces.
type eepromScrapeCollector struct {
	*TransceiverCollector
	roms fixtureEEPROMs
	self *SelfMetrics
}

func (c eepromScrapeCollector) Describe(ch chan<- *prometheus.Desc) {
	c.TransceiverCollector.Describe(ch)
	c.self.Describe(ch)
}

func (c eepromScrapeCollector) Collect(ch chan<- prometheus.Metric) {
	start := time.Now()
	errs := make(chan error)
	done := make(chan error, 1)
	go func() {
		defer close(errs)
		failed := 0
		var lastErr error
		for name := range c.roms {
			if err := c.collectInterface(c.roms, nil, name, ch, errs); err != nil {
				failed++
				lastErr = err
			}
		}
		done <- interfaceFailure(len(c.roms), failed, lastErr)
	}()
	var diagnostics []error
	for err := range errs {
		c.self.LogError(err)
		diagnostics = append(diagnostics, err)
	}
	c.self.Record(time.Since(start), diagnostics, <-done)
	c.self.Collect(ch)
}

func scrapeEEPROMs(t *testing.T, roms fixtureEEPROMs) string {
	t.Helper()
	return scrapeEEPROMsWithPowerUnit(t, roms, false)
}

func scrapeEEPROMsWithPowerUnit(t *testing.T, roms fixtureEEPROMs, powerUnitdBm bool) string {
	t.Helper()
	registry := prometheus.NewPedanticRegistry()
	registry.MustRegister(eepromScrapeCollector{
		TransceiverCollector: &TransceiverCollector{powerUnitdBm: powerUnitdBm},
		roms:                 roms,
		self:                 NewSelfMetrics(),
	})
	recorder := httptest.NewRecorder()
	promhttp.HandlerFor(registry, promhttp.HandlerOpts{}).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("scrape returned HTTP %d: %s", recorder.Code, recorder.Body)
	}
	return recorder.Body.String()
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
	body := scrapeEEPROMs(t, fixtureEEPROMs{
		"optic-test": fakeLaserEEPROM{EEPROM: rom, monitoring: true, lasers: lasers},
		"no-dom":     fakeLaserEEPROM{EEPROM: rom, monitoring: false, lasers: lasers},
	})

	const metric = "transceiver_exporter_laser_supports_monitoring_bool"
	var got []string
	for line := range strings.SplitSeq(body, "\n") {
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

const fixtureDecoderDetail = "synthetic decoder payload"

type failedTemperatureEEPROM struct{ eeprom.EEPROM }

func (failedTemperatureEEPROM) GetModuleTemperature() (eeprom.Measurement, error) {
	return nil, fmt.Errorf("%s: %w", fixtureDecoderDetail, syscall.EIO)
}

type failedThresholdMeasurement struct{ sff8636.Measurement }

func (*failedThresholdMeasurement) GetAlarmThresholds() (eeprom.AlarmThresholds, error) {
	return nil, errors.New(fixtureDecoderDetail)
}

type faultyLaser struct{ eeprom.Laser }

func (faultyLaser) GetBias() (eeprom.Measurement, error) {
	return &failedThresholdMeasurement{sff8636.Measurement{Value: 2, ThresholdsSupported: true}}, nil
}

func (faultyLaser) GetTxPower() (eeprom.Measurement, error) {
	return &failedThresholdMeasurement{sff8636.Measurement{Value: 1, ThresholdsSupported: true}}, nil
}

func (faultyLaser) GetRxPower() (eeprom.Measurement, error) {
	return nil, syscall.EIO
}

func TestScrapeOpticalReadFailures(t *testing.T) {
	var logs bytes.Buffer
	logger := log.StandardLogger()
	previous := logger.Out
	logger.SetOutput(&logs)
	t.Cleanup(func() { logger.SetOutput(previous) })

	rom := failedTemperatureEEPROM{&sff8636.EEPROM{
		ExtendedIdentifier: &sff8636.ExtendedIdentifier{},
		FreeSideMonitors:   &sff8636.FreeSideMonitors{SupplyVoltage: 3},
	}}
	lasers := []eeprom.Laser{
		faultyLaser{&sff8636.Laser{}},
		&sff8472.Laser{}, // No laser monitoring, so no reads should be attempted.
	}
	body := scrapeEEPROMs(t, fixtureEEPROMs{
		"optic-test": fakeLaserEEPROM{EEPROM: rom, monitoring: true, lasers: lasers},
	})

	const errorsTotal = "io_m7kni_exporter_collector_errors_total"
	var diagnostics []string
	for line := range strings.SplitSeq(body, "\n") {
		if strings.HasPrefix(line, errorsTotal+"{") {
			diagnostics = append(diagnostics, line)
		}
	}
	slices.Sort(diagnostics)
	wantDiagnostics := []string{
		errorsTotal + `{error_type="EIO",io_m7kni_exporter_collector_name="transceiver"} 2`,
		errorsTotal + `{error_type="_OTHER",io_m7kni_exporter_collector_name="transceiver"} 2`,
	}
	if !slices.Equal(diagnostics, wantDiagnostics) {
		t.Errorf("optical read error counters = %q, want %q", diagnostics, wantDiagnostics)
	}
	for _, want := range []string{
		`transceiver_exporter_module_voltage_volts{interface="optic-test"} 3`,
		`transceiver_exporter_module_voltage_supports_thresholds_bool{interface="optic-test"} 0`,
		`transceiver_exporter_laser_bias_current_milliamperes{interface="optic-test",laser_index="0"} 2`,
		`transceiver_exporter_laser_tx_power_milliwatts{interface="optic-test",laser_index="0"} 1`,
		`transceiver_exporter_laser_tx_power_supports_thresholds_bool{interface="optic-test",laser_index="0"} 1`,
	} {
		if !strings.Contains(body, want+"\n") {
			t.Errorf("scrape missing %q", want)
		}
	}
	if !strings.Contains(body, `io_m7kni_exporter_collector_last_success_timestamp_seconds{io_m7kni_exporter_collector_name="transceiver"} `) {
		t.Error("partial read failures should not fail the collection")
	}
	for _, missing := range []string{
		"transceiver_exporter_module_temperature_degrees_celsius{",
		"transceiver_exporter_laser_rx_power_milliwatts{",
		"transceiver_exporter_laser_tx_power_high_alarm_threshold_milliwatts{",
	} {
		if strings.Contains(body, missing) {
			t.Errorf("scrape includes failed sample %q", missing)
		}
	}
	for _, operation := range []string{"module temperature", "laser rx power", "laser bias thresholds", "laser tx power thresholds"} {
		if !strings.Contains(logs.String(), operation) {
			t.Errorf("log missing optical read diagnostic for %s", operation)
		}
	}
	if strings.Contains(logs.String(), fixtureDecoderDetail) || strings.Contains(body, fixtureDecoderDetail) {
		t.Error("optical read diagnostics expose decoder details")
	}
}

func TestScrapeOpticalPower(t *testing.T) {
	lasers := []eeprom.Laser{
		&sff8636.Laser{
			Bias: &sff8636.Measurement{Value: 2},
			TxPower: &sff8636.Measurement{
				Value:               1,
				ThresholdsSupported: true,
				Thresholds: &sff8636.MeasurementThresholds{
					HighAlarm:   100,
					HighWarning: 10,
					LowAlarm:    0.01,
					LowWarning:  0.1,
				},
			},
			RxPower: &sff8636.Measurement{
				Value:               0.1,
				ThresholdsSupported: true,
				Thresholds: &sff8636.MeasurementThresholds{
					HighAlarm:   10,
					HighWarning: 1,
					LowAlarm:    0.001,
					LowWarning:  0.01,
				},
			},
		},
		&sff8636.Laser{
			Bias:    &sff8636.Measurement{Value: 2},
			TxPower: &sff8636.Measurement{Value: 10, ThresholdsSupported: false},
			RxPower: &sff8636.Measurement{Value: 0.01, ThresholdsSupported: false},
		},
	}
	rom := &sff8636.EEPROM{
		ExtendedIdentifier: &sff8636.ExtendedIdentifier{},
		FreeSideMonitors:   &sff8636.FreeSideMonitors{},
	}

	for _, tc := range []struct {
		name         string
		powerUnitdBm bool
		want         map[string]float64
		absent       []string
	}{
		{
			name:         "milliwatts",
			powerUnitdBm: false,
			want: map[string]float64{
				`transceiver_exporter_laser_tx_power_milliwatts{interface="optic-test",laser_index="0"}`:                        1,
				`transceiver_exporter_laser_tx_power_supports_thresholds_bool{interface="optic-test",laser_index="0"}`:          1,
				`transceiver_exporter_laser_tx_power_high_alarm_threshold_milliwatts{interface="optic-test",laser_index="0"}`:   100,
				`transceiver_exporter_laser_tx_power_high_warning_threshold_milliwatts{interface="optic-test",laser_index="0"}`: 10,
				`transceiver_exporter_laser_tx_power_low_alarm_threshold_milliwatts{interface="optic-test",laser_index="0"}`:    0.01,
				`transceiver_exporter_laser_tx_power_low_warning_threshold_milliwatts{interface="optic-test",laser_index="0"}`:  0.1,
				`transceiver_exporter_laser_rx_power_milliwatts{interface="optic-test",laser_index="0"}`:                        0.1,
				`transceiver_exporter_laser_rx_power_supports_thresholds_bool{interface="optic-test",laser_index="0"}`:          1,
				`transceiver_exporter_laser_rx_power_high_alarm_threshold_milliwatts{interface="optic-test",laser_index="0"}`:   10,
				`transceiver_exporter_laser_rx_power_high_warning_threshold_milliwatts{interface="optic-test",laser_index="0"}`: 1,
				`transceiver_exporter_laser_rx_power_low_alarm_threshold_milliwatts{interface="optic-test",laser_index="0"}`:    0.001,
				`transceiver_exporter_laser_rx_power_low_warning_threshold_milliwatts{interface="optic-test",laser_index="0"}`:  0.01,
				`transceiver_exporter_laser_tx_power_milliwatts{interface="optic-test",laser_index="1"}`:                        10,
				`transceiver_exporter_laser_tx_power_supports_thresholds_bool{interface="optic-test",laser_index="1"}`:          0,
				`transceiver_exporter_laser_rx_power_milliwatts{interface="optic-test",laser_index="1"}`:                        0.01,
				`transceiver_exporter_laser_rx_power_supports_thresholds_bool{interface="optic-test",laser_index="1"}`:          0,
			},
			absent: []string{
				"transceiver_exporter_laser_tx_power_dbm{",
				"transceiver_exporter_laser_rx_power_dbm{",
				"transceiver_exporter_laser_tx_power_high_alarm_threshold_dbm{",
				"transceiver_exporter_laser_rx_power_high_alarm_threshold_dbm{",
				`transceiver_exporter_laser_tx_power_high_alarm_threshold_milliwatts{interface="optic-test",laser_index="1"}`,
				`transceiver_exporter_laser_rx_power_high_alarm_threshold_milliwatts{interface="optic-test",laser_index="1"}`,
			},
		},
		{
			name:         "dBm",
			powerUnitdBm: true,
			want: map[string]float64{
				`transceiver_exporter_laser_tx_power_dbm{interface="optic-test",laser_index="0"}`:                        0,
				`transceiver_exporter_laser_tx_power_supports_thresholds_bool{interface="optic-test",laser_index="0"}`:   1,
				`transceiver_exporter_laser_tx_power_high_alarm_threshold_dbm{interface="optic-test",laser_index="0"}`:   20,
				`transceiver_exporter_laser_tx_power_high_warning_threshold_dbm{interface="optic-test",laser_index="0"}`: 10,
				`transceiver_exporter_laser_tx_power_low_alarm_threshold_dbm{interface="optic-test",laser_index="0"}`:    -20,
				`transceiver_exporter_laser_tx_power_low_warning_threshold_dbm{interface="optic-test",laser_index="0"}`:  -10,
				`transceiver_exporter_laser_rx_power_dbm{interface="optic-test",laser_index="0"}`:                        -10,
				`transceiver_exporter_laser_rx_power_supports_thresholds_bool{interface="optic-test",laser_index="0"}`:   1,
				`transceiver_exporter_laser_rx_power_high_alarm_threshold_dbm{interface="optic-test",laser_index="0"}`:   10,
				`transceiver_exporter_laser_rx_power_high_warning_threshold_dbm{interface="optic-test",laser_index="0"}`: 0,
				`transceiver_exporter_laser_rx_power_low_alarm_threshold_dbm{interface="optic-test",laser_index="0"}`:    -30,
				`transceiver_exporter_laser_rx_power_low_warning_threshold_dbm{interface="optic-test",laser_index="0"}`:  -20,
				`transceiver_exporter_laser_tx_power_dbm{interface="optic-test",laser_index="1"}`:                        10,
				`transceiver_exporter_laser_tx_power_supports_thresholds_bool{interface="optic-test",laser_index="1"}`:   0,
				`transceiver_exporter_laser_rx_power_dbm{interface="optic-test",laser_index="1"}`:                        -20,
				`transceiver_exporter_laser_rx_power_supports_thresholds_bool{interface="optic-test",laser_index="1"}`:   0,
			},
			absent: []string{
				"transceiver_exporter_laser_tx_power_milliwatts{",
				"transceiver_exporter_laser_rx_power_milliwatts{",
				"transceiver_exporter_laser_tx_power_high_alarm_threshold_milliwatts{",
				"transceiver_exporter_laser_rx_power_high_alarm_threshold_milliwatts{",
				`transceiver_exporter_laser_tx_power_high_alarm_threshold_dbm{interface="optic-test",laser_index="1"}`,
				`transceiver_exporter_laser_rx_power_high_alarm_threshold_dbm{interface="optic-test",laser_index="1"}`,
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := scrapeEEPROMsWithPowerUnit(t, fixtureEEPROMs{
				"optic-test": fakeLaserEEPROM{EEPROM: rom, monitoring: true, lasers: lasers},
			}, tc.powerUnitdBm)

			samples := parseSampleValues(t, body)
			for series, want := range tc.want {
				got, ok := samples[series]
				if !ok {
					t.Errorf("scrape missing %q", series)
					continue
				}
				if math.Abs(got-want) > 1e-9 {
					t.Errorf("%s = %v, want %v", series, got, want)
				}
			}
			for _, absent := range tc.absent {
				if strings.Contains(body, absent) {
					t.Errorf("scrape unexpectedly contains %q", absent)
				}
			}
		})
	}
}

func parseSampleValues(t *testing.T, body string) map[string]float64 {
	t.Helper()
	samples := make(map[string]float64)
	for line := range strings.SplitSeq(body, "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		sep := strings.LastIndex(line, " ")
		if sep < 0 {
			t.Fatalf("malformed metric line %q", line)
		}
		series, valueStr := line[:sep], line[sep+1:]
		value, err := strconv.ParseFloat(valueStr, 64)
		if err != nil {
			t.Fatalf("parse metric value for %q: %v", series, err)
		}
		samples[series] = value
	}
	return samples
}

func TestScrapeOpticalPowerThresholdReadFailureDbm(t *testing.T) {
	var logs bytes.Buffer
	logger := log.StandardLogger()
	previous := logger.Out
	logger.SetOutput(&logs)
	t.Cleanup(func() { logger.SetOutput(previous) })

	rom := &sff8636.EEPROM{
		ExtendedIdentifier: &sff8636.ExtendedIdentifier{},
		FreeSideMonitors:   &sff8636.FreeSideMonitors{},
	}
	body := scrapeEEPROMsWithPowerUnit(t, fixtureEEPROMs{
		"optic-test": fakeLaserEEPROM{
			EEPROM:     rom,
			monitoring: true,
			lasers:     []eeprom.Laser{faultyLaser{&sff8636.Laser{}}},
		},
	}, true)

	for _, want := range []string{
		`transceiver_exporter_laser_tx_power_dbm{interface="optic-test",laser_index="0"} 0`,
		`transceiver_exporter_laser_tx_power_supports_thresholds_bool{interface="optic-test",laser_index="0"} 1`,
		`io_m7kni_exporter_collector_errors_total{error_type="_OTHER",io_m7kni_exporter_collector_name="transceiver"} 2`,
	} {
		if !strings.Contains(body, want+"\n") {
			t.Errorf("scrape missing %q", want)
		}
	}
	for _, absent := range []string{
		"transceiver_exporter_laser_tx_power_high_alarm_threshold_dbm{",
		"transceiver_exporter_laser_tx_power_high_warning_threshold_dbm{",
		"transceiver_exporter_laser_tx_power_low_alarm_threshold_dbm{",
		"transceiver_exporter_laser_tx_power_low_warning_threshold_dbm{",
	} {
		if strings.Contains(body, absent) {
			t.Errorf("scrape includes threshold metric after read error: %q", absent)
		}
	}
	if !strings.Contains(logs.String(), "laser tx power thresholds") {
		t.Error("log missing optical read diagnostic for laser tx power thresholds")
	}
}

func TestName(t *testing.T) {
	c := NewCollector(nil, nil, regexp.MustCompile(""), regexp.MustCompile(""), false, true, false)
	if got := c.Name(); got != "transceiver-collector" {
		t.Errorf("Name() = %q, want %q", got, "transceiver-collector")
	}
}
