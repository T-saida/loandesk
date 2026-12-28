package catalog

import "sync"

type Outcome struct {
	Member string
	BookID int
	Err    error
}

func Simulate(reg *Registry, members []string, ids []int) []Outcome {
	out := make(chan Outcome)
	var wg sync.WaitGroup

	for k, member := range members {
		wg.Go(func() {
			for i := range len(ids) {
				id := ids[(k+i)%len(ids)] // member k starts at position k
				out <- Outcome{Member: member, BookID: id, Err: reg.Borrow(id, member)}
			}
		})
	}
	go func() {
		wg.Wait()
		close(out)
	}()

	var outcomes []Outcome
	for o := range out {
		outcomes = append(outcomes, o)
	}
	return outcomes
}

type Summary struct {
	Borrowed  int
	Rejected  int
	PerMember map[string]int
}

func Summarize(outcomes []Outcome) Summary {
	s := Summary{PerMember: make(map[string]int)}
	for _, o := range outcomes {
		if o.Err != nil {
			s.Rejected++
			continue
		}
		s.Borrowed++
		s.PerMember[o.Member]++
	}
	return s
}
