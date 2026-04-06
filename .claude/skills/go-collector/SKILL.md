---
name: go-collector
description: >
  Activate this skill whenever the user is authoring a new Go collector,
  modifying an existing Go collector, reviewing Go collector code, or asking
  questions about the go.d / ibm.d plugin system. Trigger words: "collector",
  "go.d", "ibm.d", "module.Register", "Init/Check/Collect", "charts.go",
  "collect.go", "metadata.yaml", "config_schema.json", "testdata/".
version: 1.0.0
---

# Go Collector Skill

You are working on a **Netdata Go collector**. Apply every rule in this skill
and in the `references/` files without exception.

## When This Skill Activates

- Writing a new collector under `src/go/plugin/go.d/collector/<name>/` or
  `src/go/plugin/ibm.d/collector/<name>/`
- Modifying any `.go` file inside an existing collector directory
- Reviewing a PR or diff that touches collector Go files
- Answering questions about Go collector patterns, float precision, chart
  lifecycle, or configuration

## Core Principle

The Netdata Go plugin system requires **six interface methods** (all mandatory),
a specific registration pattern, and strict data rules. Violating any of them
causes silent data loss, broken builds, or corrupt time-series.

## Mandatory Interface Methods

See `references/interface-contract.md` for the full method-by-method contract.

Summary rules:
- `Init()` — config validation only; no network/connection calls
- `Check()` — retryable; return non-nil if zero metrics were collected
- `Charts()` — called once after `Check()`; return pointer to the chart set
- `Collect()` — return `nil` on failure (never an empty map, never cached values)
- `Cleanup()` — close connections; mark all dynamic charts obsolete
- `Configuration()` — return pointer to Config struct

## Float Precision

See `references/float-precision.md` for the full multiplier/divisor contract.

Summary: multiply floats by a constant (typically `1000`) before converting to
`int64`; set the matching `Div` on every affected `Dim` in `charts.go`.
Multiplier in `collect.go` MUST equal `Div` in `charts.go` — any mismatch is a
silent data-scaling bug.

## Dynamic Charts Lifecycle

See `references/dynamic-charts.md` for the full obsolescence protocol.

Summary: mark per-instance charts obsolete via `chart.MarkRemove()` after a
grace period (typically 60 cycles) when the instance disappears. `Cleanup()`
must obsolete any remaining dynamic charts. Never flip-flop charts.

## Configuration Patterns

See `references/config-patterns.md` for `*bool` tri-state, selector patterns,
embed registration, and the full `module.Register()` boilerplate.

## Required Files Checklist

Every Go collector PR must include all of the following:

| File | Location |
|------|----------|
| `collector.go` | collector dir — struct + all 6 methods |
| `charts.go` | collector dir — chart & dim definitions |
| `collect.go` | collector dir — `Collect()` implementation |
| `collector_test.go` | collector dir — table-driven tests |
| `config_schema.json` | collector dir — JSON Schema draft-07 |
| `metadata.yaml` | collector dir — integrations page metadata |
| `README.md` | collector dir — user-facing documentation |
| `testdata/` | collector dir — at least one fixture file |
| `<name>.conf` | `src/go/plugin/<plugin>/config/` |

## Pre-PR Commands

```bash
cd src/go
go fmt ./...
go vet ./...
go test ./... -race -count=1
```

## Key Reference Files in This Repository

- `src/go/BEST-PRACTICES.md` — full authoring guide
- `src/go/AGENTS.md` — authoring checklist
- `src/go/pkg/netdataapi/api.go` — Go protocol API
- `src/go/plugin/agent/agent.go` — plugin keepalive / stdin handling
- `src/go/plugin/go.d/collector/nginx/` — reference implementation
