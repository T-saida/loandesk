package catalog

import (
	"errors"
	"sync"
)

var (
	ErrNotFound    = errors.New("book not found")
	ErrOnLoan      = errors.New("book is already on loan")
	ErrNotBorrowed = errors.New("book is not on loan to this member")
)

const EarlierLoan = "(earlier loan)"

// Registry records which member holds which book.
type Registry struct {
	mu    sync.Mutex     // mu protects loans
	loans map[int]string // book ID -> member who holds it
	books map[int]bool   // known IDs; never changes after NewRegistry
}

func NewRegistry(books []Book) *Registry {
	r := &Registry{
		loans: make(map[int]string),
		books: make(map[int]bool),
	}
	for _, b := range books {
		r.books[b.ID] = true
		if b.LoanDays > 0 {
			r.loans[b.ID] = EarlierLoan
		}
	}
	return r
}

func (r *Registry) Borrow(id int, member string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if !r.books[id] {
		return ErrNotFound
	}
	if _, onLoan := r.loans[id]; onLoan {
		return ErrOnLoan
	}
	r.loans[id] = member
	return nil
}

func (r *Registry) Return(id int, member string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if !r.books[id] {
		return ErrNotFound
	}
	holder, onLoan := r.loans[id]
	if !onLoan || holder != member {
		return ErrNotBorrowed
	}
	delete(r.loans, id)
	return nil
}

func (r *Registry) Holder(id int) (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	member, ok := r.loans[id]
	return member, ok
}

// Available returns the number of books not on loan.
func (r *Registry) Available() int {
	r.mu.Lock()
	defer r.mu.Unlock()

	return len(r.books) - len(r.loans)
}

func (r *Registry) Total() int {
	return len(r.books)
}
