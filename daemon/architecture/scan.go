package architecture

import (
	"context"
	"crypto/sha256"
	"maps"
	"path"
	"runtime"
	"slices"
	"strings"
	"sync"

	"swcode/daemon/hosts"
)

// maxFiles is how many files one scan lists: past it the report says it stopped short.
const maxFiles = 5000

// maxFileBytes is how big a source file may be to be read.
const maxFileBytes = 512_000

// extensions are the source files the scan reads, in the order it tries them to find what an import names: the Go
// and script ones first, since their files reach each other by path.
var extensions = []string{
	".go", ".js", ".jsx", ".mjs", ".cjs", ".ts", ".tsx",
	".py", ".rs", ".java", ".c", ".h", ".cc", ".cpp", ".cxx", ".hpp", ".hh", ".hxx", ".cs", ".rb", ".php",
}

// ScanOptions is what a scan reads: the project's folder, where go.mod and the git history are, and the thresholds
// the project changed. Folder is the project's own or one of its subfolders.
type ScanOptions struct {
	Workspace string
	Folder    string
	Choices   Choices
}

// Scan reads the source files under its folder and builds the facts the analyses read: the graph of what reaches into
// what, what each folder holds, the functions that decide the most, and the files that change together. Test files are left out, and so are the helpers they import (a Go file importing `testing`) and the
// folders only such helpers use: a test's reach is not the project's structure.
func Scan(ctx context.Context, host hosts.Host, options ScanOptions) (Facts, error) {
	prefix := modulePrefix(ctx, host, options.Workspace)
	read, err := sourceFiles(ctx, host, options.Folder)
	if err != nil {
		return Facts{}, err
	}
	state := newScanState(read, prefix, options.Choices)
	state.packaged = packageEntries(ctx, host, options.Folder, read.files)
	for name := range manifestEntries(ctx, host, read.manifests, read.files) {
		state.packaged[name] = true
	}
	sources := parseAll(ctx, host, fileParse{texts: read.files, names: read.order, choices: options.Choices})
	for _, name := range read.order {
		state.read(name, sources[name])
	}
	state.readTests(parseAll(ctx, host, fileParse{
		texts: read.testFiles, names: slices.Sorted(maps.Keys(read.testFiles)), choices: options.Choices,
	}))
	state.markTestFiles()
	support := state.removeTestSupport()
	state.facts.Folders = foldersOf(folderFacts{
		uses: state.uses, holds: state.holds, files: state.files, lines: state.lines, tests: read.tests, entries: state.entries,
	})
	state.facts.Functions = functionsToKeep(state.functions)
	state.facts.Files = filesOf(state.fileSeen, state.filePoints, support)
	state.facts.Clones = cloneGroups(state.clones)
	state.facts.FileCircles = fileCircles(state.ownGraph(state.fileUses, support), state.ownGraph(state.loadUses, support))
	if options.Folder == options.Workspace {
		graph := fileGraph(state.facts.Imports, state.facts.Files)
		state.facts.Together, state.facts.Files, state.facts.Commits = historyOf(ctx, historyScan{
			host: host, workspace: options.Workspace, files: state.facts.Files, graph: graph, choices: options.Choices,
		})
	}
	state.markUntested(state.facts.Files, read.tests)
	state.facts.Files = filesWorthKeeping(state.facts.Files)
	state.facts.Sources = slices.Clone(read.order)
	state.facts.Module = prefix
	return state.facts, nil
}

// sourceRead is the source files a scan reads, the test files it counts, whether there were more than it reads, and
// the order the files are read in.
type sourceRead struct {
	files     map[string]string
	testFiles map[string]string
	tests     map[string]int
	order     []string
	stopped   bool
	// manifests are the Android manifests found beside the sources, by their path on the host and in the project.
	manifests map[string]string
}

