# Migrate Python Collector to Go

Migrate a Python collector to a complete Go collector. Python collector to migrate: **$ARGUMENTS**

If no argument given, ask: "Which Python collector should I migrate? Provide a name (e.g. `haproxy`) or path to the `.py` file."

---

## Step 1: Read the Python Collector

Locate the Python collector at `src/collectors/python.d.plugin/<name>/`:
- Read the main `.py` file
- Read `metadata.yaml` if it exists

Extract:
1. **What it connects to** — HTTP endpoint, socket, command, file?
2. **All metrics collected** — names, units, what they represent
3. **Config options** — keys, defaults, types
4. **Data format** — JSON, plain text, structured response?
5. **Multi-instance pattern** — does it support multiple instances?

---

## Step 2: Map to Go Equivalents

| Python pattern | Go equivalent |
|----------------|---------------|
| `self.url` / HTTP request | `web.Client` from `src/go/pkg/web/` |
| Socket connection | `net.Conn` with reconnect logic |
| `self.find_binarypath()` | `exec.LookPath()` in `Init()` |
| `self.warn()` | `c.Warning(...)` |
| Plain `bool` config | `*bool` if auto-detect involved |
| Hard instance limit | Selector-based glob/regex filter |

Map each Python metric to a Go chart definition:
- Derive chart context: `go.d.<name>_<metric_group>`
- Select exact unit string from approved list: `requests/s`, `operations/s`, `bytes/s`, `KiB/s`, `bytes`, `KiB`, `MiB`, `milliseconds`, `microseconds`, `seconds`, `percentage`, `connections`, `threads`, `processes`, `events/s`, `queries/s`, `messages/s`
- Determine chart type: `module.Line`, `module.Area`, `module.Stacked`
- Determine algorithm: `module.Absolute`, `module.Incremental`, `module.PercentOfAbsolute`

---

## Step 3: Scaffold the Go Collector

Target directory: `src/go/plugin/go.d/collector/<name>/`

Create all 8 required files following the patterns from `/new-collector`. Key differences from a fresh collector:
- Preserve all metric semantics from the Python version
- Adapt Python config keys to Go struct fields (snake_case → CamelCase in struct, snake_case in YAML tags)
- If Python used `charts_def` with multiple charts, create matching chart definitions in `charts.go`
- If Python had `ORDER` array, use that ordering for chart priorities

### collector.go
- Config struct fields must cover every Python config key
- `New()` defaults must match Python defaults exactly

### charts.go
- One chart per Python `charts_def` entry
- Preserve dimension names where possible for dashboard continuity

### collect.go
- Connect to the same endpoint/source as Python
- Parse the same data format
- Return the same metric keys as dimension IDs in `charts.go`

### metadata.yaml
- Copy metric descriptions from Python `metadata.yaml` if it exists
- Otherwise derive from Python docstrings and chart labels

---

## Step 4: Register the Collector

Add import to `src/go/plugin/go.d/collector/all/all.go`:
```go
_ "github.com/netdata/netdata/go/plugins/plugin/go.d/collector/<name>"
```

Create stock config at `src/go/plugin/go.d/config/<name>.conf` with defaults matching `New()`.

---

## Step 5: Consistency Checklist

Before finishing, verify:
- [ ] Every Python metric has a corresponding chart + dimension in Go
- [ ] All chart units use exact approved unit strings
- [ ] All Config struct fields appear in `config_schema.json`
- [ ] `New()` defaults match `config_schema.json` defaults
- [ ] `README.md` documents all config options
- [ ] `testdata/` contains at least one realistic response fixture
- [ ] `go fmt ./...` and `go vet ./...` pass

---

## Step 6: Migration Notes

After scaffolding, report:
1. **Metrics preserved** — list all Python metrics and their Go equivalents
2. **Metrics dropped** — any Python metrics that couldn't be mapped (explain why)
3. **Config changes** — any Python config keys renamed or restructured
4. **Behavioral differences** — anything the Go version does differently
5. **Next steps** — what the user needs to fill in (e.g. write actual parsing logic)
