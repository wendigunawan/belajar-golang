// Microservices patterns: Circuit Breaker, Retry with Backoff, Rate Limiter, Saga
package main

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"
)

// ---- CIRCUIT BREAKER ----
// State machine: Closed → Open → Half-Open → Closed

type CBState int

const (
	StateClosed   CBState = iota // normal, request diizinkan
	StateOpen                    // error terlalu banyak, request ditolak
	StateHalfOpen               // coba satu request untuk test recovery
)

func (s CBState) String() string {
	return [...]string{"Closed", "Open", "HalfOpen"}[s]
}

var ErrCircuitOpen = errors.New("circuit breaker terbuka")

type CircuitBreaker struct {
	mu           sync.Mutex
	state        CBState
	gagal        int
	batasGagal   int
	resetTimeout time.Duration
	terakhirGagal time.Time
}

func NewCircuitBreaker(batasGagal int, resetTimeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		state:        StateClosed,
		batasGagal:   batasGagal,
		resetTimeout: resetTimeout,
	}
}

func (cb *CircuitBreaker) Execute(fn func() error) error {
	cb.mu.Lock()
	state := cb.state
	if state == StateOpen {
		if time.Since(cb.terakhirGagal) > cb.resetTimeout {
			cb.state = StateHalfOpen
			state = StateHalfOpen
			fmt.Printf("    [CB] → HalfOpen (mencoba recovery)\n")
		} else {
			cb.mu.Unlock()
			return ErrCircuitOpen
		}
	}
	cb.mu.Unlock()

	err := fn()

	cb.mu.Lock()
	defer cb.mu.Unlock()

	if err != nil {
		cb.gagal++
		cb.terakhirGagal = time.Now()
		if cb.state == StateHalfOpen || cb.gagal >= cb.batasGagal {
			cb.state = StateOpen
			fmt.Printf("    [CB] → Open (gagal=%d)\n", cb.gagal)
		}
		return err
	}

	// Sukses: reset
	cb.gagal = 0
	cb.state = StateClosed
	return nil
}

func demoCircuitBreaker() {
	fmt.Println("=== Circuit Breaker ===")

	cb := NewCircuitBreaker(3, 50*time.Millisecond)
	gagalCount := 0

	serviceCall := func() error {
		if gagalCount < 5 {
			gagalCount++
			return errors.New("service tidak tersedia")
		}
		return nil
	}

	for i := 1; i <= 10; i++ {
		err := cb.Execute(serviceCall)
		state := cb.state
		if err != nil {
			if errors.Is(err, ErrCircuitOpen) {
				fmt.Printf("  Request #%d: DITOLAK circuit breaker (%s)\n", i, state)
			} else {
				fmt.Printf("  Request #%d: GAGAL - %v (%s)\n", i, err, state)
			}
		} else {
			fmt.Printf("  Request #%d: SUKSES (%s)\n", i, state)
		}

		// Tunggu sebentar agar Half-Open terpicu
		if i == 7 {
			time.Sleep(60 * time.Millisecond)
		}
	}
}

// ---- RETRY WITH EXPONENTIAL BACKOFF ----

type RetryConfig struct {
	MaxRetry   int
	DelayAwal  time.Duration
	DelayMaks  time.Duration
	Jitter     bool
}

func retryWithBackoff(ctx <-chan struct{}, cfg RetryConfig, fn func() error) error {
	var lastErr error
	for attempt := 0; attempt <= cfg.MaxRetry; attempt++ {
		// Cek cancellation
		select {
		case <-ctx:
			return errors.New("dibatalkan")
		default:
		}

		lastErr = fn()
		if lastErr == nil {
			return nil
		}

		if attempt < cfg.MaxRetry {
			delay := time.Duration(math.Pow(2, float64(attempt))) * cfg.DelayAwal
			if delay > cfg.DelayMaks {
				delay = cfg.DelayMaks
			}
			if cfg.Jitter {
				// Tambah jitter agar tidak ada thundering herd
				jitter := time.Duration(rand.Int63n(int64(delay / 2)))
				delay += jitter
			}
			fmt.Printf("  Attempt %d gagal, retry dalam %v...\n", attempt+1, delay.Round(time.Millisecond))
			time.Sleep(delay)
		}
	}
	return fmt.Errorf("semua %d attempt gagal: %w", cfg.MaxRetry+1, lastErr)
}

func demoRetry() {
	fmt.Println("\n=== Retry with Exponential Backoff ===")

	percobaan := 0
	fn := func() error {
		percobaan++
		if percobaan < 4 {
			return fmt.Errorf("error sementara #%d", percobaan)
		}
		return nil
	}

	done := make(chan struct{})
	defer close(done)

	err := retryWithBackoff(done, RetryConfig{
		MaxRetry:  5,
		DelayAwal: 10 * time.Millisecond,
		DelayMaks: 100 * time.Millisecond,
		Jitter:    true,
	}, fn)

	if err != nil {
		fmt.Println("  Error akhir:", err)
	} else {
		fmt.Printf("  Berhasil pada attempt ke-%d\n", percobaan)
	}
}

