# Go Collector Interface Contract

Source of truth: `CLAUDE.md` §Go Collector Development and `src/go/BEST-PRACTICES.md`.

## The Six Methods

```go
Init(ctx context.Context) error
Check(ctx context.Context) error
Charts() *module.Charts
Collect(ctx context.Context) map[string]int64
Cleanup(ctx context.Context)
Configuration() any
```

All six are mandatory. Missing any one causes a compile error via the
`module.Module` interface.

---

### Init(ctx context.Context) error

**Purpose**: Validate configuration. Set up any state that does not require a
live connection (e.g. compile regexes, build HTTP client objects, parse URLs).

**Rules**:
- Return a non-nil error only for fatal config problems (missing required
  field, invalid URL, etc.).
- **Never** make a network connection. Connection failures are retryable and
  belong in `Check()` / `Collect()`.
- Must initialize `c.charts` by calling `initCharts()`.

**Anti-pattern that causes bugs**:
```go
// WRONG — network call in Init
func (c *Collector) Init(ctx context.Context) error {
    resp, err := http.Get(c.URL)  // connection failure kills the job permanently
    ...
}
```

---

### Check(ctx context.Context) error

**Purpose**: Verify that the target is reachable and returning usable data.
Called once after `Init()` succeeds. If it returns non-nil the framework will
retry (with backoff) rather than killing the job.

**Rules**:
- Call `c.collect()` internally.
- Return a non-nil error if zero metrics were collected.
- Connection failures here are OK — the framework retries.

```go
func (c *Collector) Check(ctx context.Context) error {
    mx, err := c.collect()
    if err != nil {
        return err
    }
    if len(mx) == 0 {
        return errors.New("no metrics collected")
    }
    return nil
}
```

---

### Charts() *module.Charts

**Purpose**: Return the collector's static chart set.

**Rules**:
- Called exactly once, immediately after a successful `Check()`.
- Must return a non-nil pointer.
- Dynamic charts are added to this set via `c.charts.Add()` during `Collect()`.

```go
func (c *Collector) Charts() *module.Charts { return c.charts }
```

---

### Collect(ctx context.Context) map[string]int64

**Purpose**: Gather metrics for one collection cycle.

**Rules** (critical — violations cause silent data loss):

| Situation | Return value |
|-----------|-------------|
| Success | `map[string]int64` with all dimension keys populated |
| Any failure / zero data | `nil` — never `map[string]int64{}` |

- **Never** return cached/stale values to fill a gap. Netdata renders gaps
  explicitly; fake data corrupts the time-series.
- Log errors with `c.Error(err)` before returning nil.

```go
func (c *Collector) Collect(ctx context.Context) map[string]int64 {
    mx, err := c.collect()
    if err != nil {
        c.Error(err)
    }
    if len(mx) == 0 {
        return nil  // correct: creates a visible gap
    }
    return mx
}
```

---

### Cleanup(ctx context.Context)

**Purpose**: Release all resources when the job is stopped.

**Rules**:
- Close network connections and nil out client fields.
- Mark every dynamic chart obsolete so Netdata removes them from the UI.

```go
func (c *Collector) Cleanup(ctx context.Context) {
    for id, chart := range c.charts.Index() {
        if strings.HasPrefix(id, "instance_") {
            chart.MarkRemove()
            chart.Obsolete = true
        }
    }
    if c.client != nil {
        _ = c.client.Close()
        c.client = nil
    }
}
```

---

### Configuration() any

**Purpose**: Return a pointer to the Config struct so the framework can
serialize/deserialize job configuration.

```go
func (c *Collector) Configuration() any { return &c.Config }
```

---

## Full collector.go Skeleton

```go
// SPDX-License-Identifier: GPL-3.0-or-later

package mymodule

import (
    "context"
    "errors"
    "fmt"

    "github.com/netdata/netdata/go/plugins/plugin/agent/module"
)

//go:embed "config_schema.json"
var configSchema string

func init() {
    module.Register("mymodule", module.Creator{
        JobConfigSchema: configSchema,
        Create:          func() module.Module { return New() },
        Config:          func() any { return &Config{} },
    })
}

type Config struct {
    module.UpdateEvery `yaml:",inline" json:""`
    URL                string `yaml:"url" json:"url"`
}

type Collector struct {
    module.Base
    Config `yaml:",inline" json:""`
    charts *module.Charts
}

func New() *Collector {
    return &Collector{
        Config: Config{URL: "http://127.0.0.1:8080/metrics"},
    }
}

func (c *Collector) Configuration() any     { return &c.Config }
func (c *Collector) Charts() *module.Charts { return c.charts }

func (c *Collector) Init(ctx context.Context) error {
    if c.URL == "" {
        return errors.New("url not set")
    }
    charts, err := c.initCharts()
    if err != nil {
        return fmt.Errorf("init charts: %w", err)
    }
    c.charts = charts
    return nil
}

func (c *Collector) Check(ctx context.Context) error {
    mx, err := c.collect()
    if err != nil {
        return err
    }
    if len(mx) == 0 {
        return errors.New("no metrics collected")
    }
    return nil
}

func (c *Collector) Collect(ctx context.Context) map[string]int64 {
    mx, err := c.collect()
    if err != nil {
        c.Error(err)
    }
    if len(mx) == 0 {
        return nil
    }
    return mx
}

func (c *Collector) Cleanup(ctx context.Context) {}
```
