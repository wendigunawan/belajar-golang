# Level 03 — Advanced

Context, reflection, generics, concurrency patterns, benchmarking, dan profiling.

## Modul

| Direktori | Jalankan | Konsep |
|-----------|----------|--------|
| `01-context` | `go run ./01-context/` | Timeout, cancellation, values, graceful shutdown |
| `02-reflection` | `go run ./02-reflection/` | TypeOf, ValueOf, struct tag parsing, validator |
| `03-generics` | `go run ./03-generics/` | Map/Filter/Reduce, generic Stack/Set, constraints |
| `04-concurrency-patterns` | `go run ./04-concurrency-patterns/` | Worker pool, pipeline, fan-out/fan-in |
| `05-benchmarking` | `go test -bench=. -benchmem ./05-benchmarking/` | b.N, b.ResetTimer, allocs/op |
| `06-profiling` | `go run ./06-profiling/` | CPU/heap profiling, MemStats |

## Benchmarking

```bash
# Benchmark string operations
go test -bench=. -benchmem -benchtime=3s ./05-benchmarking/

# Baca hasil:
# BenchmarkKonkatenasiPlus-8   1000   1234567 ns/op   987654 B/op   1234 allocs/op
# ^fungsi                       ^N     ^waktu           ^memori       ^alokasi
```

## Profiling

```bash
# CPU profiling via test
go test -cpuprofile=cpu.out -bench=. ./05-benchmarking/
go tool pprof cpu.out
# Dalam pprof: top10, list <funcname>, web

# UI interaktif
go tool pprof -http=:8080 cpu.out
```
