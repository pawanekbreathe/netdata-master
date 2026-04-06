# Go Collector Configuration Patterns

Source of truth: `CLAUDE.md` §Go Collector Development and `src/go/BEST-PRACTICES.md`.

## Registration Boilerplate (Required in Every Collector)

```go
//go:embed "config_schema.json"
var configSchema string

func init() {
    module.Register("mymodule", module.Creator{
        JobConfigSchema: configSchema,
        Create:          func() module.Module { return New() },
        Config:          func() any { return &Config{} },
    })
}
```

Three non-negotiable elements:
1. `//go:embed "config_schema.json"` directive and `var configSchema string`
2. `module.Register("<name>", ...)` in `init()` — name must match the
   collector directory name
3. Both `Create` and `Config` factory functions

## *bool for Tri-State Auto-Detection

When a config flag supports three states — unset (auto-detect), true (force
on), false (force off) — use `*bool` not `bool`:

```go
type Config struct {
    module.UpdateEvery `yaml:",inline" json:""`
    URL                string `yaml:"url" json:"url"`
    TLSEnabled         *bool  `yaml:"tls_enabled" json:"tls_enabled"`
    //                  ↑ nil = auto-detect, &true = force TLS, &false = force plain
}

// In collection logic:
if c.TLSEnabled == nil {
    // auto-detect
} else if *c.TLSEnabled {
    // forced on
} else {
    // forced off
}
```

Admin configuration MUST always take precedence over auto-detection.

## Selector-Based Cardinality Protection

```go
type Config struct {
    MaxConnections   int    `yaml:"max_connections" json:"max_connections"`
    SelectConnection string `yaml:"select_connection" json:"select_connection"`
}

func New() *Collector {
    return &Collector{
        Config: Config{
            MaxConnections:   100,  // must be 100–500
            SelectConnection: "",   // default: chart all when under max
        },
    }
}
```

## config_schema.json Skeleton

Every field in the `Config` struct must have a corresponding property here.
Defaults in the JSON schema must match defaults returned by `New()`.

```json
{
  "jsonSchema": {
    "$schema": "http://json-schema.org/draft-07/schema#",
    "type": "object",
    "title": "MyModule collector configuration.",
    "properties": {
      "update_every": {
        "title": "Update every",
        "description": "Data collection frequency in seconds.",
        "type": "integer",
        "minimum": 1,
        "default": 1
      },
      "url": {
        "title": "URL",
        "description": "The URL to collect metrics from.",
        "type": "string"
      },
      "timeout": {
        "title": "Timeout",
        "description": "HTTP request timeout in seconds.",
        "type": "number",
        "minimum": 0.5,
        "default": 5
      }
    },
    "required": ["url"]
  },
  "uiSchema": {
    "uiOptions": { "fullPage": true },
    "url": { "ui:placeholder": "http://127.0.0.1:8080/metrics" }
  }
}
```

## Sync Rule

The code, stock config, `metadata.yaml`, `config_schema.json`, and any stock
alerts MUST match 100%. Even a single variation in key names, enum values, or
defaults leads to a non-working solution.
