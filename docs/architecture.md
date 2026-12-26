---
title: Architecture
description: How transceiver-exporter talks to ethtool and what happens during one scrape.
kind: explanation
reader: operator
---

# Architecture

`transceiver-exporter` is a single Go binary with no background collection loop or cache of
readings. Collection happens synchronously for each admitted HTTP request to the metrics path. Collector
health metrics and the record of logged EEPROM errors persist between scrapes.

## Request path

1. **HTTP request arrives** at `-web.telemetry-path` (default `/metrics`). The exporter serves up to
   four metrics requests at once, including response writing. If all four slots are occupied, it
   immediately returns `503 Service Unavailable` without collecting or recording collector health
   for that request. A slot becomes available when its request finishes. The limit is fixed and
   does not affect the separate health endpoint.
2. `newMetricsHandler` (in [`main.go`](https://github.com/rknightion/transceiver-exporter/blob/main/main.go))
   builds a **fresh `prometheus.Registry`** and a fresh `TransceiverCollector` for this request
   only, parameterized by the current flag values (include/exclude lists and regexes, the
   interface-features toggle, and the dBm power-unit toggle). No reading is reused or cached.
3. The registry's `Collect` invokes the collector, which:
   - **Enumerates interfaces** via `net.Interfaces()`, applying the loopback-always-excluded rule
     and the configured include/exclude filters (see
     [Configuration](configuration.md#interface-filtering-rules)).
   - **Opens one `ethtool` handle** (`ethtool.NewEthtool()`, from
     [`wobcom/go-ethtool`](https://github.com/wobcom/go-ethtool)) for the whole scrape.
   - **For each surviving interface**, calls `tool.NewInterface(name, false)`, which pulls both the
     driver info (`ETHTOOL_GDRVINFO`-equivalent) and the module EEPROM
     (`get_module_info`/`get_module_eeprom`) over `SIOCETHTOOL` ioctls.
   - Converts what comes back into Prometheus gauges and writes them to the metrics channel.
   The wrapper then records the collection's duration and errors and writes the
   [collector health](metrics.md#collector-health) metrics, which last for the life of the process.
4. `promhttp.HandlerFor` serializes the registry's collected metrics into the Prometheus text
   exposition format and writes the HTTP response.

The collector uses the flags supplied when the exporter started. Restart the exporter to change
them. See [Configuration](configuration.md).

## Failure isolation

Collection failures are handled at two levels, both non-fatal to the HTTP response:

- **Handle-level failure** (opening `ethtool` itself fails — see
  [Permissions](permissions.md)) aborts the whole pass for that scrape; the response is still
  `200 OK`, just empty of transceiver metrics.
- **Interface-level failure** reading driver information is logged and that interface is skipped;
  every other interface in the same scrape is unaffected. A failed module EEPROM read keeps the
  interface's other metrics. See [collector health](metrics.md#collector-health) for how EEPROM
  errors are counted and logged.

Enumeration, filter, handle, interface and feature errors are carried on a dedicated channel to the
collector wrapper, which logs them at ERROR level and counts them while collection continues. Some
individual measurement errors are not logged; see [Metrics](metrics.md).

## Why per-scrape, not a polling loop

There is no interval, no ticker, and no cache of readings: each admitted scrape does the ioctl work
fresh. This keeps the implementation simple and the data always current as of the scrape instant,
at the cost of the ioctl work happening on the Prometheus scrape's own request latency rather than
being amortized in the background. In practice this is cheap — the ioctl calls are local kernel
calls with no network round trip — but it does mean a very short scrape timeout on a host with many
interfaces could, in principle, be tighter than on an exporter that serves from a pre-populated
cache.

## Package layout

| Package | Role |
|---|---|
| `main` (repo root) | Flag parsing, HTTP servers, wiring the collector into a `promhttp` handler. |
| `internal/health` | Loopback-only `/healthz` HTTP server and probe used by `-healthcheck` and the container healthcheck. |
| `transceiver-collector` | The `prometheus.Collector` implementation: interface enumeration/filtering, EEPROM-to-metric translation, and the mW→dBm conversion. |
| [`wobcom/go-ethtool`](https://github.com/wobcom/go-ethtool) (external dependency) | The actual `ethtool` ioctl calls and EEPROM parsing this exporter is built on. |
