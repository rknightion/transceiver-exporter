package transceivercollector

import (
	"errors"
	"fmt"
	"net"
	"regexp"
	"strconv"
	"syscall"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/rknightion/transceiver-exporter/internal/telemetry/semconv"
	log "github.com/sirupsen/logrus"
	"github.com/wobcom/go-ethtool"
	"github.com/wobcom/go-ethtool/eeprom"
)

var (
	driverDesc              *prometheus.Desc
	driverVersionDesc       *prometheus.Desc
	firmwareVersionDesc     *prometheus.Desc
	busInfoDesc             *prometheus.Desc
	expansionRomVersionDesc *prometheus.Desc

	interfaceFeatureActiveDesc    *prometheus.Desc
	interfaceFeatureAvailableDesc *prometheus.Desc

	identifierDesc                            *prometheus.Desc
	encodingDesc                              *prometheus.Desc
	powerClassDesc                            *prometheus.Desc
	powerClassWattageDesc                     *prometheus.Desc
	signalingRateDesc                         *prometheus.Desc
	supportedLinkLengthsDesc                  *prometheus.Desc
	vendorNameDesc                            *prometheus.Desc
	vendorPNDesc                              *prometheus.Desc
	vendorRevDesc                             *prometheus.Desc
	vendorSNDesc                              *prometheus.Desc
	vendorOUIDesc                             *prometheus.Desc
	dateCodeDesc                              *prometheus.Desc
	wavelengthDesc                            *prometheus.Desc
	moduleSupportsMonitoringDesc              *prometheus.Desc
	moduleTemperatureDesc                     *prometheus.Desc
	moduleTemperatureThresholdsSupportedDesc  *prometheus.Desc
	moduleTemperatureHighAlarmThresholdDesc   *prometheus.Desc
	moduleTemperatureHighWarningThresholdDesc *prometheus.Desc
	moduleTemperatureLowAlarmThresholdDesc    *prometheus.Desc
	moduleTemperatureLowWarningThresholdDesc  *prometheus.Desc
	moduleVoltageDesc                         *prometheus.Desc
	moduleVoltageThresholdsSupportedDesc      *prometheus.Desc
	moduleVoltageHighAlarmThresholdDesc       *prometheus.Desc
	moduleVoltageHighWarningThresholdDesc     *prometheus.Desc
	moduleVoltageLowAlarmThresholdDesc        *prometheus.Desc
	moduleVoltageLowWarningThresholdDesc      *prometheus.Desc

	/* Laser monitoring information */
	laserSupportsMonitoringDesc *prometheus.Desc

	laserBiasDesc                     *prometheus.Desc
	laserBiasThresholdsSupportedDesc  *prometheus.Desc
	laserBiasHighAlarmThresholdDesc   *prometheus.Desc
	laserBiasHighWarningThresholdDesc *prometheus.Desc
	laserBiasLowAlarmThresholdDesc    *prometheus.Desc
	laserBiasLowWarningThresholdDesc  *prometheus.Desc

	laserTxPowerDescMw                      *prometheus.Desc
	laserTxPowerThresholdsSupportedDesc     *prometheus.Desc
	laserTxPowerHighAlarmThresholdDescMw    *prometheus.Desc
	laserTxPowerHighWarningThresholdDescMw  *prometheus.Desc
	laserTxPowerLowAlarmThresholdDescMw     *prometheus.Desc
	laserTxPowerLowWarningThresholdDescMw   *prometheus.Desc
	laserTxPowerDescDbm                     *prometheus.Desc
	laserTxPowerHighAlarmThresholdDescDbm   *prometheus.Desc
	laserTxPowerHighWarningThresholdDescDbm *prometheus.Desc
	laserTxPowerLowAlarmThresholdDescDbm    *prometheus.Desc
	laserTxPowerLowWarningThresholdDescDbm  *prometheus.Desc

	laserRxPowerDescMw                      *prometheus.Desc
	laserRxPowerThresholdsSupportedDesc     *prometheus.Desc
	laserRxPowerHighAlarmThresholdDescMw    *prometheus.Desc
	laserRxPowerHighWarningThresholdDescMw  *prometheus.Desc
	laserRxPowerLowAlarmThresholdDescMw     *prometheus.Desc
	laserRxPowerLowWarningThresholdDescMw   *prometheus.Desc
	laserRxPowerDescDbm                     *prometheus.Desc
	laserRxPowerHighAlarmThresholdDescDbm   *prometheus.Desc
	laserRxPowerHighWarningThresholdDescDbm *prometheus.Desc
	laserRxPowerLowAlarmThresholdDescDbm    *prometheus.Desc
	laserRxPowerLowWarningThresholdDescDbm  *prometheus.Desc
)

var laserLabels = []string{string(semconv.InterfaceKey), string(semconv.LaserIndexKey)}

// TransceiverCollector implements prometheus.Collector interface and collects various interface statistics
type TransceiverCollector struct {
	excludeInterfaces        []string
	includeInterfaces        []string
	excludeInterfacesRegex   *regexp.Regexp
	includeInterfacesRegex   *regexp.Regexp
	excludeInterfacesDown    bool
	collectInterfaceFeatures bool
	powerUnitdBm             bool
}

type measurementDesc struct {
	ValueDesc                 *prometheus.Desc
	ThresholdsSupportedDesc   *prometheus.Desc
	ThresholdsHighAlarmDesc   *prometheus.Desc
	ThresholdsHighWarningDesc *prometheus.Desc
	ThresholdsLowAlarmDesc    *prometheus.Desc
	ThresholdsLowWarningDesc  *prometheus.Desc
}

