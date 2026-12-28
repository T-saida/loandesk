package catalog

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"testing/synctest"
)

var snapshot = []Book{
	{ID: 42}, {ID: 7, LoanDays: 30}, {ID: 0},
	{ID: 18, LoanDays: 5}, {ID: 23}, {ID: 51},
}

func TestCounts(t *testing.T) {
	cases := []struct {
		name  string
		books []Book
		want  int
	}{
		{"empty", nil, 0},
		{"all available", []Book{{ID: 1}, {ID: 2}}, 2},
		{"all on loan", []Book{{ID: 1, LoanDays: 3}, {ID: 2, LoanDays: 4}}, 0},
		{"only id 0", []Book{{ID: 0}}, 1},
		{"snapshot", snapshot, 4},
	}
	for _, c := range cases {
		for _, workers := range []int{1, 2, 8} {
			t.Run(fmt.Sprintf("%s/%d", c.name, workers), func(t *testing.T) {
				report := Collect(Run(c.books, workers, nil))
				if err := report.Verify(c.books); err != nil {
					t.Fatal(err)
				}
				seq, mutex := Sequential(c.books), WithMutex(c.books, workers)
				if seq != c.want || mutex != c.want || report.Available != c.want {
					t.Fatalf("got %d %d %d, want %d", seq, mutex, report.Available, c.want)
				}
			})
		}
	}
}

func TestVerifyRejects(t *testing.T) {
	books := []Book{{ID: 1}, {ID: 2}}
	missing := Report{Records: 1, Available: 1, Seen: map[int]int{1: 1}}
	twice := Report{Records: 2, Available: 2, Seen: map[int]int{1: 2}}
	for _, r := range []Report{missing, twice} {
		if r.Verify(books) == nil {
			t.Errorf("Verify accepted %v", r.Seen)
		}
	}
}

func TestCancelWithoutReading(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		results := Run(snapshot, 2, done)
		synctest.Wait()
		close(done)
		synctest.Wait()
		select {
		case _, ok := <-results:
			if ok {
				t.Fatal("got a result after cancel")
			}
		default:
			t.Fatal("results is not closed")
		}
	})
}

func TestCancelAfterOneResult(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		results := Run(snapshot, 2, done)
		<-results
		close(done)
		for range results {
		}
	})
}

func TestRegistryErrors(t *testing.T) {
	reg := NewRegistry(snapshot)
	check := func(got, want error) {
		t.Helper()
		if !errors.Is(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	}
	check(reg.Borrow(999, "a"), ErrNotFound)
	check(reg.Borrow(7, "a"), ErrOnLoan)
	check(reg.Borrow(42, "a"), nil)
	check(reg.Borrow(42, "b"), ErrOnLoan)
	check(reg.Return(999, "a"), ErrNotFound)
	check(reg.Return(42, "b"), ErrNotBorrowed)
	check(reg.Return(0, "a"), ErrNotBorrowed)
	check(reg.Return(42, "a"), nil)
}

func TestBorrowSameBook(t *testing.T) {
	reg := NewRegistry(snapshot)
	members := make([]string, 100)
	for i := range members {
		members[i] = fmt.Sprintf("m%d", i)
	}
	sum := Summarize(Simulate(reg, members, []int{42}))
	if sum.Borrowed != 1 || sum.Rejected != 99 {
		t.Fatalf("borrowed %d, rejected %d", sum.Borrowed, sum.Rejected)
	}
}

func TestSimulate(t *testing.T) {
	ids := []int{42, 7, 0, 18, 23, 51}
	for _, n := range []int{1, 3, 8} {
		reg := NewRegistry(snapshot)
		members := make([]string, n)
		for i := range members {
			members[i] = fmt.Sprintf("m%d", i)
		}
		lent := make(map[int]bool)
		for _, o := range Simulate(reg, members, ids) {
			if o.Err != nil {
				continue
			}
			if lent[o.BookID] {
				t.Fatalf("book %d lent twice", o.BookID)
			}
			lent[o.BookID] = true
			if holder, _ := reg.Holder(o.BookID); holder != o.Member {
				t.Fatalf("book %d: holder %q, want %q", o.BookID, holder, o.Member)
			}
		}
		if len(lent) != 4 || reg.Available() != 0 {
			t.Fatalf("members %d: lent %d", n, len(lent))
		}
	}
}

func TestLoadCSV(t *testing.T) {
	const head = "id,title,loan_days\n"
	books, err := LoadCSV(strings.NewReader(head + "0,A,0\n7,B,3\n"))
	if err != nil || len(books) != 2 {
		t.Fatalf("valid input: %v, %v", books, err)
	}

	bad := []struct{ input, line string }{
		{"id,name,loan_days\n", "line 1"},
		{head + "x,A,0\n", "line 2"},
		{head + "-1,A,0\n", "line 2"},
		{head + "1,,0\n", "line 2"},
		{head + "1,A,-2\n", "line 2"},
		{head + "1,A,x\n", "line 2"},
		{head + "1,A\n", "line 2"},
		{head + "1,A,0,extra\n", "line 2"},
		{head + "7,A,0\n1,B,0\n7,C,0\n", "line 4"},
	}
	for _, c := range bad {
		_, err := LoadCSV(strings.NewReader(c.input))
		if err == nil || !strings.Contains(err.Error(), c.line) {
			t.Errorf("%q: got %v, want %s", c.input, err, c.line)
		}
	}
}
