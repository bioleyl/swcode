package architecture

import (
	"math"
	"slices"
)

// The limits the analyses read by, by their id. Each id names one of the constants in report.go, so the page can
// change it without another copy of the number.
const (
	hubFanOutLimit        = "hubFanOut"
	unstableFanInLimit    = "unstableFanIn"
	unstableShareLimit    = "unstableShare"
	chainReachLimit       = "chainReach"
	twinShareLimit        = "twinShare"
	twinEdgesLimit        = "twinEdges"
	bigFolderLinesLimit   = "bigFolderLines"
	untestedFilesLimit    = "untestedFiles"
	complexPointsLimit    = "complexPoints"
	longFunctionLimit     = "longFunctionLines"
	manyParametersLimit   = "manyParameters"
	deepNestingLimit      = "deepNesting"
	togetherTimesLimit    = "togetherTimes"
	hotspotChangesLimit   = "hotspotChanges"
	hotspotPointsLimit    = "hotspotPoints"
	knowledgeChangesLimit = "knowledgeChanges"
	knowledgeShareLimit   = "knowledgeShare"
	stableShareLimit      = "stableShare"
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
}

// limits are the thresholds a project may change, in the order the page lists them.
var limits = []Limit{
	{hubFanOutLimit, "Hub reach", "Folders a folder may reach into before it is a hub.", hubFanOut, true},
	{unstableFanInLimit, "Instability fan-in", "Folders that must use a folder before its own reach counts against it.", unstableFanIn, true},
	{unstableShareLimit, "Instability share", "Share of a folder's edges that leave it before it is unstable.", unstableShare, false},
	{chainReachLimit, "Chain reach", "Folders a folder may depend on, through what it uses and what those use, before the chain is long.", chainReach, true},
	{twinShareLimit, "Twin share", "How alike two folders' reaches must be before they are near-twins.", twinShare, false},
	{twinEdgesLimit, "Twin edges", "Edges a folder needs before it can be a near-twin.", twinEdges, true},
	{bigFolderLinesLimit, "Big folder lines", "Code lines a folder may hold before it is big.", bigFolderLines, true},
	{untestedFilesLimit, "Untested files", "Source files a folder must hold before it needs a test.", untestedFiles, true},
	{complexPointsLimit, "Complex function decisions", "Decisions a function may make before it is complex.", complexPoints, true},
	{longFunctionLimit, "Long function lines", "Lines a function may hold before it is long.", longFunctionLines, true},
	{manyParametersLimit, "Many parameters", "Parameters a function may take before it has too many.", manyParameters, true},
	{deepNestingLimit, "Deep nesting", "Control-flow blocks a function may nest before it is deep.", deepNesting, true},
	{togetherTimesLimit, "Folders changing together", "Commits a pair of folders must change in together.", togetherTimes, true},
	{hotspotChangesLimit, "Hotspot changes", "Commits a file must change in before it can be a hotspot.", hotspotChanges, true},
	{hotspotPointsLimit, "Hotspot decisions", "Decisions a file's functions must make before it is a hotspot.", hotspotPoints, true},
	{knowledgeChangesLimit, "Knowledge changes", "Commits a file must change in before one author can be said to own it.", knowledgeChanges, true},
	{knowledgeShareLimit, "Knowledge share", "Share of a file's commits one author must make before only they know it.", knowledgeShare, false},
	{stableShareLimit, "Stable share", "Instability under which a folder counts as stable.", stableShare, false},
	{cloneLinesLimit, "Clone lines", "Lines a function must hold before its copies are worth telling.", cloneLines, true},
	{cloneTokensLimit, "Clone tokens", "Tokens a function must hold before its copies are worth telling.", cloneTokens, true},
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
