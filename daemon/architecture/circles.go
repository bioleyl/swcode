package architecture

import (
	"fmt"
	"slices"
	"strings"
)

// maxBreakTrials is how many of a circle's imports are each tried out, to find the one whose removal breaks it the
// most; a larger circle is told without one.
const maxBreakTrials = 400

// namedCircleFiles is how many of a circle's files its sentence names before it counts the rest.
const namedCircleFiles = 3

// FileCircle is a group of files that use each other, directly or through the others: none can be read, changed or
// tested without all the others and what they use. The imports of types count: a type written from another file's
// code ties the two as surely as a call.
type FileCircle struct {
	// Files are the circle's files, sorted.
	Files []string `json:"files"`
	// Loads is how many of the project's files reading any one of them reaches: the circle and what it uses.
	Loads int `json:"loads"`
	// AtLoad is how many of its files load each other as they load, through imports that run code: a circle that
	// breaks a program when it starts. 0 when the circle closes only through types or modules loaded later.
	AtLoad int `json:"atLoad,omitempty"`
	// Break is the import, from one file of the circle to another, whose removal leaves the smallest circle; empty
	// when the circle was too large to try.
	Break []string `json:"break,omitempty"`
	// Left is how many files are still in one circle once Break is gone: 0 when nothing is.
	Left int `json:"left,omitempty"`
}

// ownGraph is the edges of one of the scan's file graphs between the project's own files: test code and generated
// files left out.
func (s *scanState) ownGraph(edges map[string][]string, support map[string]bool) map[string][]string {
	own := func(name string) bool { return s.fileSeen[name] && !support[dirOf(name)] }
	graph := map[string][]string{}
	for from, targets := range edges {
		if !own(from) {
			continue
		}
		for _, target := range targets {
			if own(target) {
				graph[from] = append(graph[from], target)
			}
		}
		slices.Sort(graph[from])
	}
	return graph
}

// fileCircles are the circles of the graph of what each file uses, the ones that reach the most first; loads is the
// graph of what runs at load, which tells how much of each circle runs at load too.
func fileCircles(graph, loads map[string][]string) []FileCircle {
	circles := []FileCircle{}
	for _, files := range stronglyConnected(graph, nil) {
		circle := FileCircle{Files: files, Loads: len(reachedFrom(graph, files)), AtLoad: atLoad(loads, files)}
		circle.Break, circle.Left = cheapestBreak(graph, files)
		circles = append(circles, circle)
	}
	slices.SortStableFunc(circles, func(a, b FileCircle) int {
		if loads := b.Loads - a.Loads; loads != 0 {
			return loads
		}
		if size := len(b.Files) - len(a.Files); size != 0 {
			return size
		}
		return strings.Compare(a.Files[0], b.Files[0])
	})
	return circles
}

// atLoad is how many of a circle's files are in a circle of the load graph too.
func atLoad(loads map[string][]string, files []string) int {
	within := map[string]bool{}
	for _, file := range files {
		within[file] = true
	}
	count := 0
	for _, group := range stronglyConnected(loads, within) {
		count += len(group)
	}
	return count
}

// stronglyConnected are the groups of two files or more that reach each other (Tarjan's), each sorted; within, when
// set, keeps the walk to those files, and skip leaves one edge out.
func stronglyConnected(graph map[string][]string, within map[string]bool, skip ...string) [][]string {
	walk := tarjan{graph: graph, within: within, index: map[string]int{}, low: map[string]int{}, onStack: map[string]bool{}}
	if len(skip) == 2 {
		walk.skipFrom, walk.skipTo = skip[0], skip[1]
	}
	nodes := make([]string, 0, len(graph))
	for node := range graph {
		if within == nil || within[node] {
			nodes = append(nodes, node)
		}
	}
	slices.Sort(nodes)
	for _, node := range nodes {
		if _, seen := walk.index[node]; !seen {
			walk.visit(node)
		}
	}
	return walk.groups
}

type tarjan struct {
	graph            map[string][]string
	within           map[string]bool
	skipFrom, skipTo string
	index, low       map[string]int
	onStack          map[string]bool
	stack            []string
	next             int
	groups           [][]string
}

