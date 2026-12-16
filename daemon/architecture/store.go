package architecture

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"swcode/daemon/atomicfile"
	"swcode/daemon/hosts"
	"swcode/daemon/protocol"
)

const (
	// keptFolder and keptName are where an older swcode kept a project's structure, in the project itself.
	keptFolder = ".swcode"
	keptName   = "architecture.json"
	// keptNameBytes is how much of the digest of a project's host and folder names its file.
	keptNameBytes = 12
	// keptFolderMode and keptFileMode keep the structures the person's alone, as the rest of the data folder.
	keptFolderMode = 0o700
	keptFileMode   = 0o600
	// listedFolders is how many folders the report lists, the ones that reach into the most first.
	listedFolders = 30
	// toldProblems is how many problems the prompt tells the agent of.
	toldProblems = 8
)

// Decision is what the person made of a problem the report found. None of them is a rule the tool enforces: the
// person decides, and the agent follows what they decided.
type Decision string

const (
	// Accepted: the person accepted the problem as known, or as a false positive, so it is not proposed again.
	Accepted Decision = "accepted"
)

// Acceptor is who accepted a problem: the person, or the agent that called it a false positive. The page shows the
// agent's, so the person sees what the agent let go.
type Acceptor string

const (
	ByPerson Acceptor = "person"
	ByAgent  Acceptor = "agent"
)

// acceptedWords are the decisions an older report kept. They both mean the person looked at the problem and did not
// want it proposed again, which is what Accepted says now.
var acceptedWords = map[Decision]bool{"agreed": true, "refused": true}

// Kept is what a project keeps of its structure: what the scan read, when the code was read, what the person made of
// what could change, and which analyses it reads. It is kept in a folder of the project's own, so the next session
// reads it without reading the code again and the person's choices are not lost.
type Kept struct {
	Facts
	// Derived is when the code was read.
	Derived time.Time `json:"derived"`
	// Analyses is the version of the analyses that read it: a report an older one kept lacks the facts a newer one
	// reads (0 for every report kept before the version was).
	Analyses int `json:"analyses,omitempty"`
	// Decisions are what the person made of each problem, by its id; one whose problem is gone is dropped.
	Decisions map[string]Decision `json:"decisions"`
	// Reasons say why the person accepted a problem, by its id.
	Reasons map[string]string `json:"reasons,omitempty"`
	// AcceptedBy is who accepted each problem, by its id; one left out was the person's, as every decision a report
	// kept before the agent could accept was.
	AcceptedBy map[string]Acceptor `json:"acceptedBy,omitempty"`
	// Choices are the analyses the project reads, the thresholds it changed, and the layers and dependencies it
	// declares.
	Choices Choices `json:"choices"`
}

// AnalysesVersion is raised whenever the scan reads a fact it did not read before, or reads one differently: the
// page's report is read again once, rather than showing a newer analysis finding nothing. 1: the circles of files.
const AnalysesVersion = 1

// Stale tells whether an older version of the analyses read the report: what the newer one reads is not in it.
func (k Kept) Stale() bool { return k.Analyses < AnalysesVersion }

// Problems are what the structure does that is worth a decision, by the analyses the project reads.
func (k Kept) Problems() []Problem { return k.Facts.problems(k.Choices) }

// FindProblem finds a problem the analyses found, listed or beyond the report's cap, so a decision on one the page
// did not list is not lost.
func (k Kept) FindProblem(id string) (Problem, bool) {
	for _, problem := range k.Facts.allProblems(k.Choices) {
		if problem.ID == id {
			return problem, true
		}
	}
	return Problem{}, false
}

// Shown are the problems the page lists: every one the analyses find, the undecided first, up to shownProblems
// undecided ones, and every accepted one whatever its place. The page counts what it lists, so listing fewer than the
// analyses find made the side panel say 12 where the Code health tab said 23.
func (k Kept) Shown() []Problem {
	all := k.Facts.allProblems(k.Choices)
	open := k.undecided(all)
	shown := open[:min(len(open), shownProblems)]
	for _, problem := range all {
		if _, made := k.decidedID(problem); made {
			shown = append(shown, problem)
		}
	}
	return shown
}