// ---- RATE LIMITER (Token Bucket) ----

type RateLimiter struct {
	tokens   int64     // atomic
	kapasitas int64
	refillRate int64   // token per detik
	terakhirRefill int64 // unix nano
}

func NewRateLimiter(kapasitas, ratePerDetik int) *RateLimiter {
	return &RateLimiter{
		tokens:     int64(kapasitas),
		kapasitas:  int64(kapasitas),
		refillRate: int64(ratePerDetik),
		terakhirRefill: time.Now().UnixNano(),
	}
}

func (rl *RateLimiter) Allow() bool {
	sekarang := time.Now().UnixNano()
	terakhir := atomic.LoadInt64(&rl.terakhirRefill)
	delta := time.Duration(sekarang - terakhir)

	// Hitung token baru
	tokenBaru := int64(delta.Seconds()) * rl.refillRate
	if tokenBaru > 0 {
		current := atomic.LoadInt64(&rl.tokens)
		newVal := current + tokenBaru
		if newVal > rl.kapasitas {
			newVal = rl.kapasitas
		}
		atomic.StoreInt64(&rl.tokens, newVal)
		atomic.StoreInt64(&rl.terakhirRefill, sekarang)
	}

	// Coba kurangi token
	for {
		current := atomic.LoadInt64(&rl.tokens)
		if current <= 0 {
			return false
		}
		if atomic.CompareAndSwapInt64(&rl.tokens, current, current-1) {
			return true
		}
	}
}

func demoRateLimiter() {
	fmt.Println("\n=== Rate Limiter (Token Bucket) ===")

	// 5 token kapasitas, isi ulang 10/detik
	rl := NewRateLimiter(5, 10)

	izin, tolak := 0, 0
	for i := 0; i < 10; i++ {
		if rl.Allow() {
			izin++
		} else {
			tolak++
		}
	}
	fmt.Printf("  10 request burst: %d diizinkan, %d ditolak\n", izin, tolak)
}

// ---- SAGA PATTERN ----

type SagaStep struct {
	Nama        string
	Execute     func() error
	Compensate  func() error // rollback jika langkah berikutnya gagal
}

type SagaOrchestrator struct {
	langkah   []SagaStep
	dieksekusi []int
}

func (s *SagaOrchestrator) TambahLangkah(step SagaStep) {
	s.langkah = append(s.langkah, step)
}

func (s *SagaOrchestrator) Jalankan() error {
	for i, step := range s.langkah {
		fmt.Printf("  [Saga] Langkah %d: %s\n", i+1, step.Nama)
		if err := step.Execute(); err != nil {
			fmt.Printf("  [Saga] GAGAL di langkah %d: %v\n", i+1, err)
			fmt.Println("  [Saga] Memulai kompensasi (rollback)...")
			// Rollback dalam urutan terbalik
			for j := i - 1; j >= 0; j-- {
				fmt.Printf("  [Saga] Kompensasi: %s\n", s.langkah[j].Nama)
				s.langkah[j].Compensate()
			}
			return fmt.Errorf("saga gagal: %w", err)
		}
		fmt.Printf("  [Saga] ✓ %s berhasil\n", step.Nama)
	}
	return nil
}

func demoSaga() {
	fmt.Println("\n=== Saga Pattern (Order Flow) ===")

	// Simulasi: proses order — salah satu langkah sengaja gagal
	gagalDiPembayaran := true

	orchestrator := &SagaOrchestrator{}

	orchestrator.TambahLangkah(SagaStep{
		Nama:       "Reservasi Inventori",
		Execute:    func() error { return nil },
		Compensate: func() error { fmt.Println("    → Batalkan reservasi inventori"); return nil },
	})

	orchestrator.TambahLangkah(SagaStep{
		Nama: "Proses Pembayaran",
		Execute: func() error {
			if gagalDiPembayaran {
				return errors.New("kartu kredit ditolak")
			}
			return nil
		},
		Compensate: func() error { fmt.Println("    → Refund pembayaran"); return nil },
	})

	orchestrator.TambahLangkah(SagaStep{
		Nama:       "Kirim Notifikasi",
		Execute:    func() error { return nil },
		Compensate: func() error { fmt.Println("    → Batalkan notifikasi"); return nil },
	})

	if err := orchestrator.Jalankan(); err != nil {
		fmt.Println("  Saga error:", err)
	} else {
		fmt.Println("  Saga berhasil!")
	}
}

func main() {
	demoCircuitBreaker()
	demoRetry()
	demoRateLimiter()
	demoSaga()
}
