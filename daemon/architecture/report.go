package architecture

import (
	"fmt"
	"strings"
)

// The thresholds the analyses read by: each is one place, so what the report calls a problem is read without reading
// every analysis.
const (
	// complexPoints is how many decisions a function makes before the report calls it complex.
	complexPoints = 15
	// longFunctionLines is how many lines a function holds before the report calls it long.
	longFunctionLines = 40
	// manyParameters is how many parameters a function takes before the report says so.
	manyParameters = 4
	// deepNesting is how many blocks of control flow a function may hold another inside before the report says so.
	deepNesting = 3
	// togetherTimes is how often two files must change in the same commit, and togetherShare in how much of the commits
	// of the one that changes less, before the report says so; pairedCommitFiles is how many source files a commit may
	// change and still say which belong together.
	togetherTimes     = 5
	togetherShare     = 0.7
	pairedCommitFiles = 20
	// hotspotChanges is how many commits must change a file, and hotspotPoints how many decisions its functions must
	// make, before the report calls it a hotspot.
	hotspotChanges = 8
	hotspotPoints  = 20
	// knowledgeChanges is how many commits must change a file, and knowledgeShare the share of them one author must
	// hold, before the report says only one person knows it.
	knowledgeChanges = 10
	knowledgeShare   = 0.8
	// cloneLines is how many logic lines a function must hold, and cloneTokens how many tokens, before a copy of it is
	// worth telling of.
	cloneLines  = 10
	cloneTokens = 80
	// keptClones is how many groups of clones one scan keeps, and listedFindings how many problems one of the newer
	// file and history analyses lists.
	keptClones     = 50
	listedFindings = 10
	// listedProblems is how many problems the report keeps: past it the first are listed and the rest counted.
	listedProblems = 60
	// shownProblems is how many undecided problems the page lists.
	shownProblems = 200
	// keptFunctions is how many functions one scan keeps, listedFunctions how many of them one analysis lists, and
	// keptPairs how many pairs of files that change together.
	keptFunctions   = 500
	listedFunctions = 10
	keptPairs       = 200
	// maxCommits is how many commits the coupling analysis reads.
	maxCommits = 300
)

// Facts is what a scan read of a project: its folders and what each holds, and what the analyses that read more than
// the folder graph need. It is what the project keeps, so a change of what is read needs no reading of the code again.
type Facts struct {
	// Folders are the project's folders that hold source files, by their path.
	Folders []Folder `json:"folders"`
	// Read is how many source files were read, by language; Skipped how many could not be read.
	Read    map[string]int `json:"read"`
	Skipped int            `json:"skipped"`
	// Stopped tells whether more files were there than the scan reads.
	Stopped bool `json:"stopped"`
	// Functions are the project's functions worth a look: the ones that decide, run long, take many parameters or
	// nest deep, the most decisions first.
	Functions []Function `json:"functions,omitempty"`
	// Files are the source files whose functions decide, or that the git history changed: what a hotspot and the
	// knowledge concentration read.
	Files []File `json:"files,omitempty"`
	// Clones are the groups of functions that hold the same code, the most copies first.
	Clones []CloneGroup `json:"clones,omitempty"`
	// FileCircles are the groups of files that load each other as they load, the ones that load the most first.
	FileCircles []FileCircle `json:"fileCircles,omitempty"`
	// Together are the pairs of source files, in different folders, that keep changing in the same commit, the most
	// often first.
	Together []Pair `json:"together,omitempty"`
	// Sources are the source files the scan read, and Module the module path a Go import of the project starts with:
	// what an edit's imports are resolved against, without listing the project again.
	Sources []string `json:"sources,omitempty"`
	Module  string   `json:"module,omitempty"`
	// Commits are the commits the history read, the newest first, each with the source files it changed: what explains
	// why a problem's files keep changing. Only the scan that just read the code has them; they are not kept.
	Commits []Commit `json:"-"`
	// Imports are the imports of one file into another, or into another folder, with their lines: what explains how
	// two folders are joined. Only the scan that just read the code has them; they are not kept.
	Imports []Import `json:"-"`
}

