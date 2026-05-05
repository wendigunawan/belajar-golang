// Struct: tipe data komposit untuk mengelompokkan field terkait
package main

import (
	"fmt"
	"math"
)

// ---- STRUCT DASAR ----

type Titik struct {
	X, Y float64
}

func (t Titik) Jarak(lain Titik) float64 {
	dx := t.X - lain.X
	dy := t.Y - lain.Y
	return math.Sqrt(dx*dx + dy*dy)
}

// ---- VALUE vs POINTER RECEIVER ----

type Lingkaran struct {
	Titik  // embedding — field Titik "dipromote" ke Lingkaran
	Radius float64
}

// Value receiver — digunakan untuk operasi READ-ONLY atau struct kecil
func (l Lingkaran) Luas() float64 {
	return math.Pi * l.Radius * l.Radius
}

func (l Lingkaran) Keliling() float64 {
	return 2 * math.Pi * l.Radius
}

// Pointer receiver — digunakan ketika perlu MEMODIFIKASI struct
func (l *Lingkaran) Perbesar(faktor float64) {
	l.Radius *= faktor
}

// ---- EMBEDDING (KOMPOSISI) ----

type Hewan struct {
	Nama string
}

func (h Hewan) Suara() string {
	return fmt.Sprintf("%s bersuara", h.Nama)
}

type Anjing struct {
	Hewan         // embed Hewan — Anjing "mewarisi" metode Hewan
	Ras   string
}

// Override metode dari embedded struct
func (a Anjing) Suara() string {
	return fmt.Sprintf("%s (anjing %s): Guk guk!", a.Nama, a.Ras)
}

// ---- STRUCT ANONIM ----

func main() {
	fmt.Println("=== Struct Dasar ===")

	// Struct literal — positional
	t1 := Titik{1.0, 2.0}
	// Struct literal — named fields (lebih jelas, urutan bebas)
	t2 := Titik{X: 4.0, Y: 6.0}
	fmt.Printf("  t1: %+v\n", t1)
	fmt.Printf("  t2: %+v\n", t2)
	fmt.Printf("  Jarak t1-t2: %.2f\n", t1.Jarak(t2))

	fmt.Println("\n=== Value vs Pointer Receiver ===")
	lingkaran := Lingkaran{
		Titik:  Titik{X: 0, Y: 0},
		Radius: 5,
	}
	fmt.Printf("  Lingkaran: %+v\n", lingkaran)
	fmt.Printf("  Luas: %.2f\n", lingkaran.Luas())
	fmt.Printf("  Keliling: %.2f\n", lingkaran.Keliling())

	lingkaran.Perbesar(2) // pointer receiver memodifikasi langsung
	fmt.Printf("  Setelah Perbesar(2), radius: %.0f\n", lingkaran.Radius)

	fmt.Println("\n=== Embedding (Komposisi) ===")
	anjing := Anjing{
		Hewan: Hewan{Nama: "Rex"},
		Ras:   "German Shepherd",
	}
	// Akses field dari embedded struct langsung (promoted fields)
	fmt.Printf("  Nama: %s\n", anjing.Nama) // sama dengan anjing.Hewan.Nama
	fmt.Printf("  Suara anjing: %s\n", anjing.Suara())
	fmt.Printf("  Suara hewan (embedded): %s\n", anjing.Hewan.Suara())

	fmt.Println("\n=== Struct Anonim ===")
	// Struct anonim berguna untuk data sementara atau JSON one-off
	config := struct {
		Host string
		Port int
		TLS  bool
	}{
		Host: "localhost",
		Port: 8080,
		TLS:  false,
	}
	fmt.Printf("  config: %+v\n", config)

	fmt.Println("\n=== Perbandingan Struct ===")
	// Struct bisa dibandingkan jika semua fieldnya comparable
	p1 := Titik{1, 2}
	p2 := Titik{1, 2}
	p3 := Titik{3, 4}
	fmt.Printf("  p1 == p2: %t\n", p1 == p2)
	fmt.Printf("  p1 == p3: %t\n", p1 == p3)
}
