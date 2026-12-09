package architecture

// seen is the ids a list of problems holds, with the ids an older scan gave them.
type seen map[string]bool

// seenIn is what the problems hold.
func seenIn(problems []Problem) seen {
	known := seen{}
	for _, problem := range problems {
		known[problem.ID] = true
		if problem.formerID != "" {
			known[problem.formerID] = true
		}
	}
	return known
}

// holds tells whether the problem was known: its id, or the id an older scan gave it.
func (s seen) holds(problem Problem) bool {
	return s[problem.ID] || (problem.formerID != "" && s[problem.formerID])
}

// Changes is what a change did to a list of problems: the ones it fixed, which are gone, and the ones it brought,
// which were not there.
func Changes(before, after []Problem) (fixed, brought []Problem) {
	was, now := seenIn(before), seenIn(after)
	fixed, brought = []Problem{}, []Problem{}
	for _, problem := range before {
		if !now[problem.ID] {
			fixed = append(fixed, problem)
		}
	}
	for _, problem := range after {
		if !was.holds(problem) {
			brought = append(brought, problem)
		}
	}
	return fixed, brought
}
