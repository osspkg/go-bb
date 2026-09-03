# bb usage examples

These examples target `go.osspkg.com/bb`.

## Build and reuse

```go
b := bb.New(64)
_, _ = b.WriteString("hello ")
_ = b.WriteByte('!')
_, _ = b.WriteRune('界')
b.Reset()
_, _ = b.WriteString("reused")
```

Use `WriteRune` for UTF-8 characters; `WriteByte` writes one raw byte.

## Read fields

```go
data := bb.FromBytes([]byte("one,two\nthree"))
data.Seek(0, bb.SeekStart)
first, _ := data.NextField(",") // "one", cursor before comma
_, _ = data.ReadByte()          // consume comma
line, _ := data.ReadString('\n') // "two\n", delimiter included
_, _ = first, line
```

Use `ReadNextBytes` or `ReadNextString` for multi-byte delimiters.

## Streaming and checksum

```go
var dst bytes.Buffer
src := strings.NewReader("streamed input")
b := bb.New(1024)
_, _ = b.ReadFromN(src, 4096)
_, _ = b.Seek(0, bb.SeekStart)
_, _ = b.WriteToN(&dst, 1024)
sum := b.Checksum(0, b.Size())
_ = sum
```

Add `bytes` and `strings` to the imports. `ReadFrom` and `WriteTo` use the default chunk size.

## Truncation and forks

```go
b := bb.FromBytes([]byte("Hello 世界"))
b.Truncate(8)          // preserves UTF-8 boundaries
part := b.Fork(0, 5)    // independent copy of "Hello"
fmt.Println(part.String())
```
