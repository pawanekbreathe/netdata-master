# ACLK and Streaming Patterns

Source of truth: `CLAUDE.md` §ACLK and Streaming Patterns (C).

## ACLK Overview

ACLK (Agent-Cloud Link) is the bidirectional channel between the Netdata Agent
and Netdata Cloud.

| File | Purpose |
|------|---------|
| `src/aclk/aclk.h` | Public API — include this in new code |
| `src/aclk/aclk_tx_msgs.c` | Agent → Cloud message encoding |
| `src/aclk/aclk_rx_msgs.c` | Cloud → Agent message handling |
| `src/aclk/aclk_query.c` | Query queue processing |
| `src/aclk/aclk_capas.c` | Capability declarations |
| `src/aclk/aclk_query_queue.c` | Thread-safe query queue |

## Enqueuing a Cloud Query

```c
/* Thread-safe — can be called from any thread */
aclk_queue_query(query_object);
```

## Adding a New Cloud Capability

Every new feature visible to Netdata Cloud must be declared in
`aclk_capas.c`. Add an entry to the capabilities array:

```c
/* In aclk_capas.c */
{ .name = "my-new-capability", .version = 1 }
```

## Adding a New Message Type

1. Define the protobuf schema in `src/aclk/aclk-schemas/`.
2. Add a send function in `aclk_tx_msgs.c` (agent → cloud direction).
3. Add a handler in `aclk_rx_msgs.c` (cloud → agent direction).
4. Register the handler in the dispatch table in `aclk_rx_msgs.c`.

## Streaming (Parent / Child)

- Parent/child topology is configured via `stream.conf`.
- When adding new metric types that stream, check `src/daemon/` for the
  streaming protocol handlers.
- New streamable metric types require updates to both the sender side
  (`src/streaming/`) and the receiver side.

## Naming Convention

- "Netdata Agent" (capitalized) — the product
- "`netdata`" (lowercase, code-formatted) — the running process

See `DICTIONARY.md` for complete terminology.
