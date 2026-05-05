// Package main menyediakan Kalkulator sederhana untuk demonstrasi testing.
package main

import (
	"errors"
	"fmt"
)

var ErrDivisiNol = errors.New("pembagi tidak boleh nol")

type Kalkulator struct {
	riwayat []string
}

func (k *Kalkulator) Tambah(a, b float64) float64 {
	hasil := a + b
	k.riwayat = append(k.riwayat, fmt.Sprintf("%.2f + %.2f = %.2f", a, b, hasil))
	return hasil
}

func (k *Kalkulator) Kurang(a, b float64) float64 {
	hasil := a - b
	k.riwayat = append(k.riwayat, fmt.Sprintf("%.2f - %.2f = %.2f", a, b, hasil))
	return hasil
}

func (k *Kalkulator) Kali(a, b float64) float64 {
	hasil := a * b
	k.riwayat = append(k.riwayat, fmt.Sprintf("%.2f * %.2f = %.2f", a, b, hasil))
	return hasil
}

func (k *Kalkulator) Bagi(a, b float64) (float64, error) {
	if b == 0 {
		return 0, ErrDivisiNol
	}
	hasil := a / b
	k.riwayat = append(k.riwayat, fmt.Sprintf("%.2f / %.2f = %.2f", a, b, hasil))
	return hasil, nil
}

func (k *Kalkulator) Riwayat() []string {
	return k.riwayat
}

func main() {
	k := &Kalkulator{}
	fmt.Printf("10 + 5 = %.0f\n", k.Tambah(10, 5))
	fmt.Printf("10 - 3 = %.0f\n", k.Kurang(10, 3))
	fmt.Printf("4 * 7  = %.0f\n", k.Kali(4, 7))
	if hasil, err := k.Bagi(15, 3); err == nil {
		fmt.Printf("15 / 3 = %.0f\n", hasil)
	}
	fmt.Println("\nRiwayat:", k.Riwayat())
}
