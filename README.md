# Belajar Golang: Pemula sampai Expert

Kurikulum belajar Go yang terstruktur dengan contoh kode yang bisa langsung dijalankan.

## Prasyarat

- Go 1.22+ terinstal ([golang.org/dl](https://golang.org/dl))
- Pemahaman dasar pemrograman (variabel, loop, fungsi)

## Struktur Kurikulum

```
Learning Path:

01-beginner     → Sintaks dasar, tipe data, kontrol alur, struct
      ↓
02-intermediate → Interface, error, goroutine, channel, testing
      ↓
03-advanced     → Context, reflection, generics, concurrency patterns, profiling
      ↓
04-expert       → Design patterns, microservices, gRPC, memory optimization
```

## Level & Modul

### 01 - Beginner
| # | Modul | Konsep |
|---|-------|--------|
| 01 | hello-world | Program pertama Go |
| 02 | variables | Deklarasi, zero values, blank identifier |
| 03 | types | int, float, bool, string, byte, rune |
| 04 | constants | const, iota, typed/untyped |
| 05 | control-flow | if, for, switch |
| 06 | functions | Return majemuk, variadic, closure |
| 07 | arrays-slices | Array vs slice, make, append |
| 08 | maps | CRUD, comma-ok idiom |
| 09 | pointers | Address-of, dereference |
| 10 | structs | Embedding, value vs pointer receiver |

### 02 - Intermediate
| # | Modul | Konsep |
|---|-------|--------|
| 01 | interfaces | Duck typing, type assertion |
| 02 | error-handling | Custom error, wrapping, Is/As |
| 03 | goroutines | WaitGroup, Mutex, RWMutex |
| 04 | channels | Buffered, select, done pattern |
| 05 | packages | Exported/unexported, package doc |
| 06 | file-io | os, bufio |
| 07 | json | Marshal, Unmarshal, struct tags |
| 08 | testing | Table-driven, subtests, coverage |

### 03 - Advanced
| # | Modul | Konsep |
|---|-------|--------|
| 01 | context | Timeout, cancellation, values |
| 02 | reflection | TypeOf, ValueOf, struct tags |
| 03 | generics | Type parameters, constraints |
| 04 | concurrency-patterns | Worker pool, pipeline, fan-out/fan-in |
| 05 | benchmarking | go test -bench, b.N, allocs |
| 06 | profiling | CPU/memory profiling, pprof |

### 04 - Expert
| # | Modul | Konsep |
|---|-------|--------|
| 01 | design-patterns | Singleton, factory, adapter, observer |
| 02 | microservices-patterns | Circuit breaker, retry, rate limiter, saga |
| 03 | grpc | Proto, server/client, streaming |
| 04 | memory-optimization | sync.Pool, escape analysis, zero alloc |
| 05 | advanced-testing | Fuzz, table-driven, mock |

## Cara Menjalankan

```bash
# Jalankan satu program
go run ./01-beginner/01-hello-world/

# Jalankan semua test satu level
go test ./02-intermediate/...

# Benchmark
go test -bench=. -benchmem ./03-advanced/05-benchmarking/

# Fuzz test (30 detik)
go test -fuzz=FuzzParseInput -fuzztime=30s ./04-expert/05-advanced-testing/

# Cek semua kode
go vet ./...
```

## Referensi

- [Tour of Go](https://go.dev/tour/)
- [Go by Example](https://gobyexample.com/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Spec](https://go.dev/ref/spec)
