// Memory optimization: sync.Pool, escape analysis, zero-allocation patterns
package main

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"sync"
)

// ---- SYNC.POOL ----

var bufPool = sync.Pool{
	New: func() interface{} {
		// Hanya dipanggil saat pool kosong
		b := make([]byte, 0, 4096)
		return &b
	},
}

func prosesDataDenganPool(data string) string {
	// Ambil buffer dari pool — tidak alokasi jika pool punya buffer tersedia
	bufPtr := bufPool.Get().(*[]byte)
	buf := (*bufPtr)[:0] // reset panjang, pertahankan kapasitas

	defer func() {
		*bufPtr = buf
		bufPool.Put(bufPtr) // kembalikan ke pool setelah selesai
	}()

	buf = append(buf, "processed:"...)
	buf = append(buf, data...)
	return string(buf)
}

func prosesDataTanpaPool(data string) string {
	// Alokasi baru setiap panggilan — tekanan GC lebih tinggi
	buf := make([]byte, 0, 4096)
	buf = append(buf, "processed:"...)
	buf = append(buf, data...)
	return string(buf)
}

func demoSyncPool() {
	fmt.Println("=== sync.Pool ===")
	fmt.Println("  Pool mengRecycle objek besar untuk mengurangi GC pressure")

	hasil := prosesDataDenganPool("hello world")
	fmt.Printf("  Hasil: %s\n", hasil)

	var ms runtime.MemStats

	runtime.GC()
	runtime.ReadMemStats(&ms)
	allocSebelum := ms.TotalAlloc

	for i := 0; i < 10000; i++ {
		_ = prosesDataDenganPool("test data yang cukup panjang untuk menunjukkan efek pool")
	}
	runtime.ReadMemStats(&ms)
	allocDenganPool := ms.TotalAlloc - allocSebelum

	runtime.GC()
	runtime.ReadMemStats(&ms)
	allocSebelum = ms.TotalAlloc

	for i := 0; i < 10000; i++ {
		_ = prosesDataTanpaPool("test data yang cukup panjang untuk menunjukkan efek pool")
	}
	runtime.ReadMemStats(&ms)
	allocTanpaPool := ms.TotalAlloc - allocSebelum

	fmt.Printf("  10.000 iterasi:\n")
	fmt.Printf("    Dengan pool:   %7d KB dialokasi\n", allocDenganPool/1024)
	fmt.Printf("    Tanpa pool:    %7d KB dialokasi\n", allocTanpaPool/1024)
}

// ---- ESCAPE ANALYSIS ----
//
// Cara baca output: go build -gcflags="-m" ./04-expert/04-memory-optimization/
//
// Variabel "escape to heap" artinya Go memilih heap daripada stack.
// Stack allocation jauh lebih cepat (tidak perlu GC).

// stackAlloc — nilai dikembalikan by value, tidak escape ke heap
func stackAlloc() int {
	x := 42
	return x // x di-copy, tidak escape
}

// heapAlloc — pointer dikembalikan, Go wajib alokasi di heap
func heapAlloc() *int {
	x := 42
	return &x // x escape ke heap karena alamatnya dikembalikan
}

// tips: gunakan value semantics untuk tipe kecil — hindari pointer yang tidak perlu
type PointKecil struct{ X, Y float32 } // 8 byte — bagus sebagai value

func demoEscapeAnalysis() {
	fmt.Println("\n=== Escape Analysis ===")
	fmt.Println("  Jalankan: go build -gcflags=\"-m\" ./04-expert/04-memory-optimization/")
	fmt.Println("  untuk melihat variabel mana yang escape ke heap")
	fmt.Println()

	a := stackAlloc()
	b := heapAlloc()
	fmt.Printf("  stackAlloc → %d (stack)\n", a)
	fmt.Printf("  heapAlloc  → %d (heap, via pointer)\n", *b)

	// Interface boxing selalu escape ke heap
	var iface interface{} = PointKecil{1, 2}
	fmt.Printf("  interface boxing: %v (escape ke heap)\n", iface)
}

// ---- ZERO ALLOCATION PATTERNS ----

func intToStringFmt(n int) string {
	return fmt.Sprintf("%d", n) // alokasi: format string + output string
}

func intToStringStrconv(n int) string {
	return strconv.Itoa(n) // lebih sedikit alokasi, lebih cepat
}

func gabungStringPlus(parts []string) string {
	s := ""
	for _, p := range parts {
		s += p // setiap + alokasi string baru
	}
	return s
}

func gabungStringBuilder(parts []string) string {
	var sb strings.Builder
	sb.Grow(len(parts) * 10) // pre-alloc perkiraan ukuran
	for _, p := range parts {
		sb.WriteString(p)
	}
	return sb.String()
}

func gabungStringJoin(parts []string) string {
	return strings.Join(parts, "") // paling efisien untuk slice
}

func demoZeroAlloc() {
	fmt.Println("\n=== Zero/Low Allocation Patterns ===")

	// int → string
	fmt.Println("  int ke string:")
	fmt.Printf("    fmt.Sprintf:  %q\n", intToStringFmt(42))
	fmt.Printf("    strconv.Itoa: %q\n", intToStringStrconv(42))

	// Gabung string
	parts := []string{"satu", "-", "dua", "-", "tiga"}
	fmt.Println("\n  Gabung string:")
	fmt.Printf("    Plus:    %s\n", gabungStringPlus(parts))
	fmt.Printf("    Builder: %s\n", gabungStringBuilder(parts))
	fmt.Printf("    Join:    %s\n", gabungStringJoin(parts))

	// Pre-allocate slice
	fmt.Println("\n  Pre-allocate vs append tanpa cap:")

	var ms runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&ms)
	sebelum := ms.TotalAlloc

	for i := 0; i < 1000; i++ {
		s := make([]int, 0, 100) // pre-alloc — hanya 1 alokasi
		for j := 0; j < 100; j++ {
			s = append(s, j)
		}
		_ = s
	}
	runtime.ReadMemStats(&ms)
	fmt.Printf("    Pre-alloc (make cap=100): %d KB\n", (ms.TotalAlloc-sebelum)/1024)

	runtime.GC()
	runtime.ReadMemStats(&ms)
	sebelum = ms.TotalAlloc

	for i := 0; i < 1000; i++ {
		var s []int // tanpa cap — banyak re-alokasi saat grow
		for j := 0; j < 100; j++ {
			s = append(s, j)
		}
		_ = s
	}
	runtime.ReadMemStats(&ms)
	fmt.Printf("    Tanpa pre-alloc:          %d KB\n", (ms.TotalAlloc-sebelum)/1024)
}

func main() {
	demoSyncPool()
	demoEscapeAnalysis()
	demoZeroAlloc()

	fmt.Println("\n=== Ringkasan Tips Optimasi Memori ===")
	tips := []string{
		"1. Gunakan sync.Pool untuk objek besar yang sering dibuat/dibuang",
		"2. Pre-allocate slice dengan make([]T, 0, cap) jika ukuran perkiraan diketahui",
		"3. Gunakan strings.Builder atau strings.Join, bukan + untuk banyak string",
		"4. Gunakan strconv bukan fmt.Sprintf untuk konversi angka",
		"5. Hindari boxing interface untuk tipe kecil di hot path",
		"6. Profil dulu dengan pprof, baru optimasi — jangan premature optimization",
	}
	for _, t := range tips {
		fmt.Println(" ", t)
	}
}
