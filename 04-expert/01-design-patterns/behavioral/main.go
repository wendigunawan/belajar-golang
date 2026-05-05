// Behavioral patterns: Observer, Strategy, Middleware Chain
package main

import (
	"fmt"
	"sync"
)

// ---- OBSERVER (Event Bus) ----

type EventHandler[T any] func(T)

type EventBus[T any] struct {
	mu          sync.RWMutex
	subscribers map[string][]EventHandler[T]
}

func NewEventBus[T any]() *EventBus[T] {
	return &EventBus[T]{subscribers: make(map[string][]EventHandler[T])}
}

func (eb *EventBus[T]) Subscribe(event string, handler EventHandler[T]) {
	eb.mu.Lock()
	defer eb.mu.Unlock()
	eb.subscribers[event] = append(eb.subscribers[event], handler)
}

func (eb *EventBus[T]) Publish(event string, data T) {
	eb.mu.RLock()
	handlers := eb.subscribers[event]
	eb.mu.RUnlock()

	for _, h := range handlers {
		h(data)
	}
}

type OrderEvent struct {
	OrderID int
	Total   float64
	Status  string
}

func demoObserver() {
	fmt.Println("=== Observer (Event Bus Generic) ===")

	bus := NewEventBus[OrderEvent]()

	// Subscriber: email notification
	bus.Subscribe("order.created", func(e OrderEvent) {
		fmt.Printf("  [Email] Order #%d dibuat, total: Rp%.0f\n", e.OrderID, e.Total)
	})

	// Subscriber: inventory update
	bus.Subscribe("order.created", func(e OrderEvent) {
		fmt.Printf("  [Inventory] Kurangi stok untuk order #%d\n", e.OrderID)
	})

	// Subscriber: analytics
	bus.Subscribe("order.created", func(e OrderEvent) {
		fmt.Printf("  [Analytics] Catat transaksi order #%d\n", e.OrderID)
	})

	bus.Subscribe("order.cancelled", func(e OrderEvent) {
		fmt.Printf("  [Email] Order #%d dibatalkan\n", e.OrderID)
	})

	// Publish events
	bus.Publish("order.created", OrderEvent{OrderID: 101, Total: 250000, Status: "created"})
	bus.Publish("order.cancelled", OrderEvent{OrderID: 99, Status: "cancelled"})
}

// ---- STRATEGY ----

// SortStrategy mendefinisikan algoritma pengurutan
type SortStrategy func([]int) []int

func bubbleSort(data []int) []int {
	hasil := make([]int, len(data))
	copy(hasil, data)
	n := len(hasil)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if hasil[j] > hasil[j+1] {
				hasil[j], hasil[j+1] = hasil[j+1], hasil[j]
			}
		}
	}
	return hasil
}

func insertionSort(data []int) []int {
	hasil := make([]int, len(data))
	copy(hasil, data)
	for i := 1; i < len(hasil); i++ {
		key := hasil[i]
		j := i - 1
		for j >= 0 && hasil[j] > key {
			hasil[j+1] = hasil[j]
			j--
		}
		hasil[j+1] = key
	}
	return hasil
}

type Sorter struct {
	strategi SortStrategy
}

func (s *Sorter) SetStrategi(fn SortStrategy) { s.strategi = fn }

func (s *Sorter) Urutkan(data []int) []int {
	return s.strategi(data)
}

func demoStrategy() {
	fmt.Println("\n=== Strategy (Sort) ===")

	data := []int{64, 34, 25, 12, 22, 11, 90}
	fmt.Printf("  Input: %v\n", data)

	sorter := &Sorter{}

	sorter.SetStrategi(bubbleSort)
	fmt.Printf("  Bubble Sort: %v\n", sorter.Urutkan(data))

	sorter.SetStrategi(insertionSort)
	fmt.Printf("  Insertion Sort: %v\n", sorter.Urutkan(data))
}

// ---- MIDDLEWARE CHAIN (Chain of Responsibility) ----

type Request struct {
	Nama    string
	Nilai   int
	Konteks map[string]string
}

type Response struct {
	Pesan   string
	Sukses  bool
}

type HandlerFunc func(req *Request, next func() *Response) *Response

type Pipeline struct {
	handlers []HandlerFunc
}

func (p *Pipeline) Use(h HandlerFunc) *Pipeline {
	p.handlers = append(p.handlers, h)
	return p
}

func (p *Pipeline) Execute(req *Request) *Response {
	idx := 0
	var next func() *Response
	next = func() *Response {
		if idx >= len(p.handlers) {
			return &Response{Pesan: "OK", Sukses: true}
		}
		h := p.handlers[idx]
		idx++
		return h(req, next)
	}
	return next()
}

func demoChain() {
	fmt.Println("\n=== Chain of Responsibility (Pipeline) ===")

	validasiHandler := func(req *Request, next func() *Response) *Response {
		if req.Nama == "" {
			return &Response{Pesan: "nama wajib diisi", Sukses: false}
		}
		if req.Nilai < 0 || req.Nilai > 100 {
			return &Response{Pesan: "nilai harus 0-100", Sukses: false}
		}
		fmt.Printf("  [Validasi] OK: %s\n", req.Nama)
		return next()
	}

	enrichHandler := func(req *Request, next func() *Response) *Response {
		if req.Konteks == nil {
			req.Konteks = make(map[string]string)
		}
		req.Konteks["level"] = "A"
		if req.Nilai < 60 {
			req.Konteks["level"] = "C"
		} else if req.Nilai < 80 {
			req.Konteks["level"] = "B"
		}
		fmt.Printf("  [Enrich] Level: %s\n", req.Konteks["level"])
		return next()
	}

	finalHandler := func(req *Request, next func() *Response) *Response {
		return &Response{
			Pesan:  fmt.Sprintf("Proses selesai: %s level %s", req.Nama, req.Konteks["level"]),
			Sukses: true,
		}
	}

	pipeline := &Pipeline{}
	pipeline.Use(validasiHandler).Use(enrichHandler).Use(finalHandler)

	kasus := []*Request{
		{Nama: "Alice", Nilai: 95},
		{Nama: "Bob", Nilai: 72},
		{Nama: "", Nilai: 50},
	}

	for _, req := range kasus {
		resp := pipeline.Execute(req)
		fmt.Printf("  → Sukses=%t, Pesan=%s\n", resp.Sukses, resp.Pesan)
	}
}

func main() {
	demoObserver()
	demoStrategy()
	demoChain()
}
