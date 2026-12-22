package transceivercollector

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"
	"syscall"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	log "github.com/sirupsen/logrus"
	"github.com/wobcom/go-ethtool"
)

// fakeReader answers like go-ethtool on an interface whose driver info reads and whose module
// EEPROM read fails.
type fakeReader struct{ err error }

func (f fakeReader) NewInterface(name string, ignoreEepromReadErrors bool) (*ethtool.Interface, error) {
	iface := &ethtool.Interface{Name: name, DriverInfo: &ethtool.DriverInfo{DriverName: "fake"}}
	if ignoreEepromReadErrors {
		return iface, nil
	}
	return iface, f.err
}

func TestEEPROMReadFailures(t *testing.T) {
	denied := fmt.Errorf("module info: %w", syscall.EPERM)
	// go-ethtool's error when the dump itself fails: the errno is gone.
	gaveUp := errors.New("could not read EEPROM after 3 tries")

	for name, tc := range map[string]struct {
		err, probed error
		want        string
	}{
		"permission denied":            {err: denied, want: "EPERM"},
		"no module support":            {err: fmt.Errorf("module info: %w", syscall.EOPNOTSUPP)},
		"empty cage":                   {err: gaveUp, probed: syscall.ENODEV},
		"dump fails":                   {err: gaveUp, probed: syscall.EIO, want: "EIO"},
		"unreadable without any errno": {err: gaveUp, want: "_OTHER"},
	} {
		t.Run(name, func(t *testing.T) {
			c := &TransceiverCollector{}
			ch := make(chan prometheus.Metric, 16)
			errs := make(chan error, 4)
			probe := func(string) error { return tc.probed }

			if err := c.collectInterface(fakeReader{tc.err}, probe, "eth0", ch, errs); err != nil {
				t.Fatalf("the interface itself failed: %v", err)
			}
			if len(ch) != 5 {
				t.Errorf("driver metrics = %d, want 5", len(ch))
			}
			got := ""
			if len(errs) > 0 {
				err := <-errs
				var eepromErr *EEPROMError
				if !errors.As(err, &eepromErr) || eepromErr.Interface != "eth0" {
					t.Errorf("error = %v, want an EEPROMError for eth0", err)
				}
				got = errorType(err)
			}
			if got != tc.want {
				t.Errorf("error.type = %q, want %q", got, tc.want)
			}
		})
	}
}

// The loopback interface has no module. The kernel reads the command through the request pointer
// before anything else, so a wrongly built request would give EFAULT.
func TestModuleEEPROMErrnoReachesTheKernel(t *testing.T) {
	err := moduleEEPROMErrno("lo")
	if !errors.Is(err, syscall.EPERM) && !errors.Is(err, syscall.EOPNOTSUPP) {
		t.Errorf("moduleEEPROMErrno(lo) = %v, want EPERM without CAP_NET_ADMIN or EOPNOTSUPP with it", err)
	}
}

func TestEEPROMFailureIsLoggedOncePerInterface(t *testing.T) {
	var out bytes.Buffer
	log.SetOutput(&out)
	defer log.SetOutput(os.Stderr)

	s := NewSelfMetrics()
	for range 3 {
		s.LogError(&EEPROMError{Interface: "eth0", Err: syscall.EPERM})
		s.LogError(&EEPROMError{Interface: "eth1", Err: syscall.EPERM})
	}

	for _, iface := range []string{"eth0", "eth1"} {
		if got := strings.Count(out.String(), "of interface "+iface+":"); got != 1 {
			t.Errorf("%s logged %d times, want 1:\n%s", iface, got, out.String())
		}
	}
}
