// Package main — subject under test untuk demonstrasi advanced testing
package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var ErrDivisiNol = errors.New("pembagi tidak boleh nol")

func Tambah(a, b int) int     { return a + b }
func Kurang(a, b int) int     { return a - b }
func Kali(a, b int) int       { return a * b }

func Bagi(a, b int) (int, error) {
	if b == 0 {
		return 0, ErrDivisiNol
	}
	return a / b, nil
}

// ParseEkspresi memparse "a op b" dan mengembalikan hasilnya.
// Contoh: "3 + 4" → 7
func ParseEkspresi(expr string) (int, error) {
	parts := strings.Fields(expr)
	if len(parts) != 3 {
		return 0, fmt.Errorf("format ekspresi tidak valid: %q", expr)
	}

	a, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, fmt.Errorf("operand kiri bukan angka: %q", parts[0])
	}

	b, err := strconv.Atoi(parts[2])
	if err != nil {
		return 0, fmt.Errorf("operand kanan bukan angka: %q", parts[2])
	}

	switch parts[1] {
	case "+":
		return Tambah(a, b), nil
	case "-":
		return Kurang(a, b), nil
	case "*":
		return Kali(a, b), nil
	case "/":
		return Bagi(a, b)
	default:
		return 0, fmt.Errorf("operator tidak dikenal: %q", parts[1])
	}
}

func main() {
	ekspresi := []string{"10 + 5", "20 - 8", "6 * 7", "15 / 3", "5 / 0"}
	for _, expr := range ekspresi {
		hasil, err := ParseEkspresi(expr)
		if err != nil {
			fmt.Printf("  %s = ERROR: %v\n", expr, err)
		} else {
			fmt.Printf("  %s = %d\n", expr, hasil)
		}
	}
}
