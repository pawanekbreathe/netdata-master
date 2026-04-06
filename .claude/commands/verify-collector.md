# Verify Collector Consistency

Audit the Go collector for consistency across all required files. Collector to audit: **$ARGUMENTS**

If no argument is given, ask: "Which collector should I audit? Provide a path (e.g. `src/go/plugin/go.d/collector/nginx`) or just the name."

---

## Step 1: Locate the Collector

Find the collector directory. Search for `src/go/plugin/go.d/collector/<name>/` or `src/go/plugin/ibm.d/collector/<name>/`.

Also locate:
- The stock config file: `src/go/plugin/<plugin>/config/<name>.conf`
- Health alert file: `src/go/plugin/<plugin>/health/<name>.conf` (if it exists)

---

## Step 2: File Existence Check

These files MUST exist. Missing any is an immediate blocker:

| File | Required | Notes |
|------|----------|-------|
| `collector.go` (or main `.go`) | YES | Contains module struct |
| `charts.go` | YES | Chart/dimension definitions |
| `collect.go` | YES | `Collect()` implementation |
| `config_schema.json` | YES | Dashboard dynamic config schema |
| `metadata.yaml` | YES | Integrations page metadata |
| `README.md` | YES | User-facing documentation |
| `testdata/` directory | YES | At least one fixture file |
| Stock `.conf` file | YES | Located in plugin config directory |

Report any missing files as **ERRORS** immediately.

---

## Step 3: Metrics Consistency Audit

Read `charts.go` and extract:
- All chart IDs, contexts, titles, units, types
- All dimension IDs (the `ID` field in each `module.Dim`)

Read `collect.go` and extract:
- All map keys written: `mx["<key>"] = ...`

**Cross-checks:**
1. Every dimension ID in `charts.go` must appear as a map key in `collect.go` (or in dynamic chart construction)
2. Every map key populated in `collect.go` must have a matching dimension somewhere in `charts.go`
3. Flag orphaned dimension IDs (defined but never populated) as **ERRORS**
4. Flag phantom keys (populated but no dimension) as **ERRORS**

Read `metadata.yaml` and extract all metric entries:
5. Every chart context in `charts.go` should have a matching metric in `metadata.yaml`
6. Units in `charts.go` (the `Units` field) must match units in `metadata.yaml` — flag mismatches as **ERRORS**
7. Alert definitions in `metadata.yaml` must reference chart contexts that actually exist in `charts.go`

---

## Step 4: Config Consistency Audit

Read the `Config` struct fields from `collector.go`.  
Read `config_schema.json` properties.  
Read the stock `.conf` file fields.  
Read `README.md` configuration section.

Cross-checks:
1. Every field in `Config` struct → must appear in `config_schema.json` properties
2. Default values in `config_schema.json` → must match defaults in `New()`
3. Every config option → must be documented in `README.md`
4. Stock `.conf` file → must not reference options removed from `Config`

Flag any mismatch as an **INCONSISTENCY**.

---

## Step 5: Code Pattern Audit

Check for these anti-patterns in `collector.go` / `collect.go`:

| Pattern | Severity | What to check |
|---------|----------|---------------|
| Cached values on failure | ERROR | `Collect()` should return `nil` on total failure, not a previous result |
| Empty map instead of nil | WARNING | `return map[string]int64{}` when no data — should be `return nil` |
| Connection failure in `Init()` | WARNING | `Init()` should only fail for bad config; connection errors belong in `Check()`/`Collect()` |
| Float without multiplier | ERROR | Float values must be `int64(value * 1000)` with divisor `1000` in chart Dim |
| Inconsistent multiplier | ERROR | Multiplier in `collect.go` must equal divisor in `charts.go` Dim |
| Hard numeric cardinality cap | WARNING | Prefer selector-based filtering (glob/regex) over hard limits |
| Plain `bool` for tri-state | WARNING | Auto-detected config flags should use `*bool` for unset/true/false |

---

## Step 6: Dynamic Chart Lifecycle Audit

If the collector creates per-instance dynamic charts:
- [ ] Are charts marked obsolete when instances disappear? (call `c.charts.Remove(id)` after grace period)
- [ ] Is there a tolerance/grace-period before removing (not removing on first miss)?
- [ ] Does `Cleanup()` also remove/obsolete remaining charts?

---

## Step 7: Report

Produce a structured report with these sections:

**ERRORS** — Issues causing bugs, silent data loss, or build failures  
**WARNINGS** — Deviations from best practices that should be fixed before PR  
**MISSING FILES** — Files that must be created before merging  
**INCONSISTENCIES** — Mismatches between files (metric names, units, config options)  
**PASSED** — Areas that look correct

For each issue include: file name, relevant field/line context, and the required fix.
