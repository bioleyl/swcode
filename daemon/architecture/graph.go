package architecture

import (
	"fmt"
	"slices"
	"strings"
)

// listedChains is how many long chains the chain analysis lists, and listedTwins how many pairs of near-twins.
const (
	listedChains = 3
	listedTwins  = 5
)

// circleProblems are the groups of folders that use each other, the largest first, each with the way out of it that
// costs the least.
func circleProblems(facts Facts, _ Choices) []Problem {
	found := []Problem{}
	for _, group := range circles(facts.Folders) {
		found = append(found, problem(CircleRule, strings.Join(group, "+"),
			fmt.Sprintf("%s use each other, so none of them can be read or changed on its own.", names(group)),
			breakCircle(group, facts.Folders)))
	}
	return found
}

// breakCircle is what could be done about a circle: the import of it that costs the least to cut, since the folder the
// others reach for the least is the one they need the least.
func breakCircle(group []string, folders []Folder) string {
	from, to, cut := cheapestCut(group, folders)
	if !cut {
		return "Move what they share into a folder of its own that each of them may use."
	}
	return fmt.Sprintf("Break one way: let %s not reach into %s, which the others use the least; or move what they share into a folder of its own that each of them may use.", folderLabel(from), folderLabel(to))
}

// cheapestCut is the import of a circle that costs the least to cut: one the folder it reaches for does not answer,
// toward the folder that reaches for the fewest of the others.
func cheapestCut(group []string, folders []Folder) (string, string, bool) {
	inside := map[string]bool{}
	for _, path := range group {
		inside[path] = true
	}
	edges := map[string][]string{}
	for _, folder := range folders {
		if !inside[folder.Path] {
			continue
		}
		for _, used := range folder.Uses {
			if inside[used] {
				edges[folder.Path] = append(edges[folder.Path], used)
			}
		}
	}
	from, to, found := "", "", false
	fewest := len(group)
	for pass := 0; pass < 2 && !found; pass++ {
		for _, one := range group {
			for _, other := range edges[one] {
				// An edge the other answers is half of a two-way circle: cutting it leaves the way back, so one
				// that only goes one way is cut first.
				if pass == 0 && slices.Contains(edges[other], one) {
					continue
				}
				if reach := len(edges[other]); !found || reach < fewest {
					from, to, fewest, found = one, other, reach, true
				}
			}
		}
	}
	return from, to, found
}

// circles are the groups of folders that use each other, the largest first: each of a group reaches into the next.
func circles(folders []Folder) [][]string { return stronglyConnected(usesOf(folders)) }

// stronglyConnected are the groups of a graph's names that reach each other, the largest first: Tarjan's algorithm,
// each name given the lowest index it can reach without leaving the group it is in.
func stronglyConnected(edges map[string][]string) [][]string {
	index := 0
	seen := map[string]int{}
	lowest := map[string]int{}
	kept := map[string]bool{}
	stack := []string{}
	found := [][]string{}
	names := make([]string, 0, len(edges))
	for name := range edges {
		names = append(names, name)
	}
	slices.Sort(names)
	var visit func(string)
	visit = func(name string) {
		seen[name], lowest[name] = index, index
		index++
		stack, kept[name] = append(stack, name), true
		for _, next := range edges[name] {
			if place, known := seen[next]; !known {
				visit(next)
				lowest[name] = min(lowest[name], lowest[next])
			} else if kept[next] {
				lowest[name] = min(lowest[name], place)
			}
		}
		if lowest[name] != seen[name] {
			return
		}
		group := []string{}
		for {
			last := stack[len(stack)-1]
			stack, kept[last] = stack[:len(stack)-1], false
			group = append(group, last)
			if last == name {
				break
			}
		}
		if len(group) > 1 {
			slices.Sort(group)
			found = append(found, group)
		}
	}
	for _, name := range names {
		if _, known := seen[name]; !known {
			visit(name)
		}
	}
	slices.SortStableFunc(found, func(a, b []string) int { return len(b) - len(a) })
	return found
}

