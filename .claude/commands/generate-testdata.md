# Generate Test Data and Test Stubs

Generate `testdata/` fixtures and table-driven test stubs for a Go collector. Collector: **$ARGUMENTS**

If no argument given, ask: "Which collector needs testdata? Provide a name (e.g. `nginx`) or path."

---

## Step 1: Understand the Collector

Locate the collector at `src/go/plugin/go.d/collector/<name>/` or `src/go/plugin/ibm.d/collector/<name>/`.

Read `collect.go` to understand:
1. What URLs/endpoints are fetched?
2. What is the expected response format? (JSON, Prometheus text, plain text, XML, binary)
3. What fields/keys are parsed from the response?
4. Are multiple endpoints fetched? (e.g. `/stats` and `/info` separately)

Read `charts.go` to understand:
- All dimension IDs that need to be populated
- What metric values are expected (counters, gauges, percentages)

Check if `testdata/` already exists and what fixtures are present.

---

## Step 2: Generate Realistic Fixtures

For each endpoint the collector fetches, create a realistic fixture in `testdata/`:

**Fixture file naming:**
- Single endpoint: `testdata/response.json` (or `.txt`, `.xml` as appropriate)
- Multiple endpoints: `testdata/<endpoint_name>.json`
- Version variants: `testdata/v2/response.json`
- Error cases: `testdata/empty_response.txt`, `testdata/partial_response.json`

**Fixture content rules:**
- Values must be non-zero (so metrics actually appear in test assertions)
- Values must be realistic for the service (not `1`, `2`, `3` — use plausible production values)
- Include all fields the collector parses — no missing keys
- For counter metrics: use large integers (e.g. `1234567`)
- For gauge metrics: use realistic ranges (e.g. CPU `45.2`, memory `2048000000`)
- For Prometheus format: follow the exact `# HELP / # TYPE / metric` line structure

**Example for JSON response:**
```json
{
  "connections": {
    "active": 42,
    "reading": 3,
    "writing": 8,
    "waiting": 31
  },
  "requests": {
    "total": 1547823
  }
}
```

---

## Step 3: Generate or Update collector_test.go

Read the existing `collector_test.go` if it exists. Add missing test cases or create from scratch.

Use this table-driven pattern:

```go
// SPDX-License-Identifier: GPL-3.0-or-later

package <name>

import (
    "net/http"
    "net/http/httptest"
    "os"
    "testing"
    "context"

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
            prepare: prepareCollectorWithValidResponse,
            wantNumCharts: len(baseCharts),
            wantMetrics: map[string]int64{
                // Fill with expected metric key → value pairs
                // Values must match what collect.go would parse from testdata/response.json
            },
        },
        "fail - connection refused": {
            prepare:    prepareCollectorWithConnectionRefused,
            wantErr: true,
        },
        "fail - empty response": {
            prepare: prepareCollectorWithEmptyResponse,
            wantErr: true,
        },
        "fail - invalid data": {
            prepare: prepareCollectorWithInvalidData,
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

func prepareCollectorWithValidResponse(t *testing.T) (*Collector, func()) {
    t.Helper()
    srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        data, err := os.ReadFile("testdata/response.json")
        require.NoError(t, err)
        _, _ = w.Write(data)
    }))
    col := New()
    col.URL = srv.URL
    return col, srv.Close
}

func prepareCollectorWithConnectionRefused(t *testing.T) (*Collector, func()) {
    t.Helper()
    col := New()
    col.URL = "http://127.0.0.1:65535"
    return col, func() {}
}

func prepareCollectorWithEmptyResponse(t *testing.T) (*Collector, func()) {
    t.Helper()
    srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
    col := New()
    col.URL = srv.URL
    return col, srv.Close
}

func prepareCollectorWithInvalidData(t *testing.T) (*Collector, func()) {
    t.Helper()
    srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        _, _ = w.Write([]byte("not valid json"))
    }))
    col := New()
    col.URL = srv.URL
    return col, srv.Close
}
```

---

## Step 4: Fill Expected Metric Values

For the success test case, compute the expected `wantMetrics` map by:
1. Reading the fixture file content
2. Tracing through `collect.go` logic manually
3. Computing what `int64` values would be stored for each dimension

For incremental (counter) metrics: the first `Collect()` call returns the raw value (not a delta), so `wantMetrics` should match the raw fixture values.

---

## Step 5: Summary

Report:
- Files created/updated: list with brief description
- Test cases added: list names
- Any fixtures that need real service data to be accurate (flag for manual update)
- Run command: `go test ./plugin/.../collector/<name>/... -race -v -count=1`