type measurementDescLightLevels struct {
	ThresholdsSupportedDesc *prometheus.Desc

	ValueDescMw                 *prometheus.Desc
	ThresholdsHighAlarmDescMw   *prometheus.Desc
	ThresholdsHighWarningDescMw *prometheus.Desc
	ThresholdsLowAlarmDescMw    *prometheus.Desc
	ThresholdsLowWarningDescMw  *prometheus.Desc

	ValueDescDbm                 *prometheus.Desc
	ThresholdsHighAlarmDescDbm   *prometheus.Desc
	ThresholdsHighWarningDescDbm *prometheus.Desc
	ThresholdsLowAlarmDescDbm    *prometheus.Desc
	ThresholdsLowWarningDescDbm  *prometheus.Desc
}

func init() {
	interfaceLabels := []string{string(semconv.InterfaceKey)}

	driverDesc = prometheus.NewDesc(semconv.TransceiverExporterDriverNameInfoName, semconv.TransceiverExporterDriverNameInfoDescription, []string{string(semconv.InterfaceKey), string(semconv.DriverNameKey)}, nil)
	driverVersionDesc = prometheus.NewDesc(semconv.TransceiverExporterDriverVersionInfoName, semconv.TransceiverExporterDriverVersionInfoDescription, []string{string(semconv.InterfaceKey), string(semconv.DriverVersionKey)}, nil)
	firmwareVersionDesc = prometheus.NewDesc(semconv.TransceiverExporterFirmwareVersionInfoName, semconv.TransceiverExporterFirmwareVersionInfoDescription, []string{string(semconv.InterfaceKey), string(semconv.FirmwareVersionKey)}, nil)
	busInfoDesc = prometheus.NewDesc(semconv.TransceiverExporterBusInfoName, semconv.TransceiverExporterBusInfoDescription, []string{string(semconv.InterfaceKey), string(semconv.BusInformationKey)}, nil)
	expansionRomVersionDesc = prometheus.NewDesc(semconv.TransceiverExporterExpansionRomVersionInfoName, semconv.TransceiverExporterExpansionRomVersionInfoDescription, []string{string(semconv.InterfaceKey), string(semconv.ExpansionRomVersionKey)}, nil)

	interfaceFeatureActiveDesc = prometheus.NewDesc(semconv.TransceiverExporterInterfaceFeatureActiveName, semconv.TransceiverExporterInterfaceFeatureActiveDescription, []string{string(semconv.InterfaceKey), string(semconv.FeatureNameKey)}, nil)
	interfaceFeatureAvailableDesc = prometheus.NewDesc(semconv.TransceiverExporterInterfaceFeatureAvailableName, semconv.TransceiverExporterInterfaceFeatureAvailableDescription, []string{string(semconv.InterfaceKey), string(semconv.FeatureNameKey)}, nil)

	identifierDesc = prometheus.NewDesc(semconv.TransceiverExporterIdentifierInfoName, semconv.TransceiverExporterIdentifierInfoDescription, []string{string(semconv.InterfaceKey), string(semconv.IdentifierKey)}, nil)
	encodingDesc = prometheus.NewDesc(semconv.TransceiverExporterEncodingInfoName, semconv.TransceiverExporterEncodingInfoDescription, []string{string(semconv.InterfaceKey), string(semconv.EncodingKey)}, nil)
	powerClassDesc = prometheus.NewDesc(semconv.TransceiverExporterPowerclassInfoName, semconv.TransceiverExporterPowerclassInfoDescription, interfaceLabels, nil)
	powerClassWattageDesc = prometheus.NewDesc(semconv.TransceiverExporterPowerclassWattsName, semconv.TransceiverExporterPowerclassWattsDescription, interfaceLabels, nil)
	signalingRateDesc = prometheus.NewDesc(semconv.TransceiverExporterSignalingrateBaudsPerSecondName, semconv.TransceiverExporterSignalingrateBaudsPerSecondDescription, interfaceLabels, nil)
	supportedLinkLengthsDesc = prometheus.NewDesc(semconv.TransceiverExporterSupportedLinkLengthMeterName, semconv.TransceiverExporterSupportedLinkLengthMeterDescription, []string{string(semconv.InterfaceKey), string(semconv.MediaKey)}, nil)
	vendorNameDesc = prometheus.NewDesc(semconv.TransceiverExporterVendorNameInfoName, semconv.TransceiverExporterVendorNameInfoDescription, []string{string(semconv.InterfaceKey), string(semconv.VendorNameKey)}, nil)
	vendorPNDesc = prometheus.NewDesc(semconv.TransceiverExporterVendorPartNumberInfoName, semconv.TransceiverExporterVendorPartNumberInfoDescription, []string{string(semconv.InterfaceKey), string(semconv.VendorPartNumberKey)}, nil)
	vendorRevDesc = prometheus.NewDesc(semconv.TransceiverExporterVendorRevisionInfoName, semconv.TransceiverExporterVendorRevisionInfoDescription, []string{string(semconv.InterfaceKey), string(semconv.VendorRevisionKey)}, nil)
	vendorSNDesc = prometheus.NewDesc(semconv.TransceiverExporterVendorSerialNumberInfoName, semconv.TransceiverExporterVendorSerialNumberInfoDescription, []string{string(semconv.InterfaceKey), string(semconv.VendorSerialNumberKey)}, nil)
	vendorOUIDesc = prometheus.NewDesc(semconv.TransceiverExporterVendorOuiInfoName, semconv.TransceiverExporterVendorOuiInfoDescription, []string{string(semconv.InterfaceKey), string(semconv.VendorOuiKey)}, nil)
	dateCodeDesc = prometheus.NewDesc(semconv.TransceiverExporterDateCodeUnixTimeName, semconv.TransceiverExporterDateCodeUnixTimeDescription, interfaceLabels, nil)
	wavelengthDesc = prometheus.NewDesc(semconv.TransceiverExporterWavelengthNanometerName, semconv.TransceiverExporterWavelengthNanometerDescription, interfaceLabels, nil)
	moduleSupportsMonitoringDesc = prometheus.NewDesc(semconv.TransceiverExporterModuleSupportsMonitoringBoolName, semconv.TransceiverExporterModuleSupportsMonitoringBoolDescription, interfaceLabels, nil)

	moduleTemperatureDesc = prometheus.NewDesc(semconv.TransceiverExporterModuleTemperatureDegreesCelsiusName, semconv.TransceiverExporterModuleTemperatureDegreesCelsiusDescription, interfaceLabels, nil)
	moduleTemperatureThresholdsSupportedDesc = prometheus.NewDesc(semconv.TransceiverExporterModuleTemperatureSupportsThresholdsBoolName, semconv.TransceiverExporterModuleTemperatureSupportsThresholdsBoolDescription, interfaceLabels, nil)
	moduleTemperatureHighAlarmThresholdDesc = prometheus.NewDesc(semconv.TransceiverExporterModuleTemperatureHighAlarmThresholdDegreesCelsiusName, semconv.TransceiverExporterModuleTemperatureHighAlarmThresholdDegreesCelsiusDescription, interfaceLabels, nil)
	moduleTemperatureHighWarningThresholdDesc = prometheus.NewDesc(semconv.TransceiverExporterModuleTemperatureHighWarningThresholdDegreesCelsiusName, semconv.TransceiverExporterModuleTemperatureHighWarningThresholdDegreesCelsiusDescription, interfaceLabels, nil)
	moduleTemperatureLowAlarmThresholdDesc = prometheus.NewDesc(semconv.TransceiverExporterModuleTemperatureLowAlarmThresholdDegreesCelsiusName, semconv.TransceiverExporterModuleTemperatureLowAlarmThresholdDegreesCelsiusDescription, interfaceLabels, nil)
	moduleTemperatureLowWarningThresholdDesc = prometheus.NewDesc(semconv.TransceiverExporterModuleTemperatureLowWarningThresholdDegreesCelsiusName, semconv.TransceiverExporterModuleTemperatureLowWarningThresholdDegreesCelsiusDescription, interfaceLabels, nil)

	moduleVoltageDesc = prometheus.NewDesc(semconv.TransceiverExporterModuleVoltageVoltsName, semconv.TransceiverExporterModuleVoltageVoltsDescription, interfaceLabels, nil)
	moduleVoltageThresholdsSupportedDesc = prometheus.NewDesc(semconv.TransceiverExporterModuleVoltageSupportsThresholdsBoolName, semconv.TransceiverExporterModuleVoltageSupportsThresholdsBoolDescription, interfaceLabels, nil)
	moduleVoltageHighAlarmThresholdDesc = prometheus.NewDesc(semconv.TransceiverExporterModuleVoltageHighAlarmThresholdVoltageName, semconv.TransceiverExporterModuleVoltageHighAlarmThresholdVoltageDescription, interfaceLabels, nil)
	moduleVoltageHighWarningThresholdDesc = prometheus.NewDesc(semconv.TransceiverExporterModuleVoltageHighWarningThresholdVoltageName, semconv.TransceiverExporterModuleVoltageHighWarningThresholdVoltageDescription, interfaceLabels, nil)
	moduleVoltageLowAlarmThresholdDesc = prometheus.NewDesc(semconv.TransceiverExporterModuleVoltageLowAlarmThresholdVoltageName, semconv.TransceiverExporterModuleVoltageLowAlarmThresholdVoltageDescription, interfaceLabels, nil)
	moduleVoltageLowWarningThresholdDesc = prometheus.NewDesc(semconv.TransceiverExporterModuleVoltageLowWarningThresholdVoltageName, semconv.TransceiverExporterModuleVoltageLowWarningThresholdVoltageDescription, interfaceLabels, nil)

	/* Laser monitoring information */
	laserSupportsMonitoringDesc = prometheus.NewDesc(semconv.TransceiverExporterLaserSupportsMonitoringBoolName, semconv.TransceiverExporterLaserSupportsMonitoringBoolDescription, laserLabels, nil)
	laserBiasDesc = prometheus.NewDesc(semconv.TransceiverExporterLaserBiasCurrentMilliamperesName, semconv.TransceiverExporterLaserBiasCurrentMilliamperesDescription, laserLabels, nil)
	laserBiasThresholdsSupportedDesc = prometheus.NewDesc(semconv.TransceiverExporterLaserBiasCurrentSupportsThresholdsBoolName, semconv.TransceiverExporterLaserBiasCurrentSupportsThresholdsBoolDescription, laserLabels, nil)
	laserBiasHighAlarmThresholdDesc = prometheus.NewDesc(semconv.TransceiverExporterLaserBiasCurrentHighAlarmThresholdMilliamperesName, semconv.TransceiverExporterLaserBiasCurrentHighAlarmThresholdMilliamperesDescription, laserLabels, nil)
	laserBiasHighWarningThresholdDesc = prometheus.NewDesc(semconv.TransceiverExporterLaserBiasCurrentHighWarningThresholdMilliamperesName, semconv.TransceiverExporterLaserBiasCurrentHighWarningThresholdMilliamperesDescription, laserLabels, nil)
	laserBiasLowAlarmThresholdDesc = prometheus.NewDesc(semconv.TransceiverExporterLaserBiasCurrentLowAlarmThresholdMilliamperesName, semconv.TransceiverExporterLaserBiasCurrentLowAlarmThresholdMilliamperesDescription, laserLabels, nil)
	laserBiasLowWarningThresholdDesc = prometheus.NewDesc(semconv.TransceiverExporterLaserBiasCurrentLowWarningThresholdMilliamperesName, semconv.TransceiverExporterLaserBiasCurrentLowWarningThresholdMilliamperesDescription, laserLabels, nil)

	// Laser tx/rx power descriptors are built here (once) rather than in NewCollector.
	// NewCollector runs on every scrape and can execute concurrently, so mutating these
	// package globals per request was a data race. Both the milliwatt and dBm families are
	// created unconditionally; Describe/Collect pick the right set from the powerUnitdBm flag.
	laserTxPowerThresholdsSupportedDesc = prometheus.NewDesc(semconv.TransceiverExporterLaserTxPowerSupportsThresholdsBoolName, semconv.TransceiverExporterLaserTxPowerSupportsThresholdsBoolDescription, laserLabels, nil)
	laserRxPowerThresholdsSupportedDesc = prometheus.NewDesc(semconv.TransceiverExporterLaserRxPowerSupportsThresholdsBoolName, semconv.TransceiverExporterLaserRxPowerSupportsThresholdsBoolDescription, laserLabels, nil)

	laserTxPowerDescDbm = prometheus.NewDesc(semconv.TransceiverExporterLaserTxPowerDbmName, semconv.TransceiverExporterLaserTxPowerDbmDescription, laserLabels, nil)
	laserTxPowerHighAlarmThresholdDescDbm = prometheus.NewDesc(semconv.TransceiverExporterLaserTxPowerHighAlarmThresholdDbmName, semconv.TransceiverExporterLaserTxPowerHighAlarmThresholdDbmDescription, laserLabels, nil)
	laserTxPowerHighWarningThresholdDescDbm = prometheus.NewDesc(semconv.TransceiverExporterLaserTxPowerHighWarningThresholdDbmName, semconv.TransceiverExporterLaserTxPowerHighWarningThresholdDbmDescription, laserLabels, nil)
	laserTxPowerLowAlarmThresholdDescDbm = prometheus.NewDesc(semconv.TransceiverExporterLaserTxPowerLowAlarmThresholdDbmName, semconv.TransceiverExporterLaserTxPowerLowAlarmThresholdDbmDescription, laserLabels, nil)
	laserTxPowerLowWarningThresholdDescDbm = prometheus.NewDesc(semconv.TransceiverExporterLaserTxPowerLowWarningThresholdDbmName, semconv.TransceiverExporterLaserTxPowerLowWarningThresholdDbmDescription, laserLabels, nil)

	laserRxPowerDescDbm = prometheus.NewDesc(semconv.TransceiverExporterLaserRxPowerDbmName, semconv.TransceiverExporterLaserRxPowerDbmDescription, laserLabels, nil)
	laserRxPowerHighAlarmThresholdDescDbm = prometheus.NewDesc(semconv.TransceiverExporterLaserRxPowerHighAlarmThresholdDbmName, semconv.TransceiverExporterLaserRxPowerHighAlarmThresholdDbmDescription, laserLabels, nil)
	laserRxPowerHighWarningThresholdDescDbm = prometheus.NewDesc(semconv.TransceiverExporterLaserRxPowerHighWarningThresholdDbmName, semconv.TransceiverExporterLaserRxPowerHighWarningThresholdDbmDescription, laserLabels, nil)
	laserRxPowerLowAlarmThresholdDescDbm = prometheus.NewDesc(semconv.TransceiverExporterLaserRxPowerLowAlarmThresholdDbmName, semconv.TransceiverExporterLaserRxPowerLowAlarmThresholdDbmDescription, laserLabels, nil)
	laserRxPowerLowWarningThresholdDescDbm = prometheus.NewDesc(semconv.TransceiverExporterLaserRxPowerLowWarningThresholdDbmName, semconv.TransceiverExporterLaserRxPowerLowWarningThresholdDbmDescription, laserLabels, nil)

	laserTxPowerDescMw = prometheus.NewDesc(semconv.TransceiverExporterLaserTxPowerMilliwattsName, semconv.TransceiverExporterLaserTxPowerMilliwattsDescription, laserLabels, nil)
	laserTxPowerHighAlarmThresholdDescMw = prometheus.NewDesc(semconv.TransceiverExporterLaserTxPowerHighAlarmThresholdMilliwattsName, semconv.TransceiverExporterLaserTxPowerHighAlarmThresholdMilliwattsDescription, laserLabels, nil)
	laserTxPowerHighWarningThresholdDescMw = prometheus.NewDesc(semconv.TransceiverExporterLaserTxPowerHighWarningThresholdMilliwattsName, semconv.TransceiverExporterLaserTxPowerHighWarningThresholdMilliwattsDescription, laserLabels, nil)
	laserTxPowerLowAlarmThresholdDescMw = prometheus.NewDesc(semconv.TransceiverExporterLaserTxPowerLowAlarmThresholdMilliwattsName, semconv.TransceiverExporterLaserTxPowerLowAlarmThresholdMilliwattsDescription, laserLabels, nil)
	laserTxPowerLowWarningThresholdDescMw = prometheus.NewDesc(semconv.TransceiverExporterLaserTxPowerLowWarningThresholdMilliwattsName, semconv.TransceiverExporterLaserTxPowerLowWarningThresholdMilliwattsDescription, laserLabels, nil)

	laserRxPowerDescMw = prometheus.NewDesc(semconv.TransceiverExporterLaserRxPowerMilliwattsName, semconv.TransceiverExporterLaserRxPowerMilliwattsDescription, laserLabels, nil)
	laserRxPowerHighAlarmThresholdDescMw = prometheus.NewDesc(semconv.TransceiverExporterLaserRxPowerHighAlarmThresholdMilliwattsName, semconv.TransceiverExporterLaserRxPowerHighAlarmThresholdMilliwattsDescription, laserLabels, nil)
	laserRxPowerHighWarningThresholdDescMw = prometheus.NewDesc(semconv.TransceiverExporterLaserRxPowerHighWarningThresholdMilliwattsName, semconv.TransceiverExporterLaserRxPowerHighWarningThresholdMilliwattsDescription, laserLabels, nil)
	laserRxPowerLowAlarmThresholdDescMw = prometheus.NewDesc(semconv.TransceiverExporterLaserRxPowerLowAlarmThresholdMilliwattsName, semconv.TransceiverExporterLaserRxPowerLowAlarmThresholdMilliwattsDescription, laserLabels, nil)
	laserRxPowerLowWarningThresholdDescMw = prometheus.NewDesc(semconv.TransceiverExporterLaserRxPowerLowWarningThresholdMilliwattsName, semconv.TransceiverExporterLaserRxPowerLowWarningThresholdMilliwattsDescription, laserLabels, nil)
}