// sourceFiles lists the project's source files under folder: the ones that make its structure, and its test files.
func sourceFiles(ctx context.Context, host hosts.Host, folder string) (sourceRead, error) {
	listed, err := host.ListFiles(ctx, folder, "**/*", maxFiles+1)
	if err != nil {
		return sourceRead{}, err
	}
	stopped := len(listed) > maxFiles
	if stopped {
		listed = listed[:maxFiles]
	}
	paths := host.Paths()
	read := sourceRead{
		files: map[string]string{}, testFiles: map[string]string{}, tests: map[string]int{}, stopped: stopped,
		manifests: map[string]string{},
	}
	tasks := taskFolders(listed, paths, folder)
	for _, file := range listed {
		name := slashes(paths.Rel(folder, file), paths.Separator())
		if path.Base(name) == androidManifest {
			read.manifests[name] = file
			continue
		}
		if !sourceLanguage(name) {
			continue
		}
		if taskFiles(name, tasks) {
			continue
		}
		if isTest(name) {
			read.testFiles[name] = file
			read.tests[dirOf(name)]++
			continue
		}
		read.files[name] = file
		read.order = append(read.order, name)
	}
	slices.Sort(read.order)
	return read, nil
}

// taskFolders are the folders that hold a task.json: the data of a task, which is no part of the project's code.
func taskFolders(listed []string, paths hosts.Paths, folder string) map[string]bool {
	tasks := map[string]bool{}
	for _, file := range listed {
		name := slashes(paths.Rel(folder, file), paths.Separator())
		if path.Base(name) == "task.json" {
			tasks[path.Dir(name)] = true
		}
	}
	return tasks
}

