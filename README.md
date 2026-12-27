# transceiver-exporter - Prometheus exporter for optical transceivers

[![Docs](https://img.shields.io/badge/docs-m7kni.io-003f40)](https://m7kni.io/transceiver-exporter/)
[![Release](https://img.shields.io/github/v/release/rknightion/transceiver-exporter)](https://github.com/rknightion/transceiver-exporter/releases/latest)
[![CI](https://github.com/rknightion/transceiver-exporter/actions/workflows/ci.yml/badge.svg)](https://github.com/rknightion/transceiver-exporter/actions/workflows/ci.yml)
[![License: GPL v3](https://img.shields.io/badge/License-GPL%20v3-blue.svg)](https://www.gnu.org/licenses/gpl-3.0)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/rknightion/transceiver-exporter/badge)](https://scorecard.dev/viewer/?uri=github.com/rknightion/transceiver-exporter)

Prometheus exporter for Linux optical transceiver diagnostics. It reads pluggable optic EEPROM over
`ethtool` (`SIOCETHTOOL`) and exposes vendor identity, interface driver details, and Digital Optical
Monitoring (DOM / DDM) metrics - module temperature, supply voltage, laser bias current, TX/RX
optical power and alarm/warning thresholds - as Prometheus gauges.

Works as a single static Go binary or container image on any Linux host or network OS (including
Cumulus Linux) whose NIC driver implements the `ethtool` module EEPROM operations, covering SFP,
SFP+, SFP28, QSFP, QSFP+ and QSFP28 modules with no hardcoded vendor list. It reads local Linux
interfaces directly and does not poll remote network switches over SNMP or gNMI.

Full documentation lives at **[m7kni.io/transceiver-exporter](https://m7kni.io/transceiver-exporter/)**.

> **Thank you to the original [wobcom](https://github.com/wobcom) authors** who created
> `transceiver-exporter` and the underlying [go-ethtool](https://github.com/wobcom/go-ethtool)
> library. This repository is an independently maintained continuation of that work; all original
> credit for the project belongs to wobcom.

## How it works

Every HTTP scrape of `/metrics` triggers a fresh, synchronous collection pass with no background
polling loop and no in-memory cache. Collection errors on one interface are logged and isolated so
remaining interfaces still export cleanly.

```mermaid
flowchart LR
    Prom["Prometheus scraper"] -->|"HTTP GET /metrics (:9458)"| Exporter["transceiver-exporter (Go)"]
    Exporter -->|"net.Interfaces() + filters"| NICs["Linux NICs (host network)"]
    NICs -->|"SIOCETHTOOL ioctls (CAP_NET_ADMIN)"| Optics["Pluggable optics EEPROM (SFP / SFP+ / QSFP)"]
    Optics -->|"DOM / DDM + vendor metadata"| Exporter
    Health["Loopback probe (-healthcheck)"] -->|"HTTP GET /healthz (127.0.0.1:9459)"| Exporter
```

See [Architecture](https://m7kni.io/transceiver-exporter/architecture/) for request lifecycle and
failure isolation details.

## Quick start

On the Linux host, use `sudo ethtool -m <interface>` to check whether the driver exposes the
module EEPROM. Look for optical diagnostic readings if you need Digital Optical Monitoring data.
If the host cannot read the module, start with the
[driver and module troubleshooting guide](https://m7kni.io/transceiver-exporter/troubleshooting/).
The exporter needs `CAP_NET_ADMIN` for the same EEPROM reads.

### Docker (recommended)

Multi-arch images (`linux/amd64`, `linux/arm64`) are published to GHCR on every release:

```bash
docker run -d \
  --name transceiver-exporter \
  --network host \
  --cap-drop ALL \
  --cap-add NET_ADMIN \
  --read-only \
  ghcr.io/rknightion/transceiver-exporter:latest
```

Metrics are exposed at `http://<host>:9458/metrics`. `--network host` is required so
`net.Interfaces()` sees host physical NICs instead of container-local interfaces, and
`--cap-add NET_ADMIN` is required for the `ethtool` `SIOCETHTOOL` ioctls. See
[Permissions](https://m7kni.io/transceiver-exporter/permissions/) for capability details.

### Docker Compose

A ready-to-use [`compose.yml`](./compose.yml) is included with all command-line flags documented
inline:

```bash
docker compose up -d
```

### Release binaries

Checksummed, SBOM-attached and cosign-signed Linux binaries (`amd64` and `arm64`) are attached to
each [GitHub release](https://github.com/rknightion/transceiver-exporter/releases/latest):

```bash
curl -LO https://github.com/rknightion/transceiver-exporter/releases/latest/download/transceiver-exporter_Linux_x86_64.tar.gz
tar xzf transceiver-exporter_Linux_x86_64.tar.gz
sudo setcap cap_net_admin=+ep ./transceiver-exporter
./transceiver-exporter -web.listen-address="[::]:9458"
```

### From source

Building from source requires Go (matching `go.mod`) and [`just`](https://just.systems):

```bash
just build
./bin/transceiver-exporter -web.listen-address="[::]:9458"
```

See [Installation](https://m7kni.io/transceiver-exporter/installation/) for checksum verification
and deployment options.

## What it collects

Interface and optics metrics are Prometheus gauges prefixed with `transceiver_exporter_`, labelled
by `interface` (and `laser_index` for per-laser optical readings). The exporter also reports the last
success, duration and errors of its own collector as `io_m7kni_exporter_collector_*`, under names
shared with other exporters.

| Area | Metrics collected |
|---|---|
| **Driver info** | Driver name, driver version, NIC firmware version, bus info and expansion ROM version reported by `ethtool`. |
| **Interface features** | Available and active NIC features per interface. Enabled by default; disable with `-collector.interface-features.enable=false` on many-port switches to avoid high series cardinality. |
| **Transceiver identity** | Form-factor identifier, encoding, power class and wattage, signalling rate, supported link lengths per media, wavelength, manufacture date code and vendor metadata (name, OUI, part number, revision, serial). |
| **Digital optical monitoring (DOM / DDM)** | Module temperature, supply voltage, per-laser bias current and per-laser TX/RX optical power, together with their high/low alarm and warning thresholds and threshold-support flags when supported by the optic. |

Optical TX/RX power and thresholds default to milliwatts (`*_milliwatts`) as read from the module.
Pass `-collector.optical-power-in-dbm` to convert and replace those series with their `*_dbm`
counterparts (`10 * log10(mW)`). Note that a `0` mW reading converts to `-Inf`, which can cause
issues with strict JSON consumers that do not implement IEEE 754 infinities.

See the full [Metrics reference](https://m7kni.io/transceiver-exporter/metrics/)
([`docs/metrics.md`](./docs/metrics.md)) and Weaver-generated
[Telemetry schema](https://m7kni.io/transceiver-exporter/telemetry/)
([`docs/telemetry.md`](./docs/telemetry.md)).

## Configuration

`transceiver-exporter` is configured via command-line flags (no config file or environment
variables):

| Flag | Default | Purpose |
|---|---|---|
| `-web.listen-address` | `[::]:9458` | HTTP listen address for Prometheus scrapes. |
| `-web.telemetry-path` | `/metrics` | HTTP path serving metrics. |
| `-web.health-listen-address` | `127.0.0.1:9459` | Loopback listen address for `/healthz`. |
| `-healthcheck` | `false` | Probe `/healthz` and exit `0` when healthy (used by container healthcheck). |
| `-collector.optical-power-in-dbm` | `false` | Emit TX/RX optical power and thresholds in dBm instead of mW. |
| `-collector.interface-features.enable` | `true` | Export `ethtool` interface features (disable on many-port switches). |
| `-exclude.interfaces` / `-include.interfaces` | `""` | Comma-separated interface filter lists (mutually exclusive). |
| `-exclude.interfaces-regex` / `-include.interfaces-regex` | `""` | Regex interface filters. |
| `-exclude.interfaces-down` | `false` | Skip administratively down interfaces. |

Run `./transceiver-exporter -help` or see the
[Configuration reference](https://m7kni.io/transceiver-exporter/configuration/) for filtering
precedence and examples.

## Documentation

- [Getting started](https://m7kni.io/transceiver-exporter/getting-started/) - run the exporter and verify your first scrape
- [Installation](https://m7kni.io/transceiver-exporter/installation/) - Docker, Compose, signed release binaries and source builds
- [Configuration](https://m7kni.io/transceiver-exporter/configuration/) - every CLI flag and interface filtering rule
- [Metrics reference](https://m7kni.io/transceiver-exporter/metrics/) - complete metric catalogue, labels and emission rules
- [Permissions](https://m7kni.io/transceiver-exporter/permissions/) - why `CAP_NET_ADMIN` is needed and how the container bounds privileges
- [Deployment](https://m7kni.io/transceiver-exporter/deployment/) - Prometheus scrape configuration, systemd and container patterns
- [Troubleshooting](https://m7kni.io/transceiver-exporter/troubleshooting/) - missing EEPROM metrics, driver support and `-Inf` dBm readings

## Maintainer

- `@rknightion` (this continuation)

## Original authors

The original `transceiver-exporter` and the underlying
[go-ethtool](https://github.com/wobcom/go-ethtool) library were created at
[wobcom](https://github.com/wobcom):

- `@fluepke`
- `@BarbarossaTM`
- `@vidister`