// NewCollector initializes a new TransceiverCollector
func NewCollector(excludeInterfaces []string, includeInterfaces []string, excludeInterfacesRegex, includeInterfacesRegex *regexp.Regexp, excludeInterfacesDown bool, collectInterfaceFeatures bool, powerUnitdBm bool) *TransceiverCollector {
	return &TransceiverCollector{
		excludeInterfaces:        excludeInterfaces,
		includeInterfaces:        includeInterfaces,
		excludeInterfacesRegex:   excludeInterfacesRegex,
		includeInterfacesRegex:   includeInterfacesRegex,
		excludeInterfacesDown:    excludeInterfacesDown,
		collectInterfaceFeatures: collectInterfaceFeatures,
		powerUnitdBm:             powerUnitdBm,
	}
}

// Name returns the string "transceiver-collector"
func (t *TransceiverCollector) Name() string {
	return "transceiver-collector"
}

// Describe implements prometheus.Collector interface's Describe function
func (t *TransceiverCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- driverDesc
	ch <- driverVersionDesc
	ch <- firmwareVersionDesc
	ch <- busInfoDesc
	ch <- expansionRomVersionDesc

	if t.collectInterfaceFeatures {
		ch <- interfaceFeatureActiveDesc
		ch <- interfaceFeatureAvailableDesc
	}

	ch <- identifierDesc
	ch <- encodingDesc
	ch <- powerClassDesc
	ch <- powerClassWattageDesc
	ch <- signalingRateDesc
	ch <- supportedLinkLengthsDesc
	ch <- vendorNameDesc
	ch <- vendorPNDesc
	ch <- vendorRevDesc
	ch <- vendorSNDesc
	ch <- vendorOUIDesc
	ch <- dateCodeDesc
	ch <- wavelengthDesc
	ch <- moduleSupportsMonitoringDesc
	ch <- moduleTemperatureDesc
	ch <- moduleTemperatureThresholdsSupportedDesc
	ch <- moduleTemperatureHighAlarmThresholdDesc
	ch <- moduleTemperatureHighWarningThresholdDesc
	ch <- moduleTemperatureLowAlarmThresholdDesc
	ch <- moduleTemperatureLowWarningThresholdDesc
	ch <- moduleVoltageDesc
	ch <- moduleVoltageThresholdsSupportedDesc
	ch <- moduleVoltageHighAlarmThresholdDesc
	ch <- moduleVoltageHighWarningThresholdDesc
	ch <- moduleVoltageLowAlarmThresholdDesc
	ch <- moduleVoltageLowWarningThresholdDesc

	ch <- laserSupportsMonitoringDesc

	ch <- laserBiasDesc
	ch <- laserBiasThresholdsSupportedDesc
	ch <- laserBiasHighAlarmThresholdDesc
	ch <- laserBiasHighWarningThresholdDesc
	ch <- laserBiasLowAlarmThresholdDesc
	ch <- laserBiasLowWarningThresholdDesc

	ch <- laserTxPowerThresholdsSupportedDesc
	ch <- laserRxPowerThresholdsSupportedDesc

	if t.powerUnitdBm {
		ch <- laserTxPowerDescDbm
		ch <- laserTxPowerHighAlarmThresholdDescDbm
		ch <- laserTxPowerHighWarningThresholdDescDbm
		ch <- laserTxPowerLowAlarmThresholdDescDbm
		ch <- laserTxPowerLowWarningThresholdDescDbm

		ch <- laserRxPowerDescDbm
		ch <- laserRxPowerHighAlarmThresholdDescDbm
		ch <- laserRxPowerHighWarningThresholdDescDbm
		ch <- laserRxPowerLowAlarmThresholdDescDbm
		ch <- laserRxPowerLowWarningThresholdDescDbm
	} else {
		ch <- laserTxPowerDescMw
		ch <- laserTxPowerHighAlarmThresholdDescMw
		ch <- laserTxPowerHighWarningThresholdDescMw
		ch <- laserTxPowerLowAlarmThresholdDescMw
		ch <- laserTxPowerLowWarningThresholdDescMw

		ch <- laserRxPowerDescMw
		ch <- laserRxPowerHighAlarmThresholdDescMw
		ch <- laserRxPowerHighWarningThresholdDescMw
		ch <- laserRxPowerLowAlarmThresholdDescMw
		ch <- laserRxPowerLowWarningThresholdDescMw
	}
}

