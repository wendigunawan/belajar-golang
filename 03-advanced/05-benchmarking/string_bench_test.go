// Benchmarking: ukur performa kode dengan go test -bench=. -benchmem
// Jalankan: go test -bench=. -benchmem -benchtime=3s ./03-advanced/05-benchmarking/
package main

import (
	"fmt"
	"strings"
	"testing"
)

const iterasi = 100

// BenchmarkKonkatenasiPlus menggunakan + untuk menggabungkan string
// Setiap + membuat string baru → banyak alokasi
func BenchmarkKonkatenasiPlus(b *testing.B) {
	for i := 0; i < b.N; i++ {
		s := ""
		for j := 0; j < iterasi; j++ {
			s += "hello "
		}
		_ = s
	}
}

// BenchmarkKonkatenasiBuilder menggunakan strings.Builder
// Pre-alloc buffer → lebih sedikit alokasi
func BenchmarkKonkatenasiBuilder(b *testing.B) {
	for i := 0; i < b.N; i++ {
		var sb strings.Builder
		sb.Grow(iterasi * 6) // pre-alloc kapasitas
		for j := 0; j < iterasi; j++ {
			sb.WriteString("hello ")
		}
		_ = sb.String()
	}
}

// BenchmarkKonkatenasiSprintf menggunakan fmt.Sprintf
func BenchmarkKonkatenasiSprintf(b *testing.B) {
	for i := 0; i < b.N; i++ {
		s := ""
		for j := 0; j < iterasi; j++ {
			s = fmt.Sprintf("%s%s", s, "hello ")
		}
		_ = s
	}
}

// BenchmarkKonkatenasiJoin menggunakan strings.Join — paling efisien untuk slice
func BenchmarkKonkatenasiJoin(b *testing.B) {
	parts := make([]string, iterasi)
	for i := range parts {
		parts[i] = "hello"
	}

	b.ResetTimer() // reset timer setelah setup
	for i := 0; i < b.N; i++ {
		_ = strings.Join(parts, " ")
	}
}

// Test biasa agar file valid sebagai test package
func TestMain(m *testing.M) {
	m.Run()
}
