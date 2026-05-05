package main

import (
	"fmt"
	"math/rand"
	"sort"
	"testing"
)

func buatDataAcak(n int) []int {
	data := make([]int, n)
	for i := range data {
		data[i] = rand.Intn(10000)
	}
	return data
}

// BenchmarkSortSlice menggunakan sort.Slice dengan closure
func BenchmarkSortSlice(b *testing.B) {
	for _, ukuran := range []int{100, 1000, 10000} {
		b.Run(fmt.Sprintf("n=%d", ukuran), func(b *testing.B) {
			data := buatDataAcak(ukuran)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				salinan := make([]int, len(data))
				copy(salinan, data)
				sort.Slice(salinan, func(i, j int) bool {
					return salinan[i] < salinan[j]
				})
			}
		})
	}
}

// BenchmarkSortInts menggunakan sort.Ints — lebih cepat karena tidak pakai closure
func BenchmarkSortInts(b *testing.B) {
	for _, ukuran := range []int{100, 1000, 10000} {
		b.Run(fmt.Sprintf("n=%d", ukuran), func(b *testing.B) {
			data := buatDataAcak(ukuran)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				salinan := make([]int, len(data))
				copy(salinan, data)
				sort.Ints(salinan)
			}
		})
	}
}