func (t *TransceiverCollector) getMonitoredInterfaces() ([]string, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return []string{}, fmt.Errorf("could not enumerate system's interfaces: %w", err)
	}

	InterfacesExcluded := len(t.excludeInterfaces) > 0
	InterfacesIncluded := len(t.includeInterfaces) > 0
	if InterfacesExcluded && InterfacesIncluded {
		return []string{}, errors.New("cannot include and exclude interfaces at the same time")
	}

	// check if the regex is a non-empty string to prevent matching no interfaces
	// when the default value of the cli flag is used
	regexIncludeValid := t.includeInterfacesRegex != nil && t.includeInterfacesRegex.String() != ""
	regexExcludeValid := t.excludeInterfacesRegex != nil && t.excludeInterfacesRegex.String() != ""

	var ifaceNames []string
	for _, iface := range interfaces {
		if iface.Flags&net.FlagLoopback > 0 {
			continue
		}
		if iface.Flags&net.FlagUp == 0 && t.excludeInterfacesDown {
			continue
		}
		if InterfacesExcluded && contains(t.excludeInterfaces, iface.Name) {
			continue
		}
		if InterfacesIncluded && !contains(t.includeInterfaces, iface.Name) {
			continue
		}
		if regexExcludeValid && t.excludeInterfacesRegex.MatchString(iface.Name) {
			continue
		}
		if regexIncludeValid && !t.includeInterfacesRegex.MatchString(iface.Name) {
			continue
		}

		ifaceNames = append(ifaceNames, iface.Name)
	}
	return ifaceNames, nil
}

