// Channel: saluran komunikasi antar goroutine yang type-safe
package main

import (
	"fmt"
	"time"
)

// ---- CHANNEL DASAR ----

func generator(nums ...int) <-chan int {
	// <-chan int = send-only direction dari sudut pandang caller (receive-only)
	out := make(chan int)
	go func() {
		defer close(out) // selalu close channel setelah selesai mengirim
		for _, n := range nums {
			out <- n
		}
	}()
	return out
}

func demoChannelDasar() {
	fmt.Println("=== Channel Dasar ===")

	ch := generator(1, 2, 3, 4, 5)
	// range atas channel — berhenti saat channel di-close
	for v := range ch {
		fmt.Printf("  Terima: %d\n", v)
	}
}

// ---- BUFFERED CHANNEL ----

func demoBuffered() {
	fmt.Println("\n=== Buffered Channel ===")

	// Buffered channel — pengirim tidak diblokir sampai buffer penuh
	ch := make(chan string, 3)
	ch <- "satu"
	ch <- "dua"
	ch <- "tiga"
	// ch <- "empat" // akan BLOKIR karena buffer penuh

	fmt.Printf("  len=%d, cap=%d\n", len(ch), cap(ch))
	fmt.Println("  Isi:", <-ch, <-ch, <-ch)

	// Pola semaphore: batasi concurrent goroutine
	fmt.Println("\n--- Semaphore Pattern ---")
	sem := make(chan struct{}, 2) // maks 2 goroutine bersamaan
	done := make(chan struct{}, 5)

	for i := 1; i <= 5; i++ {
		go func(id int) {
			sem <- struct{}{}        // acquire
			defer func() { <-sem }() // release
			fmt.Printf("  goroutine %d berjalan\n", id)
			time.Sleep(5 * time.Millisecond)
			done <- struct{}{}
		}(i)
	}

	for i := 0; i < 5; i++ {
		<-done
	}
}

// ---- SELECT ----

func demoSelect() {
	fmt.Println("\n=== Select ===")

	ch1 := make(chan string, 1)
	ch2 := make(chan string, 1)

	go func() { ch1 <- "dari ch1" }()
	go func() { ch2 <- "dari ch2" }()

	time.Sleep(1 * time.Millisecond)

	// select memilih case yang siap — non-deterministik jika banyak yang siap
	for i := 0; i < 2; i++ {
		select {
		case msg := <-ch1:
			fmt.Println(" ", msg)
		case msg := <-ch2:
			fmt.Println(" ", msg)
		}
	}

	// Timeout dengan time.After
	fmt.Println("\n--- Select dengan Timeout ---")
	ch := make(chan int)
	select {
	case v := <-ch:
		fmt.Println("  Terima:", v)
	case <-time.After(10 * time.Millisecond):
		fmt.Println("  Timeout! Tidak ada data.")
	}

	// Non-blocking dengan default
	fmt.Println("\n--- Non-blocking dengan Default ---")
	chNB := make(chan int, 1)
	select {
	case v := <-chNB:
		fmt.Println("  Terima:", v)
	default:
		fmt.Println("  Channel kosong, lanjut tanpa blokir.")
	}
}

// ---- DONE CHANNEL PATTERN ----

func worker(id int, done <-chan struct{}) {
	for {
		select {
		case <-done:
			fmt.Printf("  worker %d: berhenti\n", id)
			return
		default:
			// Simulasi kerja
			time.Sleep(2 * time.Millisecond)
		}
	}
}

func demoDonePattern() {
	fmt.Println("\n=== Done Channel (Graceful Shutdown) ===")

	done := make(chan struct{})

	for i := 1; i <= 3; i++ {
		go worker(i, done)
	}

	time.Sleep(10 * time.Millisecond)
	close(done) // broadcast ke semua goroutine sekaligus
	time.Sleep(5 * time.Millisecond)
	fmt.Println("  Semua worker berhenti.")
}

func main() {
	demoChannelDasar()
	demoBuffered()
	demoSelect()
	demoDonePattern()
}
