# Sync Documentation to Code

Sync `metadata.yaml`, `README.md`, and `config_schema.json` with recent Go collector code changes. Collector: **$ARGUMENTS**

If no argument given, detect changed collectors from git automatically.

---

## Step 1: Detect Changed Collectors

If a collector name or path was given, use that directly.

Otherwise:
```bash
git diff HEAD --name-only -- "src/go/plugin/*/collector/**/*.go"
```

For each changed `.go` file, identify the collector directory it belongs to.

---

## Step 2: Analyze Code Changes

For each affected collector, read the current state of:
- `charts.go` — current charts, dimensions, units, contexts
- `collector.go` — current Config struct and `New()` defaults

Then get what changed:
```bash
git diff HEAD -- src/go/plugin/*/collector/<name>/charts.go
git diff HEAD -- src/go/plugin/*/collector/<name>/collector.go
```

Identify:
- **New charts** (added `{ID:` blocks in charts.go)
- **Removed charts** (deleted chart blocks)
- **Unit changes** (`Units:` field modified)
- **New Config fields** (new struct fields)
- **Removed Config fields** (deleted struct fields)
- **Changed defaults** (different values in `New()`)

---

## Step 3: Update metadata.yaml

Invoke the `docs-syncer` agent to apply changes to `metadata.yaml`.

For each new chart: add metric entry with context, unit (exact from charts.go), dimensions.
For each removed chart: remove metric entry.
For unit changes: update unit string to match charts.go exactly.

---

## Step 4: Update config_schema.json

Invoke the `docs-syncer` agent to apply changes to `config_schema.json`.

For each new Config field: add property with type, title, description, default matching `New()`.
For each removed Config field: remove property.
For changed defaults: update `default` value.

---

## Step 5: Update README.md

Invoke the `docs-syncer` agent to apply changes to `README.md`.

Update the configuration table and monitored metrics list to reflect all changes.

---

## Step 6: Report

Show a summary of every change made to each file.

Remind: all 3 doc files plus the code changes must be committed together as a single atomic commit to satisfy the 6-file consistency requirement from CLAUDE.md.

If any change requires human judgment (e.g. writing a good metric description), flag it explicitly rather than generating placeholder text.
