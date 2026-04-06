# Go netdataapi Package

Source of truth: `src/go/pkg/netdataapi/api.go` and `CLAUDE.md`
§Multi-Language Interaction Patterns.

## Package Location

```
src/go/pkg/netdataapi/
├── api.go        ← API struct and all protocol methods
├── api_test.go
└── opts.go       ← ChartOpts, DimensionOpts, HostInfo, etc.
```

## Import Path

```go
import "github.com/netdata/netdata/go/plugins/pkg/netdataapi"
```

## Creating an API Instance

```go
api := netdataapi.New(os.Stdout)  // panics if writer is nil
```

In practice, go.d collectors do not call `netdataapi` directly — the framework
calls it on their behalf via the chart rendering layer. Direct use is needed
when writing a standalone external plugin or custom protocol tool.

## Protocol Methods

### CHART

```go
api.CHART(netdataapi.ChartOpts{
    TypeID:      "go.d",
    ID:          "nginx_requests",
    Name:        "",
    Title:       "Nginx Requests",
    Units:       "requests/s",
    Family:      "nginx",
    Context:     "go.d.nginx_requests",
    ChartType:   "line",
    Priority:    900001,
    UpdateEvery: 1,
    Options:     "",
    Plugin:      "go.d.plugin",
    Module:      "nginx",
})
```

### DIMENSION

```go
api.DIMENSION(netdataapi.DimensionOpts{
    ID:         "requests",
    Name:       "requests",
    Algorithm:  "incremental",
    Multiplier: 1,
    Divisor:    1,
    Options:    "",
})
```

### BEGIN / SET / SETEMPTY / END

```go
api.BEGIN("go.d", "nginx_requests", 0)   // 0 = auto ms since last
api.SET("requests", int64(requestCount))
api.END()
```

For dimensions with no data this cycle:
```go
api.SETEMPTY("requests")
```

### Chart Labels

```go
api.CLABEL("version", "1.25.3", 1)
api.CLABELCOMMIT()
```

### Plugin Keepalive

The agent monitors stdin. When `netdata` closes stdin (e.g. on shutdown), the
plugin must exit. See `src/go/plugin/agent/agent.go` for the goroutine that
watches for stdin EOF.

### DISABLE

```go
api.DISABLE()  // tell Netdata not to restart this plugin
os.Exit(0)
```
