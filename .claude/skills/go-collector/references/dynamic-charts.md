# Dynamic Charts: Obsolescence Lifecycle

Source of truth: `src/go/BEST-PRACTICES.md` §Dynamic charts with activity check
and §Chart Obsolescence Mechanism.

## What Are Dynamic Charts

Dynamic (per-instance) charts are created at runtime, one per monitored
entity — e.g. one chart per database, one per network interface, one per
container. Their count changes as instances appear and disappear.

## Why Proper Obsolescence Matters

Unnecessary obsolescence + recreation increases storage footprint: Netdata
flushes the time-series block (TSTB) prematurely, preventing Gorilla + ZSTD
from compressing it efficiently. **Never flip-flop** charts between active and
obsolete.

## Marking a Chart Obsolete

```go
// Available on any *module.Chart
chart.MarkRemove()
// Sets chart.Obsolete = true  → appends "obsolete" to CHART command options
// Sets chart.remove = true    → removes from charts slice after next cycle
```

The framework still sends `BEGIN/END` for obsolete charts but emits `SETEMPTY`
for all dimensions — this signals Netdata to clean up the chart.

## Grace Period Rule

Do not remove a chart on the **first** missed collection cycle. Implement a
grace period (typically 60 cycles = 1 minute at default update_every=1s):

```go
type instanceState struct {
    chart        *module.Chart
    missedCycles int
}

func (c *Collector) updateDynamicCharts(active map[string]bool) {
    for id, state := range c.instances {
        if !active[id] {
            state.missedCycles++
            if state.missedCycles >= 60 {
                state.chart.MarkRemove()
                delete(c.instances, id)
            }
        } else {
            state.missedCycles = 0
        }
    }
}
```

## Cardinality Protection

Prefer selector-based protection over hard numeric limits:

```go
type Config struct {
    MaxInstances   int    `yaml:"max_instances" json:"max_instances"`
    SelectInstance string `yaml:"select_instance" json:"select_instance"` // glob
}
```

Default `MaxInstances` MUST be 100–500. Default `SelectInstance` should be
unset (matches nothing — chart all when under max).

## Cleanup() Must Obsolete Remaining Charts

```go
func (c *Collector) Cleanup(ctx context.Context) {
    for _, state := range c.instances {
        state.chart.MarkRemove()
    }
    c.instances = nil
    // close connections...
}
```

## Adding a New Dynamic Chart Mid-Run

```go
func (c *Collector) addInstanceChart(instanceID string) *module.Chart {
    chart := &module.Chart{
        ID:    fmt.Sprintf("instance_%s_requests", instanceID),
        Title: fmt.Sprintf("%s Requests", instanceID),
        Units: "requests/s",
        Fam:   instanceID,
        Ctx:   "go.d.mymodule_instance_requests",
        Type:  module.Line,
        Dims: module.Dims{
            {ID: fmt.Sprintf("%s_requests", instanceID), Name: "requests",
             Algo: module.Incremental},
        },
    }
    if err := c.charts.Add(chart); err != nil {
        c.Warningf("failed to add chart for instance %s: %v", instanceID, err)
        return nil
    }
    return chart
}
```
