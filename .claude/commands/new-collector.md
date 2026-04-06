# New Go Collector Generator

You are helping create a **complete** new Go collector for the Netdata go.d plugin system. All 8 required files must be created. The user wants to monitor: **$ARGUMENTS**

---

## Step 1: Gather Requirements

Ask the user for any missing information:
1. **Collector name** — lowercase, underscores (e.g. `myapp`, not `my-app`)
2. **Plugin** — `go.d` (default, for general integrations) or `ibm.d` (for IBM infrastructure)
3. **Protocol** — HTTP/JSON, HTTP/Prometheus, TCP, SQL/DSN, gRPC, or other
4. **Top 3–5 metrics** to collect first
5. **Default port or URL**

---

## Step 2: Directory Layout

Base directory:
- go.d: `src/go/plugin/go.d/collector/<name>/`
- ibm.d: `src/go/plugin/ibm.d/collector/<name>/`

Files to create:
```
collector/<name>/
├── collector.go         ← Module struct + Init/Check/Cleanup/Charts/Configuration
├── collect.go           ← Collect() and internal collection helpers
├── charts.go            ← Chart and dimension definitions
├── collector_test.go    ← Table-driven unit tests
├── config_schema.json   ← JSON Schema draft-07 for dashboard dynamic config
├── metadata.yaml        ← Integrations page metadata
└── README.md            ← User-facing documentation
```

Also required outside the collector directory:
- Stock config: `src/go/plugin/<plugin>/config/<name>.conf`
- Registration: add `_ "github.com/netdata/netdata/go/plugins/plugin/<plugin>/collector/<name>"` to the plugin's `all.go`

---

## Step 3: collector.go Template

```go
// SPDX-License-Identifier: GPL-3.0-or-later

package <name>

import (
	"context"
	"errors"
	"fmt"

	"github.com/netdata/netdata/go/plugins/plugin/agent/module"
)

//go:embed "config_schema.json"
var configSchema string

func init() {
	module.Register("<name>", module.Creator{
		JobConfigSchema: configSchema,
		Create:          func() module.Module { return New() },
		Config:          func() any { return &Config{} },
	})
}

// Config holds user-configurable options. All fields must appear in config_schema.json.
type Config struct {
	module.UpdateEvery `yaml:",inline" json:""`
	URL                string `yaml:"url" json:"url"`
	// Add: Timeout, TLSConfig, Username, Password, etc. as needed
}

type Collector struct {
	module.Base
	Config `yaml:",inline" json:""`
	charts *module.Charts
	// Add client/connection fields here
}

func New() *Collector {
	return &Collector{
		Config: Config{
			URL: "http://127.0.0.1:<port>/<path>",
		},
	}
}

func (c *Collector) Configuration() any { return &c.Config }

func (c *Collector) Init(ctx context.Context) error {
	if err := c.validateConfig(); err != nil {
		return fmt.Errorf("config validation: %w", err)
	}
	// Initialize HTTP client or other connection setup here.
	// Connection failures belong in Check/Collect, NOT Init.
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

func (c *Collector) Charts() *module.Charts { return c.charts }

func (c *Collector) Collect(ctx context.Context) map[string]int64 {
	mx, err := c.collect()
	if err != nil {
		c.Error(err)
	}
	if len(mx) == 0 {
		return nil // nil = full gap; never return empty map with fake values
	}
	return mx
}

func (c *Collector) Cleanup(ctx context.Context) {
	// Close connections, nil client fields, mark dynamic charts obsolete.
}

func (c *Collector) validateConfig() error {
	if c.URL == "" {
		return errors.New("url not set")
	}
	return nil
}
```

---

## Step 4: charts.go Template

```go
// SPDX-License-Identifier: GPL-3.0-or-later

package <name>

import "github.com/netdata/netdata/go/plugins/plugin/agent/module"

const (
	// Priority base: check existing collectors and pick the next available block
	prioMyMetricA = 900001
	prioMyMetricB = 900002
)

var baseCharts = module.Charts{
	// Example chart:
	{
		ID:    "<name>_requests",
		Title: "Requests",
		Units: "requests/s",  // MUST use exact Netdata unit strings (see check-metrics skill)
		Fam:   "<name>",
		Ctx:   "<plugin>.<name>_requests", // format: <plugin>.<metric_group>
		Type:  module.Line,
		Dims: module.Dims{
			{ID: "requests_total", Name: "total", Algo: module.Incremental},
		},
		Priority: prioMyMetricA,
	},
}

func (c *Collector) initCharts() (*module.Charts, error) {
	charts := baseCharts.Copy()
	// Add dynamic charts here if needed
	return charts, nil
}
```

**Approved unit strings** (use exactly):
`requests/s`, `operations/s`, `bytes/s`, `KiB/s`, `bytes`, `KiB`, `MiB`,
`milliseconds`, `microseconds`, `seconds`, `percentage`, `connections`,
`threads`, `processes`, `events/s`, `queries/s`, `messages/s`

---

## Step 5: config_schema.json Template

```json
{
  "jsonSchema": {
    "$schema": "http://json-schema.org/draft-07/schema#",
    "type": "object",
    "title": "<Name> collector configuration.",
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
    "url": { "ui:placeholder": "http://127.0.0.1:<port>/<path>" }
  }
}
```

---

## Step 6: collector_test.go Pattern

```go
// SPDX-License-Identifier: GPL-3.0-or-later

package <name>

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCollector_testCollection(t *testing.T) {
	tests := map[string]struct {
		prepare       func(t *testing.T) (*Collector, func())
		wantMetrics   map[string]int64
		wantNumCharts int
		wantErr       bool
	}{
		"success - full response": {
			prepare: func(t *testing.T) (*Collector, func()) {
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					data, _ := os.ReadFile("testdata/response.json")
					_, _ = w.Write(data)
				}))
				col := New()
				col.URL = srv.URL
				return col, srv.Close
			},
			wantNumCharts: len(baseCharts),
			wantMetrics:   map[string]int64{ /* fill in expected key/values */ },
		},
		"fail - connection refused": {
			prepare: func(t *testing.T) (*Collector, func()) {
				col := New()
				col.URL = "http://127.0.0.1:65535"
				return col, func() {}
			},
			wantErr: true,
		},
		"fail - empty response": {
			prepare: func(t *testing.T) (*Collector, func()) {
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
				col := New()
				col.URL = srv.URL
				return col, srv.Close
			},
			wantErr: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			col, cleanup := test.prepare(t)
			defer cleanup()

			require.NoError(t, col.Init(context.Background()))

			if test.wantErr {
				assert.Error(t, col.Check(context.Background()))
				return
			}

			require.NoError(t, col.Check(context.Background()))
			mx := col.Collect(context.Background())

			assert.Equal(t, test.wantNumCharts, len(*col.Charts()))
			assert.Equal(t, test.wantMetrics, mx)
		})
	}
}
```

---

## Step 7: Final Consistency Checklist

Before finishing, verify each item:
- [ ] Every map key set in `collect.go` matches a dimension ID in `charts.go`
- [ ] Every dimension ID in `charts.go` is populated in `collect.go`
- [ ] Every chart unit in `charts.go` matches the unit in `metadata.yaml`
- [ ] Every `Config` struct field appears in `config_schema.json`
- [ ] Stock config file documents default values matching `New()`
- [ ] `README.md` documents every config option and lists monitored metrics
- [ ] `testdata/` contains at least one real response fixture
- [ ] `go fmt ./...` and `go vet ./...` pass with no output
- [ ] `go test ./plugin/.../collector/<name>/... -race -v` passes
