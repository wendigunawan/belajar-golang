# Level 04 — Expert

Design patterns, microservices patterns, gRPC, memory optimization, dan advanced testing.

## Modul

| Direktori | Jalankan | Konsep |
|-----------|----------|--------|
| `01-design-patterns/creational` | `go run ./01-design-patterns/creational/` | Singleton, functional options, builder |
| `01-design-patterns/structural` | `go run ./01-design-patterns/structural/` | Adapter, middleware decorator, caching proxy |
| `01-design-patterns/behavioral` | `go run ./01-design-patterns/behavioral/` | Observer event bus, strategy, pipeline chain |
| `02-microservices-patterns` | `go run ./02-microservices-patterns/` | Circuit breaker, retry+backoff, rate limiter, saga |
| `03-grpc/server` | `go run ./03-grpc/server/` | gRPC server + interceptor + graceful shutdown |
| `03-grpc/client` | `go run ./03-grpc/client/` | gRPC client + deadline + status codes |
| `04-memory-optimization` | `go run ./04-memory-optimization/` | sync.Pool, escape analysis, zero-alloc |
| `05-advanced-testing` | `go test -v ./05-advanced-testing/` | Table-driven, fuzz, mock/spy |

## gRPC Setup

```bash
# Install tools
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Generate kode dari .proto
cd 04-expert
protoc --go_out=. --go-grpc_out=. 03-grpc/proto/greeter.proto

# Jalankan server (terminal 1)
go run ./03-grpc/server/

# Jalankan client (terminal 2)
go run ./03-grpc/client/
```

## Escape Analysis

```bash
# Lihat variabel mana yang escape ke heap
go build -gcflags="-m" ./04-memory-optimization/

# Detail lebih lanjut
go build -gcflags="-m -m" ./04-memory-optimization/
```

## Fuzz Testing

```bash
# Jalankan fuzzer selama 30 detik
go test -fuzz=FuzzParseEkspresi -fuzztime=30s ./05-advanced-testing/

# Jika fuzzer menemukan bug, corpus disimpan di:
# testdata/fuzz/FuzzParseEkspresi/
```
