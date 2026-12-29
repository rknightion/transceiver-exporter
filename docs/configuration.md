---
title: Configuration
description: Every transceiver-exporter command-line flag, its default, and what it controls.
kind: reference
reader: operator
---

# Configuration Reference

`transceiver-exporter` is configured entirely by **command-line flags** — there is no config file
and no environment-variable layer. Every flag below is read directly from
[`main.go`](https://github.com/rknightion/transceiver-exporter/blob/main/main.go).

| Flag | Type | Default | Description |
|---|---|---|---|
| `-version` | bool | `false` | Print the version, maintainer and original-author credit, then exit. Cannot be combined with `-healthcheck`. |
| `-healthcheck` | bool | `false` | Probe the loopback `/healthz` endpoint and exit `0` when healthy or `1` when unhealthy. |
| `-web.listen-address` | string | `[::]:9458` | Address the HTTP server listens on. |
| `-web.health-listen-address` | string | `127.0.0.1:9459` | Loopback address the `/healthz` HTTP server listens on (must be loopback). When overriding this in a container (including host-networked Compose), override the container `healthcheck` with the same `-web.health-listen-address` flag because the baked-in `Dockerfile` `HEALTHCHECK` probes the default `127.0.0.1:9459`. |
| `-web.telemetry-path` | string | `/metrics` | Path under which metrics are exposed. |
| `-collector.interface-features.enable` | bool | `true` | Collect `ethtool` interface features (offloads etc.) as `transceiver_exporter_interface_feature_active`/`_available`. Consider disabling on a many-port switch — this can produce a large number of series per interface. |
| `-collector.optical-power-in-dbm` | bool | `false` | Report laser TX/RX power (and their thresholds) in dBm instead of milliwatts. When enabled, the `*_milliwatts` power metrics are **replaced** by `*_dbm` counterparts, not emitted alongside them — see [Metrics](metrics.md). |
| `-exclude.interfaces` | string | `""` | Comma-separated list of interface names to exclude from collection. |
| `-exclude.interfaces-regex` | string | `""` | Regular expression of interface names to exclude. |
| `-exclude.interfaces-down` | bool | `false` | Don't report on interfaces that are administratively down (`net.FlagUp` not set). |
| `-include.interfaces` | string | `""` | Comma-separated list of interface names to include. When set, only these interfaces are collected. |
| `-include.interfaces-regex` | string | `""` | Regular expression of interface names to include. |

## Metrics endpoint

The landing page is served at `/`. Unregistered paths such as `/metricz` return `404 Not Found`.
When upgrading, change any checks that used an unregistered path for the landing page to use `/`;
otherwise, they receive a 404 response.

If you change `-web.telemetry-path`, update your Prometheus `metrics_path` to match. For example,
with `-web.telemetry-path=/custom`, a scrape of `/metrics` returns 404 and fails.

## Health endpoint

The exporter starts a separate loopback HTTP server for `GET /healthz`. It returns `200 OK` and
`{"status":"ok"}` while the server is running. This is a process liveness check; it does not
check EEPROM access or the metrics scrape. Run `transceiver-exporter -healthcheck` to probe it;
pass the same `-web.health-listen-address` as the server if you changed the address. The probe
waits up to `3s` and exits `1` if the request fails or returns a non-200 status.

The image checks health every `30s`, with a `5s` timeout, `10s` start period and three retries.
If you change the health address in a container, override its health check to pass the same address.
For example, replace the Compose service `command` and add its `healthcheck`:

```yaml
command:
  - --web.health-listen-address=127.0.0.1:9460
healthcheck:
  test: ["CMD", "/transceiver-exporter", "-healthcheck", "-web.health-listen-address=127.0.0.1:9460"]
```

When upgrading, ensure the health address is free in the exporter's network namespace. If it is
already in use, the exporter cannot start. Set `-web.health-listen-address` to a free loopback
address and update the container health check as above.

## Interface filtering rules

Filtering is applied once per admitted scrape, in `getMonitoredInterfaces`:

1. **Loopback is always excluded**, unconditionally, regardless of any flag.
2. If you set both `-exclude.interfaces` and `-include.interfaces`, each admitted scrape logs
   `cannot include and exclude interfaces at the same time` and returns no transceiver metrics.
   The regex forms may be combined with each other or with the list forms.
3. `-exclude.interfaces-down` drops interfaces without `IFF_UP` before any include/exclude list or
   regex is evaluated.
4. Comma-separated values in `-exclude.interfaces` / `-include.interfaces` are trimmed of
   surrounding spaces.
5. An `-exclude.interfaces-regex` / `-include.interfaces-regex` value of the empty string (the
   default) is treated as "no regex filter" rather than a regex that matches everything — the
   default flag value can never accidentally exclude or restrict every interface.

An invalid regex passed to `-exclude.interfaces-regex` or `-include.interfaces-regex` fails at
startup (`error compiling exclude.interfaces-regex: ...` / `error compiling include.interfaces-regex: ...`)
before the HTTP server starts.

## Power unit

Set `-collector.optical-power-in-dbm` when starting the exporter. Restart it to change the flag.
The conversion is `10 * log10(milliwatts)`; a reading of exactly `0` mW converts to `-Inf`,
which some consumers cannot represent. See [Troubleshooting](troubleshooting.md).

## Example

```bash
./transceiver-exporter \
  -web.listen-address="[::]:9458" \
  -collector.interface-features.enable=false \
  -exclude.interfaces-regex="^(lo|docker|veth|br-).*" \
  -collector.optical-power-in-dbm=true
```
