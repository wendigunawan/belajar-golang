// Konstanta: nilai yang ditetapkan saat compile time, tidak bisa diubah
package main

import "fmt"

// Konstanta tunggal
const Pi = 3.14159265358979

// Konstanta dengan tipe eksplisit
const Versi string = "1.0.0"

// Grup konstanta
const (
	StatusOK       = 200
	StatusNotFound = 404
	StatusError    = 500
)

// iota — penghitung otomatis yang reset ke 0 di setiap const block
// Sangat berguna untuk mendefinisikan enum-like values
type HariKerja int

const (
	Senin HariKerja = iota + 1 // 1
	Selasa                      // 2
	Rabu                        // 3
	Kamis                       // 4
	Jumat                       // 5
)

func (h HariKerja) String() string {
	names := []string{"Senin", "Selasa", "Rabu", "Kamis", "Jumat"}
	if h >= Senin && h <= Jumat {
		return names[h-1]
	}
	return "Unknown"
}

// iota dengan bit shift — idiom umum untuk ukuran/flag
type UkuranFile int64

const (
	_           = iota             // buang nilai 0
	KB UkuranFile = 1 << (10 * iota) // 1024
	MB                             // 1048576
	GB                             // 1073741824
	TB                             // 1099511627776
)

// Typed vs untyped constant
// Untyped constant lebih fleksibel — bisa digunakan dengan tipe apapun yang kompatibel
const (
	UntypedInt   = 42
	UntypedFloat = 3.14
	TypedInt     int = 42
)

func main() {
	fmt.Println("=== Konstanta Dasar ===")
	fmt.Printf("Pi = %f\n", Pi)
	fmt.Printf("Versi = %s\n", Versi)

	fmt.Println("\n=== Kode Status HTTP ===")
	fmt.Printf("OK: %d, Not Found: %d, Error: %d\n", StatusOK, StatusNotFound, StatusError)

	fmt.Println("\n=== Hari Kerja (iota) ===")
	for _, hari := range []HariKerja{Senin, Selasa, Rabu, Kamis, Jumat} {
		fmt.Printf("  %d = %s\n", hari, hari)
	}

	fmt.Println("\n=== Ukuran File (iota + bit shift) ===")
	fmt.Printf("  1 KB = %d bytes\n", KB)
	fmt.Printf("  1 MB = %d bytes\n", MB)
	fmt.Printf("  1 GB = %d bytes\n", GB)
	fmt.Printf("  1 TB = %d bytes\n", TB)

	// Untyped constant kompatibel dengan berbagai tipe numerik
	var x float64 = UntypedInt // OK: 42 kompatibel dengan float64
	var y int = UntypedInt     // OK
	fmt.Println("\n=== Untyped Constant ===")
	fmt.Printf("UntypedInt sebagai float64: %f\n", x)
	fmt.Printf("UntypedInt sebagai int: %d\n", y)
}
