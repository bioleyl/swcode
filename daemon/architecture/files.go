package architecture

import (
	"crypto/sha256"
	"fmt"
	"path"
	"slices"
	"strings"
)

// fileCircleProblems are the groups of files that use each other: the same circle the folders make, read file by file.
func fileCircleProblems(facts Facts, _ Choices) []Problem {
	found := []Problem{}
	for _, group := range facts.FileCircles {
		found = append(found, problem(FileCircleRule, strings.Join(group, "+"),
			fmt.Sprintf("%s use each other, so neither can be read on its own.", names(group)),
			"Move what they share into a file of its own that both of them may use, or let one of them own the part the other reaches for."))
	}
	return found
}

// complexProblems are the functions that make many decisions.
func complexProblems(facts Facts, choices Choices) []Problem {
	found := []Problem{}
	for _, function := range byMeasure(facts.Functions, func(f Function) int { return f.Points }) {
		if function.Points < choices.limitCount(complexPointsLimit) {
			continue
		}
		found = append(found, problem(ComplexityRule, function.key(),
			fmt.Sprintf("%s in %s makes %d decisions.", quote(function.label()), function.place(), function.Points),
			"Split it by what each of its parts decides, and name each part after what it does.").formerly(function.formerKey()))
	}
	return found
}

// longProblems are the functions longer than a screen.
func longProblems(facts Facts, choices Choices) []Problem {
	found := []Problem{}
	for _, function := range byMeasure(facts.Functions, func(f Function) int { return f.Lines }) {
		if function.Lines <= choices.limitCount(longFunctionLimit) {
			continue
		}
		found = append(found, problem(LongRule, function.key(),
			fmt.Sprintf("%s in %s is %d lines long.", quote(function.label()), function.place(), function.Lines),
			"Split it by what each of its parts does, and name each part after what it does.").formerly(function.formerKey()))
	}
	return found
}

// parameterProblems are the functions that take more parameters than a person holds in mind.
func parameterProblems(facts Facts, choices Choices) []Problem {
	found := []Problem{}
	for _, function := range byMeasure(facts.Functions, func(f Function) int { return f.Params }) {
		if function.Params <= choices.limitCount(manyParametersLimit) {
			continue
		}
		found = append(found, problem(ParameterRule, function.key(),
			fmt.Sprintf("%s in %s takes %d parameters.", quote(function.label()), function.place(), function.Params),
			"Pass one value that holds what the parameters are about, or split the function by what each parameter is for.").formerly(function.formerKey()))
	}
	return found
}

// nestProblems are the functions nested deeper than a person follows at a glance.
func nestProblems(facts Facts, choices Choices) []Problem {
	found := []Problem{}
	for _, function := range byMeasure(facts.Functions, func(f Function) int { return f.Depth }) {
		if function.Depth <= choices.limitCount(deepNestingLimit) {
			continue
		}
		found = append(found, problem(NestRule, function.key(),
			fmt.Sprintf("%s in %s nests %d levels deep.", quote(function.label()), function.place(), function.Depth),
			"Return early instead of nesting, or extract the inner part into a function of its own.").formerly(function.formerKey()))
	}
	return found
}

// hotspotProblems are the files that change often and whose functions make many decisions: where a change is risky.
func hotspotProblems(facts Facts, choices Choices) []Problem {
	hotspots := []File{}
	for _, file := range facts.Files {
		if file.Changes < choices.limitCount(hotspotChangesLimit) || file.Points < choices.limitCount(hotspotPointsLimit) {
			continue
		}
		hotspots = append(hotspots, file)
	}
	slices.SortStableFunc(hotspots, func(a, b File) int {
		if score := b.Changes*b.Points - a.Changes*a.Points; score != 0 {
			return score
		}
		return strings.Compare(a.Path, b.Path)
	})
	found := []Problem{}
	for _, file := range hotspots {
		found = append(found, problem(HotspotRule, file.Path,
			fmt.Sprintf("%s changed in %d commits and its functions make %d decisions: every change there is risky.", quote(file.Path), file.Changes, file.Points),
			"Split it by what changes together, and test the parts that change most."))
	}
	return found
}

// cloneProblems are the groups of functions that hold the same code: a change in one must be made in all of them.
func cloneProblems(facts Facts, _ Choices) []Problem {
	found := []Problem{}
	for _, group := range facts.Clones {
		if len(group.Copies) < 2 {
			continue
		}
		first, second := group.Copies[0], group.Copies[1]
		said := fmt.Sprintf("%s in %s and %s in %s hold the same %d lines", quote(first.Name), quote(first.Path), quote(second.Name), quote(second.Path), group.Lines)
		if more := len(group.Copies) - 2; more > 0 {
			said += fmt.Sprintf(", and %d more functions hold them too", more)
		}
		found = append(found, problem(CloneRule, first.Path+":"+first.Name, said+".",
			"Keep one copy and call it from the others, or move the shared part into a function both of them use.").formerly(fmt.Sprintf("%s:%d", first.Path, first.Line)))
	}
	return found
}

