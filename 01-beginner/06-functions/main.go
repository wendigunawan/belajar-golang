// Fungsi di Go: multiple return, variadic, closure, first-class function
package main

import "fmt"

// ---- FUNGSI DASAR ----

// Fungsi dengan multiple return values — sangat umum di Go untuk mengembalikan (nilai, error)
func minMax(arr []int) (min, max int) {
	// Named return values — lebih deskriptif, bisa pakai bare return
	min, max = arr[0], arr[0]
	for _, v := range arr[1:] {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	return // bare return — mengembalikan named values
}

// Fungsi sebagai nilai — function adalah first-class citizen di Go
func terapkan(fn func(int, int) int, a, b int) int {
	return fn(a, b)
}

func demoFungsiDasar() {
	fmt.Println("=== Fungsi Dasar ===")

	angka := []int{3, 1, 4, 1, 5, 9, 2, 6}
	min, max := minMax(angka)
	fmt.Printf("  Data: %v\n  Min: %d, Max: %d\n", angka, min, max)

	// Fungsi anonim langsung di-assign ke variabel
	tambah := func(a, b int) int { return a + b }
	kali := func(a, b int) int { return a * b }

	fmt.Println("\n--- Fungsi sebagai Nilai ---")
	fmt.Printf("  tambah(3, 4) = %d\n", terapkan(tambah, 3, 4))
	fmt.Printf("  kali(3, 4) = %d\n", terapkan(kali, 3, 4))
}

// ---- VARIADIC ----

func jumlah(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func rata(nums ...int) float64 {
	if len(nums) == 0 {
		return 0
	}
	return float64(jumlah(nums...)) / float64(len(nums))
}

func demoVariadic() {
	fmt.Println("\n=== Variadic Function ===")
	fmt.Printf("  jumlah(1,2,3) = %d\n", jumlah(1, 2, 3))
	fmt.Printf("  jumlah(1..10) = %d\n", jumlah(1, 2, 3, 4, 5, 6, 7, 8, 9, 10))

	// Spread slice dengan ... ke variadic function
	angka := []int{10, 20, 30, 40}
	fmt.Printf("  rata-rata %v = %.2f\n", angka, rata(angka...))
}

// ---- CLOSURE ----

// makeCounter mengembalikan closure yang menyimpan state internal
func makeCounter(awal int) func() int {
	count := awal
	return func() int {
		count++
		return count
	}
}

// makeAdder mengembalikan fungsi yang sudah "menangkap" nilai x
func makeAdder(x int) func(int) int {
	return func(y int) int {
		return x + y
	}
}

func demoClosure() {
	fmt.Println("\n=== Closure ===")

	// Setiap closure punya state independen
	counterA := makeCounter(0)
	counterB := makeCounter(100)

	fmt.Printf("  counterA: %d, %d, %d\n", counterA(), counterA(), counterA())
	fmt.Printf("  counterB: %d, %d, %d\n", counterB(), counterB(), counterB())

	// Closure sebagai konfigurasi fungsi
	tambah5 := makeAdder(5)
	tambah10 := makeAdder(10)
	fmt.Printf("  tambah5(3) = %d\n", tambah5(3))
	fmt.Printf("  tambah10(3) = %d\n", tambah10(3))
}

// ---- DEFER ----

func prosesFile(nama string) {
	fmt.Printf("  Membuka file: %s\n", nama)
	// defer — eksekusi ditunda sampai fungsi sekitar return
	// Berguna untuk resource cleanup (file, koneksi, mutex)
	defer fmt.Printf("  Menutup file: %s\n", nama)

	fmt.Printf("  Memproses file: %s\n", nama)
	// File akan "ditutup" setelah fungsi ini selesai
}

func demoDefer() {
	fmt.Println("\n=== Defer ===")
	// Multiple defer dieksekusi LIFO (Last In, First Out)
	defer fmt.Println("  defer 1 — dieksekusi terakhir")
	defer fmt.Println("  defer 2 — dieksekusi kedua")
	defer fmt.Println("  defer 3 — dieksekusi pertama")

	prosesFile("data.txt")
	fmt.Println("  Selesai memproses")
}

func main() {
	demoFungsiDasar()
	demoVariadic()
	demoClosure()
	demoDefer()
}
