package catalog

import (
	"fmt"
	"sync"
)

type Result struct {
	ID        int
	Available bool
}

func feed(books []Book, jobs chan<- Book, done <-chan struct{}) {
	defer close(jobs)
	for _, b := range books {
		select {
		case jobs <- b:
		case <-done:
			return
		}
	}
}

func worker(jobs <-chan Book, results chan<- Result, done <-chan struct{}) {
	for b := range jobs {
		select {
		case results <- Result{ID: b.ID, Available: b.Available()}:
		case <-done:
			return
		}
	}
}

func Run(books []Book, workers int, done <-chan struct{}) <-chan Result {
	if workers < 1 {
		panic("catalog: Run needs at least 1 worker")
	}
	jobs := make(chan Book)
	results := make(chan Result)

	var wg sync.WaitGroup
	wg.Go(func() { feed(books, jobs, done) })
	for range workers {
		wg.Go(func() { worker(jobs, results, done) })
	}

	go func() {
		wg.Wait()
		close(results)
	}()
	return results
}

type Report struct {
	Records   int
	Available int
	Seen      map[int]int
}

func Collect(results <-chan Result) Report {
	report := Report{Seen: make(map[int]int)}
	for res := range results {
		report.Records++
		report.Seen[res.ID]++
		if res.Available {
			report.Available++
		}
	}
	return report
}

func (r Report) Verify(books []Book) error {
	if r.Records != len(books) {
		return fmt.Errorf("got %d results for %d books", r.Records, len(books))
	}
	for _, b := range books {
		if r.Seen[b.ID] != 1 {
			return fmt.Errorf("id %d seen %d times", b.ID, r.Seen[b.ID])
		}
	}
	if want := Sequential(books); r.Available != want {
		return fmt.Errorf("available %d, want %d", r.Available, want)
	}
	return nil
}

func WithMutex(books []Book, workers int) int {
	if workers < 1 {
		panic("catalog: WithMutex needs at least 1 worker")
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	count := 0
	for k := range workers {
		wg.Go(func() {
			for i := k; i < len(books); i += workers {
				if books[i].Available() {
					mu.Lock()
					count++
					mu.Unlock()
				}
			}
		})
	}
	wg.Wait()
	return count
}
