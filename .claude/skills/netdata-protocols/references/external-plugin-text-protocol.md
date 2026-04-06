# Netdata External Plugin Text Protocol

Source of truth: `CLAUDE.md` §Multi-Language Interaction Patterns and
`src/go/pkg/netdataapi/api.go`.

## Overview

External plugins communicate with the Netdata Agent by writing lines to
**stdout**. The Agent reads this stream and acts on the commands.

Plugin keepalive uses **stdin**: when Netdata closes stdin, the plugin should
exit cleanly.

## Standard Metric Write Sequence

```
CHART '<type>.<id>' '<name>' '<title>' '<units>' '<family>' '<context>' '<chart_type>' '<priority>' '<update_every>' '<options>' '<plugin>' '<module>'
DIMENSION '<id>' '<name>' '<algorithm>' '<multiplier>' '<divisor>' '<options>'
... (additional DIMENSION lines for the same chart)
BEGIN '<type>.<id>' [<milliseconds_since_last>]
SET '<dim_id>' = <integer_value>
SET '<dim_id>' = <integer_value>
END

```

(Note: `END` is followed by a blank line.)

## CHART Command

| Field | Description |
|-------|-------------|
| `type.id` | Unique chart identifier |
| `name` | Human-readable name (empty = same as id) |
| `title` | Chart title shown in dashboard |
| `units` | Y-axis unit label |
| `family` | Groups charts in the same family |
| `context` | Dot-separated context (e.g. `go.d.nginx_requests`) |
| `chart_type` | `line`, `area`, `stacked` |
| `priority` | Lower = appears first in dashboard |
| `update_every` | Collection interval in seconds |
| `options` | Space-separated flags: `obsolete`, `hidden`, `store_first`, etc. |

## DIMENSION Command

| Field | Description |
|-------|-------------|
| `id` | Dimension identifier — used in SET commands |
| `name` | Human-readable dimension name |
| `algorithm` | `absolute`, `incremental`, `percentage-of-absolute-row`, `percentage-of-incremental-row` |
| `multiplier` | Scale the stored value up (usually 1) |
| `divisor` | Scale the stored value down (use for float precision) |
| `options` | `hidden`, `nodim`, etc. |

## BEGIN Command

```
BEGIN '<type>.<id>' [<ms_since_last>]
```

Initializes a data collection cycle. The optional `ms_since_last` is the
elapsed milliseconds since the last `END` — used by the Agent for gap detection.

## SET / SETEMPTY Commands

```
SET '<dim_id>' = <integer_value>
SET '<dim_id>' =
```

Empty value after `=` (SETEMPTY) marks the dimension as having no data this
cycle. Used when charts are being obsoleted.

## END Command

```
END

```

Commits the data for the current chart cycle. Always followed by a blank line.

## Chart Obsolescence

To remove a chart, re-send the `CHART` command with `obsolete` in options,
then flush with `BEGIN/SETEMPTY.../END`:

```
CHART 'type.id' ... 'obsolete' ...
BEGIN 'type.id'
SET 'dim1' =
END

```

## Other Protocol Commands

### CLABEL / CLABEL_COMMIT (Chart Labels)

```
CLABEL '<key>' '<value>' <source_int>
CLABEL_COMMIT
```

### HOST_DEFINE / HOST_LABEL (Virtual Hosts)

```
HOST_DEFINE '<guid>' '<hostname>'
HOST_LABEL '<key>' '<value>'
HOST_DEFINE_END

```

### HOST (Switch Context)

```
HOST '<guid>'

```

### FUNCTION_RESULT_BEGIN / FUNCTION_RESULT_END

```
FUNCTION_RESULT_BEGIN <uid> <code> <content_type> <expire_timestamp>
<payload>
FUNCTION_RESULT_END

```

### CONFIG (Dynamic Configuration)

```
CONFIG <id> create <status> <type> <path> <source_type> '<source>' '<supported_cmds>' 0x0000 0x0000

```

### DISABLE

```
DISABLE
```

Tells Netdata not to restart this plugin. Used when the plugin detects it
cannot function (e.g. required binary missing).
