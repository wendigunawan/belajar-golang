// Creational patterns: Singleton, Factory, Builder
package main

import (
	"fmt"
	"sync"
)

// ---- SINGLETON (sync.Once) ----

type KoneksiDB struct {
	Host string
	Port int
}

var (
	dbInstance *KoneksiDB
	dbOnce     sync.Once
)

func GetDB() *KoneksiDB {
	dbOnce.Do(func() {
		fmt.Println("  [Singleton] Menginisialisasi koneksi DB...")
		dbInstance = &KoneksiDB{Host: "localhost", Port: 5432}
	})
	return dbInstance
}

func demoSingleton() {
	fmt.Println("=== Singleton ===")

	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			db := GetDB()
			fmt.Printf("  goroutine %d: %p (%s:%d)\n", id, db, db.Host, db.Port)
		}(i)
	}
	wg.Wait()
	fmt.Println("  Semua goroutine mendapat pointer yang sama (singleton)")
}

// ---- FACTORY + FUNCTIONAL OPTIONS ----

type ServerConfig struct {
	Host    string
	Port    int
	Timeout int // detik
	MaxConn int
	TLS     bool
}

type Option func(*ServerConfig)

func WithHost(host string) Option {
	return func(c *ServerConfig) { c.Host = host }
}

func WithPort(port int) Option {
	return func(c *ServerConfig) { c.Port = port }
}

func WithTimeout(secs int) Option {
	return func(c *ServerConfig) { c.Timeout = secs }
}

func WithTLS() Option {
	return func(c *ServerConfig) { c.TLS = true }
}

func WithMaxConn(n int) Option {
	return func(c *ServerConfig) { c.MaxConn = n }
}

// NewServer adalah factory yang menerima functional options
// Default values sudah di-set, caller hanya override yang diperlukan
func NewServer(opts ...Option) *ServerConfig {
	cfg := &ServerConfig{
		Host:    "0.0.0.0",
		Port:    8080,
		Timeout: 30,
		MaxConn: 100,
		TLS:     false,
	}
	for _, opt := range opts {
		opt(cfg)
	}
	return cfg
}

func demoFunctionalOptions() {
	fmt.Println("\n=== Functional Options (Factory) ===")

	// Server dengan semua default
	s1 := NewServer()
	fmt.Printf("  Default: %+v\n", *s1)

	// Server produksi dengan konfigurasi khusus
	s2 := NewServer(
		WithHost("api.example.com"),
		WithPort(443),
		WithTLS(),
		WithTimeout(60),
		WithMaxConn(1000),
	)
	fmt.Printf("  Produksi: %+v\n", *s2)
}

// ---- BUILDER ----

type Query struct {
	tabel  string
	kolom  []string
	where  []string
	limit  int
	offset int
}

func (q *Query) String() string {
	cols := "*"
	if len(q.kolom) > 0 {
		cols = fmt.Sprintf("%v", q.kolom)
	}
	s := fmt.Sprintf("SELECT %s FROM %s", cols, q.tabel)
	if len(q.where) > 0 {
		s += fmt.Sprintf(" WHERE %v", q.where)
	}
	if q.limit > 0 {
		s += fmt.Sprintf(" LIMIT %d", q.limit)
	}
	if q.offset > 0 {
		s += fmt.Sprintf(" OFFSET %d", q.offset)
	}
	return s
}

type QueryBuilder struct {
	q Query
}

func NewQuery(tabel string) *QueryBuilder {
	return &QueryBuilder{q: Query{tabel: tabel}}
}

func (b *QueryBuilder) Select(kolom ...string) *QueryBuilder {
	b.q.kolom = append(b.q.kolom, kolom...)
	return b // method chaining
}

func (b *QueryBuilder) Where(kondisi string) *QueryBuilder {
	b.q.where = append(b.q.where, kondisi)
	return b
}

func (b *QueryBuilder) Limit(n int) *QueryBuilder {
	b.q.limit = n
	return b
}

func (b *QueryBuilder) Offset(n int) *QueryBuilder {
	b.q.offset = n
	return b
}

func (b *QueryBuilder) Build() *Query {
	q := b.q
	return &q
}

func demoBuilder() {
	fmt.Println("\n=== Builder (Query Builder) ===")

	q1 := NewQuery("pengguna").
		Select("id", "nama", "email").
		Where("aktif = true").
		Where("umur > 18").
		Limit(10).
		Offset(20).
		Build()

	fmt.Println(" ", q1)

	q2 := NewQuery("produk").Build()
	fmt.Println(" ", q2)
}

func main() {
	demoSingleton()
	demoFunctionalOptions()
	demoBuilder()
}
