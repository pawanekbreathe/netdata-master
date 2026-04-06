---
name: c-plugin
description: >
  Activate this skill whenever the user is writing, reviewing, or debugging C
  source code in the Netdata repository. Trigger contexts: any .c or .h file
  under src/, RRD write sequences (rrddim_add/rrddim_set/rrdset_done), memory
  allocation (callocz/freez/mallocz), SQLite queries in src/database/sqlite/,
  ACLK messages in src/aclk/, streaming protocol in src/daemon/, or libnetdata
  utilities.
version: 1.0.0
---

# C Plugin Skill

You are working on **Netdata C source code**. Apply every rule in this skill
and in the `references/` files without exception.

## When This Skill Activates

- Writing or modifying any `.c` or `.h` file under `src/`
- Reviewing a diff touching C plugin code
- Implementing a new collector using the C RRD API
- Working with SQLite in `src/database/sqlite/`
- Adding ACLK message types or streaming handlers
- Asking questions about C memory management, RRD patterns, or locking

## Non-Negotiable Rules

1. **RRD write sequence**: `rrddim_add()` → `rrddim_set()` → `rrdset_done()`.
   Never hold any lock across `rrdset_done()`.
   See `references/rrd-write-sequence.md`.

2. **Memory**: Always `callocz()` / `freez()`. Never raw `malloc()` / `free()`
   in new code.
   See `references/memory-management.md`.

3. **SQLite**: Always use prepared statements via `PREPARE_STATEMENT` /
   `SQLITE_BIND_FAIL` macros. Never raw string SQL.
   See `references/sqlite-prepared-statements.md`.

4. **ACLK / Streaming**: Use the public API in `src/aclk/aclk.h`. New cloud
   capabilities must be declared in `aclk_capas.c`.
   See `references/aclk-streaming.md`.

## General C Code Conventions

- `libnetdata.h` includes everything in libnetdata — do not include individual
  libnetdata headers separately.
- Functions with the `z` suffix (`mallocz`, `reallocz`, `callocz`, `strdupz`,
  etc.) handle allocation failures automatically by calling `fatal()`. Use them
  everywhere.
- `freez()` accepts NULL pointers safely — prefer it over `free()`.
- Reusable, generic, module-agnostic code goes in `libnetdata/`.
- Double-linked lists are managed with `DOUBLE_LINKED_LIST_*` macros.
- JSON parsing: use `json-c`. Manual JSON generation: use `buffer_json_*`.
- Shared metric contexts (used by more than one collector) go in
  `src/collectors/common-contexts/`.

## C Testing Conventions

- Unit tests live in `src/daemon/unit_test.c` and plugin-specific
  `*-unittest.c` files. Declarations go in `src/daemon/unit_test.h`.
- Build flags: `CFLAGS="-O1 -DNETDATA_INTERNAL_CHECKS=1 -DNETDATA_VERIFY_LOCKS=1"`
- Use `fprintf(stderr, ...)` for test diagnostic output — not Netdata logging.
- Return convention: `0` = pass, non-zero = failure.
- Plugin-specific tests: add `tests/` subdirectory; see
  `src/collectors/cgroups.plugin/tests/` as the reference.
