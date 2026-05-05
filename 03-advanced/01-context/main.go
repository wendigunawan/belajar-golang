// Context: mekanisme pembatalan, timeout, dan propagasi nilai antar goroutine
package main

import (
	"context"
	"fmt"
	"time"
)

// ---- TIMEOUT ----

func operasiLambat(ctx context.Context, nama string) error {
	select {
	case <-time.After(200 * time.Millisecond):
		fmt.Printf("  %s: selesai\n", nama)
		return nil
	case <-ctx.Done():
		return fmt.Errorf("%s dibatalkan: %w", nama, ctx.Err())
	}
}

func demoTimeout() {
	fmt.Println("=== Context Timeout ===")

	// Operasi berhasil — timeout cukup lama
	ctx1, cancel1 := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel1()
	if err := operasiLambat(ctx1, "operasi-cepat"); err != nil {
		fmt.Println("  Error:", err)
	}

	// Operasi gagal — timeout terlalu singkat
	ctx2, cancel2 := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel2()
	if err := operasiLambat(ctx2, "operasi-lambat"); err != nil {
		fmt.Println("  Error:", err)
	}
}

// ---- CANCELLATION ----

func worker(ctx context.Context, id int, hasil chan<- string) {
	select {
	case <-time.After(time.Duration(id*50) * time.Millisecond):
		hasil <- fmt.Sprintf("worker %d selesai", id)
	case <-ctx.Done():
		hasil <- fmt.Sprintf("worker %d dibatalkan: %v", id, ctx.Err())
	}
}

func demoCancellation() {
	fmt.Println("\n=== Context Cancellation ===")

	ctx, cancel := context.WithCancel(context.Background())
	hasil := make(chan string, 5)

	for i := 1; i <= 5; i++ {
		go worker(ctx, i, hasil)
	}

	// Batalkan semua goroutine setelah 120ms
	time.AfterFunc(120*time.Millisecond, func() {
		fmt.Println("  [main] Membatalkan semua worker...")
		cancel()
	})

	for i := 0; i < 5; i++ {
		fmt.Println(" ", <-hasil)
	}
}

// ---- CONTEXT VALUES ----

// Gunakan tipe khusus sebagai key — hindari collision dengan package lain
type keyRequestID struct{}
type keyUserID struct{}

func middlewareAuth(ctx context.Context, userID int) context.Context {
	return context.WithValue(ctx, keyUserID{}, userID)
}

func middlewareRequest(ctx context.Context, reqID string) context.Context {
	return context.WithValue(ctx, keyRequestID{}, reqID)
}

func handler(ctx context.Context) {
	reqID, _ := ctx.Value(keyRequestID{}).(string)
	userID, _ := ctx.Value(keyUserID{}).(int)
	fmt.Printf("  Handler: reqID=%s, userID=%d\n", reqID, userID)
}

func demoValues() {
	fmt.Println("\n=== Context Values (Middleware Pattern) ===")

	ctx := context.Background()
	ctx = middlewareRequest(ctx, "req-abc-123")
	ctx = middlewareAuth(ctx, 42)

	handler(ctx)

	// Peringatan: jangan simpan nilai besar atau mutable di context
	// Context values untuk: request ID, auth token, trace ID — bukan business data
}

// ---- GRACEFUL SHUTDOWN ----

func server(ctx context.Context) {
	fmt.Println("  Server: mulai berjalan...")
	select {
	case <-ctx.Done():
		fmt.Println("  Server: menerima sinyal shutdown, membersihkan...")
		time.Sleep(10 * time.Millisecond) // simulasi cleanup
		fmt.Println("  Server: selesai shutdown")
	}
}

func demoGracefulShutdown() {
	fmt.Println("\n=== Graceful Shutdown ===")

	ctx, cancel := context.WithCancel(context.Background())

	go server(ctx)

	time.Sleep(50 * time.Millisecond)
	fmt.Println("  [main] Mengirim sinyal shutdown...")
	cancel()
	time.Sleep(50 * time.Millisecond)
}

func main() {
	demoTimeout()
	demoCancellation()
	demoValues()
	demoGracefulShutdown()
}
