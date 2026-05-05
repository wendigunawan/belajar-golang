// Profiling: identifikasi bottleneck CPU dan memori dengan pprof
// Jalankan: go run ./03-advanced/06-profiling/
// Lalu: go tool pprof cpu.out
package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"strings"
	"time"
)

// ---- CPU PROFILING ----

// Fungsi yang CPU-intensive — target profiling
func hitungFibonacci(n int) int {
	if n <= 1 {
		return n
	}
	return hitungFibonacci(n-1) + hitungFibonacci(n-2)
}

func kerjaIntensif() {
	// Operasi string yang banyak alokasi
	for i := 0; i < 1000; i++ {
		var sb strings.Builder
		for j := 0; j < 100; j++ {
			sb.WriteString("data")
		}
		_ = sb.String()
	}
	// Rekursi fibonacci
	_ = hitungFibonacci(30)
}

func demoCPUProfile() {
	fmt.Println("=== CPU Profiling ===")

	f, err := os.Create("cpu.out")
	if err != nil {
		fmt.Println("  Gagal buat file:", err)
		return
	}
	defer f.Close()

	// Mulai rekam profil CPU
	if err := pprof.StartCPUProfile(f); err != nil {
		fmt.Println("  Gagal mulai profiling:", err)
		return
	}
	defer pprof.StopCPUProfile()

	start := time.Now()
	kerjaIntensif()
	fmt.Printf("  Selesai dalam %v\n", time.Since(start))
	fmt.Println("  Profil CPU disimpan ke: cpu.out")
	fmt.Println("  Analisis dengan: go tool pprof cpu.out")
}

// ---- MEMORY PROFILING ----

func alokasiBanyak() {
	// Sengaja buat banyak alokasi untuk demonstrasi
	slice := make([][]byte, 0, 1000)
	for i := 0; i < 1000; i++ {
		b := make([]byte, 1024) // 1KB per alokasi
		slice = append(slice, b)
	}
	_ = slice
}

func demoMemProfile() {
	fmt.Println("\n=== Memory Profiling ===")

	alokasiBanyak()

	// Paksa GC sebelum profiling untuk hasil yang akurat
	runtime.GC()

	f, err := os.Create("mem.out")
	if err != nil {
		fmt.Println("  Gagal buat file:", err)
		return
	}
	defer f.Close()

	// Tulis heap profile
	if err := pprof.WriteHeapProfile(f); err != nil {
		fmt.Println("  Gagal tulis heap profile:", err)
		return
	}

	fmt.Println("  Heap profile disimpan ke: mem.out")
	fmt.Println("  Analisis dengan: go tool pprof mem.out")
}

// ---- MEMSTATS ----

func demoMemStats() {
	fmt.Println("\n=== Runtime MemStats ===")

	var ms runtime.MemStats

	runtime.ReadMemStats(&ms)
	fmt.Printf("  Alloc:      %7d KB (heap yang dipakai sekarang)\n", ms.Alloc/1024)
	fmt.Printf("  TotalAlloc: %7d KB (total kumulatif sejak start)\n", ms.TotalAlloc/1024)
	fmt.Printf("  Sys:        %7d KB (total memori dari OS)\n", ms.Sys/1024)
	fmt.Printf("  NumGC:      %7d (jumlah GC cycle)\n", ms.NumGC)
	fmt.Printf("  Goroutines: %7d\n", runtime.NumGoroutine())

	// Alokasi banyak lalu baca lagi
	alokasiBanyak()
	runtime.ReadMemStats(&ms)
	fmt.Printf("\n  Setelah alokasi 1000 x 1KB:\n")
	fmt.Printf("  Alloc:      %7d KB\n", ms.Alloc/1024)
	fmt.Printf("  Mallocs:    %7d (total objek dialokasikan)\n", ms.Mallocs)
	fmt.Printf("  Frees:      %7d (total objek dibebaskan)\n", ms.Frees)
}

func main() {
	demoCPUProfile()
	demoMemProfile()
	demoMemStats()

	fmt.Println("\n=== Tips Profiling ===")
	fmt.Println("  1. go test -cpuprofile=cpu.out -memprofile=mem.out -bench=.")
	fmt.Println("  2. go tool pprof cpu.out")
	fmt.Println("  3. Dalam pprof: top10, list <funcname>, web (buka browser)")
	fmt.Println("  4. go tool pprof -http=:8080 cpu.out  (UI interaktif)")
}
