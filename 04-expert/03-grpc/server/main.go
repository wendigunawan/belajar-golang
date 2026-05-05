// gRPC Server: implementasi service Greeter dengan interceptor dan graceful shutdown
//
// Prasyarat:
//   go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
//   go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
//   protoc --go_out=. --go-grpc_out=. proto/greeter.proto
//
// Jalankan server: go run ./04-expert/03-grpc/server/
package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// ---- INTERFACE MANUAL (tanpa generated code) ----
// Di project nyata, interface ini di-generate dari .proto oleh protoc

type HelloRequest struct {
	Name   string
	Repeat int32
}

type HelloReply struct {
	Message   string
	Timestamp int64
}

// ---- INTERCEPTOR ----

// loggingInterceptor mencatat semua unary RPC call
func loggingInterceptor(
	ctx context.Context,
	req interface{},
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (interface{}, error) {
	start := time.Now()
	resp, err := handler(ctx, req)
	log.Printf("[gRPC] %s | %v | err=%v", info.FullMethod, time.Since(start), err)
	return resp, err
}

// authInterceptor memverifikasi token di metadata
func authInterceptor(
	ctx context.Context,
	req interface{},
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (interface{}, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "metadata tidak ditemukan")
	}

	tokens := md.Get("authorization")
	if len(tokens) == 0 || tokens[0] != "Bearer rahasia" {
		return nil, status.Error(codes.Unauthenticated, "token tidak valid")
	}

	return handler(ctx, req)
}

// ---- SERVER IMPLEMENTATION ----

type greeterServer struct{}

func (s *greeterServer) SayHello(ctx context.Context, req *HelloRequest) (*HelloReply, error) {
	if req.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "nama tidak boleh kosong")
	}
	return &HelloReply{
		Message:   fmt.Sprintf("Halo, %s!", req.Name),
		Timestamp: time.Now().UnixMilli(),
	}, nil
}

func main() {
	port := ":50051"
	lis, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalf("Gagal listen: %v", err)
	}

	// Rantai interceptor: logging → auth → handler
	srv := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			loggingInterceptor,
			authInterceptor,
		),
	)

	// Di project nyata: pb.RegisterGreeterServer(srv, &greeterServer{})

	log.Printf("gRPC server berjalan di %s", port)

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := srv.Serve(lis); err != nil {
			log.Printf("Server error: %v", err)
		}
	}()

	<-quit
	log.Println("Menerima sinyal shutdown, menghentikan server...")
	srv.GracefulStop()
	log.Println("Server berhenti dengan bersih.")
}