// taskFiles tells whether a file is inside a task's files folder: the starting code a task gives its agent.
func taskFiles(name string, tasks map[string]bool) bool {
	for task := range tasks {
		prefix := task + "/files/"
		if task == "." {
			prefix = "files/"
		}
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

// scanState is what one scan reads while it walks the files: what each folder holds, what reaches into what, and what
// the analyses read beyond the graph.
type scanState struct {
	facts     Facts
	scanned   map[string]string
	testFiles map[string]string
	prefix    string
	holds     map[string]bool
	files     map[string]int
	lines     map[string]int
	entries   map[string]bool
	// packaged are the files the folder's package.json gives apps: ways in, though nothing imports them.
	packaged map[string]bool
	uses     map[string]map[string]bool
	fileUses map[string][]string
	// loadUses are the files each file loads as it loads: types alone and modules loaded later left out.
	loadUses     map[string][]string
	testFileUses map[string]bool
	normalFiles  map[string][]string
	functions    []Function
	fileSeen     map[string]bool
	filePoints   map[string]int
	clones       map[[sha256.Size]byte][]CloneCopy
	supportUses  map[string]bool
	supportSeen  map[string]bool
	normal       map[string]bool
	choices      Choices
}

func newScanState(read sourceRead, prefix string, choices Choices) *scanState {
	return &scanState{
		facts:        Facts{Read: map[string]int{}, Stopped: read.stopped},
		scanned:      read.files,
		testFiles:    read.testFiles,
		prefix:       prefix,
		holds:        map[string]bool{},
		files:        map[string]int{},
		lines:        map[string]int{},
		entries:      map[string]bool{},
		uses:         map[string]map[string]bool{},
		fileUses:     map[string][]string{},
		loadUses:     map[string][]string{},
		testFileUses: map[string]bool{},
		normalFiles:  map[string][]string{},
		fileSeen:     map[string]bool{},
		filePoints:   map[string]int{},
		clones:       map[[sha256.Size]byte][]CloneCopy{},
		supportUses:  map[string]bool{},
		supportSeen:  map[string]bool{},
		normal:       map[string]bool{},
		choices:      choices,
	}
}

// parsedFile is one file as its grammar read it, with its text; missing when it could not be read or was too big.
type parsedFile struct {
	text    string
	read    fileRead
	missing bool
}

// fileParse is what a scan parses in one go: the files' texts by name, the names in the listing's order, and the
// analyses the project reads.
type fileParse struct {
	texts   map[string]string
	names   []string
	choices Choices
}

// parseAll reads the files in one go where the host can (a WSL or SSH host, where each read was a round trip), and
// parses them on every core: the grammars are most of a scan's time, and reading 2,300 files one by one over WSL
// took 21 s. The results are applied in the listing's order afterwards, so a scan stays the same from run to run.
func parseAll(ctx context.Context, host hosts.Host, parse fileParse) map[string]parsedFile {
	paths := make([]string, len(parse.names))
	for index, name := range parse.names {
		paths[index] = parse.texts[name]
	}
	texts := hosts.ReadFiles(ctx, host, paths, maxFileBytes)
	parsed := make([]parsedFile, len(parse.names))
	next := make(chan int)
	var workers sync.WaitGroup
	for range max(1, runtime.GOMAXPROCS(0)) {
		workers.Go(func() {
			for index := range next {
				text, read := texts[paths[index]]
				if !read {
					parsed[index] = parsedFile{missing: true}
					continue
				}
				parsed[index] = parsedFile{text: string(text), read: readTree(parse.names[index], string(text), parse.choices)}
			}
		})
	}
	for index := range parse.names {
		next <- index
	}
	close(next)
	workers.Wait()
	byName := make(map[string]parsedFile, len(parse.names))
	for index, name := range parse.names {
		byName[name] = parsed[index]
	}
	return byName
}

// read is one source file: what its folder holds, what it reaches into, and what its functions decide.
func (s *scanState) read(name string, file parsedFile) {
	own := dirOf(name)
	s.holds[own] = true
	s.facts.Read[languageLabel(readLanguage(name))]++
	if file.missing {
		s.files[own]++
		s.facts.Skipped++
		return
	}
	text, found := file.text, file.read
	imports, entry, declared := expandGlobs(own, found.imports, s.scanned), found.entry, found.functions
	if generatedFile(name, text) {
		return
	}
	if testCode(imports) {
		s.supportSeen[own] = true
		s.markSupportUses(own, imports)
		return
	}
	s.normal[own] = true
	s.normalFiles[own] = append(s.normalFiles[own], name)
	s.files[own]++
	lines := codeLines(text)
	s.lines[own] += lines
	s.fileSeen[name] = true
	for _, function := range declared {
		s.filePoints[name] += function.Points
	}
	s.entries[own] = s.entries[own] || entry || isEntryFile(name) || s.packaged[name]
	s.addFunctions(name, declared)
	s.addClones(name, declared)
	s.addUses(sourceUses{name: name, own: own, imports: imports, text: text, loaded: found.loaded})
	s.addLoads(name, own, found.loaded)
}

// addLoads keeps the files one file loads as it loads: what a circle of files runs through.
func (s *scanState) addLoads(name, own string, loaded map[string]bool) {
	for spec := range loaded {
		if file := resolveFile(own, spec, s.prefix, s.scanned); file != "" && file != name && !slices.Contains(s.loadUses[name], file) {
			s.loadUses[name] = append(s.loadUses[name], file)
		}
	}
}

// readTests reads what the tests reach: the files only they use.
func (s *scanState) readTests(tests map[string]parsedFile) {
	for name, file := range tests {
		if file.missing {
			continue
		}
		imports := file.read.imports
		if strings.HasSuffix(name, ".go") {
			continue
		}
		own := dirOf(name)
		for _, spec := range expandGlobs(own, imports, s.scanned) {
			if target := resolveFile(own, spec, s.prefix, s.scanned); target != "" && target != name {
				s.testFileUses[target] = true
			}
		}
	}
}

// markTestFiles drops the folders whose files are all test code: the tests', the helpers they import, and what those
// helpers import in their turn.
func (s *scanState) markTestFiles() {
	support := supportFiles(s.fileUses, s.testFileUses, s.wayIn)
	for folder, files := range s.normalFiles {
		if slices.ContainsFunc(files, func(name string) bool { return !support[name] }) {
			s.normal[folder] = true
			continue
		}
		delete(s.normal, folder)
		s.supportSeen[folder] = true
	}
	// A script folder that holds tests and nothing of the project reaches into is the tests' own: its scripts are theirs too.
	for folder := range s.holds {
		if s.entries[folder] || !s.folderHasScriptTest(folder) || s.folderUsed(folder) {
			continue
		}
		delete(s.normal, folder)
		s.supportSeen[folder] = true
	}
}

// markUntested marks the files no test reaches: a Go file whose folder holds no test, a script no test file loads,
// directly or through the files it uses. A file of another language is left unmarked: nothing tells.
func (s *scanState) markUntested(files []File, tests map[string]int) {
	reached := map[string]bool{}
	queue := []string{}
	for file := range s.testFileUses {
		reached[file] = true
		queue = append(queue, file)
	}
	for len(queue) > 0 {
		file := queue[0]
		queue = queue[1:]
		for _, target := range s.fileUses[file] {
			if !reached[target] {
				reached[target] = true
				queue = append(queue, target)
			}
		}
	}
	for index, file := range files {
		switch {
		case strings.HasSuffix(file.Path, ".go"):
			files[index].Untested = tests[dirOf(file.Path)] == 0
		case scriptFile(file.Path):
			files[index].Untested = !reached[file.Path]
		}
	}
}

// scriptFile tells whether a file is JavaScript or TypeScript, whose tests the scan follows by their imports.
func scriptFile(name string) bool {
	return scriptLanguages[readLanguage(name)]
}

// wayIn tells whether a file is a way into the project: a test importing it leaves it the project's, not the test's.
func (s *scanState) wayIn(name string) bool { return s.packaged[name] || isEntryFile(name) }

func (s *scanState) folderHasScriptTest(folder string) bool {
	for name := range s.testFiles {
		if dirOf(name) == folder && !strings.HasSuffix(name, ".go") {
			return true
		}
	}
	return false
}

func (s *scanState) folderUsed(folder string) bool {
	for _, targets := range s.uses {
		if targets[folder] {
			return true
		}
	}
	return false
}

// supportFiles is the files test code alone reaches: those a test file imports, and what those import in their turn.
func supportFiles(fileUses map[string][]string, testFiles map[string]bool, wayIn func(string) bool) map[string]bool {
	users := map[string][]string{}
	for file, targets := range fileUses {
		for _, target := range targets {
			users[target] = append(users[target], file)
		}
	}
	candidates := map[string]bool{}
	for file := range testFiles {
		candidates[file] = true
	}
	support := map[string]bool{}
	for changed := true; changed; {
		changed = false
		for file := range candidates {
			if support[file] || wayIn(file) || !onlySupportFiles(users[file], support) {
				continue
			}
			support[file] = true
			changed = true
			for _, target := range fileUses[file] {
				candidates[target] = true
			}
		}
	}
	return support
}

// onlySupportFiles tells whether every user of a file is test code, which leaves no part of the project using it.
func onlySupportFiles(users []string, support map[string]bool) bool {
	for _, user := range users {
		if !support[user] {
			return false
		}
	}
	return true
}

// markSupportUses is what test code reaches into: a folder it alone uses is not part of the structure.
func (s *scanState) markSupportUses(own string, imports []string) {
	for _, spec := range imports {
		if target := resolve(own, spec, s.prefix, s.scanned); target != "" && target != own {
			s.supportUses[target] = true
		}
	}
}

func (s *scanState) addFunctions(name string, declared []functionRead) {
	s.functions = append(s.functions, functionsWorthALook(name, declared, s.choices)...)
}

// functionsWorthALook are the functions of one file that break one of the thresholds: what the report keeps of them.
func functionsWorthALook(name string, declared []functionRead, choices Choices) []Function {
	complex, long := choices.limitCount(complexPointsLimit), choices.limitCount(longFunctionLimit)
	params, depth := choices.limitCount(manyParametersLimit), choices.limitCount(deepNestingLimit)
	found := []Function{}
	for _, function := range declared {
		if function.Points < complex && function.Lines <= long && function.Params <= params && function.Depth <= depth {
			continue
		}
		found = append(found, Function{
			Folder: dirOf(name), Path: name, Owner: function.Owner, Name: function.Name, Line: function.Line,
			Points: function.Points, Params: function.Params, Lines: function.Lines, Depth: function.Depth,
		})
	}
	return found
}

// addClones keeps a function body by the tokens it holds, so the scan tells which files hold the same code.
func (s *scanState) addClones(name string, declared []functionRead) {
	tokens := s.choices.limitCount(cloneTokensLimit)
	for _, function := range declared {
		if function.Nested || function.Tokens == "" || strings.Count(function.Tokens, "\x00")+1 < tokens {
			continue
		}
		key := sha256.Sum256([]byte(function.Tokens))
		s.clones[key] = append(s.clones[key], CloneCopy{
			Path: name, Name: function.Name, Line: function.Line, Lines: function.Lines,
		})
	}
}

// sourceUses is what a source file uses: its name and folder, the imports it names and its text, and which of those
// imports it loads as it loads.
type sourceUses struct {
	name    string
	own     string
	imports []string
	text    string
	loaded  map[string]bool
}

func (s *scanState) addUses(uses sourceUses) {
	for _, spec := range uses.imports {
		// The files of one folder reach into each other without making an edge of the folders, so the files are
		// read before what a folder reaches into is known.
		file := resolveFile(uses.own, spec, s.prefix, s.scanned)
		if file != "" && file != uses.name {
			s.fileUses[uses.name] = append(s.fileUses[uses.name], file)
		}
		target := resolve(uses.own, spec, s.prefix, s.scanned)
		if (file != "" && file != uses.name) || (target != "" && target != uses.own) {
			found := importOf(uses.name, file, target, lineOf(uses.text, spec))
			found.Loaded = uses.loaded[spec]
			s.facts.Imports = append(s.facts.Imports, found)
		}
		if target == "" || target == uses.own {
			continue
		}
		if s.uses[uses.own] == nil {
			s.uses[uses.own] = map[string]bool{}
		}
		s.uses[uses.own][target] = true
	}
}

// importOf is one import as an explanation shows it: the file it reaches when one is known, else the folder.
func importOf(name, file, target string, line int) Import {
	to, folder := target, target
	if file != "" {
		to, folder = file, dirOf(file)
	}
	return Import{From: name, To: to, Folder: folder, Line: line}
}

// removeTestSupport drops the folders that are test code only, with their files and functions, from the structure.
func (s *scanState) removeTestSupport() map[string]bool {
	support := testSupport(s.normal, s.supportSeen, s.uses, s.supportUses)
	for folder := range support {
		delete(s.holds, folder)
		delete(s.files, folder)
		delete(s.lines, folder)
		delete(s.entries, folder)
		delete(s.uses, folder)
	}
	// A folder whose every file is generated, and none of the project's own, is no part of the structure either.
	for folder := range s.holds {
		if s.files[folder] == 0 {
			delete(s.holds, folder)
		}
	}
	s.functions = slices.DeleteFunc(s.functions, func(function Function) bool { return support[function.Folder] })
	return support
}

// functionsToKeep is the functions the report reads, the most decisions first.
func functionsToKeep(functions []Function) []Function {
	slices.SortStableFunc(functions, func(a, b Function) int {
		if more := b.Points - a.Points; more != 0 {
			return more
		}
		if folder := strings.Compare(a.Folder, b.Folder); folder != 0 {
			return folder
		}
		return a.Line - b.Line
	})
	if len(functions) > keptFunctions {
		return functions[:keptFunctions]
	}
	return functions
}

// folderFacts is what a scan knows of each folder: what it reaches, whether it holds source files, and how many files,
// lines and tests it has.
type folderFacts struct {
	uses    map[string]map[string]bool
	holds   map[string]bool
	files   map[string]int
	lines   map[string]int
	tests   map[string]int
	entries map[string]bool
}

// foldersOf is the folders that hold source files and the edges between them: an edge to a folder with no source file
// of its own is not one of the project's parts, and is left out.
func foldersOf(facts folderFacts) []Folder {
	folders := make([]Folder, 0, len(facts.holds))
	for name := range facts.holds {
		folders = append(folders, Folder{
			Path:  name,
			Files: facts.files[name],
			Lines: facts.lines[name],
			Tests: facts.tests[name],
			Entry: facts.entries[name],
		})
	}
	slices.SortFunc(folders, func(a, b Folder) int { return strings.Compare(a.Path, b.Path) })
	place := map[string]int{}
	for index, folder := range folders {
		place[folder.Path] = index
	}
	for index, folder := range folders {
		reached := []string{}
		for target := range facts.uses[folder.Path] {
			if _, kept := place[target]; kept {
				reached = append(reached, target)
			}
		}
		slices.Sort(reached)
		folders[index].Uses = reached
	}
	for _, folder := range folders {
		for _, target := range folder.Uses {
			index := place[target]
			folders[index].UsedBy = append(folders[index].UsedBy, folder.Path)
		}
	}
	for index := range folders {
		slices.Sort(folders[index].UsedBy)
	}
	return folders
}

// modulePrefix is the module path a Go project's own imports start with, read from its go.mod; empty when there is
// none, and then no Go import is read as one of the project's parts.
func modulePrefix(ctx context.Context, host hosts.Host, workspace string) string {
	data, err := host.ReadFile(ctx, host.Paths().Join(workspace, "go.mod"))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		if name, ok := strings.CutPrefix(strings.TrimSpace(line), "module "); ok {
			return strings.Trim(strings.TrimSpace(name), `"`)
		}
	}
	return ""
}

// isTest tells whether a file is one of the project's tests: what it imports says nothing of how the code is made,
// and a test's reach into a helper would otherwise look like the project's own.
func isTest(name string) bool {
	base := strings.ToLower(path.Base(name))
	// Vitest's type tests are `*.test-d.ts`: checked by the compiler, they are tests all the same.
	if strings.HasSuffix(base, "_test.go") || strings.Contains(base, ".test.") || strings.Contains(base, ".spec.") ||
		strings.Contains(base, ".test-d.") {
		return true
	}
	// A Java or Kotlin tree keeps its tests in a folder of their own, which no file name says.
	slashed := "/" + name + "/"
	return strings.Contains(slashed, "/src/test/") || strings.Contains(slashed, "/src/androidTest/")
}

// testCode tells whether a file is the tests' own: a Go file that imports testing is a helper of the tests, as a
// file named one of them is.
func testCode(imports []string) bool { return slices.Contains(imports, "testing") }

// codeLines is how many lines of a file hold code: comments and blank lines are no part of what a folder really holds.
func codeLines(text string) int {
	count := 0
	inBlock := false
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if inBlock {
			end := strings.Index(trimmed, "*/")
			if end < 0 {
				continue
			}
			trimmed = strings.TrimSpace(trimmed[end+2:])
			inBlock = false
		}
		if strings.HasPrefix(trimmed, "//") {
			continue
		}
		if start := strings.Index(trimmed, "/*"); start >= 0 {
			end := strings.Index(trimmed[start+2:], "*/")
			if end < 0 {
				trimmed = strings.TrimSpace(trimmed[:start])
				inBlock = true
			} else {
				trimmed = strings.TrimSpace(trimmed[:start] + trimmed[start+2+end+2:])
			}
		}
		if trimmed != "" {
			count++
		}
	}
	return count
}

