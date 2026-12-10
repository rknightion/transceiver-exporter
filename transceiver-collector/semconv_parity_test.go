package transceivercollector

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/rknightion/transceiver-exporter/internal/telemetry/semconv"
	"go.opentelemetry.io/otel/attribute"
	"go.yaml.in/yaml/v4"
)

type registryDoc struct {
	Groups []registryGroup `yaml:"groups"`
}

type registryGroup struct {
	ID         string              `yaml:"id"`
	Type       string              `yaml:"type"`
	MetricName string              `yaml:"metric_name"`
	Brief      string              `yaml:"brief"`
	Instrument string              `yaml:"instrument"`
	Attributes []registryAttrEntry `yaml:"attributes"`
}

type registryAttrEntry struct {
	ID  string `yaml:"id"`
	Ref string `yaml:"ref"`
}

type parsedDesc struct {
	fqName string
	help   string
	labels []string
}

var descPattern = regexp.MustCompile(`^Desc\{fqName: "([^"]+)", help: "([^"]*)", unit: "[^"]*", constLabels: \{\}, variableLabels: \{([^}]*)\}\}$`)

func parseDesc(t *testing.T, d *prometheus.Desc) parsedDesc {
	t.Helper()
	raw := d.String()
	m := descPattern.FindStringSubmatch(raw)
	if m == nil {
		t.Fatalf("unexpected Desc.String() format: %s", raw)
	}
	var labels []string
	if m[3] != "" {
		labels = strings.Split(m[3], ",")
	}
	slices.Sort(labels)
	return parsedDesc{
		fqName: m[1],
		help:   m[2],
		labels: labels,
	}
}

func collectAllExporterDescs(t *testing.T) map[string]parsedDesc {
	t.Helper()
	out := make(map[string]parsedDesc)

	addDesc := func(d *prometheus.Desc) {
		p := parseDesc(t, d)
		out[p.fqName] = p
	}

	for _, dbm := range []bool{false, true} {
		c := NewCollector(nil, nil, regexp.MustCompile(""), regexp.MustCompile(""), false, true, dbm)
		ch := make(chan *prometheus.Desc, 128)
		c.Describe(ch)
		close(ch)
		for d := range ch {
			addDesc(d)
		}
	}

	// Interface feature descriptors are emitted during Collect when collectInterfaceFeatures is true.
	addDesc(interfaceFeatureActiveDesc)
	addDesc(interfaceFeatureAvailableDesc)

	return out
}

func loadRegistryFile(t *testing.T, name string) registryDoc {
	t.Helper()
	path := filepath.Join("..", "telemetry", "registry", name)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var doc registryDoc
	if err := yaml.Unmarshal(data, &doc); err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	return doc
}

func TestRegistryMatchesCollectorDescriptors(t *testing.T) {
	attrDoc := loadRegistryFile(t, "attributes.yaml")
	metricDoc := loadRegistryFile(t, "metrics.yaml")

	definedAttrs := make(map[string]bool)
	for _, g := range attrDoc.Groups {
		if g.Type != "attribute_group" {
			continue
		}
		for _, a := range g.Attributes {
			definedAttrs[a.ID] = true
		}
	}

	registryMetrics := make(map[string]parsedDesc)
	referencedAttrs := make(map[string]bool)
	for _, g := range metricDoc.Groups {
		if g.Type != "metric" {
			continue
		}
		var labels []string
		for _, a := range g.Attributes {
			if !definedAttrs[a.Ref] {
				t.Errorf("metric %s references undefined attribute %q", g.MetricName, a.Ref)
			}
			referencedAttrs[a.Ref] = true
			labels = append(labels, a.Ref)
		}
		slices.Sort(labels)
		registryMetrics[g.MetricName] = parsedDesc{
			fqName: g.MetricName,
			help:   strings.TrimSpace(g.Brief),
			labels: labels,
		}
	}

	for attr := range definedAttrs {
		if !referencedAttrs[attr] {
			t.Errorf("attribute %q in attributes.yaml is not referenced by any metric", attr)
		}
	}

	collectorDescs := collectAllExporterDescs(t)
	if len(collectorDescs) != len(registryMetrics) {
		t.Errorf("descriptor count mismatch: collector=%d, registry=%d", len(collectorDescs), len(registryMetrics))
	}

	for name, want := range registryMetrics {
		got, ok := collectorDescs[name]
		if !ok {
			t.Errorf("registry metric %q missing from collector", name)
			continue
		}
		if got.help != want.help {
			t.Errorf("metric %q help mismatch: collector=%q, registry=%q", name, got.help, want.help)
		}
		if !reflect.DeepEqual(got.labels, want.labels) {
			t.Errorf("metric %q labels mismatch: collector=%v, registry=%v", name, got.labels, want.labels)
		}
	}

	for name := range collectorDescs {
		if _, ok := registryMetrics[name]; !ok {
			t.Errorf("collector metric %q missing from telemetry/registry/metrics.yaml", name)
		}
	}
}