// Folder is one part of the project: a folder that holds source files of its own.
type Folder struct {
	// Path is the folder in the project, by slashes; empty for its root.
	Path string `json:"path"`
	// Uses are the folders it reaches into; UsedBy are the folders that reach into it.
	Uses   []string `json:"uses"`
	UsedBy []string `json:"usedBy"`
	// Files is how many source files the folder holds of its own, and Lines how many lines of code they hold.
	Files int `json:"files"`
	Lines int `json:"lines"`
	// Tests is how many test files the folder holds, which are no part of the structure themselves.
	Tests int `json:"tests"`
	// Entry tells whether one of its source files is a way into the project.
	Entry bool `json:"entry"`
}

// Function is one a complexity analysis read: where it is, and how many decisions it makes.
type Function struct {
	Folder string `json:"folder"`
	// Path is the file it is in; Owner the type or class it is a method of, empty for a plain function.
	Path   string `json:"path"`
	Owner  string `json:"owner,omitempty"`
	Name   string `json:"name"`
	Line   int    `json:"line"`
	Points int    `json:"points"`
	Params int    `json:"params,omitempty"`
	Lines  int    `json:"lines,omitempty"`
	Depth  int    `json:"depth,omitempty"`
}

// File is one source file the scan read: what its functions decide, and what the project's git history says of it.
type File struct {
	Path   string `json:"path"`
	Points int    `json:"points"`
	// Changes are the commits that changed it, Authors how many people made them, and TopAuthorChanges how many the
	// person who changed it the most made.
	Changes          int `json:"changes,omitempty"`
	Authors          int `json:"authors,omitempty"`
	TopAuthorChanges int `json:"topAuthorChanges,omitempty"`
	// Untested tells that no test imports it: a Go file whose folder has no test, a script no test imports, directly
	// or through what it loads. False too when the scan cannot tell (another language).
	Untested bool `json:"untested,omitempty"`
}

// CloneGroup is functions that hold the same code: one copy of it, and how many lines it holds.
type CloneGroup struct {
	Copies []CloneCopy `json:"copies"`
	Lines  int         `json:"lines"`
}

// CloneCopy is one function of a clone group.
type CloneCopy struct {
	Path  string `json:"path"`
	Name  string `json:"name"`
	Line  int    `json:"line"`
	Lines int    `json:"lines"`
}

// Commit is one commit of the history: its short hash, day and subject, and the project's source files it changed.
type Commit struct {
	Hash    string
	Date    string
	Subject string
	Files   []string
}

// Pair is two source files that changed in the same commit: how many commits did, out of how many changed the one
// that changes less, and the shortest way each file reaches the other through what the files import, none when it
// does not.
type Pair struct {
	One   string   `json:"one"`
	Two   string   `json:"two"`
	Times int      `json:"times"`
	Of    int      `json:"of,omitempty"`
	There []string `json:"there,omitempty"`
	Back  []string `json:"back,omitempty"`
}

// Problem is something in the structure the person may want to change: which analysis found it, why it is a problem,
// and what could be done about it. Nothing of it is a rule: the person decides, and the agent follows what they
// decide. Its ID names it across scans, so a decision the person made is still there once the code changes around it.
type Problem struct {
	ID      string `json:"id"`
	Rule    string `json:"rule"`
	Said    string `json:"said"`
	Suggest string `json:"suggest"`
	// formerID is the id an older scan gave the same problem, so a decision kept under it is not lost.
	formerID string
	// places are the folders or files the problem is about, as its id names them: what a report of one folder keeps.
	places []string
}

// analysis is what one of the analyses finds in the facts.
type analysis func(Facts, Choices) []Problem

