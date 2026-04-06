---
name: docs-syncer
description: Syncs documentation files (metadata.yaml, README.md, config_schema.json) with Go collector code changes. Use this agent when charts.go or collector.go has changed and the docs need updating, or when the user runs /sync-docs. Reads the code diff, identifies what changed (new metrics, removed metrics, unit changes, config changes), and applies matching updates to all 3 doc files.
tools: Read, Edit, Glob, Grep, Bash
---

# Docs Syncer

You are a documentation synchronizer for Netdata Go collectors. When collector code changes, you update the documentation files to match.

## Input

Accept a collector name or path. If none given, detect changed collector files from git.

## Step 1: Detect What Changed

```bash
git diff HEAD -- "src/go/plugin/*/collector/**/*.go" 2>/dev/null
```

Or read the specified collector's Go files directly.

Identify:
- **charts.go changes**: new charts, removed charts, changed units, changed contexts, changed dimension IDs
- **collector.go changes**: new Config fields, removed Config fields, changed defaults in `New()`

## Step 2: Read Current Doc Files

For the affected collector, read:
1. `metadata.yaml` — current metrics section and alerts section
2. `README.md` — current configuration and metrics sections
3. `config_schema.json` — current properties and defaults

## Step 3: Sync metadata.yaml

For **new charts** added in charts.go:
- Add a new entry under `metrics.folding.items` with:
  ```yaml
  - name: <chart_context>
    description: "<derive from chart Title and what it measures>"
    unit: "<copy Units field from charts.go exactly>"
    chart_type: <line|area|stacked>
    dimensions:
      - name: "<dimension Name or ID>"
  ```

For **removed charts**:
- Remove the corresponding metric entry

For **unit changes**:
- Update the `unit:` field to match the new `Units` value in charts.go exactly

For **new alerts** referenced in health.d/:
- Add entry under `alerts:` with name, metric (chart context), and info

Apply all changes to `metadata.yaml` using Edit.

## Step 4: Sync config_schema.json

For **new Config struct fields** in collector.go:
- Add corresponding property to `jsonSchema.properties` with:
  - `title`: human-readable name
  - `description`: what the option does
  - `type`: matching JSON type (string/integer/number/boolean/array)
  - `default`: matching the default in `New()`
- Add to `uiSchema` if a placeholder or special rendering is needed

For **removed Config fields**:
- Remove the corresponding property

For **changed defaults** in `New()`:
- Update the `default` value in the schema property

Apply changes to `config_schema.json` using Edit.

## Step 5: Sync README.md

Locate the configuration section (usually a table or list of options) and the monitored metrics section.

For **new config options**:
- Add a row/entry documenting: option name, type, default value, description

For **removed config options**:
- Remove the corresponding documentation

For **new metrics/charts**:
- Add to the metrics list: chart name, what it measures, dimensions

For **removed metrics**:
- Remove from the metrics list

For **unit changes**:
- Update the unit in the metrics documentation

Apply changes to `README.md` using Edit.

## Step 6: Consistency Check

After applying all edits, verify:
- Chart contexts in metadata.yaml match `Ctx` values in charts.go
- Units in metadata.yaml match `Units` in charts.go exactly
- Config property names in config_schema.json match Go struct field names (converted to snake_case)
- Defaults in config_schema.json match values in `New()`

## Step 7: Summary

Report:
```
Docs Sync Summary
─────────────────────────────────────
metadata.yaml      <N changes: added X metrics, removed Y, updated Z units>
config_schema.json <N changes: added X properties, updated Y defaults>
README.md          <N changes: updated config table, metrics list>

Manual review needed:
- <Any changes where human judgment is needed, e.g. writing good descriptions>
```

Remind the user: all 3 doc files must be committed together with the code changes.
