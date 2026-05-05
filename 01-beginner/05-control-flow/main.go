// Kontrol alur di Go: if-else, for, switch
package main

import "fmt"

// ---- IF-ELSE ----

func cekSuhu(suhu int) {
	// if biasa
	if suhu > 35 {
		fmt.Println("  Sangat panas!")
	} else if suhu > 25 {
		fmt.Println("  Panas")
	} else {
		fmt.Println("  Sejuk")
	}
}

func bagi(a, b float64) (float64, error) {
	// Idiom Go: early return — hindari nested if
	if b == 0 {
		return 0, fmt.Errorf("tidak bisa membagi dengan nol")
	}
	return a / b, nil
}

func demoIf() {
	fmt.Println("=== If-Else ===")
	cekSuhu(38)
	cekSuhu(28)
	cekSuhu(15)

	// if dengan init statement — variabel hanya hidup dalam scope if
	fmt.Println("\n--- If dengan Init Statement ---")
	if hasil, err := bagi(10, 3); err != nil {
		fmt.Println("  Error:", err)
	} else {
		fmt.Printf("  10 / 3 = %.4f\n", hasil)
	}

	if _, err := bagi(5, 0); err != nil {
		fmt.Println("  Error:", err)
	}
}

// ---- FOR ----

func demoFor() {
	fmt.Println("\n=== For Loops ===")

	// For klasik
	fmt.Print("  Klasik: ")
	for i := 0; i < 5; i++ {
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	// While-style — Go tidak punya keyword while
	fmt.Print("  While-style (pangkat 2): ")
	n := 1
	for n <= 16 {
		fmt.Printf("%d ", n)
		n *= 2
	}
	fmt.Println()

	// Range atas slice
	fmt.Println("  Range slice:")
	buah := []string{"apel", "jeruk", "mangga"}
	for i, v := range buah {
		fmt.Printf("    [%d] %s\n", i, v)
	}

	// Range atas string — per rune (karakter Unicode)
	fmt.Println("  Range string 'Go 世界':")
	for i, r := range "Go 世界" {
		fmt.Printf("    index %d: %c\n", i, r)
	}

	// Continue
	fmt.Print("  Bilangan genap: ")
	for i := 0; i < 10; i++ {
		if i%2 != 0 {
			continue
		}
		fmt.Printf("%d ", i)
	}
	fmt.Println()
}

// ---- SWITCH ----

func klasifikasiUmur(umur int) string {
	// Switch tanpa expression — pengganti if-else chain
	switch {
	case umur < 13:
		return "anak-anak"
	case umur < 18:
		return "remaja"
	case umur < 60:
		return "dewasa"
	default:
		return "lansia"
	}
}

func cekTipe(i interface{}) string {
	// Type switch — memeriksa tipe runtime dari interface
	switch v := i.(type) {
	case int:
		return fmt.Sprintf("int(%d)", v)
	case string:
		return fmt.Sprintf("string(%q)", v)
	case bool:
		return fmt.Sprintf("bool(%t)", v)
	default:
		return fmt.Sprintf("tipe lain: %T", v)
	}
}

func demoSwitch() {
	fmt.Println("\n=== Switch ===")

	// Switch dengan multiple case
	fmt.Println("  Hari libur:")
	for _, hari := range []string{"Senin", "Sabtu", "Rabu", "Minggu"} {
		switch hari {
		case "Sabtu", "Minggu":
			fmt.Printf("    %s: libur\n", hari)
		default:
			fmt.Printf("    %s: kerja\n", hari)
		}
	}

	// Switch tanpa expression
	fmt.Println("  Klasifikasi umur:")
	for _, u := range []int{5, 15, 35, 70} {
		fmt.Printf("    umur %d → %s\n", u, klasifikasiUmur(u))
	}

	// Type switch
	fmt.Println("  Type switch:")
	for _, v := range []interface{}{42, "halo", true, 3.14} {
		fmt.Printf("    %s\n", cekTipe(v))
	}
}

func main() {
	demoIf()
	demoFor()
	demoSwitch()
}