// Collect reads every monitored interface. It sends each error it meets on errs and then, once, on
// done: the error that failed the whole collection, or nil.
func (t *TransceiverCollector) Collect(ch chan<- prometheus.Metric, errs chan error, done chan error) {
	var failure error
	defer func() {
		done <- failure
	}()

	ifaceNames, err := t.getMonitoredInterfaces()
	if err != nil {
		failure = err
		errs <- failure
		return
	}
	tool, err := ethtool.NewEthtool()
	if err != nil {
		failure = fmt.Errorf("could not instantiate ethtool: %w", err)
		errs <- failure
		return
	}
	defer tool.Close()

	failed := 0
	var lastErr error
	for _, ifaceName := range ifaceNames {
		log.Debugln("Collecting metrics for interface", ifaceName)
		if err := t.collectInterface(tool, moduleEEPROMErrno, ifaceName, ch, errs); err != nil {
			failed++
			lastErr = err
		}
	}
	failure = interfaceFailure(len(ifaceNames), failed, lastErr)
}

// collectInterface exports what one interface offers and sends every error it meets on errs. It
// returns an error only when nothing could be read. A failed EEPROM read keeps the other metrics.
func (t *TransceiverCollector) collectInterface(reader interfaceReader, probe func(string) error, name string, ch chan<- prometheus.Metric, errs chan error) error {
	iface, err := reader.NewInterface(name, false)
	if err != nil {
		if iface == nil || iface.DriverInfo == nil {
			err = fmt.Errorf("error fetching information for interface %s: %w", name, err)
			errs <- err
			return err
		}
		if eepromErr := eepromError(name, err, probe); eepromErr != nil {
			errs <- eepromErr
		}
	}
	t.exportMetricsForInterface(iface, ch, errs)
	return nil
}

