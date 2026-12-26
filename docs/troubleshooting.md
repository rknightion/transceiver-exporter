---
title: Troubleshooting
description: Common transceiver-exporter failure modes — unsupported drivers, permission errors, missing transceivers, and missing DOM data.
kind: guide
reader: operator
---

# Troubleshooting

## Metrics requests return 503

**Symptom.** A scrape returns `503 Service Unavailable` without metrics.

**Cause.** Four metrics requests are already being served. See
[Architecture](architecture.md#request-path) for the limit.

**Fix.** Reduce overlapping scrapes, for example by staggering clients or increasing their scrape
intervals. If collections are slow, exclude interfaces you do not need or disable interface feature
collection; see [Configuration](configuration.md).

## Permission denied reading transceiver data

**Symptom.** `/metrics` returns `200 OK`, but there are no `transceiver_exporter_identifier_info`
(or any EEPROM-derived) series, and the process log shows one of:

```text
could not instantiate ethtool: <error>
error fetching information for interface <name>: <error>
error reading module EEPROM of interface <name>: <error>
```

The last is logged once for each interface, and counted on every collection in
`io_m7kni_exporter_collector_errors_total` with `error_type="EPERM"`.

**Cause.** The process lacks `CAP_NET_ADMIN`. This is not surfaced as an HTTP error — the scrape
still succeeds, it simply carries fewer or zero transceiver series. See
[Permissions](permissions.md) for exactly what's required and why a Prometheus target showing
"up" can still mean this exporter has nothing useful to report.

**Fix.** Grant `CAP_NET_ADMIN` per [Permissions](permissions.md) — `--cap-add NET_ADMIN` in
Docker/Compose, `AmbientCapabilities=CAP_NET_ADMIN` under systemd, or `setcap` on the binary.

## An interface's driver doesn't support ethtool module EEPROM

**Symptom.** An interface shows up with `driver_name_info`, `driver_version_info` etc., but never
gets `identifier_info`, `vendor_name_info`, or any other EEPROM/DOM metric — even with the correct
capability and a transceiver physically present.

**Cause.** `transceiver-exporter` has no hardcoded list of supported NIC drivers or vendors; it
calls whatever the kernel's `ethtool` `get_module_info`/`get_module_eeprom` operations return for
that interface. A driver that does not implement those operations (common for some virtual NICs,
some older or minimal drivers, and interfaces that are not pluggable-optics ports at all — a
bonded/virtual interface, a management NIC with a fixed copper PHY) simply has no EEPROM data to
read, and the exporter emits driver-info metrics only. This is expected behaviour, not a bug in
the exporter.

**Fix.** Confirm the interface actually carries a pluggable transceiver and that
`ethtool -m <interface>` on the host succeeds outside the exporter — if the host's own `ethtool`
CLI cannot read the module EEPROM either, the exporter cannot either; this is a driver/kernel
capability, not something the exporter's flags can work around. If the interface is a virtual or
non-optic interface, exclude it with `-exclude.interfaces` or `-exclude.interfaces-regex` (see
[Configuration](configuration.md)) to keep it out of your dashboards' interface lists.

## An interface with no transceiver plugged in

**Symptom.** Same as above — driver-info metrics only, no identity or DOM metrics — but on an
interface you know supports pluggable optics.

**Cause.** There is genuinely no module in the cage. The `ethtool` EEPROM read has nothing to
return.

**Fix.** Nothing to fix in the exporter; this is a correct, empty result. If you want to alert on
"port that should have optics has none", build that from the *absence* of
`transceiver_exporter_identifier_info` for an interface name you expect to always carry one,
rather than from a metric value — there is no explicit "transceiver present" boolean, presence is
implied by the identity metrics existing at all.

## A transceiver that reports no DOM data

**Symptom.** `identifier_info`, `vendor_name_info` and the other identity metrics appear for the
interface, but `module_temperature_degrees_celsius`, `module_voltage_volts`, and all
`laser_*` metrics are absent.

**Cause.** `module_supports_monitoring_bool` is `0` for this module — some transceivers,
especially older or budget optics, expose vendor/identity EEPROM fields but implement no digital
optical monitoring (DOM) page at all. This is a property of the specific transceiver hardware, not
a configuration issue.

**Fix.** Check `transceiver_exporter_module_supports_monitoring_bool` for that interface. A value
of `0` means the module itself has no DOM data to give — there is nothing further to configure.
On a DOM-capable module, check `transceiver_exporter_laser_supports_monitoring_bool` for each
laser. A value of `0` means the laser has no monitoring support, so it has no per-laser readings.
A value of `1` means the laser supports monitoring. If a supported measurement is missing, check
the process log for `error reading` with the interface and reading, then compare with
`ethtool -m <interface>` on the host. See [collector health](metrics.md#collector-health) for how
these errors are counted.

## Threshold metrics missing for a value that IS present

**Symptom.** `laser_bias_current_milliamperes` (or another measurement) has a value, but none of
its four threshold series (`high_alarm`, `high_warning`, `low_alarm`, `low_warning`) exist.

**Cause.** If `*_supports_thresholds_bool` is `0`, the module reports a live reading but not
thresholds. That is not an error. If it is `1` and the threshold read fails, the exporter still
reports the live reading and leaves out the failed thresholds.

**Fix.** Check the support metric for that measurement. For a failed read, check the process log
for the interface and the read that failed, then compare with `ethtool -m <interface>` on the host.
See [collector health](metrics.md#collector-health) for how failed reads are counted.

## dBm conversion produces `-Inf`

**Symptom.** A laser power reading of exactly `0` mW, converted with
`-collector.optical-power-in-dbm`, becomes `-Inf` rather than a finite number.

**Cause.** `10 * log10(0)` is mathematically `-Inf`; the exporter does not special-case a zero
reading. This is documented, expected math, not a bug — see [Metrics](metrics.md).

**Fix.** If your scrape or storage pipeline can't handle `-Inf` (some JSON encoders that don't
fully implement IEEE 754 choke on it — Prometheus's own text exposition format handles `-Inf`
natively), leave `-collector.optical-power-in-dbm` off and consume the milliwatt series instead,
converting downstream where you control the numeric handling.

## Interface filtering errors

**Symptom.** A scrape returns no transceiver metrics and the log says
`cannot include and exclude interfaces at the same time`.

**Cause and fix.** Both list-based include and exclude flags are set. Use only one; see
[Configuration](configuration.md#interface-filtering-rules).

An invalid include or exclude regex stops the exporter at startup with an `error compiling` log.
Correct the expression and restart the exporter.

## Health endpoint cannot start

**Symptom.** The exporter exits with a `listen health endpoint` error.

**Cause and fix.** The health address is invalid, is not loopback, or is already in use. Choose a
free loopback address and update any health probe to match. See
[Configuration](configuration.md#health-endpoint).

## Still stuck?

- **[Search existing issues](https://github.com/rknightion/transceiver-exporter/issues)**.
- **[Open a new issue](https://github.com/rknightion/transceiver-exporter/issues/new)** — include
  the exporter version (`transceiver-exporter -version`), the flags in use, the NIC driver name
  (`ethtool -i <interface>` on the host), and whether `ethtool -m <interface>` succeeds outside the
  exporter.
