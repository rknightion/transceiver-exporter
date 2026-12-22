package transceivercollector

import (
	"errors"
	"fmt"
	"syscall"
	"unsafe"

	"github.com/wobcom/go-ethtool"
	"golang.org/x/sys/unix"
)

type interfaceReader interface {
	NewInterface(name string, ignoreEepromReadErrors bool) (*ethtool.Interface, error)
}

// EEPROMError is a module EEPROM that could not be read on an interface that otherwise could.
type EEPROMError struct {
	Interface string
	Err       error
}

func (e *EEPROMError) Error() string {
	return fmt.Sprintf("error reading module EEPROM of interface %s: %v", e.Interface, e.Err)
}

func (e *EEPROMError) Unwrap() error { return e.Err }

// eepromError classifies a failed module EEPROM read, and returns nil when there is no module to
// read. go-ethtool drops the errno of a failed EEPROM dump, so probe asks the kernel for it again.
func eepromError(name string, err error, probe func(string) error) error {
	var errno syscall.Errno
	if !errors.As(err, &errno) {
		if probed := probe(name); probed != nil {
			err = probed
		}
	}
	// EOPNOTSUPP: the driver has no module to read. ENODEV: the cage is empty.
	if errors.Is(err, unix.EOPNOTSUPP) || errors.Is(err, unix.ENODEV) {
		return nil
	}
	return &EEPROMError{Interface: name, Err: err}
}

// moduleEEPROMErrno reads one byte of the module EEPROM and returns the kernel's error, if any.
func moduleEEPROMErrno(name string) error {
	ifr, err := unix.NewIfreq(name)
	if err != nil {
		return err
	}
	fd, err := unix.Socket(unix.AF_INET, unix.SOCK_DGRAM|unix.SOCK_CLOEXEC, unix.IPPROTO_IP)
	if err != nil {
		return err
	}
	defer func() { _ = unix.Close(fd) }()

	// struct ethtool_eeprom with room for one byte.
	request := struct {
		cmd, magic, offset, length uint32
		data                       [4]byte
	}{cmd: unix.ETHTOOL_GMODULEEEPROM, length: 1}

	// struct ifreq, with its union holding the pointer to the request.
	arg := struct {
		name [unix.IFNAMSIZ]byte
		data unsafe.Pointer
		_    [16]byte
	}{data: unsafe.Pointer(&request)} //nolint:gosec // the ethtool ioctl takes a pointer
	copy(arg.name[:], ifr.Name())

	//nolint:gosec // the ethtool ioctl takes a pointer
	if _, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(fd), unix.SIOCETHTOOL, uintptr(unsafe.Pointer(&arg))); errno != 0 {
		return errno
	}
	return nil
}
