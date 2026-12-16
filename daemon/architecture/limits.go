package architecture

import (
	"math"
	"slices"
)

// The limits the analyses read by, by their id. Each id names one of the constants in report.go, so the page can
// change it without another copy of the number.
const (
	complexPointsLimit    = "complexPoints"
	longFunctionLimit     = "longFunctionLines"
	manyParametersLimit   = "manyParameters"
	deepNestingLimit      = "deepNesting"
	togetherTimesLimit    = "togetherTimes"
	togetherShareLimit    = "togetherShare"
	hotspotChangesLimit   = "hotspotChanges"
	hotspotPointsLimit    = "hotspotPoints"
	knowledgeChangesLimit = "knowledgeChanges"
	knowledgeShareLimit   = "knowledgeShare"
	cloneLinesLimit       = "cloneLines"
	cloneTokensLimit      = "cloneTokens"
)

// Limit is one threshold an analysis reads by, as the project's page shows it: what it is called, what it means,
// its default, and whether it counts something whole or reads a share.
type Limit struct {
	ID      string  `json:"id"`
	Label   string  `json:"label"`
	Said    string  `json:"said"`
	Default float64 `json:"default"`
	Whole   bool    `json:"whole"`
	// Rule is the analysis that reads by it, so the page shows it on that analysis' row.
	Rule string `json:"rule"`
}

// limits are the thresholds a project may change, in the order the page lists them.
var limits = []Limit{
	{complexPointsLimit, "Decisions", "Decisions a function may make before it is complex.", complexPoints, true, ComplexityRule},
	{longFunctionLimit, "Lines", "Lines a function may hold before it is long.", longFunctionLines, true, LongRule},
	{manyParametersLimit, "Parameters", "Parameters a function may take before it has too many.", manyParameters, true, ParameterRule},
	{deepNestingLimit, "Blocks", "Control-flow blocks a function may nest before it is deep.", deepNesting, true, NestRule},
	{togetherTimesLimit, "Commits", "Commits two files must change in together.", togetherTimes, true, CouplingRule},
	{togetherShareLimit, "Share", "Share of the commits of the file that changes less that must change the other too.", togetherShare, false, CouplingRule},
	{hotspotChangesLimit, "Commits", "Commits a file must change in before it can be a hotspot.", hotspotChanges, true, HotspotRule},
	{hotspotPointsLimit, "Decisions", "Decisions a file's functions must make before it is a hotspot.", hotspotPoints, true, HotspotRule},
	{knowledgeChangesLimit, "Commits", "Commits a file must change in before one author can be said to own it.", knowledgeChanges, true, KnowledgeRule},
	{knowledgeShareLimit, "Share", "Share of a file's commits one author must make before only they know it.", knowledgeShare, false, KnowledgeRule},
	{cloneLinesLimit, "Lines", "Lines a function must hold before its copies are worth telling.", cloneLines, true, CloneRule},
	{cloneTokensLimit, "Tokens", "Tokens a function must hold before its copies are worth telling.", cloneTokens, true, CloneRule},
}

// Limits are every threshold a project may change, in the order its page lists them.
func Limits() []Limit { return slices.Clone(limits) }

// LimitByID finds one threshold of the catalogue, as a project's page names it.
func LimitByID(id string) (Limit, bool) {
	for _, limit := range limits {
		if limit.ID == id {
			return limit, true
		}
	}
	return Limit{}, false
}

// Limit is the value a project reads a threshold by: the one it changed, or the default.
func (c Choices) Limit(id string) float64 {
	if value, changed := c.Thresholds[id]; changed {
		return value
	}
	if limit, known := LimitByID(id); known {
		return limit.Default
	}
	return 0
}

// limitCount is a threshold as a whole number of folders, lines, commits or points.
func (c Choices) limitCount(id string) int { return int(math.Round(c.Limit(id))) }