// generatedFile tells whether a file is generated, as its first lines say in any language: `Code generated … DO NOT
// EDIT.`, `@generated`, `Generated by …`, `Do not edit`. It changes because what it is made from did, so it is no part
// of what the project's authors write.
func generatedFile(_, text string) bool {
	lines := strings.SplitN(text, "\n", generatedHeaderLines+1)
	for _, line := range lines[:min(len(lines), generatedHeaderLines)] {
		lower := strings.ToLower(line)
		if strings.Contains(lower, "do not edit") || strings.Contains(lower, "@generated") || strings.Contains(lower, "generated by") ||
			strings.Contains(lower, "code generated") {
			return true
		}
	}
	return false
}

// generatedHeaderLines is how many first lines of a file say whether it is generated.
const generatedHeaderLines = 5

// fileGraph is what each source file reaches through its imports, among the project's own files: the file it imports,
// or every file of the package it imports (Go).
func fileGraph(imports []Import, files []File) map[string][]string {
	inFolder := map[string][]string{}
	known := map[string]bool{}
	for _, file := range files {
		inFolder[dirOf(file.Path)] = append(inFolder[dirOf(file.Path)], file.Path)
		known[file.Path] = true
	}
	graph := map[string][]string{}
	for _, one := range imports {
		if !known[one.From] {
			continue
		}
		targets := inFolder[one.Folder]
		if one.To != one.Folder {
			targets = []string{one.To}
		}
		for _, target := range targets {
			if known[target] && target != one.From && !slices.Contains(graph[one.From], target) {
				graph[one.From] = append(graph[one.From], target)
			}
		}
	}
	for from := range graph {
		slices.Sort(graph[from])
	}
	return graph
}

