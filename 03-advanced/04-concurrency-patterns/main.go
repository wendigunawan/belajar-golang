// Pola concurrency Go: worker pool, pipeline, fan-out/fan-in
package main

import (
	"fmt"
	"sync"
	"time"
)

// ---- WORKER POOL ----
//
//	Jobs ──► [Job Channel] ──► Worker1 ──►
//	                      ──► Worker2 ──► [Result Channel] ──► Collector
//	                      ──► Worker3 ──►

type Job struct {
	ID   int
	Data int
}

type Result struct {
	JobID  int
	Output int
}

func workerPool(ctx <-chan struct{}, jobs <-chan Job, results chan<- Result, id int) {
	for job := range jobs {
		select {
		case <-ctx:
			return
		default:
			// Simulasi kerja
			time.Sleep(5 * time.Millisecond)
			results <- Result{JobID: job.ID, Output: job.Data * job.Data}
		}
	}
}

func demoWorkerPool() {
	fmt.Println("=== Worker Pool ===")

	const numWorkers = 3
	const numJobs = 9

	jobs := make(chan Job, numJobs)
	results := make(chan Result, numJobs)
	done := make(chan struct{})

	// Jalankan N worker
	var wg sync.WaitGroup
	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			workerPool(done, jobs, results, id)
		}(i)
	}

	// Kirim semua job
	for i := 1; i <= numJobs; i++ {
		jobs <- Job{ID: i, Data: i}
	}
	close(jobs) // sinyal worker bahwa tidak ada job baru

	// Tunggu semua worker selesai, lalu close results
	go func() {
		wg.Wait()
		close(results)
	}()

	// Kumpulkan hasil
	fmt.Printf("  %d job dikerjakan oleh %d worker:\n", numJobs, numWorkers)
	for r := range results {
		fmt.Printf("    Job #%d: %d² = %d\n", r.JobID, r.JobID, r.Output)
	}
}

// ---- PIPELINE ----

func generate(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, n := range nums {
			out <- n
		}
	}()
	return out
}

func kuadrat(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			out <- n * n
		}
	}()
	return out
}

func filterGenap(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			if n%2 == 0 {
				out <- n
			}
		}
	}()
	return out
}

func demoPipeline() {
	fmt.Println("\n=== Pipeline ===")
	fmt.Println("  generate(1..9) → kuadrat → filterGenap")

	// Rantai pipeline: generate → kuadrat → filter genap
	c := generate(1, 2, 3, 4, 5, 6, 7, 8, 9)
	c = kuadrat(c)
	c = filterGenap(c)

	fmt.Print("  Hasil: ")
	for v := range c {
		fmt.Printf("%d ", v)
	}
	fmt.Println()
}

// ---- FAN-OUT / FAN-IN ----

// fanOut mendistribusikan input ke N goroutine
func fanOut(in <-chan int, n int) []<-chan int {
	channels := make([]<-chan int, n)
	for i := 0; i < n; i++ {
		out := make(chan int)
		channels[i] = out
		go func(out chan<- int) {
			defer close(out)
			for v := range in {
				// Simulasi pemrosesan
				time.Sleep(2 * time.Millisecond)
				out <- v * v
			}
		}(out)
	}
	return channels
}

// fanIn menggabungkan N channel menjadi satu output
func fanIn(channels ...<-chan int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup

	for _, ch := range channels {
		wg.Add(1)
		go func(c <-chan int) {
			defer wg.Done()
			for v := range c {
				out <- v
			}
		}(ch)
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

func demoFanOutFanIn() {
	fmt.Println("\n=== Fan-Out / Fan-In ===")
	fmt.Println("  Distribusikan 5 angka ke 3 goroutine, kumpulkan hasilnya")

	in := generate(1, 2, 3, 4, 5)
	channels := fanOut(in, 3)
	merged := fanIn(channels...)

	var hasil []int
	for v := range merged {
		hasil = append(hasil, v)
	}

	fmt.Printf("  Input: [1 2 3 4 5] → kuadrat via 3 goroutine\n")
	fmt.Printf("  Output: %v (urutan mungkin berbeda)\n", hasil)
}

func main() {
	demoWorkerPool()
	demoPipeline()
	demoFanOutFanIn()
}
