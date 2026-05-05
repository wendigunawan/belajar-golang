// Structural patterns: Adapter, Decorator (Middleware), Proxy
package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"
)

// ---- ADAPTER ----

// Logger interface internal kita
type Logger interface {
	Info(msg string)
	Error(msg string)
}

// ThirdPartyLogger — library eksternal yang tidak bisa kita ubah
type ThirdPartyLogger struct {
	prefix string
}

func (l *ThirdPartyLogger) Log(level, msg string) {
	fmt.Printf("[%s][%s] %s\n", l.prefix, strings.ToUpper(level), msg)
}

// Adapter membungkus ThirdPartyLogger agar sesuai interface Logger kita
type LoggerAdapter struct {
	tpl *ThirdPartyLogger
}

func NewLoggerAdapter(prefix string) Logger {
	return &LoggerAdapter{tpl: &ThirdPartyLogger{prefix: prefix}}
}

func (a *LoggerAdapter) Info(msg string)  { a.tpl.Log("info", msg) }
func (a *LoggerAdapter) Error(msg string) { a.tpl.Log("error", msg) }

func demoAdapter() {
	fmt.Println("=== Adapter ===")

	// Kode kita hanya tahu interface Logger
	var logger Logger = NewLoggerAdapter("APP")
	logger.Info("server dimulai")
	logger.Error("koneksi database gagal")
}

// ---- DECORATOR (HTTP Middleware) ----

type Middleware func(http.Handler) http.Handler

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("[LOG] %s %s - %v", r.Method, r.URL.Path, time.Since(start))
	})
}

func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")
		if token != "Bearer rahasia" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				http.Error(w, "Internal Server Error", 500)
				log.Printf("[PANIC] %v", err)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// chain menggabungkan middleware secara berurutan
func chain(h http.Handler, mw ...Middleware) http.Handler {
	for i := len(mw) - 1; i >= 0; i-- {
		h = mw[i](h)
	}
	return h
}

func demoMiddleware() {
	fmt.Println("\n=== Decorator (HTTP Middleware) ===")

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Halo dari handler!"))
	})

	// Tumpuk middleware: recovery → logging → auth → handler
	wrapped := chain(handler, recoveryMiddleware, loggingMiddleware, authMiddleware)

	// Test tanpa token
	req1 := httptest.NewRequest("GET", "/api/data", nil)
	rr1 := httptest.NewRecorder()
	wrapped.ServeHTTP(rr1, req1)
	fmt.Printf("  Tanpa token: %d %s\n", rr1.Code, strings.TrimSpace(rr1.Body.String()))

	// Test dengan token valid
	req2 := httptest.NewRequest("GET", "/api/data", nil)
	req2.Header.Set("Authorization", "Bearer rahasia")
	rr2 := httptest.NewRecorder()
	wrapped.ServeHTTP(rr2, req2)
	fmt.Printf("  Dengan token: %d %s\n", rr2.Code, rr2.Body.String())
}

// ---- PROXY (Caching) ----

type DataService interface {
	GetData(id int) (string, error)
}

// RealService — akses data yang lambat (simulasi DB call)
type RealService struct {
	callCount int
}

func (s *RealService) GetData(id int) (string, error) {
	s.callCount++
	time.Sleep(10 * time.Millisecond) // simulasi latency
	return fmt.Sprintf("data-for-id-%d", id), nil
}

// CachingProxy — proxy yang meng-cache hasil dari RealService
type CachingProxy struct {
	real  DataService
	cache map[int]string
}

func NewCachingProxy(real DataService) DataService {
	return &CachingProxy{real: real, cache: make(map[int]string)}
}

func (p *CachingProxy) GetData(id int) (string, error) {
	if cached, ok := p.cache[id]; ok {
		fmt.Printf("  [Cache HIT] id=%d\n", id)
		return cached, nil
	}
	fmt.Printf("  [Cache MISS] id=%d — memanggil real service\n", id)
	data, err := p.real.GetData(id)
	if err == nil {
		p.cache[id] = data
	}
	return data, err
}

func demoProxy() {
	fmt.Println("\n=== Proxy (Caching) ===")

	real := &RealService{}
	proxy := NewCachingProxy(real)

	ids := []int{1, 2, 1, 3, 2, 1}
	for _, id := range ids {
		data, _ := proxy.GetData(id)
		fmt.Printf("    → %s\n", data)
	}
	fmt.Printf("  Total panggilan ke real service: %d (dari %d request)\n",
		real.callCount, len(ids))
}

func main() {
	demoAdapter()
	demoMiddleware()
	demoProxy()
}
