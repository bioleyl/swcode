package architecture

import (
	"fmt"
	"path"
	"slices"
	"strings"
)

// importsPerStep is how many imports a step of a path names before it counts the rest.
const importsPerStep = 3

// Explain is what lies behind a problem, from what the scan just read: for two files that change together, each way one
// reaches the other and the imports that make every step of it; for every problem, the latest commits that changed it.
// The analysis says where changes cost; this lets the model see why, and judge what structure would make them small.
func (f Facts) Explain(problem Problem) string {
	lines := []string{fmt.Sprintf("[%s] %s", Label(problem.Rule), problem.Said), "ID: " + problem.ID, "Suggest: " + problem.Suggest}
	if pair, found := f.pairOf(problem); found {
		lines = append(lines, "", f.explainPath(pair.There, pair.One, pair.Two), "", f.explainPath(pair.Back, pair.Two, pair.One))
	}
	if circle, found := f.circleOf(problem); found {
		lines = append(lines, "", f.circleLines(circle))
	}
	lines = append(lines, "", f.commitLines(problem))
	return strings.Join(lines, "\n")
}

// circleOf is the circle of files a problem is about.
func (f Facts) circleOf(problem Problem) (FileCircle, bool) {
	if problem.Rule != FileCircleRule {
		return FileCircle{}, false
	}
	for _, circle := range f.FileCircles {
		if problem.ID == FileCircleRule+":"+circle.Files[0] {
			return circle, true
		}
	}
	return FileCircle{}, false
}

// circleLines are the imports that make a circle, each with its line, the cheapest to break marked: the model sees
// what each file takes from the next, and which import is worth moving.
func (f Facts) circleLines(circle FileCircle) string {
	in := map[string]bool{}
	for _, file := range circle.Files {
		in[file] = true
	}
	found := []string{}
	for _, one := range f.Imports {
		if !in[one.From] || !in[one.To] {
			continue
		}
		at := one.From
		if one.Line > 0 {
			at = fmt.Sprintf("%s:%d", one.From, one.Line)
		}
		line := fmt.Sprintf("- %s imports %s", at, one.To)
		if !one.Loaded {
			line += " (types only, or loaded later)"
		}
		if len(circle.Break) == 2 && one.From == circle.Break[0] && one.To == circle.Break[1] {
			line += " (the cheapest to break)"
		}
		found = append(found, line)
	}
	if len(found) == 0 {
		return "The imports of the circle are read with the code: read it again to see them."
	}
	slices.Sort(found)
	return strings.Join(append([]string{"The imports that make the circle, each with its line (open each to see what it takes):"}, found...), "\n")
}

// commitLines are the latest commits that changed what a problem is about — both files of a pair, any file of the
// others' — with what else each changed: the change that keeps landing there is what a better structure would make
// small, and the model reads it here rather than guessing it from the code alone.
func (f Facts) commitLines(problem Problem) string {
	if len(problem.places) == 0 || slices.Contains(problem.places, "") {
		return "The history is not read for a problem of the whole project."
	}
	every := problem.Rule == CouplingRule
	found := []string{}
	total := 0
	for _, commit := range f.Commits {
		if !commit.touches(problem.places, every) {
			continue
		}
		total++
		if len(found) < commitsExplained {
			found = append(found, commit.line(problem.places))
		}
	}
	if total == 0 {
		return "No commit of the history read changed it (the history is read for the project's own folder, in git, " +
			"and only when the code was just read)."
	}
	lines := []string{fmt.Sprintf("The latest commits that changed it (%d of the %d read, newest first), with what else each changed. "+
		"Read what they have in common: the change that keeps landing here is what a better structure would make small "+
		"(each case in a place of its own, one source the rest is made from, a contract written once); if they have "+
		"nothing in common, the structure is not what costs.", len(found), total)}
	return strings.Join(append(lines, found...), "\n")
}

// commitsExplained is how many commits an explanation lists, and alsoNamed how many other files a commit's line names.
const (
	commitsExplained = 12
	alsoNamed        = 4
)

// touches tells whether a commit changed a file in the places: one of them, or each of them when every is set.
func (c Commit) touches(places []string, every bool) bool {
	for _, place := range places {
		hit := slices.ContainsFunc(c.Files, func(name string) bool { return name == place || strings.HasPrefix(name, place+"/") })
		if every && !hit {
			return false
		}
		if !every && hit {
			return true
		}
	}
	return every
}

// line is one commit as an explanation lists it: its day, hash and subject, and the other files it changed.
func (c Commit) line(places []string) string {
	others := slices.DeleteFunc(slices.Clone(c.Files), func(name string) bool {
		return slices.ContainsFunc(places, func(place string) bool { return name == place || strings.HasPrefix(name, place+"/") })
	})
	line := fmt.Sprintf("- %s %s %s", c.Date, c.Hash, c.Subject)
	if len(others) == 0 {
		return line
	}
	named := others[:min(len(others), alsoNamed)]
	line += " (also " + strings.Join(named, ", ")
	if more := len(others) - len(named); more > 0 {
		line += fmt.Sprintf(" and %d more", more)
	}
	return line + ")"
}

// pairOf is the pair of files a problem of files that change together is about.
func (f Facts) pairOf(problem Problem) (Pair, bool) {
	if problem.Rule != CouplingRule {
		return Pair{}, false
	}
	for _, pair := range f.Together {
		if problem.ID == CouplingRule+":"+pair.One+"+"+pair.Two {
			return pair, true
		}
	}
	return Pair{}, false
}

// explainPath is one way from a file to another, each step with the imports that make it.
func (f Facts) explainPath(steps []string, from, to string) string {
	if steps == nil {
		return fmt.Sprintf("%s does not use %s, directly or through other files.", from, to)
	}
	lines := []string{fmt.Sprintf("%s reaches %s: %s", from, to, pathLine(steps))}
	for index := 0; index+1 < len(steps); index++ {
		lines = append(lines, f.stepLine(steps[index], steps[index+1]))
	}
	return strings.Join(lines, "\n")
}

// stepLine is one file reaching another, with the imports that make it: the line each is written on, and what it
// names (the file, or its package).
func (f Facts) stepLine(from, to string) string {
	shown, count := []string{}, 0
	for _, one := range f.Imports {
		if one.From != from || (one.To != to && (one.To != one.Folder || one.Folder != dirOf(to))) {
			continue
		}
		count++
		if count <= importsPerStep {
			shown = append(shown, importLine(one))
		}
	}
	if count > importsPerStep {
		shown = append(shown, fmt.Sprintf("%d more", count-importsPerStep))
	}
	if count == 0 {
		shown = append(shown, "the imports are read again with the code")
	}
	return fmt.Sprintf("- %s → %s: %s", from, to, strings.Join(shown, "; "))
}

// importLine is one import: where it is written and the file or folder it reaches.
func importLine(one Import) string {
	at := path.Base(one.From)
	if one.Line > 0 {
		at = fmt.Sprintf("%s:%d", at, one.Line)
	}
	target := one.To
	if one.To != one.Folder {
		target = path.Base(one.To)
	}
	return at + " imports " + target
}
