# Health Alert Generator

Generate a complete, properly structured health alert. Details: **$ARGUMENTS**

If insufficient details were provided, ask:
1. Which metric/chart context to alert on? (e.g. `nginx.active_connections`)
2. Which dimension? (leave blank for the whole chart)
3. What condition triggers the alert? (threshold value, comparison operator)
4. What severity? (`warning`, `critical`, or both with different thresholds)
5. How long must the condition persist before alerting? (e.g. `for: 2m`, or use `lookup` duration)

---

## Output: Two Files Required

Health alerts in Netdata require **both** of these to be consistent (they are part of the 6-file collector requirement):

1. An entry in the collector's `metadata.yaml` under `alerts:`
2. A `health.d/<collector>.conf` file (or entry in an existing one)

---

## File 1: `metadata.yaml` Entry

Add under the collector's top-level `alerts:` key:

```yaml
alerts:
  - name: <alert_name>
    metric: <chart_context>
    info: "Brief description of what this alert means and why it matters to operations."
    link: "https://learn.netdata.cloud/docs/alerts-and-notifications/alert-configuration-reference"
```

---

## File 2: `health.d/<collector>.conf`

Use this syntax template:

```
# =============================================================================
# <Alert name>
# Monitors: <what metric and why>
# Triggers when: <plain English — e.g. "5-minute average exceeds 80%">
# =============================================================================

 alarm: <alert_name>
    on: <chart_context>
lookup: average -5m unaligned of <dimension>   # or omit "of <dim>" for whole chart
 units: <unit string — must match chart units>
  warn: $this > <warning_threshold>
  crit: $this > <critical_threshold>            # omit if warning-only
 delay: down 15m multiplier 1.5 max 1h
  info: "Detailed description of what this means and what operator should investigate."
    to: sysadmin
```

---

## Alert Naming Rules

Format: `<collector>_<metric>_<adjective>` — all lowercase, underscores only.

Good: `nginx_requests_flood`, `redis_memory_high`, `mysql_connections_saturated`  
Bad: `nginx-alert`, `RedisMemory`, `mysql_too_many_conns_warning`

---

## Lookup Directive Reference

| Pattern | Use case |
|---------|----------|
| `average -5m unaligned` | 5-minute rolling average — standard for most thresholds |
| `average -1m unaligned` | 1-minute — for fast-moving metrics like error rates |
| `max -10m unaligned` | Worst case over 10 minutes — use for spikes |
| `sum -1h unaligned` | Hourly sum — for count/rate metrics over time |
| `min -5m unaligned` | Minimum — for "availability must stay above X" checks |

---

## Delay Directive (always include)

```
delay: down 15m multiplier 1.5 max 1h
```

This means: wait 15 minutes after the condition clears before marking as recovered, with a 1.5× backoff multiplier, capped at 1 hour. Prevents alert flapping.

---

## Threshold Guidelines

| Metric type | Warning | Critical |
|-------------|---------|----------|
| CPU/Memory % | 75–80% | 90–95% |
| Queue depth | 50–70% of max | 90% of max |
| Error rate | > 1% | > 5% |
| Connection saturation | > 70% of max | > 90% of max |
| Disk usage | 80% | 90% |

Adjust based on the specific service's behavior and SLO requirements.

---

## After Generating

Confirm the following with the user:
1. Show the exact `metadata.yaml` section to add (with line context if the file exists)
2. Show the complete `health.d/<collector>.conf` content
3. Remind: **both files are part of the 6-file consistency requirement** — they must be committed together
4. Note that the alert name in `metadata.yaml` must exactly match the `alarm:` field in the `.conf` file
