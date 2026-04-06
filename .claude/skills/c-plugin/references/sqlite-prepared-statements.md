# SQLite Prepared Statement Patterns

Source of truth: `CLAUDE.md` §Database and RRD Patterns (C). Reference
implementation: `src/database/sqlite/sqlite_metadata.c`.

## The Rule

**Always use prepared statements. Never build SQL strings by concatenation.**

Raw string SQL with dynamic values is a SQL-injection vulnerability and
bypasses SQLite's query plan cache.

## Project Macros

Netdata defines macros that wrap prepared statement preparation and binding
with error handling:

```c
/* Prepare a statement (uses a static sqlite3_stmt* per SQL string) */
PREPARE_STATEMENT(db, SQL_STRING, &stmt_ptr)

/* Bind a parameter; jumps to label `done` on failure */
SQLITE_BIND_FAIL(done, sqlite3_bind_*(stmt, param_index, value, ...))
```

## Full Pattern (from sqlite_metadata.c)

```c
static int my_db_operation(sqlite3 *db, uuid_t *host_uuid, const char *context)
{
    static __thread sqlite3_stmt *res = NULL;
    int rc = 0;
    int param = 0;

    /* Prepare once; reuses on subsequent calls */
    if (!PREPARE_STATEMENT(db, SQL_MY_QUERY, &res))
        return 1;  /* preparation failed */

    /* Bind parameters — SQLITE_BIND_FAIL jumps to done: on error */
    SQLITE_BIND_FAIL(done, sqlite3_bind_blob(res, ++param,
                     host_uuid, sizeof(*host_uuid), SQLITE_STATIC));
    SQLITE_BIND_FAIL(done, sqlite3_bind_text(res, ++param,
                     context, -1, SQLITE_STATIC));

    /* Execute */
    rc = execute_insert(res);

done:
    REPORT_BIND_FAIL(res, &param);   /* logs which bind failed, if any */
    RESET_PREPARED_STATEMENT(res);   /* sqlite3_reset() + sqlite3_clear_bindings() */
    return rc != SQLITE_DONE;
}
```

## SQL String Declaration Pattern

Define SQL strings as macros near the function that uses them:

```c
#define SQL_MY_QUERY \
    "SELECT chart_id, context FROM chart " \
    "WHERE host_id = @host_id AND context = @context"
```

## What SQLite Stores

- Health log, alert history → `src/database/sqlite/sqlite_aclk_alert.c`
- Agent registry → `src/database/sqlite/sqlite_aclk_node.c`
- Chart/dim metadata → `src/database/sqlite/sqlite_metadata.c`
- Context data → `src/database/sqlite/sqlite_context.c`

## Thread Safety

Each thread should use its own `sqlite3_stmt *` (annotate with
`static __thread`). Do not share prepared statement pointers across threads.
