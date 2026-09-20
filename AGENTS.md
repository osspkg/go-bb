# go-bb project instructions

## Project scope

- This repository is the stdlib-only Go module `go.osspkg.com/bb`.
- The module requires Go 1.24 or newer.
- Preserve the public `bb.Buffer` API unless a breaking change is explicitly requested.

## Buffer invariants

- `Buffer` has one mutable cursor. It is not safe for concurrent use without external synchronization.
- `FromBytes` starts the cursor at the end of the supplied slice; call `Seek(0, SeekStart)` before reading it.
- `Write` and `WriteByte` operate at the current cursor. `WriteAt` does not move it.
- `Fork` and `Bytes` return copied data. `ReadBytes` and `ReadNextBytes` may return views into the buffer.
- `ReadAt` follows `io.ReaderAt`: a short read returns `io.EOF`.
- Use `ReadFromLimit` for untrusted or unbounded readers. `ReadFrom` and `ReadFromN` retain read-until-EOF semantics.
- `Reset` intentionally reuses the current backing array. When capacity exceeds `maxSize`, it limits the visible capacity with a full slice expression instead of allocating a replacement. This avoids reuse-time allocations but retains the original backing allocation.

## Implementation rules

- Keep the implementation stdlib-only; do not add dependencies without an explicit request.
- Validate sizes, offsets, delimiters, reader byte counts, and other externally supplied values before indexing or allocating.
- Preserve partial I/O results when an `io.Reader` returns both data and an error.
- Loops over `io.Reader` must handle short reads and repeated `(0, nil)` results without hanging indefinitely.
- Keep memory ownership and aliasing behavior documented when changing slice-returning methods.
- Use `gofmt`/`go fmt`, idiomatic error wrapping, and table-driven regression tests for behavioral fixes.

## Documentation

- Keep `README.md`, `skills/osspkg-lib-bb-usage/SKILL.md`, and `skills/osspkg-lib-bb-usage/references/api.md` synchronized with the implementation.
- Examples must account for cursor positioning and must not describe `Fork` as zero-copy.

## Validation

Run the relevant checks before handing off changes:

```bash
go fmt ./...
GOCACHE=/tmp/go-bb-cache go test ./...
GOCACHE=/tmp/go-bb-race-cache go test -race ./...
GOCACHE=/tmp/go-bb-vet-cache go vet ./...
XDG_CACHE_HOME=/tmp/go-bb-xdg-cache GOCACHE=/tmp/go-bb-staticcheck-cache staticcheck ./...
GOCACHE=/tmp/go-bb-vuln-cache govulncheck ./...
git diff --check
```

If a tool mutates files or the worktree already contains changes, inspect `git status` and the diff before and after running it. Preserve unrelated user changes. Do not create commits unless explicitly requested.

## Project memory

Use the Chroma collection `chat_go_bb_memory` for durable repository decisions and recurring bugs.

Before a non-trivial task:

1. Ensure the collection exists with the default embedding configuration.
2. Query it for decisions and constraints relevant to the task.
3. Treat current source, tests, documentation, and explicit user instructions as higher priority than stored memory.

After a non-trivial task, update existing memory or add one concise document per genuinely durable decision. Do not store secrets, credentials, temporary logs, or routine command output.
