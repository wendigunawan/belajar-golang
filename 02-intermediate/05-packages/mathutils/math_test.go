package mathutils_test

import (
	"errors"
	"testing"

	"belajar-golang/intermediate/05-packages/mathutils"
)

func TestTambah(t *testing.T) {
	kasus := []struct {
		nama string
		a, b float64
		want float64
	}{
		{"bilangan positif", 2, 3, 5},
		{"bilangan negatif", -1, -2, -3},
		{"nol", 0, 5, 5},
		{"desimal", 1.5, 2.5, 4.0},
	}

	for _, tc := range kasus {
		t.Run(tc.nama, func(t *testing.T) {
			got := mathutils.Tambah(tc.a, tc.b)
			if got != tc.want {
				t.Errorf("Tambah(%.2f, %.2f) = %.2f, want %.2f", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

func TestBagi(t *testing.T) {
	t.Run("pembagian normal", func(t *testing.T) {
		got, err := mathutils.Bagi(10, 2)
		if err != nil {
			t.Fatalf("tidak diharapkan error: %v", err)
		}
		if got != 5 {
			t.Errorf("Bagi(10, 2) = %v, want 5", got)
		}
	})

	t.Run("pembagian dengan nol", func(t *testing.T) {
		_, err := mathutils.Bagi(10, 0)
		if err == nil {
			t.Fatal("diharapkan error, tapi tidak ada")
		}
		if !errors.Is(err, mathutils.ErrDivisiNol) {
			t.Errorf("error yang diharapkan ErrDivisiNol, dapat: %v", err)
		}
	})
}

func TestFaktorial(t *testing.T) {
	kasus := []struct {
		n    int
		want int
	}{
		{0, 1},
		{1, 1},
		{5, 120},
		{10, 3628800},
	}

	for _, tc := range kasus {
		t.Run("", func(t *testing.T) {
			if got := mathutils.Faktorial(tc.n); got != tc.want {
				t.Errorf("Faktorial(%d) = %d, want %d", tc.n, got, tc.want)
			}
		})
	}
}

func TestFibonacciN(t *testing.T) {
	t.Parallel()

	got := mathutils.FibonacciN(8)
	want := []int{0, 1, 1, 2, 3, 5, 8, 13}

	if len(got) != len(want) {
		t.Fatalf("panjang: got %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("index %d: got %d, want %d", i, got[i], want[i])
		}
	}
}
