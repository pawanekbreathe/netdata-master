# Metric Naming and Units Auditor

Audit the collector at **$ARGUMENTS** for metric naming and units consistency with Netdata conventions.

If no argument is given, ask: "Which collector should I audit? Provide a path or name."

---

## Netdata Naming Rules

### Chart Context Format
- Pattern: `<plugin>.<metric_group>` — all lowercase, dot as separator
- Valid: `nginx.connections`, `mysql.queries`, `redis.memory`
- Invalid: `Nginx.Connections`, `nginx-connections`, `nginx_connections` (no dot)

### Dimension ID Rules
- Lowercase with underscores: `active_connections`, `bytes_received`
- Must be unique **across all charts within the same job**
- For dynamic per-instance dimensions: use a consistent clean-name function, e.g. `fmt.Sprintf("%s_%s", cleanName(instance), metric)`

---

## Approved Unit Strings

Use **exactly** these strings — no abbreviations, no mixed case:

| Category | Approved Values |
|----------|----------------|
| Data rate | `kilobits/s`, `Mbit/s`, `bytes/s`, `KiB/s`, `MiB/s` |
| Data size | `bytes`, `KiB`, `MiB`, `GiB` |
| Time | `milliseconds`, `microseconds`, `seconds` |
| Rate | `requests/s`, `operations/s`, `events/s`, `queries/s`, `messages/s`, `responses/s` |
| Count | `connections`, `threads`, `processes`, `files`, `objects`, `sessions`, `entries` |
| Percentage | `percentage` ← NEVER `%` or `percent` |
| State/enum | `status`, `boolean` |
| Ratio | `ratio` |

### Common Violations to Flag
| Wrong | Correct |
|-------|---------|
| `%` | `percentage` |
| `ms` | `milliseconds` |
| `µs` | `microseconds` |
| `s` or `secs` | `seconds` |
| `B/s` | `bytes/s` |
| `MB` (binary) | `MiB` |
| `Bytes` | `bytes` |
| `req/s` | `requests/s` |

---

## Chart Type Rules

| Type | When to use |
|------|-------------|
| `module.Line` | Independent metrics that don't sum to a meaningful total |
| `module.Stacked` | Metrics that together add up to a total (e.g., CPU states) |
| `module.Area` | Bidirectional or cumulative metrics (e.g., network in/out) |

---

## Audit Steps

### 1. Read `charts.go`
Extract:
- All chart IDs
- All chart context strings (`Ctx` field)
- All chart unit strings (`Units` field)
- All chart types
- All dimension IDs (`ID` field in `module.Dim`)

### 2. Read `metadata.yaml`
Extract all metric entries with their `unit` field values.

### 3. Cross-check units
For every chart in `charts.go`:
- Is the `Units` field in the approved list? If not → **ERROR**
- Does it match the `unit` in the corresponding `metadata.yaml` metric entry? If not → **ERROR**

### 4. Check context format
For every chart context:
- Does it match `<word>.<word>` pattern (lowercase, single dot, no hyphens)? If not → **ERROR**

### 5. Check dimension ID uniqueness
Across all charts in the same collector:
- Are all static dimension IDs unique? If not → **ERROR** (duplicate dimension)

### 6. Check `collect.go` precision
For any line like `int64(value * 1000)` or similar:
- Verify the matching Dim in `charts.go` has `Div: 1000` (or the same constant)
- If multiplier ≠ divisor → **ERROR** (data will be wrong by that factor)

### 7. Check chart type usage
- Metrics that represent component states summing to a total → should be `Stacked`
- Independent metrics sharing a chart → should be `Line`
- Flag obvious misuse as **WARNING**

---

## Report Format

```
Metric Audit: <collector_name>
═══════════════════════════════

ERRORS (must fix before PR):
  charts.go:L42  Units "ms" → use "milliseconds"
  charts.go:L67  Context "myapp-requests" → use "myapp.requests"
  collect.go:L89  Multiplier 1000 but charts.go Dim Div=1 → data off by 1000x

WARNINGS (should fix):
  charts.go:L55  Type "line" for CPU-state chart → consider "stacked"

PASSED:
  - All dimension IDs are unique
  - 12/14 units match metadata.yaml
```
