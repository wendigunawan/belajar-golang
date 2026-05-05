// Variabel di Go: deklarasi eksplisit dengan tipe atau inferensi tipe dengan :=
package main

import "fmt"

func main() {
	// Deklarasi eksplisit dengan tipe
	var nama string = "Gopher"
	var umur int = 10

	// Inferensi tipe — compiler menentukan tipe dari nilai
	bahasa := "Go"
	versi := 1.22

	// Deklarasi multiple dalam satu var block
	var (
		kota    string = "Jakarta"
		negara         = "Indonesia" // inferensi: string
		populasi int
		// populasi tidak diberi nilai → zero value = 0
	)

	// Zero value: nilai default saat variabel tidak diinisialisasi
	var kosongInt int     // 0
	var kosongBool bool   // false
	var kosongStr string  // ""

	// Blank identifier _ — untuk membuang nilai yang tidak dipakai
	nilai1, _ := hitungDua()

	fmt.Println("=== Variabel Dasar ===")
	fmt.Printf("Nama: %s, Umur: %d\n", nama, umur)
	fmt.Printf("Bahasa: %s, Versi: %.2f\n", bahasa, versi)
	fmt.Printf("Kota: %s, Negara: %s\n", kota, negara)

	fmt.Println("\n=== Zero Values ===")
	fmt.Printf("int zero value: %d\n", kosongInt)
	fmt.Printf("bool zero value: %t\n", kosongBool)
	fmt.Printf("string zero value: %q\n", kosongStr)
	fmt.Printf("populasi (zero): %d\n", populasi)

	fmt.Println("\n=== Blank Identifier ===")
	fmt.Printf("Hanya nilai pertama: %d\n", nilai1)

	// %T mencetak tipe variabel — berguna untuk debugging
	fmt.Println("\n=== Tipe Variabel ===")
	fmt.Printf("tipe bahasa: %T\n", bahasa)
	fmt.Printf("tipe versi: %T\n", versi)
	fmt.Printf("tipe umur: %T\n", umur)
}

func hitungDua() (int, int) {
	return 42, 100
}
