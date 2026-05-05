// Pointer di Go: referensi ke lokasi memori
package main

import "fmt"

type Orang struct {
	Nama  string
	Umur  int
}

// Pass-by-value: fungsi mendapat SALINAN — perubahan tidak mempengaruhi asli
func tambahUmurByValue(o Orang, tambah int) Orang {
	o.Umur += tambah
	return o
}

// Pass-by-pointer: fungsi mendapat REFERENSI — perubahan mempengaruhi asli
func tambahUmurByPointer(o *Orang, tambah int) {
	o.Umur += tambah // otomatis dereference
}

func increment(n *int) {
	*n++ // dereference dengan * untuk mengakses/mengubah nilai
}

func main() {
	fmt.Println("=== Dasar Pointer ===")

	x := 42
	p := &x // & = address-of: mengambil alamat memori x
	fmt.Printf("  nilai x: %d\n", x)
	fmt.Printf("  alamat x (&x): %v\n", p)
	fmt.Printf("  nilai via pointer (*p): %d\n", *p) // * = dereference

	// Mengubah nilai via pointer
	*p = 100
	fmt.Printf("  x setelah *p=100: %d\n", x)

	fmt.Println("\n=== Pointer ke Struct ===")
	alice := Orang{Nama: "Alice", Umur: 30}
	ptr := &alice

	// Go otomatis dereference struct pointer — tidak perlu (*ptr).Nama
	ptr.Nama = "Alice Smith"
	fmt.Printf("  alice setelah modifikasi via ptr: %+v\n", alice)

	fmt.Println("\n=== Pass by Value vs Pointer ===")
	bob := Orang{Nama: "Bob", Umur: 25}

	// By value: bob tidak berubah
	bobBaru := tambahUmurByValue(bob, 5)
	fmt.Printf("  bob (asli, by value): %+v\n", bob)
	fmt.Printf("  bobBaru (hasil return): %+v\n", bobBaru)

	// By pointer: bob langsung berubah
	tambahUmurByPointer(&bob, 5)
	fmt.Printf("  bob (setelah by pointer): %+v\n", bob)

	fmt.Println("\n=== new() ===")
	// new(T) mengalokasi T di heap dan mengembalikan *T
	n := new(int)
	fmt.Printf("  new(int): nilai=%d, alamat=%v\n", *n, n)
	*n = 99
	fmt.Printf("  setelah *n=99: %d\n", *n)

	fmt.Println("\n=== Pointer Nil ===")
	var nilPtr *int
	fmt.Printf("  nil pointer: %v\n", nilPtr)
	// Dereference nil pointer → PANIC! Selalu cek dulu
	if nilPtr != nil {
		fmt.Printf("  nilai: %d\n", *nilPtr)
	} else {
		fmt.Println("  pointer nil, tidak bisa dereference")
	}

	fmt.Println("\n=== Contoh Praktis ===")
	hitung := 0
	for i := 0; i < 5; i++ {
		increment(&hitung)
	}
	fmt.Printf("  hitung setelah 5x increment: %d\n", hitung)
}
