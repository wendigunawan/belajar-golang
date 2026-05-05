// Demonstrasi penggunaan package lokal mathutils
package main

import (
	"fmt"

	"belajar-golang/intermediate/05-packages/mathutils"
)

func main() {
	fmt.Println("=== Menggunakan Package mathutils ===")

	fmt.Printf("  3 + 4 = %.0f\n", mathutils.Tambah(3, 4))
	fmt.Printf("  10 - 3 = %.0f\n", mathutils.Kurang(10, 3))
	fmt.Printf("  6 * 7 = %.0f\n", mathutils.Kali(6, 7))

	if hasil, err := mathutils.Bagi(22, 7); err != nil {
		fmt.Println("  Error:", err)
	} else {
		fmt.Printf("  22 / 7 = %.6f\n", hasil)
	}

	if _, err := mathutils.Bagi(5, 0); err != nil {
		fmt.Println("  Error pembagian nol:", err)
	}

	fmt.Printf("\n  5! = %d\n", mathutils.Faktorial(5))
	fmt.Printf("  10! = %d\n", mathutils.Faktorial(10))

	fmt.Printf("\n  Fibonacci(10) = %v\n", mathutils.FibonacciN(10))
}