// usesOf is what each folder reaches into, by its path.
func usesOf(folders []Folder) map[string][]string {
	uses := map[string][]string{}
	for _, folder := range folders {
		uses[folder.Path] = folder.Uses
	}
	return uses
}

// instabilityProblems are the folders many others use that reach into many of their own, so everything that uses them
// moves whenever anything they use does.
func instabilityProblems(facts Facts, choices Choices) []Problem {
	found := []Problem{}
	for _, folder := range facts.Folders {
		if !unstable(folder, choices) {
			continue
		}
		found = append(found, problem(InstabilityRule, folderLabel(folder.Path),
			fmt.Sprintf("%s is used by %d folders and reaches into %d: a change in any of them spreads through it.", folderLabel(folder.Path), len(folder.UsedBy), len(folder.Uses)),
			"Keep what the others need and let the rest go: split what it reaches into, or have those folders reach into the parts they need instead."))
	}
	return found
}

// unstable tells whether a folder many others use reaches into many of its own.
func unstable(folder Folder, choices Choices) bool {
	in, out := len(folder.UsedBy), len(folder.Uses)
	if in < choices.limitCount(unstableFanInLimit) || out == 0 {
		return false
	}
	return instabilityOf(folder) >= choices.Limit(unstableShareLimit)
}

// instabilityOf is the share of a folder's edges that leave it: a folder that uses many and is used by few is unstable.
func instabilityOf(folder Folder) float64 {
	total := len(folder.Uses) + len(folder.UsedBy)
	if total == 0 {
		return 0
	}
	return float64(len(folder.Uses)) / float64(total)
}

// stableEdge is one stable folder reaching into an unstable one, and how much more unstable the second is.
type stableEdge struct {
	from string
	to   string
	gap  float64
}

// stableProblems are the stable folders that reach into unstable ones: everything that depends on the stable folder
// moves whenever the unstable one does.
func stableProblems(facts Facts, choices Choices) []Problem {
	byPath := map[string]Folder{}
	for _, folder := range facts.Folders {
		byPath[folder.Path] = folder
	}
	found := []Problem{}
	for _, edge := range stableEdges(facts, choices) {
		from, to := byPath[edge.from], byPath[edge.to]
		found = append(found, problem(StableRule, edge.from+"->"+edge.to,
			fmt.Sprintf("%s is stable (used by %d, uses %d) but reaches into %s, which is unstable (uses %d, used by %d): a change there reaches it.", folderLabel(edge.from), len(from.UsedBy), len(from.Uses), folderLabel(edge.to), len(to.Uses), len(to.UsedBy)),
			fmt.Sprintf("Move what %s needs from %s behind a stable part of its own, or depend on an interface that hides it.", folderLabel(edge.from), folderLabel(edge.to))))
	}
	return found
}

// stableEdges are the edges from a stable folder to an unstable one, the widest gap first.
func stableEdges(facts Facts, choices Choices) []stableEdge {
	byPath := map[string]Folder{}
	for _, folder := range facts.Folders {
		byPath[folder.Path] = folder
	}
	edges := []stableEdge{}
	for _, folder := range facts.Folders {
		if len(folder.UsedBy) < choices.limitCount(unstableFanInLimit) || instabilityOf(folder) > choices.Limit(stableShareLimit) {
			continue
		}
		for _, used := range folder.Uses {
			target, known := byPath[used]
			if !known || instabilityOf(target) < choices.Limit(unstableShareLimit) {
				continue
			}
			edges = append(edges, stableEdge{from: folder.Path, to: used, gap: instabilityOf(target) - instabilityOf(folder)})
		}
	}
	slices.SortStableFunc(edges, func(a, b stableEdge) int {
		if a.gap != b.gap {
			if a.gap > b.gap {
				return -1
			}
			return 1
		}
		if from := strings.Compare(a.from, b.from); from != 0 {
			return from
		}
		return strings.Compare(a.to, b.to)
	})
	return edges
}