// testSupport is the folders that are test code only: every file imports testing, or the folder is reached only by
// such folders and by no part of the project.
func testSupport(normal, seen map[string]bool, uses map[string]map[string]bool, supportUses map[string]bool) map[string]bool {
	support := map[string]bool{}
	for folder := range seen {
		if !normal[folder] {
			support[folder] = true
		}
	}
	users := map[string][]string{}
	for folder, targets := range uses {
		for target := range targets {
			users[target] = append(users[target], folder)
		}
	}
	for changed := true; changed; {
		changed = false
		for folder := range normal {
			if support[folder] || !supportUses[folder] || !onlySupport(users[folder], support) {
				continue
			}
			support[folder] = true
			changed = true
			for target := range uses[folder] {
				supportUses[target] = true
			}
		}
	}
	return support
}

// onlySupport tells whether every user of a folder is test code, which leaves no part of the project using it.
func onlySupport(users []string, support map[string]bool) bool {
	for _, user := range users {
		if !support[user] {
			return false
		}
	}
	return true
}

// resolve is the folder an import names, from the folder of the file that makes it: empty when it names nothing of
// the project, a package of a dependency or a file the scan did not read.
func resolve(own, spec, prefix string, scanned map[string]string) string {
	switch {
	case strings.HasPrefix(spec, "."):
		return projectFolder(own, spec, scanned)
	case prefix != "" && strings.HasPrefix(spec, prefix+"/"):
		// A Go import names a package, which is a folder of its own: nothing of a file is looked for in it.
		return folderOf(strings.TrimPrefix(spec, prefix+"/"))
	default:
		// A module path of another language names folders from a source root, so its tail names the folder bit by
		// bit: the first part of it the run read is the folder the import reaches.
		return moduleFolder(spec, scanned)
	}
}

