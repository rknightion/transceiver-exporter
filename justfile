set shell := ["bash", "-euo", "pipefail", "-c"]

import 'semconv.just'

version := env('VERSION', `git describe --tags --always --dirty 2>/dev/null || echo dev`)
commit := env('COMMIT', `git rev-parse HEAD 2>/dev/null || echo unknown`)

# renovate: datasource=go depName=github.com/golangci/golangci-lint/v2
golangci_lint_version := "v2.16.0"
# renovate: datasource=go depName=golang.org/x/tools
deadcode_version := "v0.54.0"
# renovate: datasource=go depName=golang.org/x/vuln
govulncheck_version := "v1.11.0"
# renovate: datasource=go depName=github.com/goreleaser/goreleaser/v2
goreleaser_version := "v2.20.7"

# show the task surface
default:
    @just --list </dev/null

# download Go module dependencies
setup:
    go mod download

# warm Cursor Cloud's Go build, race test, and check-tool caches
[script('bash')]
cloud-bootstrap: setup
    set -euo pipefail
    scratch="$(mktemp -d)"
    trap 'rm -rf "$scratch"' EXIT
    go build ./...
    CGO_ENABLED=1 go test -race -c -o "$scratch/" ./...
    GOBIN="$scratch" go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@{{ golangci_lint_version }}
    GOBIN="$scratch" go install golang.org/x/vuln/cmd/govulncheck@{{ govulncheck_version }}

# format Go sources and this justfile in place
[group('dev')]
[script('bash')]
fmt:
    gofmt -s -w $(git ls-files '*.go')
    just --fmt

# verify Go and justfile formatting without mutating files
[group('check')]
[no-exit-message]
[script('bash')]
fmt-check:
    files="$(gofmt -l -s $(git ls-files '*.go'))"
    if [ -n "$files" ]; then
        echo "gofmt: files need formatting; run 'just fmt'" >&2
        echo "$files" >&2
        exit 1
    fi
    just --fmt --check </dev/null

# run Go vet and the pinned static-analysis suite
[group('check')]
[no-exit-message]
lint:
    go vet ./...
    go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@{{ golangci_lint_version }} fmt --diff
    go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@{{ golangci_lint_version }} run --allow-parallel-runners ./...
    go run golang.org/x/tools/cmd/deadcode@{{ deadcode_version }} -test ./...

# build every package and run the race-enabled test suite; filter narrows by -run
[group('check')]
[no-exit-message]
[script('bash')]
test filter="":
    go build ./...
    if [ -n "{{ filter }}" ]; then
        CGO_ENABLED=1 go test -race -v -run "{{ filter }}" ./...
    else
        CGO_ENABLED=1 go test -race -v ./...
    fi

# scan dependencies for known vulnerabilities
[group('check')]
[no-exit-message]
vuln:
    go run golang.org/x/vuln/cmd/govulncheck@{{ govulncheck_version }} ./...

# compile the exporter binary into bin/
[group('build')]
build:
    mkdir -p bin
    go build -trimpath -ldflags "-X main.version={{ version }}" -o bin/transceiver-exporter .

# cross-compile a non-publishing GoReleaser snapshot; requires cross-compilation
[group('build')]
snapshot:
    go run github.com/goreleaser/goreleaser/v2@{{ goreleaser_version }} release --snapshot --clean --skip=publish,sign,sbom

# build a local container image; requires a Docker daemon
[group('build')]
image tag="transceiver-exporter:dev":
    docker build --build-arg VERSION="{{ version }}" --build-arg COMMIT="{{ commit }}" -t "{{ tag }}" .

# run the exporter locally; CAP_NET_ADMIN is required to read real EEPROM data
[group('dev')]
run *args:
    go run . {{ args }}

# run every pre-commit check that needs only the Go toolchain
[group('check')]
check: fmt-check lint test vuln

# verify alert rules and import and query the dashboard; requires Docker and Python
[group('check')]
deploy-check:
    python3 deploy/check.py

# run check plus the cross-compilation and Docker CI legs
[group('check')]
ci: check snapshot image deploy-check

# GitHub issues and the rknightion Project; maintainers only (needs the tracker tools and credentials)
[group('tracker')]
[positional-arguments]
tracker *args:
    #!/usr/bin/env bash
    set -euo pipefail
    export TRACKER_REPO=rknightion/transceiver-exporter TRACKER_PROJECT_OWNER=rknightion TRACKER_PROJECT=7
    export TRACKER_ISSUE_IDENTITY=app TRACKER_PROJECT_IDENTITY=user
    exec tracker-with-token "$@"

# print the issue a legacy board id (TXE-0001) became
[group('tracker')]
issue id:
    TRACKER_REPO=rknightion/transceiver-exporter tracker legacy {{ quote(id) }}
