package architecture

import (
	"fmt"
	"slices"
	"strings"
)

// toldEditProblems is how many problems one edit's result names: past it the rest are counted.
const toldEditProblems = 5

// editedFile is what one version of an edited file holds: what it imports, and its functions.
type editedFile struct {
	imports   []string
	functions []functionRead
}

// EditChange is what an edit of one source file did to the project's problems: the ones it fixed and the ones it
// brought, undecided.
type EditChange struct {
	Fixed   []Problem
	Brought []Problem
}

// EditProblems is what an edit of one source file does to the problems, by the analyses the project reads: a function
// it pushed past a threshold or back under it, an import that makes or breaks a circle, goes against the layers or a
// forbidden dependency, or makes a hub. name is the file's path in the project, by slashes; before is its text before
// the edit, empty for a new file. The rest of the project is what was kept of it, so both versions are read against
// the same structure and only what the edit changed tells; a problem the person decided on is not named. A test, a
// generated file and a file no grammar reads change nothing.
func (k Kept) EditProblems(name, before, after string) EditChange {
	if isTest(name) || generatedFile(name, after) {
		return EditChange{}
	}
	now, read := readEdited(name, after, k.Choices)
	if !read {
		return EditChange{}
	}
	was, _ := readEdited(name, before, k.Choices)
	sources := k.sourcesWith(name)
	fixed, brought := Changes(
		k.undecided(k.withFile(name, was, sources).allProblems(k.Choices)),
		k.undecided(k.withFile(name, now, sources).allProblems(k.Choices)),
	)
	return EditChange{Fixed: fixed, Brought: brought}
}

// EditText is what an edit's result tells the model of what it did to the problems: how many it fixed, and each it
// brought with what could be done and its id, so a false positive can be accepted. A fix that brings another problem
// is called what it is, a move, so the model does not chase the new one. Empty when it changed none.
func EditText(change EditChange) string {
	if len(change.Brought) == 0 {
		if len(change.Fixed) == 0 {
			return ""
		}
		return fmt.Sprintf("[This edit fixed %d of what the project's code health analyses call a problem.]", len(change.Fixed))
	}
	header := "[This edit brings what the project's code health analyses call a problem. Fix it when it is in the code " +
		"you are writing and the fix is small; if the code is right as it is, call acceptproblem with the id and why; " +
		"otherwise leave it and tell the person when you are done. Do not chase it into other parts of the project:]"
	if len(change.Fixed) > 0 {
		header = fmt.Sprintf("[This edit fixed %d of what the project's code health analyses call a problem and brought %d: "+
			"it only moved them. Undo that part of the edit, or keep it and tell the person; do not chase the new problem "+
			"with another change:]", len(change.Fixed), len(change.Brought))
	}
	lines := []string{header}
	for index, problem := range change.Brought {
		if index == toldEditProblems {
			lines = append(lines, fmt.Sprintf("[and %d more]", len(change.Brought)-toldEditProblems))
			break
		}
		lines = append(lines, fmt.Sprintf("- [%s] %s %s (id %s)", labels[problem.Rule], problem.Said, problem.Suggest, problem.ID))
	}
	return strings.Join(lines, "\n")
}

// readEdited is what one version of a file holds; false when no grammar reads it.
func readEdited(name, text string, choices Choices) (editedFile, bool) {
	if text == "" {
		return editedFile{}, false
	}
	imports, _, functions, read := readTree(name, text, choices)
	return editedFile{imports: imports, functions: functions}, read
}

// sourcesWith are the source files the scan read, with the edited one, which may be new: what an import resolves
// against.
func (k Kept) sourcesWith(name string) map[string]string {
	sources := make(map[string]string, len(k.Sources)+1)
	for _, source := range k.Sources {
		sources[source] = source
	}
	sources[name] = name
	return sources
}

// withFile is the kept facts with one file as the edit left it: its functions in place of the ones kept of it, and
// its folder reaching into what it imports. An import into a folder the project does not hold makes no edge, as in
// a scan; the file's folder is added when the project held none, so a new folder is not an orphan of the edit's.
func (k Kept) withFile(name string, file editedFile, sources map[string]string) Facts {
	facts := k.Facts
	facts.Functions = slices.DeleteFunc(slices.Clone(k.Functions), func(function Function) bool { return function.Path == name })
	facts.Functions = append(facts.Functions, functionsWorthALook(name, file.functions, k.Choices)...)
	facts.Folders = foldersWith(k.Folders, dirOf(name), k.reachedBy(name, file.imports, sources))
	return facts
}

// reachedBy are the folders a file's imports reach, its own folder left out.
func (k Kept) reachedBy(name string, imports []string, sources map[string]string) []string {
	own := dirOf(name)
	reached := []string{}
	for _, spec := range imports {
		if target := resolve(own, spec, k.Module, sources); target != own && !slices.Contains(reached, target) {
			reached = append(reached, target)
		}
	}
	return reached
}

// foldersWith are the folders with one of them reaching into more: each edge added both ways, Uses and UsedBy, to a
// folder the project holds. The folders are copied, so what was kept does not change.
func foldersWith(folders []Folder, own string, targets []string) []Folder {
	copied := make([]Folder, 0, len(folders)+1)
	place := map[string]int{}
	for _, folder := range folders {
		folder.Uses, folder.UsedBy = slices.Clone(folder.Uses), slices.Clone(folder.UsedBy)
		place[folder.Path] = len(copied)
		copied = append(copied, folder)
	}
	if _, held := place[own]; !held {
		place[own] = len(copied)
		copied = append(copied, Folder{Path: own, Files: 1})
	}
	from := &copied[place[own]]
	for _, target := range targets {
		index, held := place[target]
		if !held || slices.Contains(from.Uses, target) {
			continue
		}
		from.Uses = append(from.Uses, target)
		copied[index].UsedBy = append(copied[index].UsedBy, own)
	}
	return copied
}
