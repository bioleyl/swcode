package architecture

import (
	"context"
	"path"
	"regexp"
	"slices"
	"strings"

	"swcode/daemon/hosts"
)

// maxFiles is how many files one scan lists: past it the report says it stopped short.
const maxFiles = 2000

// maxFileBytes is how big a source file may be to be read.
const maxFileBytes = 512_000

// extensions are the source files a language of the catalogue may name, in the order the scan tries them to find
// what an import names: the Go and script ones first, since their files reach each other by path.
var extensions = []string{
	".go", ".js", ".jsx", ".mjs", ".cjs", ".ts", ".tsx",
	".py", ".rs", ".java", ".kt", ".c", ".h", ".cc", ".cpp", ".cxx", ".hpp", ".cs", ".rb", ".php",
	".sh", ".lua", ".zig", ".swift", ".dart", ".ex", ".exs", ".erl", ".hrl", ".hs", ".ml", ".clj", ".scala",
	".d", ".nim", ".jl", ".pl", ".pm", ".r", ".sql", ".vue", ".svelte", ".astro",
}

// Scan reads the source files under folder and builds the facts the analyses read: the graph of what reaches into
// what, what each folder holds, the functions that decide the most, the files that use each other, and the folders that
// change together. folder is the project's folder or one of its own; workspace is the project's, where go.mod and the
// git history are read from. Test files are left out, and so are the helpers they import (a Go file importing
// `testing`) and the folders only such helpers use: a test's reach is not the project's structure.
func Scan(ctx context.Context, host hosts.Host, workspace, folder string) (Facts, error) {
	prefix := modulePrefix(ctx, host, workspace)
	read, err := sourceFiles(ctx, host, folder)
	if err != nil {
		return Facts{}, err
	}
	state := newScanState(read, prefix)
	for _, name := range read.order {
		state.read(ctx, host, name)
	}
	state.readTests(ctx, host)
	state.markTestFiles()
	support := state.removeTestSupport()
	state.facts.Folders = foldersOf(state.uses, state.holds, state.files, state.lines, read.tests, state.entries)
	for index := range state.facts.Folders {
		folder := &state.facts.Folders[index]
		folder.Tested = state.tested[folder.Path]
		folder.UI = state.ui[folder.Path]
		folder.Facade = state.facade[folder.Path]
	}
	state.facts.Functions = functionsToKeep(state.functions)
	state.facts.FileCircles = stronglyConnected(withoutFolders(state.fileUses, support))
	if folder == workspace {
		state.facts.Together = together(ctx, host, workspace, state.facts.Folders)
	}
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
	read := sourceRead{files: map[string]string{}, testFiles: map[string]string{}, tests: map[string]int{}, stopped: stopped}
	tasks := taskFolders(listed, paths, folder)
	for _, file := range listed {
		name := slashes(paths.Rel(folder, file), paths.Separator())
		if !sourceLanguage(languageOf(name)) {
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
	facts        Facts
	scanned      map[string]string
	testFiles    map[string]string
	prefix       string
	holds        map[string]bool
	files        map[string]int
	lines        map[string]int
	entries      map[string]bool
	uses         map[string]map[string]bool
	fileUses     map[string][]string
	testFileUses map[string]bool
	tested       map[string]bool
	ui           map[string]bool
	facade       map[string]bool
	reexports    map[string]string
	normalFiles  map[string][]string
	functions    []Function
	supportUses  map[string]bool
	supportSeen  map[string]bool
	normal       map[string]bool
}

func newScanState(read sourceRead, prefix string) *scanState {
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
		testFileUses: map[string]bool{},
		tested:       map[string]bool{},
		ui:           map[string]bool{},
		facade:       map[string]bool{},
		reexports:    map[string]string{},
		normalFiles:  map[string][]string{},
		supportUses:  map[string]bool{},
		supportSeen:  map[string]bool{},
		normal:       map[string]bool{},
	}
}

// read is one source file: what its folder holds, what it reaches into, and what its functions decide.
func (s *scanState) read(ctx context.Context, host hosts.Host, name string) {
	own := dirOf(name)
	s.holds[own] = true
	s.facts.Read[languageLabel(readLanguage(name))]++
	text, err := host.ReadFile(ctx, s.scanned[name])
	if err != nil || len(text) > maxFileBytes {
		s.files[own]++
		s.facts.Skipped++
		return
	}
	imports, entry, declared := readFile(name, string(text))
	if spec, reexport := reexportSpec(string(text)); reexport {
		if target := resolveFile(own, spec, s.prefix, s.scanned); target != "" {
			s.reexports[name] = target
		}
	}
	if generatedFile(name, string(text)) {
		return
	}
	if testCode(imports) {
		s.supportSeen[own] = true
		s.markSupportUses(own, imports)
		return
	}
	if _, seen := s.ui[own]; !seen {
		s.ui[own] = true
	}
	if !uiCode(string(text)) {
		s.ui[own] = false
	}
	s.normal[own] = true
	s.normalFiles[own] = append(s.normalFiles[own], name)
	s.files[own]++
	s.lines[own] += codeLines(string(text))
	s.entries[own] = s.entries[own] || entry || isEntryFile(name)
	s.addFunctions(own, declared)
	s.addUses(name, own, imports)
}

// readTests reads what the tests reach: the folders their imports cover, and the files only they use.
func (s *scanState) readTests(ctx context.Context, host hosts.Host) {
	for name, file := range s.testFiles {
		text, err := host.ReadFile(ctx, file)
		if err != nil || len(text) > maxFileBytes {
			continue
		}
		imports, _, _ := readFile(name, string(text))
		own := dirOf(name)
		script := !strings.HasSuffix(name, ".go")
		s.tested[own] = true
		for _, spec := range imports {
			if target := resolve(own, spec, s.prefix, s.scanned); target != "" && target != own {
				s.tested[target] = true
			}
			if !script {
				continue
			}
			if target := resolveFile(own, spec, s.prefix, s.scanned); target != "" && target != name {
				s.testFileUses[target] = true
				if reexport, ok := s.reexports[target]; ok {
					s.tested[dirOf(reexport)] = true
				}
			}
		}
	}
}

// markTestFiles drops the folders whose files are all test code: the tests', the helpers they import, and what those
// helpers import in their turn.
func (s *scanState) markTestFiles() {
	support := supportFiles(s.fileUses, s.testFileUses)
	for folder, files := range s.normalFiles {
		if slices.ContainsFunc(files, func(name string) bool { return !support[name] }) {
			s.normal[folder] = true
			continue
		}
		delete(s.normal, folder)
		s.supportSeen[folder] = true
	}
	for folder, files := range s.normalFiles {
		if len(files) == 0 {
			continue
		}
		facade := true
		for _, name := range files {
			if _, reexport := s.reexports[name]; !reexport {
				facade = false
				break
			}
		}
		s.facade[folder] = facade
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
func supportFiles(fileUses map[string][]string, testFiles map[string]bool) map[string]bool {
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
			if support[file] || !onlySupportFiles(users[file], support) {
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

func (s *scanState) addFunctions(own string, declared []functionRead) {
	for _, function := range declared {
		if function.Points < complexPoints && function.Lines <= longFunctionLines &&
			function.Params <= manyParameters && function.Depth <= deepNesting {
			continue
		}
		s.functions = append(s.functions, Function{
			Folder: own, Name: function.Name, Line: function.Line, Points: function.Points,
			Params: function.Params, Lines: function.Lines, Depth: function.Depth,
		})
	}
}

func (s *scanState) addUses(name, own string, imports []string) {
	for _, spec := range imports {
		// The files of one folder reach into each other without making an edge of the folders, so the files are
		// read before what a folder reaches into is known.
		if file := resolveFile(own, spec, s.prefix, s.scanned); file != "" && file != name {
			s.fileUses[name] = append(s.fileUses[name], file)
		}
		target := resolve(own, spec, s.prefix, s.scanned)
		if target == "" || target == own {
			continue
		}
		if s.uses[own] == nil {
			s.uses[own] = map[string]bool{}
		}
		s.uses[own][target] = true
	}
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

// readFile is what a source file holds: what it imports, whether it is a way into the project, and what each of its
// functions is. The grammar of the file's language reads every language the catalogue knows; the Go parser and the
// script patterns read what a grammar could not, so a file is never left out of the structure.
func readFile(name, text string) (imports []string, entry bool, functions []functionRead) {
	if imports, entry, functions, ok := readTree(name, text); ok {
		return imports, entry, functions
	}
	if strings.HasSuffix(name, ".go") {
		return readGo(name, text)
	}
	if scriptFile(name) {
		return scriptImports(text), false, readScript(text)
	}
	return nil, false, nil
}

// scriptFile tells whether a file is JavaScript or TypeScript, which the script patterns read.
func scriptFile(name string) bool {
	switch strings.ToLower(path.Ext(name)) {
	case ".js", ".jsx", ".mjs", ".cjs", ".ts", ".tsx":
		return true
	}
	return false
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

// foldersOf is the folders that hold source files and the edges between them: an edge to a folder with no source file
// of its own is not one of the project's parts, and is left out.
func foldersOf(uses map[string]map[string]bool, holds map[string]bool, files, lines, tests map[string]int, entries map[string]bool) []Folder {
	folders := make([]Folder, 0, len(holds))
	for name := range holds {
		folders = append(folders, Folder{
			Path:  name,
			Files: files[name],
			Lines: lines[name],
			Tests: tests[name],
			Entry: entries[name],
		})
	}
	slices.SortFunc(folders, func(a, b Folder) int { return strings.Compare(a.Path, b.Path) })
	place := map[string]int{}
	for index, folder := range folders {
		place[folder.Path] = index
	}
	for index, folder := range folders {
		reached := []string{}
		for target := range uses[folder.Path] {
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
// and a test's reach into a helper would otherwise look like a circle of the project's own.
func isTest(name string) bool {
	base := strings.ToLower(path.Base(name))
	if strings.HasSuffix(base, "_test.go") || strings.Contains(base, ".test.") || strings.Contains(base, ".spec.") {
		return true
	}
	// A Java or Kotlin tree keeps its tests in a folder of their own, which no file name says.
	slashed := "/" + name + "/"
	return strings.Contains(slashed, "/src/test/") || strings.Contains(slashed, "/src/androidTest/")
}

// testCode tells whether a file is the tests' own: a Go file that imports testing is a helper of the tests, as a
// file named one of them is.
func testCode(imports []string) bool { return slices.Contains(imports, "testing") }

// reexportSpec is the file a file only re-exports, and whether it only does that: a test that reaches a re-export
// reaches what it names.
func reexportSpec(text string) (string, bool) {
	spec := ""
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "//") {
			continue
		}
		rest, found := strings.CutPrefix(trimmed, "export * from '")
		if !found {
			return "", false
		}
		end := strings.Index(rest, "'")
		if end < 0 || strings.TrimSpace(rest[end+1:]) != ";" {
			return "", false
		}
		if spec != "" {
			return "", false
		}
		spec = rest[:end]
	}
	return spec, spec != ""
}

// uiCode tells whether a file is a component: it draws with the project's own component library, and the e2e suite
// drives it in a browser, where a unit test would need a DOM the project does not set up.
func uiCode(text string) bool {
	return strings.Contains(text, "'@jadis/core'") || strings.Contains(text, "\"@jadis/core\"") ||
		strings.Contains(text, "'@syware/jlib'") || strings.Contains(text, "\"@syware/jlib\"")
}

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

// generatedFile tells whether a Go file is generated: the `Code generated … DO NOT EDIT.` line before its package
// says it is no code a person writes, so neither its size nor its functions are the project's own.
func generatedFile(name, text string) bool {
	if !strings.HasSuffix(name, ".go") {
		return false
	}
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "package ") {
			return false
		}
		if strings.HasPrefix(line, "// Code generated ") && strings.HasSuffix(line, " DO NOT EDIT.") {
			return true
		}
	}
	return false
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

// withoutFolders is the file edges that stay once the files of the folders are left out.
func withoutFolders(fileUses map[string][]string, folders map[string]bool) map[string][]string {
	kept := map[string][]string{}
	for name, targets := range fileUses {
		if folders[dirOf(name)] {
			continue
		}
		reached := []string{}
		for _, target := range targets {
			if !folders[dirOf(target)] {
				reached = append(reached, target)
			}
		}
		if len(reached) > 0 {
			kept[name] = reached
		}
	}
	return kept
}

// scriptImport is a JavaScript or TypeScript import — from, import or require — of a path that starts in the
// project. A path written as a word of code is not one.
var scriptImport = regexp.MustCompile(`(?:from|import|require)\s*\(?\s*['"](\.{1,2}/[^'"]+)['"]`)

// scriptImports are the paths a JavaScript or TypeScript file reaches into, read by the pattern above.
func scriptImports(text string) []string {
	found := scriptImport.FindAllStringSubmatch(text, -1)
	paths := make([]string, 0, len(found))
	for _, each := range found {
		paths = append(paths, each[1])
	}
	return paths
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
