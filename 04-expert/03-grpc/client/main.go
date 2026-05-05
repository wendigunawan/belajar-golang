// gRPC Client: koneksi, unary call, deadline propagation, dan error handling
//
// Jalankan setelah server: go run ./04-expert/03-grpc/client/
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func main() {
	// Buat koneksi ke server
	conn, err := grpc.NewClient("localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("Gagal koneksi: %v", err)
	}
	defer conn.Close()

	log.Println("Terhubung ke gRPC server localhost:50051")

	// ---- UNARY CALL ----
	fmt.Println("\n=== Unary RPC Call ===")

	// Tambah metadata (auth token)
	md := metadata.Pairs("authorization", "Bearer rahasia")
	ctx := metadata.NewOutgoingContext(context.Background(), md)

	// Deadline propagation — context timeout diteruskan ke server
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// Di project nyata: client := pb.NewGreeterClient(conn)
	// resp, err := client.SayHello(ctx, &pb.HelloRequest{Name: "Gopher"})
	fmt.Println("  [Demo] Contoh cara panggil unary RPC:")
	fmt.Println("    ctx, cancel := context.WithTimeout(ctx, 5*time.Second)")
	fmt.Println("    resp, err := client.SayHello(ctx, &pb.HelloRequest{Name: \"Gopher\"})")

	// ---- ERROR HANDLING dengan gRPC Status ----
	fmt.Println("\n=== gRPC Error Handling ===")
	fmt.Println("  gRPC menggunakan status codes, bukan error biasa:")

	contohError := status.Errorf(codes.NotFound, "user dengan id %d tidak ditemukan", 42)
	s, _ := status.FromError(contohError)
	fmt.Printf("  Code: %v\n", s.Code())
	fmt.Printf("  Message: %s\n", s.Message())
	fmt.Printf("  Is NotFound: %t\n", s.Code() == codes.NotFound)

	// Cek tipe error
	switch s.Code() {
	case codes.NotFound:
		fmt.Println("  → Resource tidak ditemukan, mungkin perlu dibuat dulu")
	case codes.Unauthenticated:
		fmt.Println("  → Token tidak valid, refresh token")
	case codes.DeadlineExceeded:
		fmt.Println("  → Request timeout, coba lagi")
	case codes.Unavailable:
		fmt.Println("  → Server tidak tersedia, circuit breaker")
	}

	// ---- METADATA ----
	fmt.Println("\n=== Metadata ===")
	fmt.Println("  Metadata dikirim sebagai HTTP/2 headers")
	fmt.Printf("  Metadata yang dikirim: %v\n", md)

	_ = ctx // suppress unused warning
}
