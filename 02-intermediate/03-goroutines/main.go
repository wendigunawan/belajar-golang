// Goroutine: thread ringan yang dikelola runtime Go
package main

import (
	"fmt"
	"sync"
	"time"
)

// ---- GOROUTINE DASAR ----

func cetakPesan(id int, pesan string) {
	fmt.Printf("  [goroutine %d] %s\n", id, pesan)
}

func demoGoroutine() {
	fmt.Println("=== Goroutine Dasar ===")

	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			cetakPesan(id, "halo!")
		}(i) // capture i dengan parameter — hindari closure-loop bug
	}

	wg.Wait()
	fmt.Println("  Semua goroutine selesai.")
}

// ---- SYNC.MUTEX ----

type Counter struct {
	mu    sync.Mutex
	nilai int
}

func (c *Counter) Increment() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.nilai++
}

func (c *Counter) Nilai() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.nilai
}

func demoMutex() {
	fmt.Println("\n=== Mutex (akses data bersama) ===")

	counter := &Counter{}
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter.Increment()
		}()
	}

	wg.Wait()
	fmt.Printf("  Counter setelah 1000 increment: %d\n", counter.Nilai())
}

// ---- SYNC.RWMUTEX ----

type Cache struct {
	mu   sync.RWMutex
	data map[string]string
}

func (c *Cache) Set(key, val string) {
	c.mu.Lock() // tulis — exclusive
	defer c.mu.Unlock()
	c.data[key] = val
}

func (c *Cache) Get(key string) (string, bool) {
	c.mu.RLock() // baca — bisa concurrent
	defer c.mu.RUnlock()
	v, ok := c.data[key]
	return v, ok
}

func demoRWMutex() {
	fmt.Println("\n=== RWMutex (banyak pembaca, satu penulis) ===")

	cache := &Cache{data: make(map[string]string)}
	var wg sync.WaitGroup

	// 1 penulis
	wg.Add(1)
	go func() {
		defer wg.Done()
		cache.Set("nama", "Gopher")
	}()

	// 5 pembaca concurrent
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			time.Sleep(1 * time.Millisecond) // pastikan penulis sudah tulis
			if v, ok := cache.Get("nama"); ok {
				fmt.Printf("  pembaca %d: %s\n", id, v)
			}
		}(i)
	}

	wg.Wait()
}

// ---- SYNC.ONCE ----

var (
	onceInstance *struct{ nama string }
	once         sync.Once
)

func getInstance() *struct{ nama string } {
	once.Do(func() {
		fmt.Println("  [Once] Inisialisasi singleton...")
		onceInstance = &struct{ nama string }{nama: "Singleton"}
	})
	return onceInstance
}

func demoOnce() {
	fmt.Println("\n=== sync.Once (inisialisasi satu kali) ===")

	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			inst := getInstance()
			_ = inst
		}()
	}
	wg.Wait()
	fmt.Printf("  Instance: %+v\n", getInstance())
}

func main() {
	demoGoroutine()
	demoMutex()
	demoRWMutex()
	demoOnce()
}