func (t *TransceiverCollector) exportMetricsForInterface(iface *ethtool.Interface, ch chan<- prometheus.Metric, errs chan error) {
	if t.collectInterfaceFeatures {
		log.Debugln("Getting Interface features for", iface.Name)
		features, err := iface.GetFeatures()
		if err != nil {
			errs <- fmt.Errorf("error fetching features for interface %s: %w", iface.Name, err)
		} else {
			for name, status := range features {
				ch <- prometheus.MustNewConstMetric(interfaceFeatureAvailableDesc, prometheus.GaugeValue, boolToFloat64(status.Available), iface.Name, name)
				ch <- prometheus.MustNewConstMetric(interfaceFeatureActiveDesc, prometheus.GaugeValue, boolToFloat64(status.Active), iface.Name, name)
			}
		}
	}
	if iface.DriverInfo != nil {
		exportDriverInfoMetricsForInterface(iface.Name, iface.DriverInfo, ch)
	}
	if iface.Eeprom != nil {
		t.exportEEPROMMetricsForInterface(iface.Name, iface.Eeprom, ch, errs)
	}
}

func exportDriverInfoMetricsForInterface(ifaceName string, driverInfo *ethtool.DriverInfo, ch chan<- prometheus.Metric) {
	log.Debugln("Exporting Driver Info Metrics for", ifaceName)

	ch <- prometheus.MustNewConstMetric(driverDesc, prometheus.GaugeValue, 1, ifaceName, cString(driverInfo.DriverName))
	ch <- prometheus.MustNewConstMetric(driverVersionDesc, prometheus.GaugeValue, 1, ifaceName, cString(driverInfo.DriverVersion))
	ch <- prometheus.MustNewConstMetric(firmwareVersionDesc, prometheus.GaugeValue, 1, ifaceName, cString(driverInfo.FirmwareVersion))
	ch <- prometheus.MustNewConstMetric(busInfoDesc, prometheus.GaugeValue, 1, ifaceName, cString(driverInfo.BusInfo))
	ch <- prometheus.MustNewConstMetric(expansionRomVersionDesc, prometheus.GaugeValue, 1, ifaceName, cString(driverInfo.ExpansionRomVersion))
}