// resolveFile is the file an import names, from the folder of the file that makes it: empty when it names a package of
// the project rather than a file, or a file the scan did not read.
func resolveFile(own, spec, prefix string, scanned map[string]string) string {
	if !strings.HasPrefix(spec, ".") || (prefix != "" && strings.HasPrefix(spec, prefix+"/")) {
		return ""
	}
	target := joinIn(own, spec)
	if target == "" || strings.HasPrefix(target, "..") {
		return ""
	}
	// An import may write the file's own extension (`./text.ts`), as a glob's matches all do.
	if _, ok := scanned[target]; ok {
		return target
	}
	for _, candidate := range candidates(target) {
		if _, ok := scanned[candidate]; ok {
			return candidate
		}
	}
	// TypeScript names the file it imports with a script extension: `./rig.js` is `rig.ts` in the tree.
	if script := withoutScriptExtension(target); script != target {
		for _, candidate := range candidates(script) {
			if _, ok := scanned[candidate]; ok {
				return candidate
			}
		}
	}
	return ""
}

// withoutScriptExtension is a path as a script import writes it, without the `.js` its file is compiled to.
func withoutScriptExtension(target string) string {
	for _, extension := range []string{".js", ".jsx", ".mjs", ".cjs"} {
		if trimmed, ok := strings.CutSuffix(target, extension); ok {
			return trimmed
		}
	}
	return target
}

