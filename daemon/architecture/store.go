package architecture

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"swcode/daemon/hosts"
)

const (
	// keptFolder is the folder of a project the tooling owns, where its structure is kept.
	keptFolder = ".swcode"
	// keptName is the file a project's structure is kept in.
	keptName = "architecture.json"
	// listedFolders is how many folders the report lists, the ones that reach into the most first.
	listedFolders = 30
	// toldProblems is how many problems the prompt tells the agent of.
	toldProblems = 8
)

// Decision is what the person made of a problem the report found. None of them is a rule the tool enforces: the
// person decides, and the agent follows what they decided.
type Decision string

const (
	// Agreed: the person said to do what the report suggests.
	Agreed Decision = "agreed"
	// Refused: the person said to leave it, so it is not proposed again.
	Refused Decision = "refused"
)

// decisionWords is what the report says of a problem the person made a decision on; a problem with none says nothing.
var decisionWords = map[Decision]string{
	Agreed:  "The person agreed to this.",
	Refused: "The person said to leave it.",
}

// Kept is what a project keeps of its structure: what the scan read, when the code was read, what the person made of
// what could change, and which analyses it reads. It is kept in a folder of the project's own, so the next session
// reads it without reading the code again and the person's choices are not lost.
type Kept struct {
	Facts
	// Derived is when the code was read.
	Derived time.Time `json:"derived"`
	// Decisions are what the person made of each problem, by its id; one whose problem is gone is dropped.
	Decisions map[string]Decision `json:"decisions"`
	// Choices are the analyses the project reads, and the order of the layers it declares.
	Choices Choices `json:"choices"`
}

// Problems are what the structure does that is worth a decision, by the analyses the project reads.
func (k Kept) Problems() []Problem { return k.Facts.problems(k.Choices) }

// More tells whether the structure has more problems than the report lists.
func (k Kept) More() bool { return len(k.Facts.allProblems(k.Choices)) > listedProblems }

// Undecided are the problems the person has not made a decision on: what a turn's end tells them of.
func (k Kept) Undecided() []Problem {
	found := []Problem{}
	for _, problem := range k.Problems() {
		if _, made := k.Decisions[problem.ID]; !made {
			found = append(found, problem)
		}
	}
	return found
}

// Label is what an analysis is called, as a problem says which one found it; empty for one the catalogue does not
// know any more.
func Label(rule string) string { return labels[rule] }

// Keep is what the scan read, with the decisions the person made of the problems that are still there.
func Keep(facts Facts, decisions map[string]Decision, choices Choices, now time.Time) Kept {
	kept := map[string]Decision{}
	for _, problem := range facts.problems(choices) {
		if decision, made := decisions[problem.ID]; made {
			kept[problem.ID] = decision
		}
	}
	return Kept{Facts: facts, Derived: now, Decisions: kept, Choices: choices}
}

// Store is where a project keeps its structure: one file in a folder of the project's own, on the project's host.
type Store struct {
	Host      hosts.Host
	Workspace string
}

// file is where the project keeps its structure.
func (s Store) file() string { return s.Host.Paths().Join(s.Workspace, keptFolder, keptName) }

// Load is what the project keeps: nothing when it keeps none, or when the file cannot be read.
func (s Store) Load(ctx context.Context) (Kept, bool) {
	data, err := s.Host.ReadFile(ctx, s.file())
	if err != nil {
		return Kept{}, false
	}
	var kept Kept
	if json.Unmarshal(data, &kept) != nil {
		return Kept{}, false
	}
	return kept, true
}

// Read reads the code of the project's folder again and keeps what it read, with the decisions the person made of
// the problems that are still there and the analyses the project reads. It is what a turn's end does with the
// project its turn changed.
func (s Store) Read(ctx context.Context, now time.Time) (Kept, error) {
	if err := ctx.Err(); err != nil {
		return Kept{}, err
	}
	stored, _ := s.Load(ctx)
	facts, err := Scan(ctx, s.Host, s.Workspace, s.Workspace)
	if err != nil {
		return Kept{}, err
	}
	// A session that went while its structure was read takes its folder with it: nothing is written there.
	if err := ctx.Err(); err != nil {
		return Kept{}, err
	}
	kept := Keep(facts, stored.Decisions, stored.Choices, now)
	return kept, s.Save(ctx, kept)
}

