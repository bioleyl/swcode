package architecture

import (
	"fmt"
	"strings"
)

// The thresholds the analyses read by: each is one place, so what the report calls a problem is read without reading
// every analysis.
const (
	// hubFanOut is how many folders a folder reaches into before the report calls it a hub.
	hubFanOut = 8
	// unstableFanIn is how many folders must use a folder before its own reach counts against it.
	unstableFanIn = 3
	// unstableShare is the share of its own edges that makes a folder unstable: out / (in + out).
	unstableShare = 0.7
	// chainReach is how many folders a folder may depend on, through what it uses and what those use, before the report
	// says so.
	chainReach = 6
	// twinShare is how alike two folders' reaches must be before the report calls them near-twins.
	twinShare = 0.8
	// twinEdges is how many edges a folder must have before its reach says anything of a twin: two leaves that share
	// one dependency and one user are no evidence of one.
	twinEdges = 3
	// bigFolderLines is how many lines of code, not comments or blank lines, a folder holds before the report calls it
	// big.
	bigFolderLines = 2000
	// untestedFiles is how many source files a folder must hold before the report asks for a test of its own.
	untestedFiles = 3
	// complexPoints is how many decisions a function makes before the report calls it complex.
	complexPoints = 15
	// longFunctionLines is how many lines a function holds before the report calls it long.
	longFunctionLines = 40
	// manyParameters is how many parameters a function takes before the report says so.
	manyParameters = 4
	// deepNesting is how many blocks of control flow a function may hold another inside before the report says so.
	deepNesting = 3
	// togetherTimes is how often two folders must change in the same commit before the report says so.
	togetherTimes = 5
	// hotspotChanges is how many commits must change a file, and hotspotPoints how many decisions its functions must
	// make, before the report calls it a hotspot.
	hotspotChanges = 8
	hotspotPoints  = 20
	// knowledgeChanges is how many commits must change a file, and knowledgeShare the share of them one author must
	// hold, before the report says only one person knows it.
	knowledgeChanges = 10
	knowledgeShare   = 0.8
	// stableShare is the instability under which a folder is stable enough to count as one others depend on, and
	// unstableShare above which the one it reaches into counts as volatile.
	stableShare = 0.3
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
	// keptFunctions is how many functions one scan keeps, listedFunctions how many of them one analysis lists, and
	// listedTogether how many pairs of folders.
	keptFunctions   = 500
	listedFunctions = 10
	listedTogether  = 20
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
	// FileCircles are the groups of files that use each other.
	FileCircles [][]string `json:"fileCircles,omitempty"`
	// Together are the pairs of folders that change in the same commit, the most often first.
	Together []Pair `json:"together,omitempty"`
	// Sources are the source files the scan read, and Module the module path a Go import of the project starts with:
	// what an edit's imports are resolved against, without listing the project again.
	Sources []string `json:"sources,omitempty"`
	Module  string   `json:"module,omitempty"`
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
	// Tested tells whether a test file reaches into the folder, whether it sits in it or elsewhere.
	Tested bool `json:"tested,omitempty"`
	// UI tells whether every file in it is a component, which the project's own browser tests exercise, not unit tests.
	UI bool `json:"ui,omitempty"`
	// Facade tells whether every file in it only re-exports another: a facade holds no code of its own to test.
	Facade bool `json:"facade,omitempty"`
	// LoadedBy is the folder that loads this one's files through a glob (`import.meta.glob('./pages/**/*.ts')`), if
	// one does: the folders one glob loads are the parts of one set.
	LoadedBy string `json:"loadedBy,omitempty"`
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

// Pair is two folders that changed in the same commit, and how many commits they did.
type Pair struct {
	One   string `json:"one"`
	Two   string `json:"two"`
	Times int    `json:"times"`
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
	CircleRule:      circleProblems,
	FileCircleRule:  fileCircleProblems,
	InstabilityRule: instabilityProblems,
	HubRule:         hubProblems,
	LayeringRule:    layerProblems,
	OrphanRule:      orphanProblems,
	ChainRule:       chainProblems,
	TwinRule:        twinProblems,
	SizeRule:        sizeProblems,
	UntestedRule:    untestedProblems,
	ComplexityRule:  complexProblems,
	LongRule:        longProblems,
	ParameterRule:   parameterProblems,
	NestRule:        nestProblems,
	CouplingRule:    couplingProblems,
	HotspotRule:     hotspotProblems,
	CloneRule:       cloneProblems,
	KnowledgeRule:   knowledgeProblems,
	StableRule:      stableProblems,
	ForbiddenRule:   forbiddenProblems,
}

// listedPerRule is how many problems one analysis lists in the report, for the analyses that may find many: one of
// them must not fill the report alone. A problem past it is still found, so a decision on it is kept.
var listedPerRule = map[string]int{
	ChainRule:      listedChains,
	TwinRule:       listedTwins,
	ComplexityRule: listedFunctions,
	LongRule:       listedFunctions,
	ParameterRule:  listedFunctions,
	NestRule:       listedFunctions,
	HotspotRule:    listedFindings,
	CloneRule:      listedFindings,
	KnowledgeRule:  listedFindings,
	StableRule:     listedFindings,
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

// names is the folders of a group, as one list.
func names(group []string) string {
	switch len(group) {
	case 1:
		return folderLabel(group[0])
	case 2:
		return folderLabel(group[0]) + " and " + folderLabel(group[1])
	default:
		return strings.Join(group[:len(group)-1], ", ") + " and " + folderLabel(group[len(group)-1])
	}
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
