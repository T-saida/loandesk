// Command loandesk runs the library loan desk.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/T-saida/loandesk/catalog"
)

func main() {
	file := flag.String("file", "books.csv", "catalog file")
	workers := flag.Int("workers", 4, "number of workers")
	members := flag.Int("members", 3, "number of members")
	flag.Parse()

	if err := run(os.Stdout, *file, *workers, *members); err != nil {
		fmt.Fprintln(os.Stderr, "loandesk:", err)
		os.Exit(1)
	}
}

func run(w io.Writer, path string, workers, members int) error {
	if workers < 1 {
		return fmt.Errorf("-workers must be at least 1, got %d", workers)
	}
	if members < 1 {
		return fmt.Errorf("-members must be at least 1, got %d", members)
	}

	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	books, err := catalog.LoadCSV(f)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	fmt.Fprintf(w, "Loaded %d books from %s\n", len(books), path)

	// three counts that must agree
	report := catalog.Collect(catalog.Run(books, workers, nil))
	if err := report.Verify(books); err != nil {
		return err
	}
	seq := catalog.Sequential(books)
	mutex := catalog.WithMutex(books, workers)
	if seq != report.Available || seq != mutex {
		return fmt.Errorf("counts disagree: %d, %d, %d", seq, report.Available, mutex)
	}
	fmt.Fprintf(w, "%-10s %d\n", "Records", report.Records)
	fmt.Fprintf(w, "%-10s %d\n", "Sequential", seq)
	fmt.Fprintf(w, "%-10s %d\n", "Channel", report.Available)
	fmt.Fprintf(w, "%-10s %d\n", "Mutex", mutex)
	fmt.Fprintln(w, "Every ID seen once: true")

	// cancelled run: take one result, cancel, drain
	done := make(chan struct{})
	results := catalog.Run(books, workers, done)
	<-results
	close(done)
	for range results {
	}
	fmt.Fprintln(w, "Cancelled run stopped")

	// simulation
	names := make([]string, members)
	for i := range names {
		names[i] = fmt.Sprintf("member-%d", i+1)
	}
	ids := make([]int, len(books))
	for i, b := range books {
		ids[i] = b.ID
	}
	reg := catalog.NewRegistry(books)
	outcomes := catalog.Simulate(reg, names, ids)
	sum := catalog.Summarize(outcomes)

	fmt.Fprintf(w, "Members %d tried %d books each\n", members, len(ids))
	fmt.Fprintf(w, "Borrowed %d, rejected %d\n", sum.Borrowed, sum.Rejected)
	fmt.Fprintf(w, "Available after simulation %d\n", reg.Available())

	for _, o := range outcomes {
		if o.Err == nil {
			if err := reg.Return(o.BookID, o.Member); err != nil {
				return err
			}
		}
	}
	fmt.Fprintf(w, "Available after returns %d\n", reg.Available())
	return nil
}