// Save writes what the project keeps, the folder made when it is not there.
func (s Store) Save(ctx context.Context, kept Kept) error {
	data, err := json.MarshalIndent(kept, "", "  ")
	if err != nil {
		return err
	}
	return s.Host.WriteFile(ctx, s.file(), data)
}

// Text is what the project keeps, as the model reads it: what the project is made of, what is worth a decision, and
// what the person made of it.
func (k Kept) Text(root string) string {
	lines := []string{
		"Architecture of " + root + ", read from " + k.sources() + ".",
		"What the code does now, read on " + k.Derived.Format(time.DateOnly) + ". Nothing here is a rule: the person " +
			"decides, and the agent follows what they decide.",
	}
	if k.Stopped {
		lines = append(lines, fmt.Sprintf("[the scan stopped at %d files: the project holds more]", maxFiles))
	}
	if k.Skipped > 0 {
		lines = append(lines, fmt.Sprintf("[%d source files could not be read]", k.Skipped))
	}
	lines = append(lines, "", k.folderLines())
	if len(k.Problems()) == 0 {
		lines = append(lines, "Nothing here is worth a decision, by the analyses the project reads.")
	} else {
		lines = append(lines, k.problemLines())
	}
	return strings.Join(lines, "\n")
}

// sources is how much of the project was read, as the report says it.
func (k Kept) sources() string {
	total := 0
	for _, count := range k.Read {
		total += count
	}
	languages := make([]string, 0, len(k.Read))
	for language, count := range k.Read {
		languages = append(languages, fmt.Sprintf("%s %d", language, count))
	}
	slices.Sort(languages)
	return fmt.Sprintf("%d source files (%s)", total, strings.Join(languages, ", "))
}

// folderLines is the project's folders, the ones that reach into the most first.
func (k Kept) folderLines() string {
	folders := slices.Clone(k.Folders)
	slices.SortStableFunc(folders, func(a, b Folder) int {
		if reached := len(b.Uses) - len(a.Uses); reached != 0 {
			return reached
		}
		return strings.Compare(a.Path, b.Path)
	})
	lines := []string{"Folders, by what they reach into:"}
	for index, folder := range folders {
		if index == listedFolders {
			lines = append(lines, fmt.Sprintf("[and %d more folders]", len(folders)-listedFolders))
			break
		}
		lines = append(lines, fmt.Sprintf("- %s: uses %d, used by %d, %d files and %d lines", folderLabel(folder.Path), len(folder.Uses), len(folder.UsedBy), folder.Files, folder.Lines))
	}
	return strings.Join(lines, "\n")
}

// labels are what the analyses are called, by their id, as a problem says which one found it.
var labels = func() map[string]string {
	named := map[string]string{}
	for _, rule := range rules {
		named[rule.ID] = rule.Label
	}
	return named
}()

// problemLines is the problems, each with the analysis that found it, what could be done about it, and what the person
// made of it.
func (k Kept) problemLines() string {
	problems := k.Problems()
	lines := []string{fmt.Sprintf("%d things worth a decision:", min(len(problems), toldProblems))}
	for index, problem := range problems {
		if index == toldProblems {
			lines = append(lines, fmt.Sprintf("[and %d more]", len(problems)-toldProblems))
			break
		}
		lines = append(lines, fmt.Sprintf("%d. [%s] %s", index+1, labels[problem.Rule], problem.Said), "   Suggest: "+problem.Suggest)
		if said := decisionWords[k.Decisions[problem.ID]]; said != "" {
			lines = append(lines, "   "+said)
		}
	}
	return strings.Join(lines, "\n")
}
