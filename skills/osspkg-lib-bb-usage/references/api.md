# bb API reference

Package `go.osspkg.com/bb` (`package bb`). `Buffer` has mutable cursor state and is not safe for concurrent use without external synchronization.

## Constructors and representation

- `New(size int) *Buffer` — creates an empty buffer; non-positive sizes use 1024-byte initial capacity.
- `FromBytes(b []byte) *Buffer` — uses the slice as initial data and starts the cursor at `Size()`; seek to `SeekStart` before reading.
- `Bytes() []byte` — returns a copy of all stored bytes.
- `String() string` — returns all stored bytes as a string.
- `Size() int` — total stored bytes.
- `Len() int` — unread bytes (`Size() - Index()`).
- `Index() int` — current cursor position.
- `Reset()` — clears data, moves the cursor to zero, and reuses the current backing storage with visible capacity up to 100,000 bytes.

## Writing

- `Write(p []byte) (int, error)` — writes at the cursor, advances it, and grows as needed; empty input returns `(0, nil)`.
- `WriteString(s string) (int, error)` — writes a string as bytes.
- `WriteByte(b byte) error` — writes one raw byte at the cursor.
- `WriteRune(r rune) (int, error)` — writes a UTF-8 encoded rune at the cursor, advances it, and returns its byte length.
- `WriteAt(p []byte, off int64) (int, error)` — writes at an absolute offset without moving the cursor; negative offsets become zero and gaps are zero-filled.
- `WriteTo(w io.Writer) (int64, error)` — writes unread data using the default chunk size and advances the cursor.
- `WriteToN(w io.Writer, size int) (int64, error)` — `WriteTo` with an explicit chunk size up to 16 MiB.

## Reading

- `Read(p []byte) (int, error)` — reads from the cursor and advances it; empty destinations error, exhaustion returns `io.EOF`.
- `ReadAt(p []byte, off int64) (int, error)` — reads from an absolute offset without changing the cursor; returns `io.EOF` for a short read.
- `ReadByte() (byte, error)` — reads one byte; exhaustion returns `io.EOF`.
- `UnreadByte() error` — moves the cursor back one byte; errors at the beginning.
- `ReadRune() (rune, int, error)` — decodes and consumes one UTF-8 rune, returning rune and byte width.
- `UnreadRune() error` — moves to the start of the previous UTF-8 rune; errors at the beginning.
- `ReadBytes(delim byte) ([]byte, error)` — reads through a byte delimiter, including it when found.
- `ReadString(delim byte) (string, error)` — `ReadBytes` converted to a string.
- `ReadNextBytes(delim []byte) ([]byte, error)` — reads through a byte-slice delimiter, including it when found; empty delimiters return an error.
- `ReadNextString(delim string) (string, error)` — `ReadNextBytes` converted to a string; empty delimiters return an error.
- `NextField(sep string) ([]byte, error)` — returns bytes before the separator and consumes it when present; empty separators return an error.
- `ReadFrom(r io.Reader) (int64, error)` — appends data from an `io.Reader` using the default chunk size.
- `ReadFromN(r io.Reader, size int) (int64, error)` — appends data using an explicit chunk size up to 16 MiB.
- `ReadFromLimit(r io.Reader, limit int64) (int64, error)` — appends at most `limit` bytes using the default chunk size; use it for untrusted or unbounded readers.

## Cursor and ranges

- `Seek(offset int64, whence int) (int64, error)` — seeks relative to `SeekStart`, `SeekCurr`, or `SeekEnd`; positions clamp to `[0, Size()]`.
- `Discard(n int) int` — advances by up to `n` bytes and returns actual movement.
- `Resume(n int) int` — moves backward by up to `n` bytes and returns actual movement.
- `Next(n int) []byte` — returns up to `n` unread bytes as a copy and advances the cursor; non-positive values return `nil`.
- `Truncate(n int)` — removes up to `n` bytes from the end, respecting UTF-8 rune boundaries.
- `Fork(offset, length int) *Buffer` — returns an independent copied buffer for a range; overlong ranges are shortened.
- `Checksum(offset, length int) uint32` — calculates the package CRC32 for a range; invalid ranges return zero.

## Seek constants

- `SeekStart` — beginning (`io.SeekStart`).
- `SeekCurr` — current cursor (`io.SeekCurrent`).
- `SeekEnd` — end (`io.SeekEnd`).
