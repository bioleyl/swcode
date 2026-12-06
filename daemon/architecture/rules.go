package architecture

import (
	"slices"
	"strings"
)

// The analyses, by their id. Each is one way of reading the same code: what it looks for is what the project's page
// says of it, and what it finds is a problem the person decides on.
const (
	CircleRule      = "circle"
	FileCircleRule  = "file-circle"
	InstabilityRule = "instability"
	HubRule         = "hub"
	LayeringRule    = "layering"
	OrphanRule      = "orphan"
	ChainRule       = "chain"
	TwinRule        = "twin"
	SizeRule        = "size"
	UntestedRule    = "untested"
	ComplexityRule  = "complexity"
	LongRule        = "long"
	ParameterRule   = "parameters"
	NestRule        = "nesting"
	CouplingRule    = "coupling"
)

// Rule is one of the analyses the scan makes of a project's structure.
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
	{CircleRule, "Circles", "Folders that use each other, so none of them can be read or changed on its own."},
	{FileCircleRule, "Circles between files", "The same, file by file: two files that use each other."},
	{InstabilityRule, "Instability", "A folder many others use that reaches into many of its own: it moves whenever anything it uses moves."},
	{HubRule, "Hubs", "A folder that reaches into too many others: a change in any of them touches it."},
	{LayeringRule, "Layers", "An import that goes against the order of the layers the project declares."},
	{OrphanRule, "Orphans", "A folder nothing reaches into and that is no entry point: dead code, or a part with no way in."},
	{ChainRule, "Long chains", "A folder whose changes reach far: what it uses, and what they use in their turn."},
	{TwinRule, "Near-twins", "Two folders that reach into almost the same folders: one of them, or both, could go."},
	{SizeRule, "Big folders", "A folder that holds a lot of source: a part that is really several."},
	{UntestedRule, "Untested folders", "A folder that holds source files and no test of its own."},
	{ComplexityRule, "Complex functions", "A function that makes many decisions: hard to read, and hard to change."},
	{LongRule, "Long functions", "A function that runs past a screenful: hard to hold in mind, and hard to test."},
	{ParameterRule, "Many parameters", "A function that asks for a lot of values at once: its callers must know too much of it."},
	{NestRule, "Deep nesting", "A function nested inside its own branches: hard to follow, and easy to break."},
	{CouplingRule, "Folders that change together", "Two folders that change in the same commit again and again: they are one part, or they belong together."},
}

// startsOn are the analyses a project reads before it makes a choice of its own.
var startsOn = []string{CircleRule, InstabilityRule, HubRule}

// Choices is what a project made of the analyses: which it reads, and the order of the layers the layering analysis
// reads against. An analysis the project made no choice of is the one it starts on.
type Choices struct {
	// Chosen is the project's choice of each analysis, by its id.
	Chosen map[string]bool `json:"on,omitempty"`
	// Layers is the order of the layers, as the project wrote it: one layer per line, and the folders of a layer by
	// commas. The first line is the layer that uses no other.
	Layers []string `json:"layers,omitempty"`
}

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
