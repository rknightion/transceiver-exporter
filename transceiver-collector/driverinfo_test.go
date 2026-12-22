package transceivercollector

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/wobcom/go-ethtool"
)

// A driver can leave old bytes in its fixed-size fields after the terminating NUL, and go-ethtool
// only trims NULs from the ends.
func TestDriverInfoLabelsStopAtTheFirstNUL(t *testing.T) {
	ch := make(chan prometheus.Metric, 5)
	exportDriverInfoMetricsForInterface("eth0", &ethtool.DriverInfo{
		DriverName:          "veth\x00old",
		DriverVersion:       "1.0\x000-1024",
		FirmwareVersion:     "N/A\x00old",
		BusInfo:             "tun\x00old",
		ExpansionRomVersion: "\x00old",
	}, ch)
	close(ch)

	got := make(map[string]string)
	for metric := range ch {
		var m dto.Metric
		if err := metric.Write(&m); err != nil {
			t.Fatal(err)
		}
		for _, l := range m.GetLabel() {
			got[l.GetName()] = l.GetValue()
		}
	}
	for label, want := range map[string]string{
		"driver_name":           "veth",
		"driver_version":        "1.0",
		"firmware_version":      "N/A",
		"bus_information":       "tun",
		"expansion_rom_version": "",
	} {
		if got[label] != want {
			t.Errorf("%s = %q, want %q", label, got[label], want)
		}
	}
}
