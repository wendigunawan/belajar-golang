package main

import (
	"errors"
	"testing"
)

func TestTambah(t *testing.T) {
	t.Parallel()

	kasus := []struct {
		nama string
		a, b float64
		want float64
	}{
		{"positif", 2, 3, 5},
		{"negatif", -1, -2, -3},
		{"nol", 0, 0, 0},
		{"desimal", 1.1, 2.2, 3.3000000000000003},
	}

	for _, tc := range kasus {
		tc := tc // capture loop variable untuk t.Parallel
		t.Run(tc.nama, func(t *testing.T) {
			t.Parallel()
			k := &Kalkulator{}
			if got := k.Tambah(tc.a, tc.b); got != tc.want {
				t.Errorf("Tambah(%.2f, %.2f) = %v, want %v", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

func TestBagi(t *testing.T) {
	t.Helper() // tandai sebagai helper agar error menunjuk ke pemanggil

	t.Run("hasil normal", func(t *testing.T) {
		k := &Kalkulator{}
		got, err := k.Bagi(10, 2)
		if err != nil {
			t.Fatalf("tidak diharapkan error: %v", err)
		}
		if got != 5 {
			t.Errorf("Bagi(10, 2) = %v, want 5", got)
		}
	})

	t.Run("bagi dengan nol", func(t *testing.T) {
		k := &Kalkulator{}
		_, err := k.Bagi(10, 0)
		if err == nil {
			t.Fatal("diharapkan error, tidak ada yang dikembalikan")
		}
		if !errors.Is(err, ErrDivisiNol) {
			t.Errorf("error yang diharapkan ErrDivisiNol, dapat: %v", err)
		}
	})
}

func TestRiwayat(t *testing.T) {
	k := &Kalkulator{}
	k.Tambah(1, 2)
	k.Kurang(5, 3)

	riwayat := k.Riwayat()
	if len(riwayat) != 2 {
		t.Errorf("panjang riwayat: got %d, want 2", len(riwayat))
	}
}

// Benchmark — jalankan dengan: go test -bench=. -benchmem
func BenchmarkTambah(b *testing.B) {
	k := &Kalkulator{}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		k.Tambah(float64(i), float64(i+1))
	}
}