func (t *tarjan) visit(node string) {
	t.index[node], t.low[node] = t.next, t.next
	t.next++
	t.stack = append(t.stack, node)
	t.onStack[node] = true
	for _, target := range t.graph[node] {
		if (t.within != nil && !t.within[target]) || (node == t.skipFrom && target == t.skipTo) {
			continue
		}
		if _, seen := t.index[target]; !seen {
			t.visit(target)
			t.low[node] = min(t.low[node], t.low[target])
		} else if t.onStack[target] {
			t.low[node] = min(t.low[node], t.index[target])
		}
	}
	if t.low[node] != t.index[node] {
		return
	}
	group := []string{}
	for {
		top := t.stack[len(t.stack)-1]
		t.stack = t.stack[:len(t.stack)-1]
		t.onStack[top] = false
		group = append(group, top)
		if top == node {
			break
		}
	}
	if len(group) > 1 {
		slices.Sort(group)
		t.groups = append(t.groups, group)
	}
}

// reachedFrom are the files loading any of the given ones loads, those included.
func reachedFrom(graph map[string][]string, files []string) map[string]bool {
	reached := map[string]bool{}
	queue := slices.Clone(files)
	for _, file := range files {
		reached[file] = true
	}
	for len(queue) > 0 {
		file := queue[0]
		queue = queue[1:]
		for _, target := range graph[file] {
			if !reached[target] {
				reached[target] = true
				queue = append(queue, target)
			}
		}
	}
	return reached
}

// cheapestBreak is the import within a circle whose removal leaves the smallest circle of its files, and how many
// files that circle still holds (0: none is left). Nothing is tried for a circle with too many imports.
func cheapestBreak(graph map[string][]string, files []string) ([]string, int) {
	within := map[string]bool{}
	for _, file := range files {
		within[file] = true
	}
	edges := [][2]string{}
	for _, from := range files {
		for _, to := range graph[from] {
			if within[to] {
				edges = append(edges, [2]string{from, to})
			}
		}
	}
	if len(edges) > maxBreakTrials {
		return nil, 0
	}
	best, left := []string(nil), len(files)+1
	for _, edge := range edges {
		largest := 0
		for _, group := range stronglyConnected(graph, within, edge[0], edge[1]) {
			largest = max(largest, len(group))
		}
		if largest < left {
			best, left = []string{edge[0], edge[1]}, largest
		}
	}
	return best, left
}

// fileCircleProblems are the circles of files that load each other.
func fileCircleProblems(facts Facts, _ Choices) []Problem {
	found := []Problem{}
	for _, circle := range facts.FileCircles {
		found = append(found, circleProblem(circle))
	}
	return found
}

func circleProblem(circle FileCircle) Problem {
	said := fmt.Sprintf("%s use each other: none of the %d can be read, changed or tested without the others", circleNames(circle.Files), len(circle.Files))
	if extra := circle.Loads - len(circle.Files); extra > 0 {
		said += fmt.Sprintf(", and reading any one of them reaches %d more files", extra)
	}
	switch {
	case circle.AtLoad == len(circle.Files):
		said += "; they load each other as they load, too"
	case circle.AtLoad > 0:
		said += fmt.Sprintf("; %d of them load each other as they load, too", circle.AtLoad)
	}
	suggest := "Break it where one file reaches back: " + breakWays
	if len(circle.Break) == 2 {
		suggest = fmt.Sprintf("Break it at %s importing %s: ", quote(circle.Break[0]), quote(circle.Break[1]))
		if circle.Left == 0 {
			suggest += "without that import, no circle is left. "
		} else {
			suggest += fmt.Sprintf("without that import, the largest circle left holds %d files. ", circle.Left)
		}
		suggest += strings.ToUpper(breakWays[:1]) + breakWays[1:]
	}
	found := problem(FileCircleRule, circle.Files[0], said+".", suggest)
	found.places = slices.Clone(circle.Files)
	return found
}

// breakWays are the ways one import of a circle goes: what it is said with.
const breakWays = "move what it takes into a file both may use; when it takes a type written from the other's code (typeof), declare the type on its own and let the code follow it; or load the other later where it is only needed then."

// circleNames names a circle's first files and counts the rest.
func circleNames(files []string) string {
	named := []string{}
	for _, file := range files[:min(len(files), namedCircleFiles)] {
		named = append(named, quote(file))
	}
	if more := len(files) - len(named); more > 0 {
		return fmt.Sprintf("%s and %d more files", strings.Join(named, ", "), more)
	}
	if len(named) == 2 {
		return named[0] + " and " + named[1]
	}
	return strings.Join(named[:len(named)-1], ", ") + " and " + named[len(named)-1]
}
