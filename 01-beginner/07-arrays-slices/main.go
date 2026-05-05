// Array dan slice: tipe koleksi fundamental di Go
package main

import "fmt"

func demoArray() {
	fmt.Println("=== Array ===")

	// Array berukuran tetap — ukuran adalah bagian dari tipe
	var a [5]int
	fmt.Printf("  Array zero: %v\n", a)

	// Array literal
	b := [3]string{"apel", "jeruk", "mangga"}
	fmt.Printf("  Array literal: %v\n", b)

	// [...]  — compiler hitung panjangnya
	c := [...]int{1, 2, 3, 4, 5}
	fmt.Printf("  Array [...]: %v, len=%d\n", c, len(c))

	// Array adalah VALUE TYPE — assignment membuat salinan
	d := c
	d[0] = 999
	fmt.Printf("  c setelah d[0]=999: %v (tidak berubah)\n", c)
	fmt.Printf("  d: %v\n", d)

	// Array 2 dimensi
	matriks := [2][3]int{{1, 2, 3}, {4, 5, 6}}
	fmt.Println("  Matriks 2x3:")
	for _, baris := range matriks {
		fmt.Printf("    %v\n", baris)
	}
}

func demoSlice() {
	fmt.Println("\n=== Slice ===")

	// Slice adalah REFERENSI ke array — lebih fleksibel dari array
	// Slice literal
	s := []int{10, 20, 30, 40, 50}
	fmt.Printf("  Slice: %v, len=%d, cap=%d\n", s, len(s), cap(s))

	// make() — buat slice dengan len dan cap tertentu
	s2 := make([]int, 3, 6) // len=3, cap=6
	fmt.Printf("  make([]int, 3, 6): %v, len=%d, cap=%d\n", s2, len(s2), cap(s2))

	// append() — tambah elemen; jika cap penuh, Go alokasi array baru
	s3 := []int{1, 2, 3}
	s3 = append(s3, 4, 5)
	fmt.Printf("  Setelah append: %v\n", s3)

	// Slicing — s[low:high] mengambil elemen [low, high)
	fmt.Println("\n--- Slicing ---")
	data := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	fmt.Printf("  data: %v\n", data)
	fmt.Printf("  data[2:5]: %v\n", data[2:5])
	fmt.Printf("  data[:4]: %v\n", data[:4])
	fmt.Printf("  data[6:]: %v\n", data[6:])

	// Slice berbagi array dasar yang sama
	fmt.Println("\n--- Slice Berbagi Array ===")
	asli := []int{1, 2, 3, 4, 5}
	irisan := asli[1:4]
	irisan[0] = 99
	fmt.Printf("  Setelah irisan[0]=99, asli: %v\n", asli) // asli ikut berubah!

	// copy() — salin slice tanpa berbagi array
	src := []int{1, 2, 3}
	dst := make([]int, len(src))
	n := copy(dst, src)
	dst[0] = 999
	fmt.Printf("  copy: src=%v, dst=%v, n=%d\n", src, dst, n)

	// nil slice vs empty slice
	fmt.Println("\n--- Nil vs Empty Slice ---")
	var nilSlice []int
	emptySlice := []int{}
	fmt.Printf("  nil slice: %v, len=%d, nil=%t\n", nilSlice, len(nilSlice), nilSlice == nil)
	fmt.Printf("  empty slice: %v, len=%d, nil=%t\n", emptySlice, len(emptySlice), emptySlice == nil)
}

func main() {
	demoArray()
	demoSlice()
}
