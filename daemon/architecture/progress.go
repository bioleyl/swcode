package architecture

import (
	"slices"
	"strings"
)

// groupRules are the analyses whose problem is a group of folders or files that use each other: the group changes as
// it is broken, one member at a time, and a smaller group is what is left of the same problem, not a new one.
var groupRules = map[string]bool{CircleRule: true, FileCircleRule: true}

// seen is what a list of problems holds, by id and, for a circle, by its members, so a problem of another list can be
// told known even when a change made its circle smaller.
type seen struct {
	ids    map[string]bool
	groups map[string][][]string
}

// seenIn is what the problems hold.
func seenIn(problems []Problem) seen {
	known := seen{ids: map[string]bool{}, groups: map[string][][]string{}}
	for _, problem := range problems {
		known.ids[problem.ID] = true
		if problem.formerID != "" {
			known.ids[problem.formerID] = true
		}
		if groupRules[problem.Rule] {
			known.groups[problem.Rule] = append(known.groups[problem.Rule], problem.places)
		}
	}
	return known
}

// holds tells whether the problem was known: its id, the id an older scan gave it, or a circle it is part of.
func (s seen) holds(problem Problem) bool {
	if s.ids[problem.ID] || (problem.formerID != "" && s.ids[problem.formerID]) {
		return true
	}
	return slices.ContainsFunc(s.groups[problem.Rule], func(group []string) bool { return containsAll(group, problem.places) })
}

// remains tells whether something of the problem is still there: its id, or a part of its circle.
func (s seen) remains(problem Problem) bool {
	if s.ids[problem.ID] {
		return true
	}
	return slices.ContainsFunc(s.groups[problem.Rule], func(group []string) bool { return containsAll(problem.places, group) })
}

// containsAll tells whether every member of part is one of whole's.
func containsAll(whole, part []string) bool {
	for _, member := range part {
		if !slices.Contains(whole, member) {
			return false
		}
	}
	return true
}

// Changes is what a change did to a list of problems: the ones it fixed, of which nothing is left, and the ones it
// brought, which were not there. A circle the change made smaller is neither.
func Changes(before, after []Problem) (fixed, brought []Problem) {
	was, now := seenIn(before), seenIn(after)
	fixed, brought = []Problem{}, []Problem{}
	for _, problem := range before {
		if !now.remains(problem) {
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

// groupOf are the members a circle's id names, and whether the id is one of a circle's.
func groupOf(id string) (string, []string, bool) {
	rule, key, named := strings.Cut(id, ":")
	if !named || !groupRules[rule] {
		return "", nil, false
	}
	return rule, strings.Split(key, "+"), true
}
