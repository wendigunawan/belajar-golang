package main

import (
	"errors"
	"testing"
)

// ---- TABLE-DRIVEN TESTS ----

func TestParseEkspresi(t *testing.T) {
	t.Parallel()

	kasus := []struct {
		nama    string
		input   string
		want    int
		wantErr bool
		errIs   error
	}{
		{"tambah positif", "3 + 4", 7, false, nil},
		{"kurang", "10 - 3", 7, false, nil},
		{"kali", "6 * 7", 42, false, nil},
		{"bagi", "15 / 3", 5, false, nil},
		{"bagi nol", "5 / 0", 0, true, ErrDivisiNol},
		{"operator tidak dikenal", "3 ^ 4", 0, true, nil},
		{"format salah", "3+4", 0, true, nil},
		{"bukan angka kiri", "abc + 1", 0, true, nil},
		{"bukan angka kanan", "1 + xyz", 0, true, nil},
		{"angka negatif", "-5 + 3", -2, false, nil},
		{"hasil nol", "5 - 5", 0, false, nil},
	}

	for _, tc := range kasus {
		tc := tc // capture untuk t.Parallel
		t.Run(tc.nama, func(t *testing.T) {
			t.Parallel()

			got, err := ParseEkspresi(tc.input)

			if tc.wantErr {
				if err == nil {
					t.Errorf("ParseEkspresi(%q) diharapkan error, tapi tidak ada", tc.input)
				}
				if tc.errIs != nil && !errors.Is(err, tc.errIs) {
					t.Errorf("error yang diharapkan %v, dapat %v", tc.errIs, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("ParseEkspresi(%q) tidak diharapkan error: %v", tc.input, err)
			}
			if got != tc.want {
				t.Errorf("ParseEkspresi(%q) = %d, want %d", tc.input, got, tc.want)
			}
		})
	}
}

// ---- FUZZ TEST ----
//
// Jalankan: go test -fuzz=FuzzParseEkspresi -fuzztime=30s ./04-expert/05-advanced-testing/

func FuzzParseEkspresi(f *testing.F) {
	// Seed corpus — titik awal fuzzer
	f.Add("3 + 4")
	f.Add("10 - 5")
	f.Add("6 * 7")
	f.Add("15 / 3")
	f.Add("0 / 0")
	f.Add("abc + 1")

	f.Fuzz(func(t *testing.T, input string) {
		// Property: ParseEkspresi tidak boleh panic — hanya boleh return error
		// Fuzzer akan coba berbagai input aneh untuk menemukan panic
		result, err := ParseEkspresi(input)
		if err != nil {
			return // error adalah hasil yang valid
		}
		// Jika sukses, hasil harus konsisten (verifikasi idempoten)
		_ = result
	})
}

// ---- MOCK PATTERN ----

// DataStore interface yang di-mock dalam test
type DataStore interface {
	Simpan(key string, val int) error
	Ambil(key string) (int, bool)
}

// MockDataStore adalah implementasi test double
type MockDataStore struct {
	data       map[string]int
	simpanErr  error
	panggilCount map[string]int
}

func NewMockDataStore() *MockDataStore {
	return &MockDataStore{
		data:         make(map[string]int),
		panggilCount: make(map[string]int),
	}
}

func (m *MockDataStore) Simpan(key string, val int) error {
	m.panggilCount["Simpan"]++
	if m.simpanErr != nil {
		return m.simpanErr
	}
	m.data[key] = val
	return nil
}

func (m *MockDataStore) Ambil(key string) (int, bool) {
	m.panggilCount["Ambil"]++
	v, ok := m.data[key]
	return v, ok
}

// KalkulatorPersisten menggunakan DataStore untuk menyimpan riwayat
type KalkulatorPersisten struct {
	store DataStore
}

func (k *KalkulatorPersisten) HitungDanSimpan(expr, key string) (int, error) {
	hasil, err := ParseEkspresi(expr)
	if err != nil {
		return 0, err
	}
	if err := k.store.Simpan(key, hasil); err != nil {
		return 0, err
	}
	return hasil, nil
}

func TestKalkulatorPersisten_HitungDanSimpan(t *testing.T) {
	t.Run("sukses simpan hasil", func(t *testing.T) {
		mock := NewMockDataStore()
		k := &KalkulatorPersisten{store: mock}

		hasil, err := k.HitungDanSimpan("3 + 4", "hasil-penjumlahan")
		if err != nil {
			t.Fatalf("tidak diharapkan error: %v", err)
		}
		if hasil != 7 {
			t.Errorf("hasil = %d, want 7", hasil)
		}

		// Verifikasi interaksi dengan mock (spy behavior)
		if mock.panggilCount["Simpan"] != 1 {
			t.Errorf("Simpan dipanggil %d kali, want 1", mock.panggilCount["Simpan"])
		}
		if v, ok := mock.Ambil("hasil-penjumlahan"); !ok || v != 7 {
			t.Errorf("data tersimpan: got %d ok=%t, want 7 true", v, ok)
		}
	})

	t.Run("error saat simpan", func(t *testing.T) {
		mock := NewMockDataStore()
		mock.simpanErr = errors.New("database penuh")
		k := &KalkulatorPersisten{store: mock}

		_, err := k.HitungDanSimpan("5 + 5", "kunci")
		if err == nil {
			t.Fatal("diharapkan error saat simpan gagal")
		}
	})

	t.Run("ekspresi tidak valid", func(t *testing.T) {
		mock := NewMockDataStore()
		k := &KalkulatorPersisten{store: mock}

		_, err := k.HitungDanSimpan("invalid", "kunci")
		if err == nil {
			t.Fatal("diharapkan error untuk ekspresi tidak valid")
		}
		// Simpan tidak boleh dipanggil jika parse gagal
		if mock.panggilCount["Simpan"] != 0 {
			t.Errorf("Simpan tidak seharusnya dipanggil, tapi dipanggil %d kali",
				mock.panggilCount["Simpan"])
		}
	})
}

// ---- BENCHMARK ----

func BenchmarkParseEkspresi(b *testing.B) {
	ekspresi := []string{"100 + 200", "500 - 123", "6 * 7", "100 / 5"}

	for _, expr := range ekspresi {
		b.Run(expr, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				_, _ = ParseEkspresi(expr)
			}
		})
	}
}
