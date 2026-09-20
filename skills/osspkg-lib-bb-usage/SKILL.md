---
name: osspkg-lib-bb-usage
description: Use the go.osspkg.com/bb Go buffer library for cursor-based byte, string, rune, delimiter, seek, fork, checksum, and streaming operations.
metadata:
  short-description: Use the bb Go buffer library
---

# bb library

Use this skill when implementing or reviewing Go code that should use `go.osspkg.com/bb` (`package bb`) instead of composing a custom byte buffer.

## Workflow

- Import `go.osspkg.com/bb`; the module requires Go 1.24 or newer.
- Choose `bb.New(capacity)` for an empty reusable buffer or `bb.FromBytes(data)` for existing data.
- Treat `Buffer` as a cursor: `Index()` is the current position, `Len()` is unread data, and `Size()` is total data.
- Remember that `FromBytes` starts with its cursor at the end of the input. Call `Seek(0, bb.SeekStart)` before reading it.
- Use `Next` when a copied byte slice is sufficient; use `Read`/`ReadAt` when `io.Reader` semantics or an offset are needed.
- Check errors from reads and seeks. Empty reads return an error, exhausted reads return `io.EOF`, and seek positions are clamped to the buffer bounds.
- Use `ReadFromLimit` when reading from an untrusted or unbounded source; `ReadFrom` and `ReadFromN` preserve read-until-EOF semantics.
- Do not share one `Buffer` between goroutines without external synchronization; the implementation has mutable cursor state and no internal mutex.

Read [references/examples.md](references/examples.md) for focused, copyable examples and [references/api.md](references/api.md) for the complete method and constant reference.

## Important behavior

`Write` and `WriteByte` operate at the current cursor and advance it. `WriteAt` writes at an absolute offset without moving the cursor. `ReadBytes`/`ReadString` include the delimiter when it is found; `NextField` excludes its separator. `Fork` and `Bytes` return copied data, so subsequent changes do not alias the original buffer.
