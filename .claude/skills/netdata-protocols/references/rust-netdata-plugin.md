# Rust netdata-plugin Crate

Source of truth: `CLAUDE.md` §Multi-Language Interaction Patterns and
`src/crates/netdata-plugin/`.

## Crate Location

```
src/crates/netdata-plugin/
├── bridge/         ← C FFI bridge
├── charts-derive/  ← Derive macros for chart definitions
├── error/          ← Error types (NetdataPluginError, Result)
├── protocol/       ← tokio codec for line-based protocol encoding
│   └── src/
│       ├── lib.rs            ← Re-exports
│       ├── transport.rs      ← MessageReader, MessageWriter, Transport
│       ├── tokio_codec.rs    ← tokio framing codec
│       ├── message_parser.rs ← Message enum (parsed inbound messages)
│       ├── line_parser.rs
│       └── word_iterator.rs
├── rt/             ← Runtime utilities
├── schema/         ← Schema types
└── types/          ← Shared type definitions
```

## Core Types (from protocol crate)

```rust
use netdata_plugin::protocol::{
    Transport, MessageReader, MessageWriter,
    Message,
    FunctionCall, FunctionCancel, FunctionDeclaration,
    FunctionResult,
    NetdataPluginError, Result,
};
```

## Transport

The `Transport` struct wraps `tokio` async I/O for line-based protocol
communication:

- `MessageWriter` — encodes and sends protocol messages to stdout
- `MessageReader` — decodes inbound messages from stdin (function calls,
  config updates, keepalive)
- `Transport` — combines both into a single bidirectional channel

## Message Enum

Inbound messages parsed from stdin:

```rust
pub enum Message {
    FunctionCall(FunctionCall),
    FunctionCancel(FunctionCancel),
    FunctionProgressRequest(FunctionProgressRequest),
    ConfigDeclaration(ConfigDeclaration),
    // ...
}
```

## Key Principle

The `protocol` sub-crate provides a **tokio codec for line-based protocol
encoding** — it handles framing and encoding/decoding message types. Plugin
authors compose Transport with their tokio runtime rather than writing raw stdout.

## When to Use Rust vs Go

- **Go** (`go.d.plugin` or `ibm.d.plugin`): All new general-purpose collectors.
  Prefer Go.
- **Rust** (`src/crates/netdata-plugin/`): Used in the journal reader and
  OpenTelemetry connector. Use Rust when async I/O or low-level system access
  requires it, and the team has Rust expertise.
