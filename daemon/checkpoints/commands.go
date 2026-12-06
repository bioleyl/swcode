package checkpoints

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"swcode/daemon/hosts"
)

const (
	// treeLimit is how long looking at the workspace may take: a repository with a huge folder git does not ignore
	// is given up on, and the turn's restore point then holds what the file tools wrote, as before.
	treeLimit = 30 * time.Second
	// maxCommandFiles is how many files changed by commands one restore point keeps.
	maxCommandFiles = 500
	gitState        = "git"
	changesFolder   = "changes"
	changesList     = "list"
	// ignoredList is what git ignored when the turn started: files that were there before it, though git's first
	// look did not hold them.
	ignoredList = "ignored"
	added       = "A"
	fields      = 3
)

// treeScript writes the workspace's files as a git tree and prints its name: every file git does not ignore,
// committed or not. Its index and its objects are the session's own, in its scratch folder, so the repository's
// index, objects and refs stay as they are; nothing is printed outside a repository, or when git fails. git runs
// no monitor of the repository's choosing while it looks.
func treeScript(scratch string) string {
	state := hosts.ShellWord(scratch + "/" + gitState)
	return strings.Join([]string{
		`git rev-parse --is-inside-work-tree >/dev/null 2>&1 || exit 0`,
		`state=` + state,
		`mkdir -p "$state/objects" || exit 0`,
		// The repository's own index knows which files have not changed since git last read them: starting from
		// it, only the others are read again. The session's index then remembers its own.
		`[ -f "$state/index" ] || cp "$(git rev-parse --git-path index)" "$state/index" 2>/dev/null`,
		`objects=$(cd "$(git rev-parse --git-path objects)" 2>/dev/null && pwd) || exit 0`,
		`export GIT_INDEX_FILE="$state/index" GIT_OBJECT_DIRECTORY="$state/objects" GIT_ALTERNATE_OBJECT_DIRECTORIES="$objects"`,
		`git -c core.fsmonitor=false add -A -- . >/dev/null 2>&1 || exit 0`,
		`tree=$(git write-tree 2>/dev/null) || exit 0`,
	}, "\n")
}

// ignoredScript lists what git ignores now, a folder wholly ignored as one line, named as the changes will name them.
const ignoredScript = `git -c core.fsmonitor=false -c core.quotePath=false ls-files --others --ignored --exclude-standard --directory > "$state/` + ignoredList + `" 2>/dev/null`

// changesScript looks at the workspace again and writes, in the scratch folder, what changed since a tree: a list
// (a line per file: A for one that was not there, else M with the name of the copy of what it held), and those
// copies. Links and repositories inside the repository are left out: a restore writes files.
func changesScript(scratch, before string) string {
	out := hosts.ShellWord(scratch + "/" + gitState + "/" + changesFolder)
	return strings.Join([]string{
		treeScript(scratch),
		`out=` + out,
		`rm -rf -- "$out" && mkdir -p "$out" || exit 0`,
		`tab=$(printf '\t')`,
		`n=0`,
		// Whether a path is a line of the list, or under a folder of it (a line ending in /).
		`was_ignored() { [ -s "$state/` + ignoredList + `" ] && path="$1" awk 'BEGIN { path = ENVIRON["path"]; found = 1 } $0 == path || (substr($0, length($0)) == "/" && index(path, $0) == 1) { found = 0; exit } END { exit found }' "$state/` + ignoredList + `"; }`,
		`git -c core.quotePath=false diff --raw --no-abbrev --no-renames --relative ` + before + ` "$tree" -- . | while IFS="$tab" read -r meta path; do`,
		`  set -- $meta`,
		`  case "$1$2" in *120000*|*160000*) continue ;; esac`,
		fmt.Sprintf(`  [ "$n" -lt %d ] || break`, maxCommandFiles),
		`  if [ "$5" = A ]; then`,
		// A file git ignored at the turn's start was there before it, and is no file the turn made: the turn only
		// changed what git ignores. Listed as made, a restore would delete it.
		`    was_ignored "$path" && continue`,
		`    printf 'A\t-\t%s\n' "$path"`,
		`  else`,
		`    size=$(git cat-file -s "$3" 2>/dev/null) || continue`,
		fmt.Sprintf(`    [ "$size" -le %d ] || continue`, maxKeptBytes),
		`    git cat-file blob "$3" > "$out/$n" || continue`,
		`    printf 'M\t%s\t%s\n' "$n" "$path"`,
		`  fi`,
		`  n=$((n+1))`,
		`done > "$out/list"`,
	}, "\n")
}

