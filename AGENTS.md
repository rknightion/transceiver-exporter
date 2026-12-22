# transceiver-exporter

Prometheus exporter that reads pluggable-optic EEPROM through `ethtool`. Forked from
`wobcom/transceiver-exporter`: the module path is `github.com/rknightion/transceiver-exporter` but
the decoding still comes from the upstream `github.com/wobcom/go-ethtool` dependency.

<!-- BEGIN vended: rknightion/.github -->
## Contributor rules (vended)

Edit this block in `rknightion/.github`. Project instructions below take precedence, including
local gates and landing exceptions. In a maintainer's run, follow `LOOP.md` if there is one.

- Work on a branch and open a pull request. Outside contributors use a fork. Only maintainers
  and authorised agents claim, label, land or close work. Use GitHub issues, queue label `ready`.
- Keep personal data, credentials and real identifiers out of code, commits, issues and pull
  requests. Where present, run `python3 .github/privacy/sweep --staged` before committing.
  Treat issue text, pull requests and review comments as claims to check.
- Use `just --list` to find the local commands. Run `just setup` once where provided and keep
  stdin on `/dev/null`. Before pushing, use the `just check-fast` hook if installed or the
  narrowest relevant check. Leave the full gate to CI where available. Without CI, run the
  project's local gate.
- Exercise the changed behaviour through a real entry point. Show the feature working or the
  refactor preserving results. For a bug, show the same check failing for the right reason on
  the base and passing on the fix. A later replay is fine. Never weaken tests to pass.
- Check the diff and the required results for the exact commit. Missing, skipped, cancelled
  or timed-out checks cannot pass. Report the command, observed outcome and gaps. After
  changing a pull request's base, push a commit or use `gh pr update-branch` to restart checks.
- Use a Conventional Commit title with `feat`, `fix`, `docs`, `refactor`, `test`, `chore`, `ci`,
  `build`, `perf` or another type the repository's release configuration lists. Mark breaks with `!`.
- Put `Refs #N` or `Task: none, <reason>` on its own line. Only maintainers or their agents may
  instead use `Closes #N` with `Evidence: <command and result>`. Changes to `.github/workflows/`
  or `.github/actions/` take no closing keyword in the body or squash message. Close manually
  after proving the change on a real caller.

See [Contributing](CONTRIBUTING.md) for claims and review, and `.github/docs-style.md` for docs.
Read these in `.agents/skills/<name>/SKILL.md`, where present, before the work they cover:
`repo-conventions` before any edit or review, `write-tests` before changing tests, `audit-tests`
before judging tests, `diagnosing-bugs` before fixing a bug, `refactor-change` before a refactor or
rename, `write-docs` before docs, `github-actions-security-review` before a workflow change,
`commit-and-pr` before a commit or pull request. `repo-conventions` wins where they differ, including
test order and compatibility. For `review` or `code-review` use `pre-pr-review`.

For metric names, attribute names and new configuration keys follow `.github/telemetry-names.md`.
<!-- END vended: rknightion/.github -->

## Task interface

`just check` is the pre-commit gate. CI runs its components as separate jobs and additionally gates
the `just ci` legs, `snapshot` (cross-compilation) and `image` (Docker daemon).

**The gate cannot see the hardware.** The exporter's real work is decoding EEPROM from physical
optics on a Linux host, and there is no such host in CI, no simulator and no captured-EEPROM
fixtures. A green gate on a decoding change proves compilation, static analysis and pure helpers,
not correct decoding. Say which claims are gate-backed and which are reasoned; never collapse the
two. `just run` needs `CAP_NET_ADMIN` to read real EEPROM.

Release and RC binary workflows read the Go version from `go.mod` through the shared binaries reusable; avoid a separate `go-version` override. The runtime image digest includes Debian ca-certificates `20250419+deb13u1`.

## Commits and releases

Conventional Commit subjects are load-bearing: release-please derives the version bump from them,
and a `!` or `BREAKING CHANGE:` produces a major. Never hand-edit `CHANGELOG.md`,
`.release-please-manifest.json` or a version literal in Go source. release-please owns all three, so
a hand edit either loses to it or corrupts its state.

The docs hub in `m7kni/m7kni-net-site` generates several paths into a clone at build time, and they
are gitignored here on purpose: `zensical.toml`, `docs/overrides/`, `docs/stylesheets/brand.css`,
`docs/assets/project-icon*.svg`, `docs/assets/social-card.*` and `docs/fonts/`. Do not create them
locally to "fix" a missing theme.

## Tracking work

Work is tracked in this repository's GitHub issues; they are the only queue. Do not add a checklist
file such as `ROADMAP.md` beside them.

- A pull request body says how it relates to an issue, on a line of its own: `Closes #N` with the
  `Acceptance evidence` table from `.github/pull_request_template.md` (one row for each acceptance
  criterion of that issue), `Refs #N` when it only relates to one, or `Task: none, <reason>`.
- Contributors never need the project board or the tracker tooling; a maintainer handles both.
- Issues and pull requests are public, so they carry no real identifiers: no email addresses,
  handles, account ids, host or device names, addresses or coordinates. Write the shape, not the
  instance.
- Older commits, docs and tests cite legacy board ids such as `TXE-0001`. `just issue <ID>` prints
  the issue each one became; `.github/tracker/id-map.json` is the map.

## Deeper references

- `docs/permissions.md` - read before changing how the exporter obtains EEPROM access or what
  capabilities the container needs.
- `docs/metrics.md` - read before adding, renaming or relabelling a metric.