// hubProblems are the folders that reach into too many others; one that is unstable as well is left to that analysis,
// so the same folder is not said twice, and one that puts the others together (`composes`) is left to do it.
func hubProblems(facts Facts, choices Choices) []Problem {
	found := []Problem{}
	loaded := loadedFolders(facts)
	for _, folder := range facts.Folders {
		reach := partsReached(folder, loaded)
		if composes(folder) || unstable(folder, choices) || reach < choices.limitCount(hubFanOutLimit) {
			continue
		}
		found = append(found, problem(HubRule, folderLabel(folder.Path),
			fmt.Sprintf("%s reaches into %d folders: a change in any of them touches it.", folderLabel(folder.Path), reach),
			"Split what it reaches into by what each part of it is for, and let each part reach into the folders it needs."))
	}
	return found
}

// pageFolders are the names of the folders whose files are a frontend's pages: a page puts the parts of the app
// together, so it reaches into many of them by what it is for.
var pageFolders = map[string]bool{"pages": true, "views": true, "screens": true, "routes": true}

// composes tells whether a folder's work is to put the others together: a way into the project, or a frontend's
// pages. Reaching into many folders, and depending on a long chain of them, is then what it is for.
func composes(folder Folder) bool {
	return folder.Entry || pageFolders[folder.Path[strings.LastIndex(folder.Path, "/")+1:]]
}

// loadedFolders are the folder each folder loaded through a glob is loaded by.
func loadedFolders(facts Facts) map[string]string {
	found := map[string]string{}
	for _, folder := range facts.Folders {
		if folder.LoadedBy != "" {
			found[folder.Path] = folder.LoadedBy
		}
	}
	return found
}

// partsReached is how many parts a folder reaches into: the folders its glob loads are one set, and count once.
func partsReached(folder Folder, loaded map[string]string) int {
	reach, set := 0, false
	for _, target := range folder.Uses {
		if loaded[target] != folder.Path {
			reach++
			continue
		}
		if !set {
			reach++
			set = true
		}
	}
	return reach
}

// layerProblems are the imports that go against the order the project declares: a folder in a layer that reaches into
// one above it. A folder the order does not name is left out, and none is read before the project declares an order.
func layerProblems(facts Facts, choices Choices) []Problem {
	layers := choices.layers()
	level := map[string]int{}
	for index, layer := range layers {
		for _, folder := range layer {
			if _, named := level[folder]; !named {
				level[folder] = index
			}
		}
	}
	found := []Problem{}
	for _, folder := range facts.Folders {
		own, named := level[folder.Path]
		if !named {
			continue
		}
		for _, used := range folder.Uses {
			above, known := level[used]
			if !known || above <= own {
				continue
			}
			found = append(found, problem(LayeringRule, folder.Path+"+"+used,
				fmt.Sprintf("%s is in layer %d and reaches into %s in layer %d, above it: the order the project declares says it should not.", folderLabel(folder.Path), own+1, folderLabel(used), above+1),
				fmt.Sprintf("Move what %s needs from it into a layer below, or let %s reach into it instead.", folderLabel(folder.Path), folderLabel(used))))
		}
	}
	return found
}

// forbiddenProblems are the imports the project forbade: a folder under one side of a rule that reaches into one under
// the other. A rule names a folder or a prefix of one, so a whole area can be forbidden at once.
func forbiddenProblems(facts Facts, choices Choices) []Problem {
	rules := choices.forbidden()
	if len(rules) == 0 {
		return []Problem{}
	}
	found := []Problem{}
	for _, folder := range facts.Folders {
		for _, used := range folder.Uses {
			if !forbiddenEdge(folder.Path, used, rules) {
				continue
			}
			found = append(found, problem(ForbiddenRule, folder.Path+"->"+used,
				fmt.Sprintf("%s reaches into %s, which the project forbids.", folderLabel(folder.Path), folderLabel(used)),
				fmt.Sprintf("Remove the dependency, or move what %s needs from %s into a part both of them may use.", folderLabel(folder.Path), folderLabel(used))))
		}
	}
	return found
}

