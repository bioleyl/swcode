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

// extensions are the source files the scan reads, in the order it tries them to find what an import names.
var extensions = []string{".go", ".js", ".jsx", ".mjs", ".cjs", ".ts", ".tsx"}

// languages is what each of those extensions is called, for the report.
var languages = map[string]string{
	".go": "Go", ".js": "JavaScript", ".jsx": "JavaScript", ".mjs": "JavaScript", ".cjs": "JavaScript",
	".ts": "TypeScript", ".tsx": "TypeScript",
}

// Scan reads the source files under folder and builds the facts the analyses read: the graph of what reaches into
// what, what each folder holds, the functions that decide the most, the files that use each other, and the folders that
// change together. folder is the project's folder or one of its own; workspace is the project's, where go.mod and the
// git history are read from. Test files are left out, and so are the helpers they import (a Go file importing
// `testing`) and the folders only such helpers use: a test's reach is not the project's structure.
func Scan(ctx context.Context, host hosts.Host, workspace, folder string) (Facts, error) {
	prefix := modulePrefix(ctx, host, workspace)
	listed, err := host.ListFiles(ctx, folder, "**/*", maxFiles+1)
	if err != nil {
		return Facts{}, err
	}
	stopped := len(listed) > maxFiles
	if stopped {
		listed = listed[:maxFiles]
	}
	paths := host.Paths()
	scanned := map[string]string{}
	tests := map[string]int{}
	order := []string{}
	for _, file := range listed {
		name := slashes(paths.Rel(folder, file), paths.Separator())
		if _, known := languages[strings.ToLower(path.Ext(name))]; !known {
			continue
		}
		if isTest(name) {
			tests[dirOf(name)]++
			continue
		}
		scanned[name] = file
		order = append(order, name)
	}
	slices.Sort(order)

	facts := Facts{Read: map[string]int{}, Skipped: 0, Stopped: stopped}
	holds := map[string]bool{}
	files := map[string]int{}
	lines := map[string]int{}
	entries := map[string]bool{}
	uses := map[string]map[string]bool{}
	fileUses := map[string][]string{}
	functions := []Function{}
	// supportUses are the folders test code reaches into, and supportSeen the folders that hold test code only; normal
	// are the folders that hold a file of the project's own.
	supportUses := map[string]bool{}
	supportSeen := map[string]bool{}
	normal := map[string]bool{}
	for _, name := range order {
		own := dirOf(name)
		holds[own] = true
		facts.Read[languages[strings.ToLower(path.Ext(name))]]++
		text, err := host.ReadFile(ctx, scanned[name])
		if err != nil || len(text) > maxFileBytes {
			files[own]++
			facts.Skipped++
			continue
		}
		imports, entry, declared := readFile(name, string(text))
		if generatedFile(name, string(text)) {
			continue
		}
		if testCode(imports) {
			supportSeen[own] = true
			for _, spec := range imports {
				if target := resolve(own, spec, prefix, scanned); target != "" && target != own {
					supportUses[target] = true
				}
			}
			continue
		}
		normal[own] = true
		files[own]++
		lines[own] += strings.Count(string(text), "\n") + 1
		entries[own] = entries[own] || entry || isEntryFile(name)
		for _, function := range declared {
			if function.Points < complexPoints {
				continue
			}
			functions = append(functions, Function{Folder: own, Name: function.Name, Line: function.Line, Points: function.Points})
		}
		for _, spec := range imports {
			// The files of one folder reach into each other without making an edge of the folders, so the files are
			// read before what a folder reaches into is known.
			if file := resolveFile(own, spec, prefix, scanned); file != "" && file != name {
				fileUses[name] = append(fileUses[name], file)
			}
			target := resolve(own, spec, prefix, scanned)
			if target == "" || target == own {
				continue
			}
			if uses[own] == nil {
				uses[own] = map[string]bool{}
			}
			uses[own][target] = true
		}
	}
	// A helper the tests import is no part of the project's structure, nor is a folder only such helpers use.
	support := testSupport(normal, supportSeen, uses, supportUses)
	for folder := range support {
		delete(holds, folder)
		delete(files, folder)
		delete(lines, folder)
		delete(tests, folder)
		delete(entries, folder)
		delete(uses, folder)
	}
	// A folder whose every file is generated, and none of the project's own, is no part of the structure either.
	for folder := range holds {
		if files[folder] == 0 && tests[folder] == 0 {
			delete(holds, folder)
		}
	}
	functions = slices.DeleteFunc(functions, func(function Function) bool { return support[function.Folder] })
	facts.Folders = foldersOf(uses, holds, files, lines, tests, entries)
	facts.Complex = mostComplex(functions)
	facts.FileCircles = stronglyConnected(withoutFolders(fileUses, support))
	if folder == workspace {
		facts.Together = together(ctx, host, workspace, facts.Folders)
	}
	return facts, nil
}

// readFile is what a source file holds: what it imports, whether it is a way into the project, and what each of its
// functions decides. A Go file is read by the parser; a script by the patterns the analysis keeps.
func readFile(name, text string) (imports []string, entry bool, functions []functionRead) {
	if strings.HasSuffix(name, ".go") {
		return readGo(name, text)
	}
	return scriptImports(text), false, readScript(text)
}

// mostComplex is the functions that decide the most, the most decisions first.
func mostComplex(functions []Function) []Function {
	slices.SortStableFunc(functions, func(a, b Function) int {
		if more := b.Points - a.Points; more != 0 {
			return more
		}
		if folder := strings.Compare(a.Folder, b.Folder); folder != 0 {
			return folder
		}
		return a.Line - b.Line
	})
	if len(functions) > listedFunctions {
		return functions[:listedFunctions]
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
	return strings.HasSuffix(base, "_test.go") || strings.Contains(base, ".test.") || strings.Contains(base, ".spec.")
}

// testCode tells whether a file is the tests' own: a Go file that imports testing is a helper of the tests, as a
// file named one of them is.
func testCode(imports []string) bool { return slices.Contains(imports, "testing") }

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
		return ""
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

// candidates are the files an import may name: the path itself with each extension, and an index of its own.
func candidates(target string) []string {
	found := make([]string, 0, len(extensions)*2)
	for _, extension := range extensions {
		found = append(found, target+extension, target+"/index"+extension)
	}
	return found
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