// knowledgeProblems are the files whose changes one author makes again and again: only they know it. A file only one
// person ever changed says nothing: there is no one else to tell of it.
func knowledgeProblems(facts Facts, choices Choices) []Problem {
	owned := []File{}
	for _, file := range facts.Files {
		if file.Authors < 2 || file.Changes < choices.limitCount(knowledgeChangesLimit) || file.TopAuthorChanges == 0 {
			continue
		}
		if float64(file.TopAuthorChanges) < choices.Limit(knowledgeShareLimit)*float64(file.Changes) {
			continue
		}
		owned = append(owned, file)
	}
	slices.SortStableFunc(owned, func(a, b File) int {
		if changes := b.Changes - a.Changes; changes != 0 {
			return changes
		}
		if top := b.TopAuthorChanges - a.TopAuthorChanges; top != 0 {
			return top
		}
		return strings.Compare(a.Path, b.Path)
	})
	found := []Problem{}
	for _, file := range owned {
		percent := file.TopAuthorChanges * 100 / file.Changes
		found = append(found, problem(KnowledgeRule, file.Path,
			fmt.Sprintf("%s changed in %d commits, %d of them by one author (%d%%): only one person knows it.", quote(file.Path), file.Changes, file.TopAuthorChanges, percent),
			"Have someone else change it with its author, or write down what it does where the whole team reads it."))
	}
	return found
}

// byMeasure are the functions ordered by one of their facts, the largest first, and then by where they are.
func byMeasure(functions []Function, measure func(Function) int) []Function {
	ordered := slices.Clone(functions)
	slices.SortStableFunc(ordered, func(a, b Function) int {
		if more := measure(b) - measure(a); more != 0 {
			return more
		}
		return strings.Compare(a.key(), b.key())
	})
	return ordered
}

// label is a function as the report names it: `Service.Close` for a method, `parse` for a plain function.
func (f Function) label() string {
	if f.Owner == "" {
		return f.Name
	}
	return f.Owner + "." + f.Name
}

// place is where a function is, as the report says it: its file and line, or its folder for a report kept before
// the scan named files.
func (f Function) place() string {
	if f.Path == "" {
		return fmt.Sprintf("%s, line %d", folderLabel(f.Folder), f.Line)
	}
	return fmt.Sprintf("%s:%d", f.Path, f.Line)
}

// key names a function across scans: its file and its name, its type's included, so two methods of one name in one
// folder are two problems.
func (f Function) key() string { return f.Path + ":" + f.label() }

// formerKey is the key a scan gave a function before it named files and types: its folder and bare name.
func (f Function) formerKey() string { return f.Folder + "/" + f.Name }

// functionRead is one function a file holds, before the scan says which folder it is in.
type functionRead struct {
	Name string
	// Owner is the type or class it is a method of; empty for a plain function.
	Owner  string
	Line   int
	Points int
	Params int
	Lines  int
	Depth  int
	// Nested tells whether another function of the file holds it: it is part of that function, not one of the
	// project's own to report as a clone.
	Nested bool
	// Tokens is the body's code as tokens, without comments or formatting: two functions that hold the same code
	// hold the same tokens. Empty for a function too short to be worth a clone.
	Tokens string
}

// isEntryFile tells whether a source file is a way into the project by its name and place alone: a main of either
// language, a build's config, a script the project's tooling runs, or a static file a server hands out.
func isEntryFile(name string) bool {
	base := path.Base(name)
	switch base {
	case "main.go", "main.ts", "main.tsx", "main.js", "main.jsx", "main.mjs", "main.cjs":
		return true
	}
	if strings.HasPrefix(base, "vite.config.") || strings.HasPrefix(base, "vitest.config.") {
		return true
	}
	if path.Base(path.Dir(name)) == "scripts" {
		return true
	}
	return strings.Contains("/"+name+"/", "/public/")
}

// filesOf are the source files the scan read, each with what its functions decide.
func filesOf(read map[string]bool, points map[string]int, support map[string]bool) []File {
	files := make([]File, 0, len(read))
	for name := range read {
		if support[dirOf(name)] {
			continue
		}
		files = append(files, File{Path: name, Points: points[name]})
	}
	slices.SortFunc(files, func(a, b File) int { return strings.Compare(a.Path, b.Path) })
	return files
}

// filesWorthKeeping drops the files neither the history nor the complexity analyses have anything to say of.
func filesWorthKeeping(files []File) []File {
	kept := make([]File, 0, len(files))
	for _, file := range files {
		if file.Changes > 0 || file.Points > 0 {
			kept = append(kept, file)
		}
	}
	return kept
}

// cloneGroups are the function bodies more than one function holds, the most copies first.
func cloneGroups(clones map[[sha256.Size]byte][]CloneCopy) []CloneGroup {
	groups := []CloneGroup{}
	for _, copies := range clones {
		if len(copies) < 2 {
			continue
		}
		slices.SortFunc(copies, func(a, b CloneCopy) int {
			if name := strings.Compare(a.Path, b.Path); name != 0 {
				return name
			}
			return a.Line - b.Line
		})
		groups = append(groups, CloneGroup{Copies: copies, Lines: copies[0].Lines})
	}
	slices.SortStableFunc(groups, func(a, b CloneGroup) int {
		if copies := len(b.Copies) - len(a.Copies); copies != 0 {
			return copies
		}
		if lines := b.Lines - a.Lines; lines != 0 {
			return lines
		}
		return strings.Compare(a.Copies[0].Path, b.Copies[0].Path)
	})
	if len(groups) > keptClones {
		return groups[:keptClones]
	}
	return groups
}
