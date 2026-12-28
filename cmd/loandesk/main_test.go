package main

import (
	"strings"
	"testing"
)

func TestRunSameOutput(t *testing.T) {
	var first string
	for _, workers := range []int{1, 2, 8} {
		var out strings.Builder
		if err := run(&out, "../../books.csv", workers, 3); err != nil {
			t.Fatal(err)
		}
		if first == "" {
			first = out.String()
		} else if out.String() != first {
			t.Errorf("output differs for %d workers", workers)
		}
	}
}