// More tells whether the analyses find more undecided problems than the page lists.
func (k Kept) More() bool { return len(k.undecided(k.Facts.allProblems(k.Choices))) > shownProblems }

// Accept keeps a problem accepted, with why and who accepted it.
func (k *Kept) Accept(id, reason string, by Acceptor) {
	if k.Decisions == nil {
		k.Decisions = map[string]Decision{}
	}
	if k.Reasons == nil {
		k.Reasons = map[string]string{}
	}
	if k.AcceptedBy == nil {
		k.AcceptedBy = map[string]Acceptor{}
	}
	k.Decisions[id] = Accepted
	k.Reasons[id] = reason
	k.AcceptedBy[id] = by
}

// Forget leaves a problem undecided again, its reason and who accepted it going with the decision.
func (k *Kept) Forget(id string) {
	delete(k.Decisions, id)
	delete(k.Reasons, id)
	delete(k.AcceptedBy, id)
}

// Acceptor is who accepted a problem; the person for a decision kept before the agent could accept one.
func (k Kept) Acceptor(id string) Acceptor {
	if by, known := k.AcceptedBy[id]; known {
		return by
	}
	return ByPerson
}

// NewSince are the undecided problems the structure has now and did not have when before was kept: what a change
// made between the two scans brought.
func (k Kept) NewSince(before Kept) []Problem {
	if before.Stale() {
		// Older analyses read before: what the newer ones find was not brought by the change.
		return []Problem{}
	}
	known := seenIn(before.Facts.allProblems(before.Choices))
	found := []Problem{}
	for _, problem := range k.undecided(k.Facts.allProblems(k.Choices)) {
		if !known.holds(problem) {
			found = append(found, problem)
		}
	}
	return found
}

// undecided are the problems of a list the person has not made a decision on.
func (k Kept) undecided(problems []Problem) []Problem {
	found := []Problem{}
	for _, problem := range problems {
		if _, made := k.decidedID(problem); !made {
			found = append(found, problem)
		}
	}
	return found
}

// Label is what an analysis is called, as a problem says which one found it; empty for one the catalogue does not
// know any more.
func Label(rule string) string { return labels[rule] }

// Keep is what the scan read, with the decisions the person made of the problems that are still there.
// A decision kept under the id an older scan gave the problem moves to its id now.
func Keep(facts Facts, before Kept, now time.Time) Kept {
	kept := Kept{Facts: facts, Derived: now, Analyses: AnalysesVersion, Decisions: map[string]Decision{}, Choices: before.Choices}
	for _, problem := range facts.allProblems(before.Choices) {
		decided, made := before.decidedID(problem)
		if !made {
			continue
		}
		kept.Accept(problem.ID, before.Reasons[decided], before.Acceptor(decided))
		if kept.Reasons[problem.ID] == "" {
			delete(kept.Reasons, problem.ID)
		}
	}
	return kept
}

// Found is how many undecided problems one analysis finds in the facts kept, whether the project reads it or not: what
// turning it on would bring. An analysis that is not known finds none.
func (k Kept) Found(rule string) int {
	find, known := analyses[rule]
	if !known {
		return 0
	}
	count := 0
	for _, problem := range find(k.Facts, k.Choices) {
		if _, decided := k.decidedID(problem); !decided {
			count++
		}
	}
	return count
}

// decidedID is the id a decision on a problem is kept under: its own, or the one an older scan gave it.
func (k Kept) decidedID(problem Problem) (string, bool) {
	if _, made := k.Decisions[problem.ID]; made {
		return problem.ID, true
	}
	if _, made := k.Decisions[problem.formerID]; made && problem.formerID != "" {
		return problem.formerID, true
	}
	return "", false
}

// Store is where a project's structure is kept: one file per project in the daemon's own data folder, on this
// computer whatever the project's host, so nothing of swcode's is written into the project.
type Store struct {
	// Host is the project's host, where its code is read.
	Host      hosts.Host
	Workspace string
	// Folder is the daemon's folder of kept structures (`<data>/architecture`); empty keeps nothing.
	Folder string
	// Place is the project's host, which with the workspace names the project's file.
	Place protocol.HostRef
	// Saved is told after each save, so the pages showing the project read what it keeps now; nil tells nobody.
	Saved func()
}

