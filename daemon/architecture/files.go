package architecture

import (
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
func complexProblems(facts Facts, _ Choices) []Problem {
	found := []Problem{}
	for _, function := range byMeasure(facts.Functions, func(f Function) int { return f.Points }) {
		if function.Points < complexPoints {
			continue
		}
		found = append(found, problem(ComplexityRule, function.Folder+"/"+function.Name,
			fmt.Sprintf("%s in %s makes %d decisions, from line %d.", quote(function.Name), folderLabel(function.Folder), function.Points, function.Line),
			"Split it by what each of its parts decides, and name each part after what it does."))
	}
	return firstProblems(found, listedFunctions)
}

// longProblems are the functions longer than a screen.
func longProblems(facts Facts, _ Choices) []Problem {
	found := []Problem{}
	for _, function := range byMeasure(facts.Functions, func(f Function) int { return f.Lines }) {
		if function.Lines <= longFunctionLines {
			continue
		}
		found = append(found, problem(LongRule, function.Folder+"/"+function.Name,
			fmt.Sprintf("%s in %s is %d lines long, from line %d.", quote(function.Name), folderLabel(function.Folder), function.Lines, function.Line),
			"Split it by what each of its parts does, and name each part after what it does."))
	}
	return firstProblems(found, listedFunctions)
}

// parameterProblems are the functions that take more parameters than a person holds in mind.
func parameterProblems(facts Facts, _ Choices) []Problem {
	found := []Problem{}
	for _, function := range byMeasure(facts.Functions, func(f Function) int { return f.Params }) {
		if function.Params <= manyParameters {
			continue
		}
		found = append(found, problem(ParameterRule, function.Folder+"/"+function.Name,
			fmt.Sprintf("%s in %s takes %d parameters, from line %d.", quote(function.Name), folderLabel(function.Folder), function.Params, function.Line),
			"Pass one value that holds what the parameters are about, or split the function by what each parameter is for."))
	}
	return firstProblems(found, listedFunctions)
}

// nestProblems are the functions nested deeper than a person follows at a glance.
func nestProblems(facts Facts, _ Choices) []Problem {
	found := []Problem{}
	for _, function := range byMeasure(facts.Functions, func(f Function) int { return f.Depth }) {
		if function.Depth <= deepNesting {
			continue
		}
		found = append(found, problem(NestRule, function.Folder+"/"+function.Name,
			fmt.Sprintf("%s in %s nests %d levels deep, from line %d.", quote(function.Name), folderLabel(function.Folder), function.Depth, function.Line),
			"Return early instead of nesting, or extract the inner part into a function of its own."))
	}
	return firstProblems(found, listedFunctions)
}

// byMeasure are the functions ordered by one of their facts, the largest first, and then by where they are.
func byMeasure(functions []Function, measure func(Function) int) []Function {
	ordered := slices.Clone(functions)
	slices.SortStableFunc(ordered, func(a, b Function) int {
		if more := measure(b) - measure(a); more != 0 {
			return more
		}
		return strings.Compare(a.Folder+"/"+a.Name, b.Folder+"/"+b.Name)
	})
	return ordered
}

// functionRead is one function a file holds, before the scan says which folder it is in.
type functionRead struct {
	Name   string
	Line   int
	Points int
	Params int
	Lines  int
	Depth  int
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
