package architecture

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"regexp"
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

// readGo is what a Go file imports and holds: the package that is a way into the project, and what each of its
// functions decides. A file that does not parse gives nothing, so nothing of it is guessed at.
func readGo(name, text string) (imports []string, entry bool, functions []functionRead) {
	source := token.NewFileSet()
	file, err := parser.ParseFile(source, name, text, parser.SkipObjectResolution)
	if err != nil {
		return nil, false, nil
	}
	for _, each := range file.Imports {
		imports = append(imports, strings.Trim(each.Path.Value, `"`))
	}
	for _, declaration := range file.Decls {
		declared, ok := declaration.(*ast.FuncDecl)
		if !ok || declared.Body == nil {
			continue
		}
		functions = append(functions, functionRead{
			Name:   declared.Name.Name,
			Line:   source.Position(declared.Pos()).Line,
			Points: decisionsIn(declared.Body),
		})
	}
	return imports, file.Name.Name == "main", functions
}

// decisionsIn is how many decisions a function body makes: its branches, its loops, its cases and its boolean
// operators, which is what makes it hard to read.
func decisionsIn(body ast.Node) int {
	count := 0
	ast.Inspect(body, func(node ast.Node) bool {
		switch each := node.(type) {
		case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt, *ast.CaseClause, *ast.CommClause:
			count++
		case *ast.BinaryExpr:
			if each.Op == token.LAND || each.Op == token.LOR {
				count++
			}
		}
		return true
	})
	return count
}

// scriptFunctions are the ways a JavaScript or TypeScript file names a function: a declaration, an arrow assigned to a
// name, and a method of a class or an object.
var scriptFunctions = []*regexp.Regexp{
	regexp.MustCompile(`\bfunction\s+([A-Za-z_$][\w$]*)\s*\(`),
	regexp.MustCompile(`\b(?:const|let|var)\s+([A-Za-z_$][\w$]*)\s*=\s*(?:async\s*)?(?:function\s*)?(?:\([^()]*\)|[A-Za-z_$][\w$]*)\s*=>`),
	regexp.MustCompile(`(?m)^\s*(?:export\s+)?(?:default\s+)?(?:public\s+|private\s+|protected\s+|static\s+|async\s+|get\s+|set\s+)*([A-Za-z_$][\w$]*)\s*\([^()]*\)\s*\{`),
}

// scriptKeywords are the words that stand where a function's name does but decide rather than declare, which the
// method pattern cannot tell from a name on its own.
var scriptKeywords = map[string]bool{
	"catch": true, "do": true, "else": true, "for": true, "function": true, "if": true, "return": true,
	"switch": true, "while": true, "with": true,
}

// scriptDecisions are the words a JavaScript or TypeScript body decides by.
var scriptDecisions = regexp.MustCompile(`\b(?:if|for|while|case|catch)\b|&&|\|\||\?\?`)

// scriptNoise is what is not code in a JavaScript or TypeScript file: a comment, or a string of any of its quotes.
var scriptNoise = regexp.MustCompile(`(?s)//[^\n]*|/\*.*?\*/|'(?:\\.|[^'\\\n])*'|"(?:\\.|[^"\\\n])*"|` + "`(?:\\\\.|[^`\\\\])*`")

// readScript is what a JavaScript or TypeScript file holds, read by the patterns above and not by a parser: each
// function it can name, and how many decisions the body of it makes, its braces matched.
func readScript(text string) []functionRead {
	clean := blankScriptNoise(text)
	found := []functionRead{}
	seen := map[int]bool{}
	for _, pattern := range scriptFunctions {
		for _, match := range pattern.FindAllStringSubmatchIndex(clean, -1) {
			start := match[0]
			if seen[start] {
				continue
			}
			seen[start] = true
			name := clean[match[2]:match[3]]
			if scriptKeywords[name] {
				continue
			}
			body, closed := scriptBody(clean, match[1])
			if !closed {
				continue
			}
			found = append(found, functionRead{
				Name:   name,
				Line:   lineOf(clean, start),
				Points: len(scriptDecisions.FindAllString(body, -1)),
			})
		}
	}
	slices.SortStableFunc(found, func(a, b functionRead) int { return a.Line - b.Line })
	return found
}

// blankScriptNoise is a script with its comments and its strings turned to spaces, the lines kept where they were.
func blankScriptNoise(text string) string {
	return scriptNoise.ReplaceAllStringFunc(text, func(noise string) string {
		return strings.Repeat(" ", len(noise)-strings.Count(noise, "\n")) + strings.Repeat("\n", strings.Count(noise, "\n"))
	})
}

// scriptBody is the body of a function that starts at name: from its first brace to the one that closes it.
func scriptBody(clean string, name int) (string, bool) {
	open := strings.IndexByte(clean[name:], '{')
	if open < 0 {
		return "", false
	}
	depth := 0
	for index := name + open; index < len(clean); index++ {
		switch clean[index] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return clean[name+open : index+1], true
			}
		}
	}
	return "", false
}

// lineOf is the line a place in a text is on, counting from one.
func lineOf(text string, at int) int { return strings.Count(text[:at], "\n") + 1 }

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
