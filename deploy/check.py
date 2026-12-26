"""Validate the deployment assets against disposable Prometheus and Grafana instances."""

import base64
import json
import os
import secrets
import subprocess
import time
from pathlib import Path
from tempfile import TemporaryDirectory
from urllib.error import HTTPError, URLError
from urllib.request import Request, urlopen

# renovate: datasource=docker depName=prom/prometheus
PROMETHEUS = "prom/prometheus:v3.17.0@sha256:a6f2ddb4d32d78318cb4b13444db5bc15121785be19b74599ae1067a9a20761c"
# renovate: datasource=docker depName=grafana/grafana
GRAFANA = "grafana/grafana:13.4.1@sha256:5733544633c2af3000acf7cb689848aaa9a87f8562d15e3f27b3f0f1341263a7"
ASSETS = Path(__file__).resolve().parent


def docker(*args, capture=False, check=True, env=None):
    return subprocess.run(
        ["docker", *args],
        check=check,
        capture_output=capture,
        text=True,
        timeout=120,
        env=env,
    ).stdout


def check_dashboard(url, password):
    auth = base64.b64encode(f"admin:{password}".encode()).decode()

    def api(path, payload=None):
        body = None if payload is None else json.dumps(payload).encode()
        request = Request(
            url + path,
            body,
            {
                "Authorization": f"Basic {auth}",
                "Content-Type": "application/json",
            },
        )
        with urlopen(request, timeout=5) as response:
            return json.load(response)

    for attempt in range(30):
        try:
            api("/api/health")
            break
        except (URLError, OSError):
            if attempt == 29:
                raise
            time.sleep(1)

    source = api(
        "/api/datasources",
        {
            "name": "Fixture Prometheus",
            "type": "prometheus",
            "url": "http://prometheus:9090",
            "access": "proxy",
        },
    )["datasource"]
    dashboard = json.loads((ASSETS / "transceiver-dashboard.json").read_text())
    imported = api(
        "/api/dashboards/import",
        {
            "dashboard": dashboard,
            "inputs": [
                {"name": "DS_PROMETHEUS", "type": "datasource", "value": source["uid"]}
            ],
        },
    )
    saved = api(f"/api/dashboards/uid/{imported['uid']}")["dashboard"]

    checked = 0
    for panel in saved["panels"]:
        for target in panel["targets"]:
            datasource = target.get("datasource", panel["datasource"])
            if datasource["uid"] != source["uid"]:
                raise RuntimeError(
                    f"{panel['title']}: Grafana did not bind the Prometheus input"
                )
            query = dict(
                target, datasource=datasource, intervalMs=60000, maxDataPoints=10
            )
            try:
                # The fixture has a sample at Unix time 1700000000.
                result = api(
                    "/api/ds/query",
                    {
                        "from": "1699999940000",
                        "to": "1700000060000",
                        "queries": [query],
                    },
                )["results"][target["refId"]]
            except HTTPError as error:
                raise RuntimeError(
                    f"{target['expr']}: {error.read().decode()}"
                ) from error
            if result.get("error") or not any(
                value is not None
                for frame in result.get("frames", [])
                for value in frame["data"]["values"][1]
            ):
                raise RuntimeError(
                    f"{target['expr']}: {result.get('error') or 'no samples'}"
                )
            checked += 1
    if not checked:
        raise RuntimeError("Imported dashboard contains no queries")
    print(
        f"Grafana imported {saved['title']} and returned samples for all {checked} queries."
    )


def main():
    promtool = (
        "run",
        "--rm",
        "--network",
        "none",
        "--entrypoint",
        "/bin/promtool",
        "-v",
        f"{ASSETS}:/assets:ro",
        "-w",
        "/assets",
    )
    docker(*promtool, PROMETHEUS, "check", "rules", "transceiver-alerts.yml")
    docker(*promtool, PROMETHEUS, "test", "rules", "transceiver-alerts.test.yml")

    with TemporaryDirectory(prefix="transceiver-deploy-") as storage:
        network = Path(storage).name
        prom_name, grafana_name = network + "-prometheus", network + "-grafana"
        volume = f"{storage}:/fixture"
        user = f"{os.getuid()}:{os.getgid()}"
        docker(
            *promtool,
            "--user",
            user,
            "-v",
            volume,
            PROMETHEUS,
            "tsdb",
            "create-blocks-from",
            "openmetrics",
            "dashboard-fixture.openmetrics",
            "/fixture",
        )
        docker("network", "create", network, capture=True)
        try:
            docker(
                "run",
                "--rm",
                "-d",
                "--name",
                prom_name,
                "--network",
                network,
                "--network-alias",
                "prometheus",
                "--user",
                user,
                "-v",
                volume,
                PROMETHEUS,
                "--config.file=/dev/null",
                "--storage.tsdb.path=/fixture",
                capture=True,
            )
            password = secrets.token_urlsafe()
            docker(
                "run",
                "--rm",
                "-d",
                "--name",
                grafana_name,
                "--network",
                network,
                "-p",
                "127.0.0.1::3000",
                "-e",
                "GF_SECURITY_ADMIN_PASSWORD",
                "-e",
                "GF_ANALYTICS_REPORTING_ENABLED=false",
                "-e",
                "GF_ANALYTICS_CHECK_FOR_UPDATES=false",
                "-e",
                "GF_ANALYTICS_CHECK_FOR_PLUGIN_UPDATES=false",
                "-e",
                "GF_PLUGINS_PREINSTALL_DISABLED=true",
                GRAFANA,
                capture=True,
                env=dict(os.environ, GF_SECURITY_ADMIN_PASSWORD=password),
            )
            address = docker("port", grafana_name, "3000/tcp", capture=True).strip()
            check_dashboard(f"http://{address}", password)
        finally:
            docker("rm", "-f", grafana_name, prom_name, capture=True, check=False)
            docker("network", "rm", network, capture=True, check=False)


if __name__ == "__main__":
    main()