// analyses are what each analysis of the catalogue finds, by its id.
var analyses = map[string]analysis{
	CouplingRule:   couplingProblems,
	FileCircleRule: fileCircleProblems,
	HotspotRule:    hotspotProblems,
	LayeringRule:   layerProblems,
	ForbiddenRule:  forbiddenProblems,
	ComplexityRule: complexProblems,
	LongRule:       longProblems,
	ParameterRule:  parameterProblems,
	NestRule:       nestProblems,
	CloneRule:      cloneProblems,
	KnowledgeRule:  knowledgeProblems,
}

// listedPerRule is how many problems one analysis lists in the report, for the analyses that may find many: one of
// them must not fill the report alone. A problem past it is still found, so a decision on it is kept.
var listedPerRule = map[string]int{
	CouplingRule:   listedFindings,
	FileCircleRule: listedFindings,
	ComplexityRule: listedFunctions,
	LongRule:       listedFunctions,
	ParameterRule:  listedFunctions,
	NestRule:       listedFunctions,
	HotspotRule:    listedFindings,
	CloneRule:      listedFindings,
	KnowledgeRule:  listedFindings,
	ForbiddenRule:  listedFindings,
}

// problems is what the structure does that is worth a decision, by the analyses the project reads, in the order the
// page lists them.
func (f Facts) problems(choices Choices) []Problem {
	found := f.listedProblems(choices)
	if len(found) > listedProblems {
		return found[:listedProblems]
	}
	return found
}

// listedProblems is what each analysis the project reads lists: its first problems, up to what it may list.
func (f Facts) listedProblems(choices Choices) []Problem {
	found := []Problem{}
	for _, rule := range choices.Read() {
		find, known := analyses[rule.ID]
		if !known {
			continue
		}
		found = append(found, firstProblems(find(f, choices), rule.ID)...)
	}
	return found
}

// allProblems is every problem the structure has, listed in the report or not.
func (f Facts) allProblems(choices Choices) []Problem {
	found := []Problem{}
	for _, rule := range choices.Read() {
		if find, known := analyses[rule.ID]; known {
			found = append(found, find(f, choices)...)
		}
	}
	return found
}

// problem is one problem, its id made of the analysis and what it is about, so the same problem keeps its id across
// scans and a decision on it survives the code changing around it.
func problem(rule, key, said, suggest string) Problem {
	return Problem{ID: rule + ":" + key, Rule: rule, Said: said, Suggest: suggest, places: placesOf(rule, key)}
}

// placesOf are the folders or files a problem's key names: the members of a group by "+", the two ends of a
// dependency by "->", and the file of a function, its name after the last ":".
func placesOf(rule, key string) []string {
	if functionRules[rule] {
		if file, _, named := strings.Cut(key, ":"); named {
			return []string{file}
		}
	}
	places := []string{}
	for _, group := range strings.Split(key, "->") {
		places = append(places, strings.Split(group, "+")...)
	}
	return places
}

// functionRules are the analyses whose problem is one function, or a copy of one, named by its file.
var functionRules = map[string]bool{ComplexityRule: true, LongRule: true, ParameterRule: true, NestRule: true, CloneRule: true}

// Within tells whether a problem is about the folder, or something in it; every problem is within the project's own
// folder, named "".
func (p Problem) Within(folder string) bool {
	if folder == "" {
		return true
	}
	for _, place := range p.places {
		if place == folder || strings.HasPrefix(place, folder+"/") {
			return true
		}
	}
	return false
}

// formerly is a problem with the id an older scan gave it.
func (p Problem) formerly(key string) Problem {
	p.formerID = p.Rule + ":" + key
	return p
}

// firstProblems are the first problems of one analysis, as many as it may list in the report.
func firstProblems(found []Problem, rule string) []Problem {
	if limit, capped := listedPerRule[rule]; capped && len(found) > limit {
		return found[:limit]
	}
	return found
}

// folderLabel is a folder as the report writes it: the project's root is a dot.
func folderLabel(folder string) string {
	if folder == "" {
		return "."
	}
	return folder
}

// quote is a name as the report writes it in a sentence, so a path is told from the words around it.
func quote(name string) string { return fmt.Sprintf("`%s`", name) }
