# Required Files Checklist for Go Collectors

Source of truth: `CLAUDE.md` §Collector Consistency Requirements and
`src/go/BEST-PRACTICES.md` §File Organization.

## File Set (All Required Before PR)

### Inside `src/go/plugin/<plugin>/collector/<name>/`

| File | Purpose | Blocker if Missing |
|------|---------|-------------------|
| `collector.go` | Module struct + all 6 interface methods | YES |
| `charts.go` | Chart and dimension definitions | YES |
| `collect.go` | `Collect()` implementation | YES |
| `collector_test.go` | Table-driven unit tests | YES |
| `config_schema.json` | JSON Schema draft-07 for dashboard dynamic config | YES |
| `metadata.yaml` | Integrations page metadata | YES |
| `README.md` | User-facing documentation | YES |
| `testdata/` | At least one real response fixture file | YES |

### Outside the Collector Directory

| File | Location | Purpose | Blocker if Missing |
|------|----------|---------|-------------------|
| `<name>.conf` | `src/go/plugin/<plugin>/config/` | Stock config for manual editing | YES |
| Import registration | `src/go/plugin/<plugin>/all.go` | Registers the module | YES |
| Health alert | `src/health/health.d/<name>.conf` | Alert definitions | When applicable |

## metadata.yaml Content Requirements

```yaml
plugin_name: go.d.plugin          # or ibm.d.plugin
modules:
  - meta:
      module_name: <name>
      monitored_instance:
        name: <Human Name>
        link: <upstream URL>
        categories: [data-collection.<category>]
        icon_filename: "<icon>.svg"
    overview:
      data_collection:
        metrics_description: |
          What metrics are collected.
        method_description: |
          How the collector gathers them.
    setup:
      prerequisites:
        list:
          - title: <Requirement>
            description: <What to do>
      configuration:
        file:
          name: go.d/<name>.conf
        options:
          description: <description>
          folding: {title: Config options, enabled: true}
          list:
            - name: <option>
              description: <description>
              default_value: <default>
              required: <true|false>
        examples:
          folding: {title: Config, enabled: true}
          list:
            - name: Basic
              description: <description>
              config: |
                jobs:
                  - name: local
                    url: http://localhost:<port>
    troubleshooting:
      problems:
        list:
          - name: <Problem>
            description: <Solution>
    metrics:
      folding: {title: Metrics, enabled: false}
      description: ""
      availability: []
      scopes:
        - name: global
          description: These metrics refer to the entire monitored instance.
          labels: []
          metrics:
            - name: <plugin>.<context>
              description: <description>
              unit: <units>
              chart_type: line
              dimensions:
                - name: <dim_name>
```

## README.md Required Sections

```markdown
# <Name> collector

## Overview
What the collector monitors and why.

## Collected metrics
Table or list of all contexts with descriptions.

## Configuration
All config options with defaults.

## Requirements / Prerequisites
What must be set up before the collector works.

## Troubleshooting
Common problems and their solutions.
```
