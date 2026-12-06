package architecture

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"swcode/daemon/hosts"
)

// historyTimeout is how long the coupling analysis waits for the project's git history.
const historyTimeout = 20 * time.Second

// together are the pairs of folders that change in the same commit again and again: they are one part, or they belong
// together. A project that is no git repository, or one whose history cannot be read, gives none.
func together(ctx context.Context, host hosts.Host, workspace string, folders []Folder) []Pair {
	known := map[string]bool{}
	for _, folder := range folders {
		known[folder.Path] = true
	}
	log := host.Run(ctx, fmt.Sprintf("git log --no-merges --relative -n %d --name-only --pretty=format:%%x01", maxCommits), hosts.CommandOptions{
		Cwd:     workspace,
		Timeout: historyTimeout,
	})
	if log.ExitCode == nil || *log.ExitCode != 0 {
		return nil
	}
	times := map[string]int{}
	seen := map[string]Pair{}
	for _, commit := range strings.Split(log.Output, "\x01") {
		changed := changedFolders(commit, host.Paths().Separator(), known)
		for first := 0; first < len(changed); first++ {
			for second := first + 1; second < len(changed); second++ {
				pair := Pair{One: changed[first], Two: changed[second]}
				if pair.Two < pair.One {
					pair.One, pair.Two = pair.Two, pair.One
				}
				key := pair.One + "\x00" + pair.Two
				times[key]++
				seen[key] = pair
			}
		}
	}
	found := []Pair{}
	for key, counted := range times {
		if counted < togetherTimes {
			continue
		}
		pair := seen[key]
		pair.Times = counted
		found = append(found, pair)
	}
	slices.SortStableFunc(found, func(a, b Pair) int {
		if more := b.Times - a.Times; more != 0 {
			return more
		}
		return strings.Compare(a.One+" "+a.Two, b.One+" "+b.Two)
	})
	if len(found) > listedTogether {
		return found[:listedTogether]
	}
	return found
}

// changedFolders are the project's folders one commit changed, the project's root left out: what is at the root changes
// with everything, and would couple it to all of them.
func changedFolders(commit, separator string, known map[string]bool) []string {
	changed := []string{}
	for _, line := range strings.Split(commit, "\n") {
		name := slashes(strings.TrimSpace(line), separator)
		if name == "" {
			continue
		}
		folder := dirOf(name)
		if folder == "" || !known[folder] || slices.Contains(changed, folder) {
			continue
		}
		changed = append(changed, folder)
	}
	return changed
}

// couplingProblems are the pairs of folders that change together and that neither reaches into the other: what changes
// in both is one thing, kept in two places.
func couplingProblems(facts Facts, _ Choices) []Problem {
	uses := usesOf(facts.Folders)
	facades := facadeFolders(facts)
	found := []Problem{}
	for _, pair := range facts.Together {
		if facades[pair.One] || facades[pair.Two] || reachesInto(uses, pair.One, pair.Two) || reachesInto(uses, pair.Two, pair.One) {
			continue
		}
		found = append(found, problem(CouplingRule, pair.One+"+"+pair.Two,
			fmt.Sprintf("%s and %s changed in the same commit %d times, and neither reaches into the other.", folderLabel(pair.One), folderLabel(pair.Two), pair.Times),
			"Read what changes in both: if it is one thing, move it into a folder of its own that both of them may use; if it is two, let each of them change on its own."))
	}
	return found
}

// reachesInto tells whether one folder reaches into the other, directly.
func reachesInto(uses map[string][]string, from, to string) bool {
	return slices.Contains(uses[from], to)
}