// file is where the project's structure is kept: a name made of its host and folder, which may hold any character.
func (s Store) file() string {
	place := s.Place
	// A reference that names no host is this computer's, as an older session's is.
	if place.Value == nil {
		place = protocol.HostRef{Value: protocol.HostRefLocal{}}
	}
	sum := sha256.Sum256([]byte(hosts.Key(place) + "\n" + s.Workspace))
	return filepath.Join(s.Folder, hex.EncodeToString(sum[:keptNameBytes])+".json")
}

// legacyFile is where an older swcode kept the structure: in a folder of the project's own.
func (s Store) legacyFile() string { return s.Host.Paths().Join(s.Workspace, keptFolder, keptName) }

// Load is what the project keeps: nothing when it keeps none, or when the file cannot be read. A structure an older
// swcode kept in the project is read when the daemon keeps none yet, and the next save moves it.
func (s Store) Load(ctx context.Context) (Kept, bool) {
	if s.Folder == "" {
		return Kept{}, false
	}
	data, err := os.ReadFile(s.file())
	if err != nil && s.Host != nil {
		data, err = s.Host.ReadFile(ctx, s.legacyFile())
	}
	if err != nil {
		return Kept{}, false
	}
	var kept Kept
	if json.Unmarshal(data, &kept) != nil {
		return Kept{}, false
	}
	// A report written before acceptance had one answer turned both of its words into it.
	for id, decision := range kept.Decisions {
		if decision != Accepted && acceptedWords[decision] {
			kept.Decisions[id] = Accepted
		}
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
	facts, err := Scan(ctx, s.Host, ScanOptions{Workspace: s.Workspace, Folder: s.Workspace, Choices: stored.Choices})
	if err != nil {
		return Kept{}, err
	}
	// A session that went while its structure was read takes its folder with it: nothing is written there.
	if err := ctx.Err(); err != nil {
		return Kept{}, err
	}
	kept := Keep(facts, stored, now)
	return kept, s.Save(ctx, kept)
}

// Save writes what the project keeps, the folder made private when it is not there, and removes what an older swcode
// kept in the project, which this file now holds.
func (s Store) Save(ctx context.Context, kept Kept) error {
	if s.Folder == "" {
		return nil
	}
	data, err := json.MarshalIndent(kept, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(s.Folder, keptFolderMode); err != nil {
		return err
	}
	if err := atomicfile.Write(s.file(), data, keptFileMode); err != nil {
		return err
	}
	if s.Host != nil {
		_ = s.Host.RemoveFile(ctx, s.legacyFile())
	}
	if s.Saved != nil {
		s.Saved()
	}
	return nil
}

// Scope is what a report covers: the folder it is about, and what was kept before the code was read again, so it can
// say what changed since.
type Scope struct {
	// Root is the folder as the report names it.
	Root string
	// Within is the folder or file of the project the report keeps to, by slashes; "" for the whole project. File
	// tells it names a file: the report lists the file's folder, and keeps its problems to the file.
	Within string
	File   bool
	// Before is what was kept before the code was read again; Had tells whether anything was.
	Before Kept
	Had    bool
}

// explained is what codehealth with a problem's id shows beyond its commits, for the analyses that show more.
var explained = map[string]string{
	CouplingRule:   "codehealth with this problem's id shows how the two files are joined, with the imports of each step.",
	FileCircleRule: "codehealth with this problem's id lists the imports that make the circle, each with its line.",
}

// Text is what the project keeps, as the model reads it: what the project is made of, how many problems are left and
// what changed since the code was last read, and the problems worth a look first. A problem decided on is counted,
// not listed: the decision was made.
func (k Kept) Text(scope Scope) string {
	lines := []string{
		"Code health of " + scope.Root + ", read from " + k.sources() + ".",
		"What the code does now, read on " + k.Derived.Format(time.DateOnly) + ". Nothing here is a rule: the person " +
			"decides, and the agent follows what they decide.",
	}
	if k.Stopped {
		lines = append(lines, fmt.Sprintf("[the scan stopped at %d files: the project holds more]", maxFiles))
	}
	if k.Skipped > 0 {
		lines = append(lines, fmt.Sprintf("[%d source files could not be read]", k.Skipped))
	}
	listed := scope.Within
	if scope.File {
		listed = dirOf(scope.Within)
	}
	lines = append(lines, "", k.folderLines(listed), k.progressLine(scope))
	if problems := k.openWithin(scope.Within); len(problems) > 0 {
		lines = append(lines, problemLines(problems))
	}
	return strings.Join(lines, "\n")
}

// openWithin are the undecided problems about a folder of the project, every one the analyses find.
func (k Kept) openWithin(folder string) []Problem {
	found := []Problem{}
	for _, problem := range k.undecided(k.Facts.allProblems(k.Choices)) {
		if problem.Within(folder) {
			found = append(found, problem)
		}
	}
	return found
}

// progressLine is how many problems are left, how many were accepted, and what changed since the code was last read.
// A report kept to a folder says so, with the whole project's count beside it: a folder's "0 left" read as the
// project's once, and the model told the person every problem was fixed.
func (k Kept) progressLine(scope Scope) string {
	open := k.openWithin(scope.Within)
	accepted := 0
	for _, problem := range k.Facts.allProblems(k.Choices) {
		if _, made := k.decidedID(problem); made && problem.Within(scope.Within) {
			accepted++
		}
	}
	said := fmt.Sprintf("%d problems left in the whole project, by the analyses it reads; %d accepted.", len(open), accepted)
	if scope.Within != "" {
		said = fmt.Sprintf("%d problems left in %s, by the analyses the project reads (%d in the whole project); %d accepted there.",
			len(open), scope.Within, len(k.openWithin("")), accepted)
	}
	if !scope.Had {
		return said
	}
	if scope.Before.Stale() {
		return said + " The analyses changed since the code was last read: what they find now is not what a change brought."
	}
	fixed, brought := Changes(scope.Before.openWithin(scope.Within), open)
	if len(fixed) == 0 && len(brought) == 0 {
		return said + " None fixed or brought since the code was last read."
	}
	said += fmt.Sprintf(" Since the code was last read: %d fixed, %d new.", len(fixed), len(brought))
	if len(fixed) > 0 && len(brought) > 0 {
		said += " A change that fixes one problem by bringing another only moves it: undo it, or tell the person."
	}
	return said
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
func (k Kept) folderLines(within string) string {
	folders := slices.DeleteFunc(slices.Clone(k.Folders), func(folder Folder) bool {
		return within != "" && folder.Path != within && !strings.HasPrefix(folder.Path, within+"/")
	})
	slices.SortStableFunc(folders, func(a, b Folder) int {
		if reached := len(b.Uses) - len(a.Uses); reached != 0 {
			return reached
		}
		return strings.Compare(a.Path, b.Path)
	})
	lines := []string{"Folders, by what they reach into (a map: what uses what finds no problem by itself):"}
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

// problemLines is the problems worth a look first, each with the analysis that found it, its id and what could be done
// about it: each analysis lists its first, so one analysis does not fill the list.
func problemLines(problems []Problem) string {
	listed := []Problem{}
	for _, rule := range rules {
		of := slices.DeleteFunc(slices.Clone(problems), func(problem Problem) bool { return problem.Rule != rule.ID })
		listed = append(listed, firstProblems(of, rule.ID)...)
	}
	shown := listed[:min(len(listed), toldProblems)]
	lines := []string{"The ones to look at first:"}
	for index, problem := range shown {
		lines = append(lines, fmt.Sprintf("%d. [%s] %s", index+1, labels[problem.Rule], problem.Said), "   ID: "+problem.ID, "   Suggest: "+problem.Suggest)
		if explains, said := explained[problem.Rule]; said {
			lines = append(lines, "   Explain: "+explains)
		}
	}
	if more := len(problems) - len(shown); more > 0 {
		lines = append(lines, fmt.Sprintf("[and %d more]", more))
	}
	return strings.Join(lines, "\n")
}