// forbiddenEdge tells whether one folder reaching into another is forbidden by one of the project's rules.
func forbiddenEdge(from, to string, rules []Forbidden) bool {
	for _, rule := range rules {
		if underFolder(from, rule.From) && underFolder(to, rule.To) {
			return true
		}
	}
	return false
}

// underFolder tells whether a folder is the one a prefix names, or one below it. The root's prefix names every folder.
func underFolder(folder, prefix string) bool {
	prefix = strings.Trim(prefix, "/")
	if prefix == "" || prefix == "." {
		return true
	}
	return folder == prefix || strings.HasPrefix(folder, prefix+"/")
}

// orphanProblems are the folders nothing reaches into and that are no way into the project: dead code, or a part with
// no way in.
func orphanProblems(facts Facts, _ Choices) []Problem {
	found := []Problem{}
	for _, folder := range facts.Folders {
		if folder.Path == "" || folder.Entry || len(folder.UsedBy) > 0 {
			continue
		}
		found = append(found, problem(OrphanRule, folder.Path,
			fmt.Sprintf("%s holds %d source files and nothing reaches into it.", folderLabel(folder.Path), folder.Files),
			"If it is not a way into the project, it is dead code: remove it, or give it the way in it is missing."))
	}
	return found
}

// chainProblems are the folders that depend on many others: what they use, and what those use in their turn. A change
// in any of those can reach them.
func chainProblems(facts Facts, choices Choices) []Problem {
	uses := usesOf(facts.Folders)
	reached := make([][]string, len(facts.Folders))
	order := make([]int, len(facts.Folders))
	for index, folder := range facts.Folders {
		reached[index] = reachOf(folder.Path, uses)
		order[index] = index
	}
	slices.SortStableFunc(order, func(a, b int) int {
		if longer := len(reached[b]) - len(reached[a]); longer != 0 {
			return longer
		}
		return strings.Compare(facts.Folders[a].Path, facts.Folders[b].Path)
	})
	found := []Problem{}
	for _, index := range order {
		folder := facts.Folders[index]
		if composes(folder) {
			continue
		}
		if len(reached[index]) < choices.limitCount(chainReachLimit) {
			break
		}
		found = append(found, problem(ChainRule, folderLabel(folder.Path),
			fmt.Sprintf("%s depends, through what it uses and what those use, on %d folders: %s. A change in any of them can reach it.", folderLabel(folder.Path), len(reached[index]), listOf(reached[index], 4)),
			"Keep what it needs to the nearest of them, and let what it does not need be reached for by the folders that use it."))
	}
	return found
}

// reachOf is every folder start depends on, through what it uses and what those use, itself left out.
func reachOf(start string, uses map[string][]string) []string {
	seen := map[string]bool{start: true}
	queue := []string{start}
	found := []string{}
	for len(queue) > 0 {
		for _, next := range uses[queue[0]] {
			if seen[next] {
				continue
			}
			seen[next] = true
			found = append(found, next)
			queue = append(queue, next)
		}
		queue = queue[1:]
	}
	slices.Sort(found)
	return found
}

// listOf is the first of a list, as one sentence, the rest counted.
func listOf(names []string, most int) string {
	shown := names
	rest := ""
	if len(names) > most {
		shown, rest = names[:most], fmt.Sprintf(" and %d more", len(names)-most)
	}
	return strings.Join(shown, ", ") + rest
}