func (t *TransceiverCollector) exportEEPROMMetricsForInterface(ifaceName string, rom eeprom.EEPROM, ch chan<- prometheus.Metric, errs chan<- error) {
	log.Debugln("Exporting EEPROM Metrics for", ifaceName)

	ch <- prometheus.MustNewConstMetric(identifierDesc, prometheus.GaugeValue, 1, ifaceName, rom.GetIdentifier().String())
	ch <- prometheus.MustNewConstMetric(encodingDesc, prometheus.GaugeValue, 1, ifaceName, rom.GetEncoding())
	ch <- prometheus.MustNewConstMetric(powerClassDesc, prometheus.GaugeValue, float64(byte(rom.GetPowerClass())), ifaceName)
	ch <- prometheus.MustNewConstMetric(powerClassWattageDesc, prometheus.GaugeValue, rom.GetPowerClass().GetMaxPower(), ifaceName)
	ch <- prometheus.MustNewConstMetric(signalingRateDesc, prometheus.GaugeValue, rom.GetSignalingRate(), ifaceName)
	for mediaName, supportedLength := range rom.GetSupportedLinkLengths() {
		ch <- prometheus.MustNewConstMetric(supportedLinkLengthsDesc, prometheus.GaugeValue, supportedLength, ifaceName, mediaName)
	}
	ch <- prometheus.MustNewConstMetric(vendorNameDesc, prometheus.GaugeValue, 1, ifaceName, rom.GetVendorName())
	ch <- prometheus.MustNewConstMetric(vendorPNDesc, prometheus.GaugeValue, 1, ifaceName, rom.GetVendorPN())
	ch <- prometheus.MustNewConstMetric(vendorRevDesc, prometheus.GaugeValue, 1, ifaceName, rom.GetVendorRev())
	ch <- prometheus.MustNewConstMetric(vendorSNDesc, prometheus.GaugeValue, 1, ifaceName, rom.GetVendorSN())
	ch <- prometheus.MustNewConstMetric(vendorOUIDesc, prometheus.GaugeValue, 1, ifaceName, rom.GetVendorOUI().String())
	ch <- prometheus.MustNewConstMetric(dateCodeDesc, prometheus.GaugeValue, float64(rom.GetDateCode().Unix()), ifaceName)
	ch <- prometheus.MustNewConstMetric(wavelengthDesc, prometheus.GaugeValue, rom.GetWavelength(), ifaceName)
	ch <- prometheus.MustNewConstMetric(moduleSupportsMonitoringDesc, prometheus.GaugeValue, boolToFloat64(rom.SupportsMonitoring()), ifaceName)

	if rom.SupportsMonitoring() {
		temperature, err := rom.GetModuleTemperature()
		if err != nil {
			errs <- opticalReadError(ifaceName, "module temperature", err)
		} else {
			thresholdErr := exportMeasurement([]string{ifaceName}, temperature, &measurementDesc{
				moduleTemperatureDesc,
				moduleTemperatureThresholdsSupportedDesc,
				moduleTemperatureHighAlarmThresholdDesc,
				moduleTemperatureHighWarningThresholdDesc,
				moduleTemperatureLowAlarmThresholdDesc,
				moduleTemperatureLowWarningThresholdDesc,
			}, ch)
			if thresholdErr != nil {
				errs <- opticalReadError(ifaceName, "module temperature thresholds", thresholdErr)
			}
		}
		voltage, err := rom.GetModuleVoltage()
		if err != nil {
			errs <- opticalReadError(ifaceName, "module voltage", err)
		} else {
			thresholdErr := exportMeasurement([]string{ifaceName}, voltage, &measurementDesc{
				moduleVoltageDesc,
				moduleVoltageThresholdsSupportedDesc,
				moduleVoltageHighAlarmThresholdDesc,
				moduleVoltageHighWarningThresholdDesc,
				moduleVoltageLowAlarmThresholdDesc,
				moduleVoltageLowWarningThresholdDesc,
			}, ch)
			if thresholdErr != nil {
				errs <- opticalReadError(ifaceName, "module voltage thresholds", thresholdErr)
			}
		}
		for index, laser := range rom.GetLasers() {
			laserLabels := []string{ifaceName, strconv.Itoa(index)}
			supportsMonitoring := laser.SupportsMonitoring()
			ch <- prometheus.MustNewConstMetric(laserSupportsMonitoringDesc, prometheus.GaugeValue, boolToFloat64(supportsMonitoring), laserLabels...)
			if !supportsMonitoring {
				continue
			}

			bias, err := laser.GetBias()
			if err != nil {
				errs <- opticalReadError(ifaceName, "laser bias", err)
			} else {
				thresholdErr := exportMeasurement(laserLabels, bias, &measurementDesc{
					laserBiasDesc,
					laserBiasThresholdsSupportedDesc,
					laserBiasHighAlarmThresholdDesc,
					laserBiasHighWarningThresholdDesc,
					laserBiasLowAlarmThresholdDesc,
					laserBiasLowWarningThresholdDesc,
				}, ch)
				if thresholdErr != nil {
					errs <- opticalReadError(ifaceName, "laser bias thresholds", thresholdErr)
				}
			}
			txPower, err := laser.GetTxPower()
			if err != nil {
				errs <- opticalReadError(ifaceName, "laser tx power", err)
			} else {
				thresholdErr := t.exportMeasurementLightLevels(laserLabels, txPower, &measurementDescLightLevels{
					ThresholdsSupportedDesc:      laserTxPowerThresholdsSupportedDesc,
					ValueDescMw:                  laserTxPowerDescMw,
					ThresholdsHighAlarmDescMw:    laserTxPowerHighAlarmThresholdDescMw,
					ThresholdsHighWarningDescMw:  laserTxPowerHighWarningThresholdDescMw,
					ThresholdsLowAlarmDescMw:     laserTxPowerLowAlarmThresholdDescMw,
					ThresholdsLowWarningDescMw:   laserTxPowerLowWarningThresholdDescMw,
					ValueDescDbm:                 laserTxPowerDescDbm,
					ThresholdsHighAlarmDescDbm:   laserTxPowerHighAlarmThresholdDescDbm,
					ThresholdsHighWarningDescDbm: laserTxPowerHighWarningThresholdDescDbm,
					ThresholdsLowAlarmDescDbm:    laserTxPowerLowAlarmThresholdDescDbm,
					ThresholdsLowWarningDescDbm:  laserTxPowerLowWarningThresholdDescDbm,
				}, ch)
				if thresholdErr != nil {
					errs <- opticalReadError(ifaceName, "laser tx power thresholds", thresholdErr)
				}
			}
			rxPower, err := laser.GetRxPower()
			if err != nil {
				errs <- opticalReadError(ifaceName, "laser rx power", err)
			} else {
				thresholdErr := t.exportMeasurementLightLevels(laserLabels, rxPower, &measurementDescLightLevels{
					ThresholdsSupportedDesc:      laserRxPowerThresholdsSupportedDesc,
					ValueDescMw:                  laserRxPowerDescMw,
					ThresholdsHighAlarmDescMw:    laserRxPowerHighAlarmThresholdDescMw,
					ThresholdsHighWarningDescMw:  laserRxPowerHighWarningThresholdDescMw,
					ThresholdsLowAlarmDescMw:     laserRxPowerLowAlarmThresholdDescMw,
					ThresholdsLowWarningDescMw:   laserRxPowerLowWarningThresholdDescMw,
					ValueDescDbm:                 laserRxPowerDescDbm,
					ThresholdsHighAlarmDescDbm:   laserRxPowerHighAlarmThresholdDescDbm,
					ThresholdsHighWarningDescDbm: laserRxPowerHighWarningThresholdDescDbm,
					ThresholdsLowAlarmDescDbm:    laserRxPowerLowAlarmThresholdDescDbm,
					ThresholdsLowWarningDescDbm:  laserRxPowerLowWarningThresholdDescDbm,
				}, ch)
				if thresholdErr != nil {
					errs <- opticalReadError(ifaceName, "laser rx power thresholds", thresholdErr)
				}
			}
		}
	}
}

