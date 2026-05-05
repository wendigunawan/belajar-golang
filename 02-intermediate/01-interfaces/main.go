// Interface di Go: kontrak perilaku yang diimplementasikan secara implisit (duck typing)
package main

import (
	"fmt"
	"math"
)

// ---- INTERFACE DASAR ----

// Interface mendefinisikan PERILAKU (method set), bukan data
type Bentuk interface {
	Luas() float64
	Keliling() float64
}

type Persegi struct{ Sisi float64 }
type Segitiga struct{ Alas, Tinggi, Sisi1, Sisi2, Sisi3 float64 }

type LingkaranIF struct{ Radius float64 }

func (p Persegi) Luas() float64    { return p.Sisi * p.Sisi }
func (p Persegi) Keliling() float64 { return 4 * p.Sisi }

func (l LingkaranIF) Luas() float64    { return math.Pi * l.Radius * l.Radius }
func (l LingkaranIF) Keliling() float64 { return 2 * math.Pi * l.Radius }

func (s Segitiga) Luas() float64    { return 0.5 * s.Alas * s.Tinggi }
func (s Segitiga) Keliling() float64 { return s.Sisi1 + s.Sisi2 + s.Sisi3 }

// Polimorfisme — fungsi menerima interface, bekerja dengan tipe apapun yang implementasinya cocok
func cetakInfo(b Bentuk) {
	fmt.Printf("  Luas: %.2f, Keliling: %.2f\n", b.Luas(), b.Keliling())
}

// ---- INTERFACE COMPOSITION ----

type Pembaca interface {
	Baca() string
}

type Penulis interface {
	Tulis(s string)
}

// Interface bisa di-compose dari interface lain
type PembacaPenulis interface {
	Pembaca
	Penulis
}

type Buffer struct{ data string }

func (b *Buffer) Baca() string   { return b.data }
func (b *Buffer) Tulis(s string) { b.data += s }

// ---- TYPE ASSERTION ----

func prosesNilai(i interface{}) {
	// Type assertion: i.(T) — ambil nilai konkret dari interface
	if s, ok := i.(string); ok {
		fmt.Printf("  string: %q (panjang=%d)\n", s, len(s))
		return
	}
	if n, ok := i.(int); ok {
		fmt.Printf("  int: %d (kuadrat=%d)\n", n, n*n)
		return
	}
	fmt.Printf("  tipe tidak dikenal: %T = %v\n", i, i)
}

// ---- EMPTY INTERFACE ----

func cetakApa(v interface{}) {
	// interface{} (atau 'any' di Go 1.18+) menerima nilai tipe apapun
	fmt.Printf("  %T: %v\n", v, v)
}

func main() {
	fmt.Println("=== Interface & Polimorfisme ===")
	bentuk := []Bentuk{
		Persegi{Sisi: 5},
		LingkaranIF{Radius: 3},
		Segitiga{Alas: 6, Tinggi: 4, Sisi1: 5, Sisi2: 5, Sisi3: 6},
	}
	for _, b := range bentuk {
		fmt.Printf("  %T:\n", b)
		cetakInfo(b)
	}

	fmt.Println("\n=== Interface Composition ===")
	buf := &Buffer{}
	buf.Tulis("Halo ")
	buf.Tulis("Dunia")
	fmt.Printf("  Buffer baca: %q\n", buf.Baca())

	fmt.Println("\n=== Type Assertion ===")
	nilai := []interface{}{"halo", 42, 3.14, true}
	for _, v := range nilai {
		prosesNilai(v)
	}

	fmt.Println("\n=== Empty Interface (any) ===")
	cetakApa(42)
	cetakApa("teks")
	cetakApa([]int{1, 2, 3})

	// Interface nil vs interface yang menyimpan pointer nil — jebakan umum!
	fmt.Println("\n=== Interface Nil ===")
	var b Bentuk // nil interface
	fmt.Printf("  interface nil: %v, nil=%t\n", b, b == nil)

	var p *Persegi = nil
	b = p // interface tidak nil meski pointer yang disimpan nil!
	fmt.Printf("  interface berisi nil pointer: nil=%t\n", b == nil)
}
