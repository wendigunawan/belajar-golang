// Map: struktur data key-value yang built-in di Go
package main

import (
	"fmt"
	"sort"
)

func main() {
	fmt.Println("=== Map Dasar ===")

	// Deklarasi dengan make
	skor := make(map[string]int)
	skor["Alice"] = 90
	skor["Bob"] = 85
	skor["Charlie"] = 92
	fmt.Printf("  skor: %v\n", skor)

	// Map literal
	ibu_kota := map[string]string{
		"Indonesia": "Jakarta",
		"Jepang":    "Tokyo",
		"Prancis":   "Paris",
	}
	fmt.Printf("  ibu_kota: %v\n", ibu_kota)

	// Baca nilai
	fmt.Println("\n=== Baca & Comma-ok Idiom ===")
	fmt.Printf("  Ibu kota Indonesia: %s\n", ibu_kota["Indonesia"])

	// Comma-ok idiom — cek apakah key ada
	if kota, ada := ibu_kota["Jerman"]; ada {
		fmt.Printf("  Ibu kota Jerman: %s\n", kota)
	} else {
		fmt.Println("  Jerman tidak ada di map")
	}

	// Membaca key yang tidak ada → zero value, BUKAN error/panic
	nilai := skor["David"] // 0
	fmt.Printf("  skor David (tidak ada): %d\n", nilai)

	// Update dan delete
	fmt.Println("\n=== Update & Delete ===")
	skor["Alice"] = 95
	delete(skor, "Bob")
	fmt.Printf("  Setelah update Alice dan delete Bob: %v\n", skor)

	// Iterasi map — urutan TIDAK DIJAMIN
	fmt.Println("\n=== Iterasi Map (diurutkan) ===")
	kunci := make([]string, 0, len(skor))
	for k := range skor {
		kunci = append(kunci, k)
	}
	sort.Strings(kunci) // urutkan dulu untuk output yang konsisten
	for _, k := range kunci {
		fmt.Printf("  %s: %d\n", k, skor[k])
	}

	// Map of slices — pola umum untuk grouping
	fmt.Println("\n=== Map of Slices (Grouping) ===")
	departemen := map[string][]string{
		"Engineering": {"Alice", "Bob"},
		"Marketing":   {"Charlie"},
	}
	departemen["Engineering"] = append(departemen["Engineering"], "David")
	for dept, anggota := range departemen {
		fmt.Printf("  %s: %v\n", dept, anggota)
	}

	// Map tidak bisa dibandingkan dengan == kecuali dengan nil
	var m map[string]int
	fmt.Printf("\n=== Nil Map ===\n  nil map: %v, nil=%t\n", m, m == nil)
	// Membaca dari nil map aman (return zero value)
	fmt.Printf("  baca nil map[\"x\"]: %d\n", m["x"])
	// JANGAN tulis ke nil map — akan panic!
}