// Keep the errno for the collector health label, but not the decoder's error text.
func opticalReadError(ifaceName, reading string, err error) error {
	var errno syscall.Errno
	if errors.As(err, &errno) {
		return fmt.Errorf("error reading %s for interface %s: %w", reading, ifaceName, errno)
	}
	return fmt.Errorf("error reading %s for interface %s", reading, ifaceName)
}

func exportMeasurement(labels []string, measurement eeprom.Measurement, measurementDesc *measurementDesc, ch chan<- prometheus.Metric) error {
	ch <- prometheus.MustNewConstMetric(measurementDesc.ValueDesc, prometheus.GaugeValue, measurement.GetValue(), labels...)
	thresholdsSupported := measurement.SupportsThresholds()
	ch <- prometheus.MustNewConstMetric(measurementDesc.ThresholdsSupportedDesc, prometheus.GaugeValue, boolToFloat64(thresholdsSupported), labels...)
	if thresholdsSupported {
		thresholds, err := measurement.GetAlarmThresholds()
		if err != nil {
			return err
		}
		ch <- prometheus.MustNewConstMetric(measurementDesc.ThresholdsHighAlarmDesc, prometheus.GaugeValue, thresholds.GetHighAlarm(), labels...)
		ch <- prometheus.MustNewConstMetric(measurementDesc.ThresholdsHighWarningDesc, prometheus.GaugeValue, thresholds.GetHighWarning(), labels...)
		ch <- prometheus.MustNewConstMetric(measurementDesc.ThresholdsLowAlarmDesc, prometheus.GaugeValue, thresholds.GetLowAlarm(), labels...)
		ch <- prometheus.MustNewConstMetric(measurementDesc.ThresholdsLowWarningDesc, prometheus.GaugeValue, thresholds.GetLowWarning(), labels...)
	}
	return nil
}

func (t *TransceiverCollector) exportMeasurementLightLevels(labels []string, measurement eeprom.Measurement, measurementDesc *measurementDescLightLevels, ch chan<- prometheus.Metric) error {
	if t.powerUnitdBm {
		ch <- prometheus.MustNewConstMetric(measurementDesc.ValueDescDbm, prometheus.GaugeValue, milliwattsToDbm(measurement.GetValue()), labels...)
	} else {
		ch <- prometheus.MustNewConstMetric(measurementDesc.ValueDescMw, prometheus.GaugeValue, measurement.GetValue(), labels...)
	}

	thresholdsSupported := measurement.SupportsThresholds()
	ch <- prometheus.MustNewConstMetric(measurementDesc.ThresholdsSupportedDesc, prometheus.GaugeValue, boolToFloat64(thresholdsSupported), labels...)
	if thresholdsSupported {
		thresholds, err := measurement.GetAlarmThresholds()
		if err != nil {
			return err
		}

		if t.powerUnitdBm {
			ch <- prometheus.MustNewConstMetric(measurementDesc.ThresholdsHighAlarmDescDbm, prometheus.GaugeValue, milliwattsToDbm(thresholds.GetHighAlarm()), labels...)
			ch <- prometheus.MustNewConstMetric(measurementDesc.ThresholdsHighWarningDescDbm, prometheus.GaugeValue, milliwattsToDbm(thresholds.GetHighWarning()), labels...)
			ch <- prometheus.MustNewConstMetric(measurementDesc.ThresholdsLowAlarmDescDbm, prometheus.GaugeValue, milliwattsToDbm(thresholds.GetLowAlarm()), labels...)
			ch <- prometheus.MustNewConstMetric(measurementDesc.ThresholdsLowWarningDescDbm, prometheus.GaugeValue, milliwattsToDbm(thresholds.GetLowWarning()), labels...)
		} else {
			ch <- prometheus.MustNewConstMetric(measurementDesc.ThresholdsHighAlarmDescMw, prometheus.GaugeValue, thresholds.GetHighAlarm(), labels...)
			ch <- prometheus.MustNewConstMetric(measurementDesc.ThresholdsHighWarningDescMw, prometheus.GaugeValue, thresholds.GetHighWarning(), labels...)
			ch <- prometheus.MustNewConstMetric(measurementDesc.ThresholdsLowAlarmDescMw, prometheus.GaugeValue, thresholds.GetLowAlarm(), labels...)
			ch <- prometheus.MustNewConstMetric(measurementDesc.ThresholdsLowWarningDescMw, prometheus.GaugeValue, thresholds.GetLowWarning(), labels...)
		}
	}
	return nil
}
