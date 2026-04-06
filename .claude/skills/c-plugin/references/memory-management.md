# Memory Management in Netdata C Code

Source of truth: `CLAUDE.md` §C code and §Database and RRD Patterns (C).

## The Rule

**In new code: always use the `z`-suffix allocators. Never use raw `malloc`,
`calloc`, `realloc`, or `free`.**

## Allocator Reference

| Function | Equivalent to | Behaviour on failure |
|----------|--------------|----------------------|
| `mallocz(size)` | `malloc(size)` | Calls `fatal()` — exits Netdata |
| `callocz(n, size)` | `calloc(n, size)` | Calls `fatal()` — exits Netdata |
| `reallocz(ptr, size)` | `realloc(ptr, size)` | Calls `fatal()` — exits Netdata |
| `strdupz(s)` | `strdup(s)` | Calls `fatal()` — exits Netdata |
| `freez(ptr)` | `free(ptr)` | Accepts NULL safely — no crash |

All of these are declared via `libnetdata.h` (included automatically — no
separate header needed).

## Why freez() Over free()

`freez()` accepts NULL explicitly, making intent clear and code auditable.
Use `freez()` everywhere; treat any `free()` in new code as an ERROR.

## Pattern: Struct Allocation

```c
/* Allocate and zero-initialize */
struct my_struct *obj = callocz(1, sizeof(struct my_struct));

/* ... use obj ... */

/* Free fields, then the struct */
freez(obj->name);
freez(obj->url);
freez(obj);
```

## Pattern: String Building

```c
char *copy = strdupz(original);   /* duplicates, fatal on OOM */
freez(copy);                       /* safe to call even if copy == NULL */
```

## Pattern: Dynamic Arrays

```c
size_t capacity = 16;
struct item *arr = callocz(capacity, sizeof(*arr));

/* grow */
capacity *= 2;
arr = reallocz(arr, capacity * sizeof(*arr));
```

## Where Reusable Code Goes

Generic, module-agnostic utilities belong in `libnetdata/`. Do not duplicate
utility functions across plugins. Before writing a helper, check whether it
already exists in `src/libnetdata/`.

## Double-Linked Lists

Do not implement linked list management manually. Use the macros:

```c
DOUBLE_LINKED_LIST_APPEND_ITEM_UNSAFE(list_head, item, prev_field, next_field);
DOUBLE_LINKED_LIST_REMOVE_ITEM_UNSAFE(list_head, item, prev_field, next_field);
```

These are declared in `libnetdata.h`.
