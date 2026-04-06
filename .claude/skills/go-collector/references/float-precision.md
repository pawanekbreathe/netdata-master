# Float Precision: Multiplier / Divisor Pattern

Source of truth: `CLAUDE.md` §Go Collector Development and `src/go/BEST-PRACTICES.md`.

## Why This Exists

Netdata's protocol transmits only integer values (`int64`). Many real-world
metrics are naturally floating-point (percentages, latencies, load averages).
The precision system preserves decimal places by scaling at collection time and
unscaling at rendering time.

## The Contract

```
collected_float  ×  precision_constant  →  int64  (sent over protocol)
                                               ↕
                                           Dim.Div = precision_constant
                                               ↕
                             stored and rendered value = original float
```

**Both sides of the equation must use the same constant.** A mismatch is a
silent scaling bug — charts will display values 10× or 1000× off without any
error.

## Standard Precision Constant

Most Go collectors use `1000`:

```go
// collect.go
const precision = 1000

mx["response_time_ms"] = int64(math.Round(responseTimeSeconds * 1000 * precision))
//                                                                       ↑
//                                         unit conversion (s → ms) × precision
```

```go
// charts.go
module.Dim{ID: "response_time_ms", Name: "response_time", Div: precision}
//                                                              ↑
//                                                    MUST equal precision above
```

## Rules

1. **Apply precision once** — during the `collect()` phase only.
2. **Always use `math.Round` for floats** to avoid off-by-one from truncation:
   ```go
   mx["cpu_usage"] = int64(math.Round(cpuPercent * precision))
   ```
3. **Multiplier in collect.go MUST equal Div in charts.go** — treat any
   mismatch as an ERROR.
4. **Storing a raw float as int64 without precision** is an ERROR — the value
   will be silently truncated.

## Common Patterns

### Simple percentage (2 decimal places)

```go
// collect.go
mx["hit_ratio"] = int64(math.Round(hitRatio * 10000))

// charts.go
{ID: "hit_ratio", Name: "hit", Div: 10000}
// Units: "percentage"
```

### Response time (milliseconds, 3 decimal places)

```go
// collect.go
mx["latency"] = int64(math.Round(latencySeconds * 1000 * 1000))
// latencySeconds × 1000 → milliseconds; × 1000 → integer with 3dp

// charts.go
{ID: "latency", Name: "latency", Div: 1000}
// Units: "milliseconds"
```

### Counter metrics (integers only)

```go
// collect.go — no precision needed
mx["requests_total"] = requestsTotal  // already int64

// charts.go
{ID: "requests_total", Name: "requests", Algo: module.Incremental}
// No Div needed
```

## Checklist Before PR

- [ ] Every float-to-int64 conversion uses `int64(math.Round(value * N))`
- [ ] Every corresponding `Dim` in `charts.go` has `Div: N`
- [ ] `N` is identical in both places — verify by searching for the constant
- [ ] No raw float assigned directly to `int64` field