// moduleRoots are the folders a project keeps its source in, which a module path may start from without naming them.
var moduleRoots = []string{"", "src/", "src/main/java/", "src/main/kotlin/", "lib/"}

// moduleFolder is the folder a module path names: its tail, as far as the scan read it, under one of the roots a
// project keeps its source in.
func moduleFolder(spec string, scanned map[string]string) string {
	trimmed := strings.Trim(spec, "/")
	if trimmed == "" || trimmed == "." || trimmed == ".." {
		return ""
	}
	for candidate := trimmed; candidate != "." && candidate != "/" && candidate != ""; candidate = path.Dir(candidate) {
		for _, root := range moduleRoots {
			full := joinIn("", root+candidate)
			if folderRead(full, scanned) {
				return full
			}
			if file := folderFile(full, scanned); file != "" {
				return dirOf(file)
			}
		}
	}
	return ""
}

// folderRead tells whether the scan read a file below a folder.
func folderRead(folder string, scanned map[string]string) bool {
	prefix := folder + "/"
	for name := range scanned {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

// folderFile is the file a module path names of its own, such as a Python module or a Java class.
func folderFile(target string, scanned map[string]string) string {
	for _, candidate := range candidates(target) {
		if _, ok := scanned[candidate]; ok {
			return candidate
		}
	}
	return ""
}

// folderOf is the folder a path in the project's root names, empty when it leaves the project.
func folderOf(spec string) string {
	folder := joinIn("", spec)
	if folder == "" || strings.HasPrefix(folder, "..") {
		return ""
	}
	return folder
}

// projectFolder is the folder a path in the project names: the one of the file it is, when the scan read it, and
// otherwise the folder itself. Empty when the path leaves the project.
func projectFolder(own, spec string, scanned map[string]string) string {
	target := joinIn(own, spec)
	if target == "" || strings.HasPrefix(target, "..") {
		return ""
	}
	for _, candidate := range candidates(target) {
		if _, ok := scanned[candidate]; ok {
			return dirOf(candidate)
		}
	}
	return dirOf(target)
}

// candidates are the files an import may name: the path itself with each extension, an index of its own, and the
// names a package has in Go-like, Python and Rust trees.
func candidates(target string) []string {
	found := make([]string, 0, len(extensions)*2+2)
	for _, extension := range extensions {
		found = append(found, target+extension, target+"/index"+extension)
	}
	return append(found, target+"/__init__.py", target+"/mod.rs")
}

// joinIn is a path written in a folder, cleaned; the project's root is the empty folder.
func joinIn(own, spec string) string {
	if own == "" {
		return path.Clean(spec)
	}
	return path.Clean(own + "/" + spec)
}

// dirOf is the folder a path is in: the empty folder for the project's root.
func dirOf(name string) string {
	folder := path.Dir(name)
	if folder == "." {
		return ""
	}
	return folder
}

// slashes is a path as the report writes it, by slashes on every host.
func slashes(name, separator string) string {
	if separator == "" || separator == "/" {
		return name
	}
	return strings.ReplaceAll(name, separator, "/")
}
