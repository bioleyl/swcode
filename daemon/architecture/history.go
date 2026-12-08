package architecture

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"swcode/daemon/hosts"
)

// historyTimeout is how long the history analyses wait for the project's git history.
const historyTimeout = 20 * time.Second

// historyChunk is how many commits one git log call reads: a whole log of maxCommits files at once is more than the
// command keeps, so the history is read a chunk at a time.
const historyChunk = 25

// historyOf is what the project's git history says: the folders that change in the same commit, and each source file
// with how often it changed and by how many people. A project that is no git repository, or one whose history cannot
// be read, gives neither.
func historyOf(ctx context.Context, host hosts.Host, workspace string, folders []Folder, files []File, choices Choices) ([]Pair, []File) {
	known := map[string]bool{}
	for _, folder := range folders {
		known[folder.Path] = true
	}
	read := readHistory(ctx, host, workspace, known)
	return read.pairs(choices), withHistory(files, read.files)
}

// historyRead is what the git history gave: how often each folder pair changed together, and what each file's changes
// say of its authors.
type historyRead struct {
	times map[string]int
	seen  map[string]Pair
	files map[string]fileHistory
	// renamed is the name each file has now, by a name it had in the older commits still to read: a file moved keeps
	// the changes it had before.
	renamed map[string]string
}

// readHistory reads the project's git history a chunk at a time, the most recent commits first.
func readHistory(ctx context.Context, host hosts.Host, workspace string, known map[string]bool) historyRead {
	read := historyRead{times: map[string]int{}, seen: map[string]Pair{}, files: map[string]fileHistory{}, renamed: map[string]string{}}
	historyCtx, cancel := context.WithTimeout(ctx, historyTimeout)
	defer cancel()
	for skip := 0; skip < maxCommits; skip += historyChunk {
		log := host.Run(historyCtx, fmt.Sprintf("git log --no-merges --relative --skip=%d -n %d --name-status -M --pretty=format:%%x01%%an", skip, historyChunk), hosts.CommandOptions{
			Cwd:     workspace,
			Timeout: historyTimeout,
		})
		if log.ExitCode == nil || *log.ExitCode != 0 {
			break
		}
		if read.take(log.Output, host.Paths().Separator(), known) < historyChunk {
			break
		}
	}
	return read
}

// take adds the commits one git log call wrote, and gives how many they were.
func (h *historyRead) take(output, separator string, known map[string]bool) int {
	commits := 0
	for _, commit := range strings.Split(output, "\x01") {
		author, changed, moves := changedFiles(commit, separator)
		if author == "" && len(changed) == 0 {
			continue
		}
		commits++
		h.addCommit(author, h.currentNames(changed), known)
		h.addRenames(moves)
	}
	return commits
}

// addCommit is one commit: what it says of each file's authors, and the folder pairs it changed together.
func (h *historyRead) addCommit(author string, changed []string, known map[string]bool) {
	for _, name := range changed {
		record := h.files[name]
		record.Changes++
		if record.Authors == nil {
			record.Authors = map[string]int{}
		}
		record.Authors[author]++
		h.files[name] = record
	}
	for _, pair := range folderPairs(changedFolders(changed, known)) {
		key := pair.One + "\x00" + pair.Two
		h.times[key]++
		h.seen[key] = pair
	}
}

// pairs are the folder pairs that changed together often enough to be a problem, the most often first.
func (h historyRead) pairs(choices Choices) []Pair {
	found := []Pair{}
	for key, counted := range h.times {
		if counted < choices.limitCount(togetherTimesLimit) {
			continue
		}
		pair := h.seen[key]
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
		found = found[:listedTogether]
	}
	return found
}

// fileHistory is what the git history says of one file: how many commits changed it, and how many of them each author
// made.
type fileHistory struct {
	Changes int
	Authors map[string]int
}

// currentNames are the names the files one commit changed have now, through the renames of the newer commits.
func (h *historyRead) currentNames(changed []string) []string {
	current := make([]string, 0, len(changed))
	for _, name := range changed {
		if now, moved := h.renamed[name]; moved {
			name = now
		}
		if !slices.Contains(current, name) {
			current = append(current, name)
		}
	}
	return current
}

// addRenames remembers what one commit moved: the older commits name the file by its old name.
func (h *historyRead) addRenames(moves []rename) {
	for _, move := range moves {
		now := move.to
		if later, moved := h.renamed[now]; moved {
			now = later
		}
		h.renamed[move.from] = now
	}
}

// rename is a file one commit moved, from its old name to its new one.
type rename struct{ from, to string }

// changedFiles are the files one commit changed, by the names it left them with, the author who made it (the first
// line the git log wrote after its separator), and the files it moved. A line is a status, then one name, or the old
// and the new for a rename or a copy (`R087\told\tnew`).
func changedFiles(commit, separator string) (string, []string, []rename) {
	lines := strings.Split(commit, "\n")
	if len(lines) == 0 {
		return "", nil, nil
	}
	author := strings.TrimSpace(lines[0])
	changed := []string{}
	moves := []rename{}
	seen := map[string]bool{}
	for _, line := range lines[1:] {
		fields := strings.Split(strings.TrimSpace(line), "\t")
		name := slashes(fields[len(fields)-1], separator)
		if len(fields) == 3 && strings.HasPrefix(fields[0], "R") {
			moves = append(moves, rename{from: slashes(fields[1], separator), to: name})
		}
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		changed = append(changed, name)
	}
	return author, changed, moves
}

// changedFolders are the project's folders one commit changed, the project's root left out: what is at the root changes
// with everything, and would couple it to all of them.
func changedFolders(files []string, known map[string]bool) []string {
	changed := []string{}
	for _, name := range files {
		folder := dirOf(name)
		if folder == "" || !known[folder] || slices.Contains(changed, folder) {
			continue
		}
		changed = append(changed, folder)
	}
	return changed
}

// folderPairs are the pairs of folders among those one commit changed, each with its folders in order.
func folderPairs(folders []string) []Pair {
	pairs := []Pair{}
	for first := 0; first < len(folders); first++ {
		for second := first + 1; second < len(folders); second++ {
			pair := Pair{One: folders[first], Two: folders[second]}
			if pair.Two < pair.One {
				pair.One, pair.Two = pair.Two, pair.One
			}
			pairs = append(pairs, pair)
		}
	}
	return pairs
}

// withHistory is the files, each with what the git history says of it. A file the history does not name keeps none.
func withHistory(files []File, history map[string]fileHistory) []File {
	for index := range files {
		record, known := history[files[index].Path]
		if !known {
			continue
		}
		files[index].Changes = record.Changes
		files[index].Authors = len(record.Authors)
		files[index].TopAuthorChanges = topAuthorChanges(record.Authors)
	}
	return files
}

// topAuthorChanges is how many of a file's commits the author who made the most of them made.
func topAuthorChanges(authors map[string]int) int {
	most := 0
	for _, count := range authors {
		if count > most {
			most = count
		}
	}
	return most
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