// twinProblems are the pairs of folders that reach into, and are reached by, almost the same folders: one of them, or
// both, could go.
func twinProblems(facts Facts, choices Choices) []Problem {
	found := []Problem{}
	facades := facadeFolders(facts)
	share, edges := choices.Limit(twinShareLimit), choices.limitCount(twinEdgesLimit)
	for first := 0; first < len(facts.Folders); first++ {
		for second := first + 1; second < len(facts.Folders); second++ {
			one, two := facts.Folders[first], facts.Folders[second]
			if siblingsOfFacade(one, two, facades) || loadedTogether(one, two) || !twins(one, two, share, edges) {
				continue
			}
			found = append(found, problem(TwinRule, one.Path+"+"+two.Path,
				fmt.Sprintf("%s and %s reach into, and are reached by, almost the same folders.", folderLabel(one.Path), folderLabel(two.Path)),
				"Read what each of them is for: if it is the same thing, keep one of them and let the folders around use it."))
		}
	}
	return found
}

// facadeFolders are the folders that only re-export others, and the ways in, which gather the project's parts for
// whoever uses it (a package's index): their subfolders are not twins just because the facade uses them both.
func facadeFolders(facts Facts) map[string]bool {
	found := map[string]bool{}
	for _, folder := range facts.Folders {
		if folder.Facade || folder.Entry {
			found[folder.Path] = true
		}
	}
	return found
}

// loadedTogether tells whether one glob loads both folders and nothing else uses them: they are the parts of one set,
// such as the pages of a site, alike by design.
func loadedTogether(one, two Folder) bool {
	return one.LoadedBy != "" && one.LoadedBy == two.LoadedBy &&
		slices.Equal(one.UsedBy, []string{one.LoadedBy}) && slices.Equal(two.UsedBy, []string{two.LoadedBy})
}

// siblingsOfFacade tells whether one facade is the only user of both folders.
func siblingsOfFacade(one, two Folder, facades map[string]bool) bool {
	return len(one.UsedBy) == 1 && len(two.UsedBy) == 1 && one.UsedBy[0] == two.UsedBy[0] && facades[one.UsedBy[0]]
}

// twins tells whether two folders reach into, and are reached by, almost the same folders.
func twins(one, two Folder, share float64, edges int) bool {
	if len(one.Uses)+len(one.UsedBy) < edges || len(two.Uses)+len(two.UsedBy) < edges {
		return false
	}
	return alike(one.Uses, two.Uses, share) && alike(one.UsedBy, two.UsedBy, share)
}

// alike tells whether two lists of folders are almost the same: one that uses the other has a different list from
// it, which is what tells a layer from a twin.
func alike(first, second []string, share float64) bool {
	a, b := folderSet(first), folderSet(second)
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	shared := 0
	for path := range a {
		if b[path] {
			shared++
		}
	}
	return float64(shared)/float64(len(a)+len(b)-shared) >= share
}

func folderSet(paths []string) map[string]bool {
	found := map[string]bool{}
	for _, path := range paths {
		found[path] = true
	}
	return found
}

// sizeProblems are the folders that hold a lot of source: a part that is really several.
func sizeProblems(facts Facts, choices Choices) []Problem {
	found := []Problem{}
	for _, folder := range facts.Folders {
		if folder.Lines < choices.limitCount(bigFolderLinesLimit) {
			continue
		}
		found = append(found, problem(SizeRule, folderLabel(folder.Path),
			fmt.Sprintf("%s holds %d source files and %d lines: a part that is really several.", folderLabel(folder.Path), folder.Files, folder.Lines),
			"Split it by what each of its parts is for, and let the folders around it use the part they need."))
	}
	return found
}

// untestedProblems are the folders that hold source files and no test of their own.
func untestedProblems(facts Facts, choices Choices) []Problem {
	found := []Problem{}
	for _, folder := range facts.Folders {
		if folder.Files < choices.limitCount(untestedFilesLimit) || folder.Entry || folder.UI || folder.Facade || folder.Tested || folder.Tests > 0 {
			continue
		}
		found = append(found, problem(UntestedRule, folderLabel(folder.Path),
			fmt.Sprintf("%s holds %d source files and no test of its own.", folderLabel(folder.Path), folder.Files),
			"Test it from beside the code it holds, the way the project's own tests are written: what the folder does is then read by a test that moves with it."))
	}
	return found
}
