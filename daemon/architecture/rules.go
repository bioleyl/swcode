package architecture

import (
	"slices"
	"strings"
)

// The analyses, by their id. Each reads a fact that costs something on its own: code that keeps changing together,
// files that cannot load without each other, a file both complex and often changed, a function hard to read, a copy,
// the rules the person declared. Which folder uses which explains a problem and finds none by itself: a folder that
// reaches far may cost nothing. A circle of files that use each other is the one shape of the graph that costs on its
// own, read file by file: none of its files is read, changed or tested alone. Imports of types count.
const (
	CouplingRule   = "coupling"
	FileCircleRule = "file-circle"
	HotspotRule    = "hotspot"
	LayeringRule   = "layering"
	ForbiddenRule  = "forbidden"
	ComplexityRule = "complexity"
	LongRule       = "long"
	ParameterRule  = "parameters"
	NestRule       = "nesting"
	CloneRule      = "clone"
	KnowledgeRule  = "knowledge"
)

// Rule is one of the analyses the scan makes of a project.
type Rule struct {
	// ID names the analysis, and is what a problem says it broke.
	ID string `json:"id"`
	// Label is what the project's page calls it.
	Label string `json:"label"`
	// Said is what it looks for, as the page says it.
	Said string `json:"said"`
}

// rules are the analyses, in the order the project's page lists them.
var rules = []Rule{
	{CouplingRule, "Files that change together", "Two files in different folders that change in the same commit most of the time, though neither only uses the other: they use each other, or the same thing is written in both."},
	{FileCircleRule, "Files that use each other", "Files that import each other, directly or through others, types included: none of them can be read, changed or tested without all the others."},
	{HotspotRule, "Hotspots", "A file that changes often and makes many decisions: every change there is risky."},
	{LayeringRule, "Layers", "An import that goes against the order of the layers the project declares."},
	{ForbiddenRule, "Forbidden dependencies", "A folder that reaches into another the project forbade."},
	{ComplexityRule, "Complex functions", "A function that makes many decisions: hard to read, and hard to change."},
	{LongRule, "Long functions", "A function that runs past a screenful: hard to hold in mind, and hard to test."},
	{ParameterRule, "Many parameters", "A function that asks for a lot of values at once: its callers must know too much of it."},
	{NestRule, "Deep nesting", "A function nested inside its own branches: hard to follow, and easy to break."},
	{CloneRule, "Clones", "Functions that hold the same code: a change in one must be made in all of them."},
	{KnowledgeRule, "Knowledge concentration", "A file one person changes again and again: only they know it."},
}

// startsOn are the analyses a project reads before it makes a choice of its own. Layers and forbidden dependencies
// find nothing until the project declares them.
var startsOn = []string{CouplingRule, FileCircleRule, HotspotRule, LayeringRule, ForbiddenRule, ComplexityRule}

// Choices is what a project made of the analyses: which it reads, and the order of the layers the layering analysis
// reads against. An analysis the project made no choice of is the one it starts on.
type Choices struct {
	// Chosen is the project's choice of each analysis, by its id.
	Chosen map[string]bool `json:"on,omitempty"`
	// Layers is the order of the layers, as the project wrote them: one layer per line, and the folders of a layer by
	// commas. The first line is the layer that uses no other.
	Layers []string `json:"layers,omitempty"`
	// Forbidden are the dependencies the project forbade, as it wrote them: one `from -> to` per line, each a folder
	// or a prefix of one.
	Forbidden []string `json:"forbidden,omitempty"`
	// Thresholds are the changes the project made to the analyses' thresholds, by their id; a threshold left out is
	// the default in report.go.
	Thresholds map[string]float64 `json:"thresholds,omitempty"`
}

// Recommended tells whether an analysis is one a project starts on: the page's Recommended set.
func Recommended(rule string) bool { return slices.Contains(startsOn, rule) }

// Rules are every analysis there is, in the order the project's page lists them.
func Rules() []Rule { return slices.Clone(rules) }

// On tells whether one of the analyses is read.
func (c Choices) On(rule string) bool {
	if made, chosen := c.Chosen[rule]; chosen {
		return made
	}
	return slices.Contains(startsOn, rule)
}

// Read are the analyses the project reads, in the order the page lists them.
func (c Choices) Read() []Rule {
	found := []Rule{}
	for _, rule := range rules {
		if c.On(rule.ID) {
			found = append(found, rule)
		}
	}
	return found
}

// layers is the order the layering analysis reads, as the project wrote it: each line a layer of folders, by commas.
// A line that names nothing is no layer.
func (c Choices) layers() [][]string {
	found := [][]string{}
	for _, line := range c.Layers {
		folders := []string{}
		for _, part := range strings.Split(line, ",") {
			if folder := strings.TrimSpace(part); folder != "" {
				folders = append(folders, folder)
			}
		}
		if len(folders) > 0 {
			found = append(found, folders)
		}
	}
	return found
}

// Forbidden is one dependency the project forbade: a folder under From may not reach into one under To.
type Forbidden struct {
	From string
	To   string
}

// forbidden are the dependencies the project forbade, as the lines it wrote them in: `from -> to`, each a folder or a
// prefix of one. A line that names no folder on either side is no rule.
func (c Choices) forbidden() []Forbidden {
	found := []Forbidden{}
	for _, line := range c.Forbidden {
		from, to, cut := strings.Cut(line, "->")
		if !cut {
			continue
		}
		from, to = strings.TrimSpace(from), strings.TrimSpace(to)
		if from == "" || to == "" {
			continue
		}
		found = append(found, Forbidden{From: from, To: to})
	}
	return found
}