// treeNow is the workspace's files as a git tree, as the script printed it: empty where there is none to have.
func (r *Recorder) run(script string) string {
	ctx, cancel := context.WithTimeout(context.Background(), treeLimit)
	defer cancel()
	result := r.host.Run(ctx, script, hosts.CommandOptions{Cwd: r.workspace, Timeout: treeLimit})
	if result.ExitCode == nil || *result.ExitCode != 0 {
		return ""
	}
	return strings.TrimSpace(result.Output)
}

// WatchCommands keeps what the turn's commands change too, in a git repository: the workspace's files are looked at
// now, while the model writes its first reply, and again when the turn ends. scratch is the session's scratch
// folder on the host. The turn's first command waits for the first look.
func (r *Recorder) WatchCommands(scratch string) {
	if r.workspace == "" || scratch == "" {
		return
	}
	r.scratch = scratch
	r.looked = make(chan struct{})
	go func() {
		defer close(r.looked)
		r.before = r.run(treeScript(scratch) + "\n" + ignoredScript + "\necho \"$tree\"")
	}()
}

// wait waits for the first look at the workspace, when the turn's commands are watched.
func (r *Recorder) wait() {
	if r.looked != nil {
		<-r.looked
	}
}

func (h recordingHost) Run(ctx context.Context, command string, options hosts.CommandOptions) hosts.CommandResult {
	h.recorder.wait()
	return h.Host.Run(ctx, command, options)
}

func (h recordingHost) StartJob(ctx context.Context, command, cwd string) (string, error) {
	h.recorder.wait()
	return h.Host.StartJob(ctx, command, cwd)
}

// keepCommandFiles adds the files the turn's commands changed to the restore point: what git says changed between
// its two looks. A file the tools wrote too is kept as git had it, which is how it was before the turn, whatever a
// command did to it before the tool's first write.
func (r *Recorder) keepCommandFiles() {
	r.wait()
	if r.before == "" {
		return
	}
	paths := r.host.Paths()
	out := paths.Join(r.scratch, gitState, changesFolder)
	r.run(changesScript(r.scratch, r.before))
	ctx, cancel := context.WithTimeout(context.Background(), treeLimit)
	defer cancel()
	defer func() { _ = r.host.RemoveFolder(context.WithoutCancel(ctx), out) }()
	list, err := r.host.ReadFile(ctx, paths.Join(out, changesList))
	if err != nil {
		return
	}
	known := map[string]int{}
	for index, file := range r.files {
		known[file.Path] = index
	}
	for _, change := range parseChanges(string(list)) {
		r.keepChange(ctx, change, known, out, paths)
	}
}

// commandChange is one file a command changed: what the restore point keeps of it, and the copy git holds under the
// changes folder.
type commandChange struct {
	kept   KeptFile
	stored string
}

// parseChanges reads git's list of what changed: the state, the copy's path, and the file, for each.
func parseChanges(list string) []commandChange {
	changes := []commandChange{}
	for _, line := range strings.Split(strings.TrimRight(list, "\n"), "\n") {
		parts := strings.SplitN(line, "\t", fields)
		if len(parts) != fields || parts[2] == "" {
			continue
		}
		changes = append(changes, commandChange{kept: KeptFile{Existed: parts[0] != added, Path: parts[2]}, stored: parts[1]})
	}
	return changes
}

// keepChange adds one change to the restore point: a file the tools wrote too is kept as git had it.
func (r *Recorder) keepChange(ctx context.Context, change commandChange, known map[string]int, out string, paths hosts.Paths) {
	index, tooled := known[change.kept.Path]
	if !tooled {
		index = len(r.files)
	}
	if change.kept.Existed && !r.storeChange(ctx, &change, index, out, paths) {
		return
	}
	if tooled && !change.kept.Existed && r.files[index].Existed {
		// The tool read the file before it wrote it: it was there, whatever git held of it.
		return
	}
	if tooled {
		r.files[index] = change.kept
		return
	}
	known[change.kept.Path] = index
	r.files = append(r.files, change.kept)
}

// storeChange keeps git's copy of a file the command changed, named after its place in the restore point.
func (r *Recorder) storeChange(ctx context.Context, change *commandChange, index int, out string, paths hosts.Paths) bool {
	data, err := r.host.ReadFile(ctx, paths.Join(out, change.stored))
	if err != nil {
		r.store.log(err)
		return false
	}
	change.kept.Stored = fmt.Sprintf(blobFormat, index)
	if err := os.MkdirAll(r.folder(), ownerOnly); err != nil {
		r.store.log(err)
		return false
	}
	if err := os.WriteFile(filepath.Join(r.folder(), change.kept.Stored), data, fileOnly); err != nil {
		r.store.log(err)
		return false
	}
	return true
}
