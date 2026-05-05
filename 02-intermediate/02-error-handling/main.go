// Error handling di Go: eksplisit, berbasis nilai (bukan exception)
package main

import (
	"errors"
	"fmt"
)

// ---- ERROR DASAR ----

var ErrDivisiNol = errors.New("pembagi tidak boleh nol") // sentinel error

func bagi(a, b float64) (float64, error) {
	if b == 0 {
		return 0, ErrDivisiNol
	}
	return a / b, nil
}

// ---- CUSTOM ERROR ----

// Struct yang mengimplementasi interface error
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validasi gagal pada field %q: %s", e.Field, e.Message)
}

func validasiUmur(umur int) error {
	if umur < 0 {
		return &ValidationError{Field: "umur", Message: "tidak boleh negatif"}
	}
	if umur > 150 {
		return &ValidationError{Field: "umur", Message: "tidak realistis"}
	}
	return nil
}

// ---- ERROR WRAPPING ----

type DBError struct {
	Code int
	Err  error
}

func (e *DBError) Error() string {
	return fmt.Sprintf("db error (kode %d): %v", e.Code, e.Err)
}

// Unwrap memungkinkan errors.Is dan errors.As menembus lapisan wrapping
func (e *DBError) Unwrap() error {
	return e.Err
}

var ErrKoneksi = errors.New("koneksi database gagal")

func queryDB(id int) (string, error) {
	if id <= 0 {
		// %w — wrap error, sehingga errors.Is/As bisa menembus wrap
		return "", fmt.Errorf("queryDB id=%d: %w", id, &DBError{Code: 500, Err: ErrKoneksi})
	}
	return fmt.Sprintf("data-%d", id), nil
}

func getUser(id int) (string, error) {
	data, err := queryDB(id)
	if err != nil {
		// Tambah konteks saat propagasi error ke atas
		return "", fmt.Errorf("getUser: %w", err)
	}
	return data, nil
}

func main() {
	fmt.Println("=== Error Dasar & Sentinel Error ===")
	if hasil, err := bagi(10, 3); err != nil {
		fmt.Println("  Error:", err)
	} else {
		fmt.Printf("  10 / 3 = %.4f\n", hasil)
	}

	if _, err := bagi(5, 0); err != nil {
		fmt.Println("  Error:", err)
		// errors.Is — cek apakah error dalam chain cocok dengan target
		if errors.Is(err, ErrDivisiNol) {
			fmt.Println("  → Ini adalah ErrDivisiNol!")
		}
	}

	fmt.Println("\n=== Custom Error & errors.As ===")
	for _, umur := range []int{25, -1, 200} {
		err := validasiUmur(umur)
		if err != nil {
			// errors.As — ekstrak tipe error konkret dari chain
			var valErr *ValidationError
			if errors.As(err, &valErr) {
				fmt.Printf("  Umur %d: field=%q, pesan=%s\n", umur, valErr.Field, valErr.Message)
			}
		} else {
			fmt.Printf("  Umur %d: valid\n", umur)
		}
	}

	fmt.Println("\n=== Error Wrapping Chain ===")
	_, err := getUser(-1)
	if err != nil {
		fmt.Println("  Error lengkap:", err)

		// errors.Is menembus seluruh chain wrapping
		if errors.Is(err, ErrKoneksi) {
			fmt.Println("  → Root cause: ErrKoneksi")
		}

		// errors.As menembus chain untuk mendapat DBError
		var dbErr *DBError
		if errors.As(err, &dbErr) {
			fmt.Printf("  → DB error code: %d\n", dbErr.Code)
		}
	}

	fmt.Println("\n=== Pola Idiomatic Go ===")
	// Selalu tangani error segera — jangan defer penanganan
	data, err := getUser(42)
	if err != nil {
		fmt.Println("  Error:", err)
		return
	}
	fmt.Println("  Data:", data)
}
