# Cross-File Sync Rules for Collector Artifacts

Source of truth: `CLAUDE.md` §Collector Consistency Requirements and
`src/go/BEST-PRACTICES.md`.

## The Fundamental Invariant

> The code, the stock configuration, the metadata.yaml, the config_schema.json,
> and any stock alerts MUST match 100%. Even the slightest variation between
> them in config keys, possible values, enum values, contexts, dimension names,
> etc. LEADS TO A NON WORKING SOLUTION.

## Configuration Option Sync

When any config option is **added, renamed, removed, or has its default changed**:

| File | What to Update |
|------|---------------|
| `collector.go` `Config` struct | Field name, type, default in `New()` |
| `config_schema.json` | Property name, type, default, enum values |
| `src/go/plugin/<plugin>/config/<name>.conf` | Commented-out option with description |
| `metadata.yaml` (setup.configuration.options) | Option name, description, default |
| `README.md` (Configuration section) | Option name, description, example |

## Metric / Chart Sync

When a metric is **added, renamed, or has its units changed**:

| File | What to Update |
|------|---------------|
| `charts.go` | Chart ID, context (`Ctx`), units (`Units`) |
| `collect.go` | Map keys must match dimension IDs in `charts.go` |
| `metadata.yaml` (metrics.scopes) | Metric name (= context), unit, dimensions |
| `README.md` (Collected metrics section) | Metric name, description, units |
| `src/health/health.d/<name>.conf` | Alert `on:` field references chart context |

## Units Consistency Rules

- Units in `charts.go` `Units` field MUST match units in `metadata.yaml` metric
  entry — any mismatch is a blocker.
- Use exact Netdata unit strings. Approved examples:
  `requests/s`, `operations/s`, `bytes/s`, `KiB/s`, `bytes`, `KiB`, `MiB`,
  `milliseconds`, `microseconds`, `seconds`, `percentage`, `connections`,
  `threads`, `processes`, `events/s`, `queries/s`, `messages/s`

## Dimension ID → Map Key Contract

Every `Dim.ID` in `charts.go` must be populated as `mx["<ID>"]` in
`collect.go`. Violations:

- **Orphaned dimension**: defined in `charts.go`, never populated → silent gap every cycle.
- **Phantom key**: populated in `collect.go`, no matching dimension → value silently discarded.

## Float Precision Contract

The multiplier constant used in `collect.go` (`int64(value * N)`) must equal
the `Div: N` on the corresponding `Dim` in `charts.go`. Treat any mismatch as
a data-scaling bug (ERROR).

## Alert Sync

Alert definitions in `metadata.yaml` reference chart contexts. Those contexts
must exist in `charts.go`. When a chart is renamed or removed, check:
- `metadata.yaml` `alerts` section
- `src/health/health.d/<name>.conf` `on:` field

## Pre-PR Verification Sequence

1. Build a list of all config options from `Config` struct.
2. Verify each appears in `config_schema.json`, `metadata.yaml`, stock conf,
   and `README.md`.
3. Build a list of all chart contexts from `charts.go`.
4. Verify each appears in `metadata.yaml` metrics and `README.md`.
5. Verify all dimension IDs have matching map keys in `collect.go`.
6. Verify all float conversions have matching `Div` values.
7. Run `go fmt ./... && go vet ./... && go test ./... -race -count=1`.
