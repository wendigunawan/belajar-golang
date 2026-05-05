# Level 02 — Intermediate

Interface, error handling, concurrency, package, dan testing.

## Modul

| Direktori | Jalankan | Konsep |
|-----------|----------|--------|
| `01-interfaces` | `go run ./01-interfaces/` | Duck typing, type assertion, komposisi |
| `02-error-handling` | `go run ./02-error-handling/` | errors.Is/As, wrapping, custom error |
| `03-goroutines` | `go run ./03-goroutines/` | WaitGroup, Mutex, RWMutex, Once |
| `04-channels` | `go run ./04-channels/` | Buffered, select, semaphore, done pattern |
| `05-packages` | `go run ./05-packages/` | Exported/unexported, package doc |
| `06-file-io` | `go run ./06-file-io/` | os, bufio.Scanner, bufio.Writer |
| `07-json` | `go run ./07-json/` | Marshal/Unmarshal, struct tags, streaming |
| `08-testing` | `go test -v ./08-testing/` | Subtests, t.Parallel, benchmark |

## Testing

```bash
# Jalankan semua test
go test ./...

# Dengan coverage
go test -cover ./...

# Benchmark
go test -bench=. -benchmem ./08-testing/
```
