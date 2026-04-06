---
name: netdata-protocols
description: >
  Activate this skill when working with the communication protocol between
  Netdata plugins and the Netdata Agent core. Trigger contexts: external plugin
  stdout protocol (CHART/DIMENSION/BEGIN/SET/END), the Go netdataapi package
  (src/go/pkg/netdataapi/), the Rust netdata-plugin crate
  (src/crates/netdata-plugin/), Python collectors in
  src/collectors/python.d.plugin/, plugin keepalive/stdin handling, or any
  question about how plugins communicate with the Agent.
version: 1.0.0
---

# Netdata Protocols Skill

You are working with the **Netdata external plugin communication protocol**.
Three language runtimes (Go, Rust, Python) can host plugins; each has its own
library wrapping the same underlying text protocol.

## When This Skill Activates

- Writing a new external plugin in any language
- Debugging why a plugin's charts don't appear in the dashboard
- Working on the `netdataapi` Go package or Rust `netdata-plugin` crate
- Adding new protocol message types (CONFIG, FUNCTION, HOST_DEFINE, etc.)
- Migrating a Python collector to Go
- Any question about CHART/DIMENSION/BEGIN/SET/END message ordering

## The Core Protocol

The Netdata external plugin text protocol is written to **stdout** by the
plugin and read by the Agent. The standard metric write sequence is:

```
CHART → DIMENSION → BEGIN → SET/SETEMPTY → END
```

See `references/external-plugin-text-protocol.md` for the full message
reference with all fields.

## Language-Specific Libraries

| Language | Library | Location |
|----------|---------|----------|
| Go | `netdataapi` package | `src/go/pkg/netdataapi/` |
| Rust | `netdata-plugin` crate | `src/crates/netdata-plugin/` |
| Python | `python_modules/bases/` | `src/collectors/python.d.plugin/python_modules/bases/` |

See the per-language reference files for usage details:
- `references/go-netdataapi.md`
- `references/rust-netdata-plugin.md`
- `references/python-legacy-framework.md`

## Plugin Keepalive

Go plugins use stdin for keepalive. When `netdata` closes stdin, the plugin
should exit. See `src/go/plugin/agent/agent.go` for the implementation pattern.

## Prefer Go for New Collectors

Python collectors are legacy. For any new collector, use Go (`go.d.plugin`)
unless there is a compelling reason to use Rust or Python. IBM infrastructure
collectors may use `ibm.d.plugin` instead of `go.d.plugin`.
