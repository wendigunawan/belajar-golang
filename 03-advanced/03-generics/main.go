// Generics di Go 1.18+: fungsi dan tipe yang bekerja dengan berbagai tipe
package main

import (
	"cmp"
	"fmt"
	"sort"
)

// ---- FUNGSI GENERIC ----

// Map mengubah slice []T menjadi []U menggunakan fungsi transformasi
func Map[T, U any](slice []T, fn func(T) U) []U {
	result := make([]U, len(slice))
	for i, v := range slice {
		result[i] = fn(v)
	}
	return result
}

// Filter mengembalikan elemen yang memenuhi predikat
func Filter[T any](slice []T, pred func(T) bool) []T {
	var result []T
	for _, v := range slice {
		if pred(v) {
			result = append(result, v)
		}
	}
	return result
}

// Reduce mereduksi slice menjadi satu nilai
func Reduce[T, U any](slice []T, awal U, fn func(U, T) U) U {
	acc := awal
	for _, v := range slice {
		acc = fn(acc, v)
	}
	return acc
}

// Min mengembalikan nilai minimum dari dua nilai yang comparable
func Min[T cmp.Ordered](a, b T) T {
	if a < b {
		return a
	}
	return b
}

// Contains memeriksa apakah elemen ada dalam slice
func Contains[T comparable](slice []T, target T) bool {
	for _, v := range slice {
		if v == target {
			return true
		}
	}
	return false
}

// ---- TIPE GENERIC ----

// Stack generic — LIFO
type Stack[T any] struct {
	data []T
}

func (s *Stack[T]) Push(v T) {
	s.data = append(s.data, v)
}

func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.data) == 0 {
		return zero, false
	}
	top := s.data[len(s.data)-1]
	s.data = s.data[:len(s.data)-1]
	return top, true
}

func (s *Stack[T]) Peek() (T, bool) {
	var zero T
	if len(s.data) == 0 {
		return zero, false
	}
	return s.data[len(s.data)-1], true
}

func (s *Stack[T]) Len() int { return len(s.data) }

// Set generic — koleksi unik
type Set[T comparable] struct {
	data map[T]struct{}
}

func NewSet[T comparable]() *Set[T] {
	return &Set[T]{data: make(map[T]struct{})}
}

func (s *Set[T]) Add(v T)            { s.data[v] = struct{}{} }
func (s *Set[T]) Contains(v T) bool  { _, ok := s.data[v]; return ok }
func (s *Set[T]) Remove(v T)         { delete(s.data, v) }
func (s *Set[T]) Len() int           { return len(s.data) }

func (s *Set[T]) Slice() []T {
	result := make([]T, 0, len(s.data))
	for v := range s.data {
		result = append(result, v)
	}
	return result
}

// ---- CUSTOM CONSTRAINT ----

// Number mendefinisikan constraint untuk semua tipe numerik
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~float32 | ~float64
}

func Jumlah[T Number](slice []T) T {
	var total T
	for _, v := range slice {
		total += v
	}
	return total
}

func main() {
	fmt.Println("=== Fungsi Generic ===")

	angka := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	// Map: kalikan dua
	dua := Map(angka, func(n int) int { return n * 2 })
	fmt.Println("  Map (*2):", dua)

	// Map: int → string
	str := Map(angka, func(n int) string { return fmt.Sprintf("item-%d", n) })
	fmt.Println("  Map (→string):", str[:3], "...")

	// Filter: hanya bilangan genap
	genap := Filter(angka, func(n int) bool { return n%2 == 0 })
	fmt.Println("  Filter (genap):", genap)

	// Reduce: jumlahkan semua
	total := Reduce(angka, 0, func(acc, n int) int { return acc + n })
	fmt.Printf("  Reduce (sum): %d\n", total)

	fmt.Printf("  Min(3, 7): %d\n", Min(3, 7))
	fmt.Printf("  Min(\"abc\", \"xyz\"): %s\n", Min("abc", "xyz"))
	fmt.Printf("  Contains([1..10], 5): %t\n", Contains(angka, 5))
	fmt.Printf("  Contains([1..10], 11): %t\n", Contains(angka, 11))

	fmt.Println("\n=== Stack Generic ===")
	s := &Stack[string]{}
	s.Push("pertama")
	s.Push("kedua")
	s.Push("ketiga")
	fmt.Printf("  Len: %d\n", s.Len())
	for s.Len() > 0 {
		if v, ok := s.Pop(); ok {
			fmt.Printf("  Pop: %s\n", v)
		}
	}

	fmt.Println("\n=== Set Generic ===")
	set := NewSet[int]()
	for _, n := range []int{1, 2, 2, 3, 3, 3} {
		set.Add(n)
	}
	fmt.Printf("  Set dari [1,2,2,3,3,3]: len=%d\n", set.Len())
	fmt.Printf("  Contains(2): %t, Contains(5): %t\n", set.Contains(2), set.Contains(5))

	fmt.Println("\n=== Custom Constraint (Number) ===")
	ints := []int{1, 2, 3, 4, 5}
	floats := []float64{1.1, 2.2, 3.3}
	fmt.Printf("  Jumlah int: %d\n", Jumlah(ints))
	fmt.Printf("  Jumlah float64: %.1f\n", Jumlah(floats))

	fmt.Println("\n=== Generic Sort ===")
	kata := []string{"pisang", "apel", "mangga", "jeruk"}
	sort.Slice(kata, func(i, j int) bool { return kata[i] < kata[j] })
	fmt.Println("  Terurut:", kata)
}