func TestPublishedPrometheusContractUnchanged(t *testing.T) {
	ifaceOnly := []string{"interface"}
	laserOnly := []string{"interface", "laser_index"}

	wantContract := map[string][]string{
		"transceiver_exporter_driver_name_info":                                          {"driver_name", "interface"},
		"transceiver_exporter_driver_version_info":                                       {"driver_version", "interface"},
		"transceiver_exporter_firmware_version_info":                                     {"firmware_version", "interface"},
		"transceiver_exporter_bus_info":                                                  {"bus_information", "interface"},
		"transceiver_exporter_expansion_rom_version_info":                                {"expansion_rom_version", "interface"},
		"transceiver_exporter_interface_feature_active":                                  {"feature_name", "interface"},
		"transceiver_exporter_interface_feature_available":                               {"feature_name", "interface"},
		"transceiver_exporter_identifier_info":                                           {"identifier", "interface"},
		"transceiver_exporter_encoding_info":                                             {"encoding", "interface"},
		"transceiver_exporter_powerclass_info":                                           ifaceOnly,
		"transceiver_exporter_powerclass_watts":                                          ifaceOnly,
		"transceiver_exporter_signalingrate_bauds_per_second":                            ifaceOnly,
		"transceiver_exporter_supported_link_length_meter":                               {"interface", "media"},
		"transceiver_exporter_vendor_name_info":                                          {"interface", "vendor_name"},
		"transceiver_exporter_vendor_part_number_info":                                   {"interface", "vendor_part_number"},
		"transceiver_exporter_vendor_revision_info":                                      {"interface", "vendor_revision"},
		"transceiver_exporter_vendor_serial_number_info":                                 {"interface", "vendor_serial_number"},
		"transceiver_exporter_vendor_oui_info":                                           {"interface", "vendor_oui"},
		"transceiver_exporter_date_code_unix_time":                                       ifaceOnly,
		"transceiver_exporter_wavelength_nanometer":                                      ifaceOnly,
		"transceiver_exporter_module_supports_monitoring_bool":                           ifaceOnly,
		"transceiver_exporter_module_temperature_degrees_celsius":                        ifaceOnly,
		"transceiver_exporter_module_temperature_supports_thresholds_bool":               ifaceOnly,
		"transceiver_exporter_module_temperature_high_alarm_threshold_degrees_celsius":   ifaceOnly,
		"transceiver_exporter_module_temperature_high_warning_threshold_degrees_celsius": ifaceOnly,
		"transceiver_exporter_module_temperature_low_alarm_threshold_degrees_celsius":    ifaceOnly,
		"transceiver_exporter_module_temperature_low_warning_threshold_degrees_celsius":  ifaceOnly,
		"transceiver_exporter_module_voltage_volts":                                      ifaceOnly,
		"transceiver_exporter_module_voltage_supports_thresholds_bool":                   ifaceOnly,
		"transceiver_exporter_module_voltage_high_alarm_threshold_voltage":               ifaceOnly,
		"transceiver_exporter_module_voltage_high_warning_threshold_voltage":             ifaceOnly,
		"transceiver_exporter_module_voltage_low_alarm_threshold_voltage":                ifaceOnly,
		"transceiver_exporter_module_voltage_low_warning_threshold_voltage":              ifaceOnly,
		"transceiver_exporter_laser_supports_monitoring_bool":                            laserOnly,
		"transceiver_exporter_laser_bias_current_milliamperes":                           laserOnly,
		"transceiver_exporter_laser_bias_current_supports_thresholds_bool":               laserOnly,
		"transceiver_exporter_laser_bias_current_high_alarm_threshold_milliamperes":      laserOnly,
		"transceiver_exporter_laser_bias_current_high_warning_threshold_milliamperes":    laserOnly,
		"transceiver_exporter_laser_bias_current_low_alarm_threshold_milliamperes":       laserOnly,
		"transceiver_exporter_laser_bias_current_low_warning_threshold_milliamperes":     laserOnly,
		"transceiver_exporter_laser_tx_power_supports_thresholds_bool":                   laserOnly,
		"transceiver_exporter_laser_rx_power_supports_thresholds_bool":                   laserOnly,
		"transceiver_exporter_laser_tx_power_dbm":                                        laserOnly,
		"transceiver_exporter_laser_tx_power_high_alarm_threshold_dbm":                   laserOnly,
		"transceiver_exporter_laser_tx_power_high_warning_threshold_dbm":                 laserOnly,
		"transceiver_exporter_laser_tx_power_low_alarm_threshold_dbm":                    laserOnly,
		"transceiver_exporter_laser_tx_power_low_warning_threshold_dbm":                  laserOnly,
		"transceiver_exporter_laser_rx_power_dbm":                                        laserOnly,
		"transceiver_exporter_laser_rx_power_high_alarm_threshold_dbm":                   laserOnly,
		"transceiver_exporter_laser_rx_power_high_warning_threshold_dbm":                 laserOnly,
		"transceiver_exporter_laser_rx_power_low_alarm_threshold_dbm":                    laserOnly,
		"transceiver_exporter_laser_rx_power_low_warning_threshold_dbm":                  laserOnly,
		"transceiver_exporter_laser_tx_power_milliwatts":                                 laserOnly,
		"transceiver_exporter_laser_tx_power_high_alarm_threshold_milliwatts":            laserOnly,
		"transceiver_exporter_laser_tx_power_high_warning_threshold_milliwatts":          laserOnly,
		"transceiver_exporter_laser_tx_power_low_alarm_threshold_milliwatts":             laserOnly,
		"transceiver_exporter_laser_tx_power_low_warning_threshold_milliwatts":           laserOnly,
		"transceiver_exporter_laser_rx_power_milliwatts":                                 laserOnly,
		"transceiver_exporter_laser_rx_power_high_alarm_threshold_milliwatts":            laserOnly,
		"transceiver_exporter_laser_rx_power_high_warning_threshold_milliwatts":          laserOnly,
		"transceiver_exporter_laser_rx_power_low_alarm_threshold_milliwatts":             laserOnly,
		"transceiver_exporter_laser_rx_power_low_warning_threshold_milliwatts":           laserOnly,
	}

	gotDescs := collectAllExporterDescs(t)
	if len(gotDescs) != len(wantContract) {
		t.Fatalf("exported metric count = %d, want %d", len(gotDescs), len(wantContract))
	}

	for name, wantLabels := range wantContract {
		got, ok := gotDescs[name]
		if !ok {
			t.Errorf("published metric %q missing", name)
			continue
		}
		if !reflect.DeepEqual(got.labels, wantLabels) {
			t.Errorf("published metric %q labels = %v, want %v", name, got.labels, wantLabels)
		}
	}

	// Verify generated semconv attribute keys match the published Prometheus label names.
	wantKeys := map[attribute.Key]string{
		semconv.BusInformationKey:      "bus_information",
		semconv.DriverNameKey:          "driver_name",
		semconv.DriverVersionKey:       "driver_version",
		semconv.EncodingKey:            "encoding",
		semconv.ExpansionRomVersionKey: "expansion_rom_version",
		semconv.FeatureNameKey:         "feature_name",
		semconv.FirmwareVersionKey:     "firmware_version",
		semconv.IdentifierKey:          "identifier",
		semconv.InterfaceKey:           "interface",
		semconv.LaserIndexKey:          "laser_index",
		semconv.MediaKey:               "media",
		semconv.VendorNameKey:          "vendor_name",
		semconv.VendorOuiKey:           "vendor_oui",
		semconv.VendorPartNumberKey:    "vendor_part_number",
		semconv.VendorRevisionKey:      "vendor_revision",
		semconv.VendorSerialNumberKey:  "vendor_serial_number",
	}
	for gotKey, wantName := range wantKeys {
		if string(gotKey) != wantName {
			t.Errorf("semconv attribute key = %q, want %q", string(gotKey), wantName)
		}
	}
}
