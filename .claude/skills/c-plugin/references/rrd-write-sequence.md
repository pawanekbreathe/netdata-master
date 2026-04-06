# RRD Write Sequence

Source of truth: `CLAUDE.md` §Database and RRD Patterns (C).

## The Mandatory Sequence

```c
/* 1. Define the dimension (once, usually at startup or chart creation) */
RRDDIM *rd = rrddim_add(st, "requests", NULL, 1, 1, RRD_ALGORITHM_INCREMENTAL);

/* 2. Per collection cycle: set the value */
rrddim_set(st, "requests", (collected_number)value);
/* OR using the pointer directly (faster): */
rrddim_set_by_pointer(st, rd, (collected_number)value);

/* 3. Commit the cycle */
rrdset_done(st);
```

The sequence is always: **add → set → done**. `rrdset_done()` is the commit
point that advances the time slot in the database.

## The Lock Rule (Critical)

**Never hold any lock across `rrdset_done()`.**

```c
/* WRONG */
netdata_mutex_lock(&my_lock);
rrddim_set(st, "dim", value);
rrdset_done(st);                // rrdset_done internally acquires RRD locks
netdata_mutex_unlock(&my_lock); // deadlock risk

/* CORRECT */
netdata_mutex_lock(&my_lock);
collected_number snapshot = my_data;
netdata_mutex_unlock(&my_lock); // release before entering RRD
rrddim_set(st, "dim", snapshot);
rrdset_done(st);
```

## DB Engine Lock Rule

The DB Engine in `src/database/engine/` uses a lock-free page cache. Do not
hold any external lock while calling engine functions — this includes
`rrdset_done()` which may internally flush to the engine.

## Chart Creation Pattern

```c
RRDSET *st = rrdset_create_localhost(
    "type",         /* chart type (e.g. "net") */
    "id",           /* chart id (e.g. "eth0_packets") */
    NULL,           /* chart name (NULL = same as id) */
    "family",       /* chart family (e.g. "eth0") */
    "context",      /* context (e.g. "net.packets") */
    "Title",        /* chart title */
    "packets/s",    /* units */
    PLUGIN_NAME,    /* plugin name */
    MODULE_NAME,    /* module name */
    NETDATA_CHART_PRIO_NETWORKING_IFACE_PACKETS,
    update_every,
    RRDSET_TYPE_LINE
);

rd_received = rrddim_add(st, "received", NULL,  1, 1, RRD_ALGORITHM_INCREMENTAL);
rd_sent     = rrddim_add(st, "sent",     NULL, -1, 1, RRD_ALGORITHM_INCREMENTAL);
```

## Shared Contexts

If a metric context is used by more than one collector, define it in
`src/collectors/common-contexts/`. Include `common-contexts.h` after defining
the required macros:

```c
#define _COMMON_PLUGIN_NAME "myplugin"
#define _COMMON_PLUGIN_MODULE_NAME "mymodule"
#include "collectors/common-contexts/common-contexts.h"
```
