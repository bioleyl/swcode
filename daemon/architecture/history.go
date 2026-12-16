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

// historyScan is a project whose history is read: where it is, the source files it read, what each reaches, and the
// analyses the project reads.
type historyScan struct {
	host      hosts.Host
	workspace string
	files     []File
	graph     map[string][]string
	choices   Choices
}

// historyOf is what the project's git history says: the source files that keep changing in the same commit, and each
// source file with how often it changed and by how many people. graph is what each source file reaches, so a pair says
// how its files are joined. A project that is no git repository, or one whose history cannot be read, gives none of it.
func historyOf(ctx context.Context, scan historyScan) ([]Pair, []File, []Commit) {
	known := map[string]bool{}
	for _, file := range scan.files {
		known[file.Path] = true
	}
	read := readHistory(ctx, scan.host, scan.workspace, known)
	return read.pairs(scan.choices, scan.graph), withHistory(scan.files, read.files), read.commits
}

// historyRead is what the git history gave: how often each pair of source files changed together, how many commits
// each file was counted in for that, and what each file's changes say of its authors.
type historyRead struct {
	together map[[2]string]int
	paired   map[string]int
	files    map[string]fileHistory
	// commits are the commits read, the newest first, each with the project's source files it changed.
	commits []Commit
	// renamed is the name each file has now, by a name it had in the older commits still to read: a file moved keeps
	// the changes it had before.
	renamed map[string]string
}

// readHistory reads the project's git history a chunk at a time, the most recent commits first.
func readHistory(ctx context.Context, host hosts.Host, workspace string, known map[string]bool) historyRead {
	read := historyRead{together: map[[2]string]int{}, paired: map[string]int{}, files: map[string]fileHistory{}, renamed: map[string]string{}}
	historyCtx, cancel := context.WithTimeout(ctx, historyTimeout)
	defer cancel()
	for skip := 0; skip < maxCommits; skip += historyChunk {
		log := host.Run(historyCtx, fmt.Sprintf("git log --no-merges --relative --skip=%d -n %d --name-status -M --date=short --pretty=format:%%x01%%an%%x02%%h%%x02%%ad%%x02%%s", skip, historyChunk), hosts.CommandOptions{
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
		head, changed, moves := changedFiles(commit, separator)
		if head.author == "" && len(changed) == 0 {
			continue
		}
		commits++
		current := h.currentNames(changed)
		h.addCommit(head.author, current, known)
		h.commits = append(h.commits, Commit{
			Hash: head.hash, Date: head.date, Subject: head.subject,
			Files: slices.DeleteFunc(current, func(name string) bool { return !known[name] }),
		})
		h.addRenames(moves)
	}
	return commits
}

// addCommit is one commit: what it says of each file's authors, and the source files it changed together. A commit
// that changes many source files at once (a rename, a formatting pass) says nothing of which belong together, and
// counts for no pair.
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
	sources := slices.DeleteFunc(slices.Clone(changed), func(name string) bool { return !known[name] })
	if len(sources) > pairedCommitFiles {
		return
	}
	slices.Sort(sources)
	for first, one := range sources {
		h.paired[one]++
		for _, two := range sources[first+1:] {
			if dirOf(one) != dirOf(two) {
				h.together[[2]string{one, two}]++
			}
		}
	}
}

// pairs are the pairs of files in different folders that changed together often enough, and in enough of the commits
// of the one that changes less, to be worth a look, the most often first; each with the ways its files reach each other.
func (h historyRead) pairs(choices Choices, graph map[string][]string) []Pair {
	found := []Pair{}
	for key, counted := range h.together {
		of := min(h.paired[key[0]], h.paired[key[1]])
		if counted < choices.limitCount(togetherTimesLimit) || float64(counted) < choices.Limit(togetherShareLimit)*float64(of) {
			continue
		}
		found = append(found, Pair{
			One: key[0], Two: key[1], Times: counted, Of: of,
			There: pathOf(graph, key[0], key[1]), Back: pathOf(graph, key[1], key[0]),
		})
	}
	slices.SortStableFunc(found, func(a, b Pair) int {
		if more := b.Times - a.Times; more != 0 {
			return more
		}
		return strings.Compare(a.One+" "+a.Two, b.One+" "+b.Two)
	})
	if len(found) > keptPairs {
		found = found[:keptPairs]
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

// commitHead is what the git log says of a commit before its files: its author, short hash, day and subject.
type commitHead struct{ author, hash, date, subject string }

// changedFiles are the files one commit changed, by the names it left them with, what the commit is (the first line the
// git log wrote after its separator: author, hash, day and subject by \x02), and the files it moved. A line is a status,
// then one name, or the old and the new for a rename or a copy (`R087\told\tnew`).
func changedFiles(commit, separator string) (commitHead, []string, []rename) {
	lines := strings.Split(commit, "\n")
	if len(lines) == 0 {
		return commitHead{}, nil, nil
	}
	parts := strings.SplitN(strings.TrimSpace(lines[0]), "\x02", 4)
	head := commitHead{author: parts[0]}
	if len(parts) == 4 {
		head.hash, head.date, head.subject = parts[1], parts[2], parts[3]
	}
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
	return head, changed, moves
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
