package architecture

import (
	"fmt"
	"slices"
	"strings"
)

// couplingProblems are the pairs of source files, in different folders, that keep changing in the same commit, unless
// one of them only reaches the other: a change going down to what a file uses is how code is built, and says nothing.
// What is left are two files that use each other, a circle every change across it pays for, and two that are not
// joined at all: the same thing likely written in both. The history finds the problem; the imports only explain it.
func couplingProblems(facts Facts, _ Choices) []Problem {
	found := []Problem{}
	for _, pair := range facts.Together {
		if (pair.There == nil) != (pair.Back == nil) {
			continue
		}
		found = append(found, couplingProblem(pair))
	}
	return found
}

// couplingProblem is one pair as the report tells it: joined both ways, with the two paths, or not joined at all.
func couplingProblem(pair Pair) Problem {
	one, two := quote(pair.One), quote(pair.Two)
	key := pair.One + "+" + pair.Two
	together := fmt.Sprintf("%s and %s changed in the same commit %d times (%s)", one, two, pair.Times, shareOf(pair))
	if pair.There == nil {
		return problem(CouplingRule, key,
			together+", and neither uses the other: the same thing is likely written in both.",
			"Read what changes in both: if it is one thing, keep it in one place both may use, or make one from the other; if it is two, let each change on its own. If it must be written twice (two languages, a contract), accept it with why.")
	}
	return problem(CouplingRule, key,
		fmt.Sprintf("%s, and use each other: %s, and back %s.", together, pathLine(pair.There), pathLine(pair.Back)),
		"Find the way that should not be there (codehealth with this id lists the imports of each step), and move what it reaches for into a file both may use, or have it handed to the code that needs it. Do not copy a declaration to avoid an import.")
}

// shareOf is how much of the commits of the file that changes less changed the other too, as a sentence says it.
func shareOf(pair Pair) string {
	if pair.Of == 0 {
		return "every time"
	}
	return fmt.Sprintf("%d of the %d commits of the one that changes less", pair.Times, pair.Of)
}

// pathOf is the shortest way from one file or folder to another through what each reaches, both ends included; nil
// when there is none.
func pathOf(graph map[string][]string, from, to string) []string {
	cameFrom := map[string]string{from: from}
	queue := []string{from}
	for len(queue) > 0 {
		at := queue[0]
		queue = queue[1:]
		for _, next := range graph[at] {
			if _, seen := cameFrom[next]; seen {
				continue
			}
			cameFrom[next] = at
			if next == to {
				return walkBack(cameFrom, from, to)
			}
			queue = append(queue, next)
		}
	}
	return nil
}

// walkBack is the path a search found, from its start to where it ended.
func walkBack(cameFrom map[string]string, from, to string) []string {
	path := []string{to}
	for at := to; at != from; {
		at = cameFrom[at]
		path = append(path, at)
	}
	slices.Reverse(path)
	return path
}

// pathLine is a path as a sentence writes it.
func pathLine(path []string) string {
	named := make([]string, len(path))
	for index, name := range path {
		named[index] = folderLabel(name)
	}
	return strings.Join(named, " → ")
}
