// Tipe data dasar Go: integer, float, bool, string, byte, rune
package main

import (
	"fmt"
	"unsafe"
)

func main() {
	// Integer — pilih ukuran sesuai kebutuhan
	var i8 int8 = 127           // -128 sampai 127
	var i16 int16 = 32767
	var i32 int32 = 2147483647
	var i64 int64 = 9223372036854775807
	var i int = 100             // ukuran sesuai platform (32 atau 64 bit)

	// Unsigned integer — tidak ada nilai negatif
	var u8 uint8 = 255
	var u uint = 42

	// Float
	var f32 float32 = 3.14
	var f64 float64 = 3.141592653589793

	// Boolean
	var benar bool = true
	var salah bool = false

	// String — urutan byte (bukan karakter), immutable
	var s string = "Halo, 世界"

	// byte adalah alias uint8 — merepresentasikan satu byte ASCII
	var b byte = 'A' // 65

	// rune adalah alias int32 — merepresentasikan satu karakter Unicode
	var r rune = '界' // kode Unicode

	fmt.Println("=== Integer ===")
	fmt.Printf("int8(%d), int16(%d), int32(%d), int64(%d), int(%d)\n", i8, i16, i32, i64, i)
	fmt.Printf("uint8(%d), uint(%d)\n", u8, u)

	fmt.Println("\n=== Float ===")
	fmt.Printf("float32: %.7f (ukuran: %d byte)\n", f32, unsafe.Sizeof(f32))
	fmt.Printf("float64: %.15f (ukuran: %d byte)\n", f64, unsafe.Sizeof(f64))

	fmt.Println("\n=== Bool ===")
	fmt.Printf("benar: %t, salah: %t\n", benar, salah)

	fmt.Println("\n=== String ===")
	fmt.Printf("string: %q\n", s)
	fmt.Printf("panjang byte: %d\n", len(s))

	fmt.Println("\n=== Byte & Rune ===")
	fmt.Printf("byte 'A': %d (%c)\n", b, b)
	fmt.Printf("rune '界': %d (%c)\n", r, r)

	// Konversi tipe — Go WAJIB eksplisit, tidak ada implicit conversion
	fmt.Println("\n=== Konversi Tipe ===")
	x := 42
	y := float64(x)  // int → float64
	z := uint(x)     // int → uint
	fmt.Printf("int(%d) → float64(%f) → uint(%d)\n", x, y, z)

	// Konversi int → string menghasilkan karakter Unicode, bukan angka
	// Gunakan fmt.Sprintf atau strconv.Itoa untuk konversi angka ke string
	fmt.Printf("string(rune(65)) = %q  ← karakter, bukan \"65\"\n", string(rune(65)))
}
