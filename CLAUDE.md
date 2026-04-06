# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

THE MOST IMPORTANT RULES ARE:

1. You MUST ALWAYS find the root cause of a problem, before giving a solution.
2. Patching without understanding the problem IS NOT ALLOWED.
3. Before patching code, we MUST understand the code base and the potential implications of our changes.
4. We do not duplicate code. We first check if similar code already exists and to reuse it.

## Collector Consistency Requirements

When working on collectors (especially Go collectors), ALL of the following files MUST be kept in sync before creating a PR:

1. **The code** - All .go files implementing the collector
2. **metadata.yaml** - Proper information for the Netdata integrations page, including:
   - Metric descriptions with correct units
   - Alert definitions
   - Setup instructions
   - Configuration examples
3. **config_schema.json** - Schema for dynamic configuration in the dashboard
4. **Stock config file** (.conf file) - Example configuration users edit manually
5. **Health alerts** (health.d/*.conf) - Alert definitions for the collector metrics
6. **README.md** - Comprehensive documentation describing:
   - What the collector monitors
   - How it works
   - Configuration options
   - Troubleshooting

These files MUST be consistent with each other. For example:
- If units change in code, they MUST be updated in metadata.yaml
- If new metrics are added, they MUST be documented in metadata.yaml and README.md
- If configuration options change, they MUST be updated in config_schema.json, stock config, and documentation

## C code
- gcc, clang, glibc and muslc
- libnetdata.h includes everything in libnetdata (just a couple of exceptions) so there is no need to include individual libnetdata headers
- Functions with 'z' suffix (mallocz, reallocz, callocz, strdupz, etc.) handle allocation failures automatically by calling fatal() to exit Netdata
- The freez() function accepts NULL pointers without crashing
- Resuable, generic, module agnostic code, goes to libnetdata
- Double linked lists are managed with DOUBLE_LINKED_LIST_* macros
- json-c for json parsing
- buffer_json_* for manual json generation

## Naming Conventions
- "Netdata Agent" (capitalized) when referring to the product
- "`netdata`" (lowercase, code-formatted) when referring to the process
- See DICTIONARY.md for precise terminology

## Go Collector Development

The Go plugin system lives in `src/go/`. Each collector implements six interface methods — all are required:

```go
Init(ctx context.Context) error                   // fatal init failures (bad config); NOT connection failures
Check(ctx context.Context) error                  // retryable; return non-nil if zero metrics collected
Charts() *module.Charts                           // called once after Check; return pointer to chart set
Collect(ctx context.Context) map[string]int64     // nil return = full gap (never cache values to fill gaps)
Cleanup(ctx context.Context)                      // close connections; mark dynamic charts obsolete
Configuration() any                               // return pointer to Config struct
```

**Critical data rules:**
- `Collect()` returning `nil` means "no data this cycle" — the caller creates a gap in the time series. This is correct. Never return cached/stale values.
- Floats must be multiplied by a precision constant (e.g. `×1000`) before storing as `int64`. The matching `charts.go` Dim divisor must divide by the same constant.
- Use `*bool` pointer fields in Config for tri-state (unset/true/false) when auto-detection is involved.
- Selector-based cardinality protection (glob/regex patterns) is preferred over hard numeric limits.

**Registration pattern (every collector must have this):**
```go
//go:embed "config_schema.json"
var configSchema string

func init() {
    module.Register("mymodule", module.Creator{
        JobConfigSchema: configSchema,
        Create: func() module.Module { return New() },
        Config: func() any { return &Config{} },
    })
}
```

**Before any Go collector PR:**
```bash
cd src/go
go fmt ./...
go vet ./...
go test ./... -race -count=1
```

See `src/go/AGENTS.md` for the full collector authoring checklist and `src/go/BEST-PRACTICES.md` for idiomatic patterns. A reference implementation: `src/go/plugin/go.d/collector/nginx/`.

## Database and RRD Patterns (C)

- Core RRD write sequence: `rrddim_add()` → `rrddim_set()` → `rrdset_done()`. **Never hold locks across `rrdset_done()`.**
- DB Engine (`src/database/engine/`) uses a lock-free page cache — avoid holding any external lock while calling engine functions.
- SQLite (`src/database/sqlite/`) stores health log, alert history, and agent registry. Always use prepared statements (see `sqlite_metadata.c` for the pattern).
- Shared metric contexts (contexts used by more than one collector) belong in `src/collectors/common-contexts/`.
- All memory: use `callocz()`/`freez()` — never raw `malloc`/`free` in new code.

## ACLK and Streaming Patterns (C)

- ACLK public API: `src/aclk/aclk.h`. Message directions: `aclk_tx_msgs.c` (agent→cloud), `aclk_rx_msgs.c` (cloud→agent).
- To enqueue a cloud query: `aclk_queue_query()` — thread-safe.
- New cloud-visible capabilities must be declared in `aclk_capas.c`.
- Parent/child streaming topology is configured via `stream.conf`. When adding new metric types that stream, check `src/daemon/` for the streaming protocol handlers.

## Multi-Language Interaction Patterns

**Go → Netdata Agent (C):** Plugins communicate via stdout using the Netdata external plugin text protocol. The `netdataapi` package (`src/go/pkg/netdataapi/`) encodes all protocol messages. The standard write sequence is: `CHART → DIMENSION → BEGIN → SET/SETEMPTY → END`. Plugin keepalive uses stdin; see `src/go/plugin/agent/agent.go`.

**Rust → Netdata Agent:** Use the `netdata-plugin` crate (`src/crates/netdata-plugin/`). The `protocol` sub-crate provides a tokio codec for line-based protocol encoding.

**Python → Netdata Agent (legacy):** Python collectors in `src/collectors/python.d.plugin/` use the `python_modules/bases/` framework. Prefer Go for any new collector.

## C Testing Conventions

- Unit tests are embedded in `src/daemon/unit_test.c` and plugin-specific `*-unittest.c` files. Declarations go in `src/daemon/unit_test.h`.
- Build flags for tests: `CFLAGS="-O1 -DNETDATA_INTERNAL_CHECKS=1 -DNETDATA_VERIFY_LOCKS=1"`.
- Use `fprintf(stderr, ...)` for test diagnostic output — not the Netdata logging functions.
- Return convention: `0` = pass, non-zero = failure.
- For plugin-specific tests, add a `tests/` subdirectory in the plugin directory (see `src/collectors/cgroups.plugin/tests/` as the reference pattern).
