// Package mathutils menyediakan fungsi matematika dasar.
// Nama fungsi diawali huruf kapital agar exported (bisa diakses dari luar package).
package mathutils

import "errors"

// ErrDivisiNol adalah sentinel error untuk pembagian dengan nol.
var ErrDivisiNol = errors.New("pembagi tidak boleh nol")

// Tambah menjumlahkan dua bilangan float64.
func Tambah(a, b float64) float64 {
	return a + b
}

// Kurang mengurangkan b dari a.
func Kurang(a, b float64) float64 {
	return a - b
}

// Kali mengalikan dua bilangan float64.
func Kali(a, b float64) float64 {
	return a * b
}

// Bagi membagi a dengan b. Mengembalikan error jika b nol.
func Bagi(a, b float64) (float64, error) {
	if b == 0 {
		return 0, ErrDivisiNol
	}
	return a / b, nil
}

// Faktorial mengembalikan n! untuk n >= 0.
// Unexported helper: faktorialRekursif tidak terlihat dari luar package.
func Faktorial(n int) int {
	if n < 0 {
		return -1
	}
	return faktorialRekursif(n)
}

func faktorialRekursif(n int) int {
	if n <= 1 {
		return 1
	}
	return n * faktorialRekursif(n-1)
}

// FibonacciN mengembalikan slice n bilangan Fibonacci pertama.
func FibonacciN(n int) []int {
	if n <= 0 {
		return nil
	}
	fib := make([]int, n)
	for i := range fib {
		if i < 2 {
			fib[i] = i
		} else {
			fib[i] = fib[i-1] + fib[i-2]
		}
	}
	return fib
}
