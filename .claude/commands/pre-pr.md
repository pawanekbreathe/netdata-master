# Pre-PR Gate

Run a complete pre-PR check on all changes in the current branch. Optional scope: **$ARGUMENTS** (collector name or `all`).

This command is the final gate before opening a PR. It runs all validators and tests, then outputs a GO / NO-GO verdict with specific issues to fix.

---

## Step 1: Identify What Changed

```bash
git diff main...HEAD --name-only 2>/dev/null || git diff HEAD~1 --name-only
git status --short
```

Identify:
- **Changed collectors** — any `src/go/plugin/*/collector/<name>/` directories with modifications
- **Changed C files** — any `src/**/*.c` or `src/**/*.h`
- **Changed docs** — any `metadata.yaml`, `README.md`, `config_schema.json`
- **Uncommitted changes** — warn if `git status` shows untracked or modified files

---

## Step 2: Collector Validation

For each changed collector, invoke the `collector-validator` agent.

This checks:
- All 8 required files exist
- Dimension IDs match map keys in collect.go
- Chart units match metadata.yaml
- Config struct fields match config_schema.json
- Float precision: multiplier equals divisor

Collect all ERRORS, WARNINGS, MISSING FILES, INCONSISTENCIES.

---

## Step 3: Code Review

For all changed source files (Go and C), invoke the `code-reviewer` agent.

This checks:
- Go: interface correctness, nil-return discipline, float precision, config patterns
- C: RRD sequences, lock safety, memory management

Collect all ERRORS and WARNINGS.

---

## Step 4: Run Tests

For changed files, invoke the `test-runner` agent.

This runs:
- `go fmt ./...` — flag modified files
- `go vet ./...` — flag analysis errors
- `go test ./... -race -count=1` — flag failing tests
- YAML lint for changed `.yaml` files
- Shell check for changed `.sh` files

Collect all FAIL results.

---

## Step 5: CLAUDE.md Rules Check

Verify the four core rules from CLAUDE.md:

1. **Root cause identified** — Does the diff address an underlying problem (not just a symptom)?
2. **No duplicate code** — Does any new code duplicate existing utilities?
3. **Implications understood** — Are all affected files updated (not just the obvious ones)?
4. **Consistency maintained** — For each changed collector: were ALL 6 required files updated together?

---

## Step 6: Final Report

```
╔══════════════════════════════════════════════════╗
║              PRE-PR CHECK RESULTS                ║
╠══════════════════════════════════════════════════╣
║  Collectors checked : <N>                        ║
║  Files reviewed     : <N>                        ║
║  Tests run          : <N>                        ║
╚══════════════════════════════════════════════════╝

BLOCKERS (must fix before merge)
─────────────────────────────────
<If none: "None — no blockers found ✓">
<Otherwise list each with file, issue, fix>

REQUIRED CHANGES (fix before opening PR)
─────────────────────────────────────────
<If none: "None ✓">
<Otherwise list each with file, issue, fix>

TEST RESULTS
─────────────
go fmt      : PASS / MODIFIED (list files)
go vet      : PASS / FAIL
go test     : PASS / FAIL (N tests, X failed)
yamllint    : PASS / FAIL / SKIPPED
shellcheck  : PASS / FAIL / SKIPPED

UNCOMMITTED CHANGES
────────────────────
<List any untracked or modified files not yet staged>

══════════════════════════════════════════════════

VERDICT: ✅ GO  (all checks passed — safe to open PR)
       — or —
VERDICT: ❌ NO-GO  (N blockers, M required changes)

To reach GO status:
1. <specific step>
2. <specific step>
```
