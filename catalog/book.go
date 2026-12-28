package catalog

import (
	"encoding/csv"
	"fmt"
	"io"
	"slices"
	"strconv"
)

type Book struct {
	ID       int
	Title    string
	LoanDays int
}

func (b Book) Available() bool {
	return b.LoanDays == 0
}

func LoadCSV(r io.Reader) ([]Book, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1

	header, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("line 1: cannot read header: %w", err)
	}
	if !slices.Equal(header, []string{"id", "title", "loan_days"}) {
		return nil, fmt.Errorf("line 1: header must be id,title,loan_days")
	}

	var books []Book
	seen := make(map[int]int)

	for {
		rec, err := cr.Read()
		if err == io.EOF {
			return books, nil
		}
		if err != nil {
			return nil, err
		}
		line, _ := cr.FieldPos(0)

		if len(rec) != 3 {
			return nil, fmt.Errorf("line %d: want 3 fields, got %d", line, len(rec))
		}
		id, err := strconv.Atoi(rec[0])
		if err != nil || id < 0 {
			return nil, fmt.Errorf("line %d: bad id %q", line, rec[0])
		}
		if rec[1] == "" {
			return nil, fmt.Errorf("line %d: empty title", line)
		}
		days, err := strconv.Atoi(rec[2])
		if err != nil || days < 0 {
			return nil, fmt.Errorf("line %d: bad loan_days %q", line, rec[2])
		}
		if first, ok := seen[id]; ok {
			return nil, fmt.Errorf("line %d: duplicate id %d (first seen on line %d)", line, id, first)
		}
		seen[id] = line
		books = append(books, Book{ID: id, Title: rec[1], LoanDays: days})
	}
}

func Sequential(books []Book) int {
	count := 0
	for _, b := range books {
		if b.Available() {
			count++
		}
	}
	return count
}
