package tools

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"swcode/daemon/architecture"
	"swcode/daemon/hosts"
	"swcode/daemon/protocol"
)

// codeHealthName is what the model calls the architecture tool: the code's health is more than its folders now, its
// functions, copies and history too.
const codeHealthName = "codehealth"

type architectureInput struct {
	// Path is the folder to report on; the whole project when it is empty.
	Path string `json:"path"`
}

// architectureTool reads the project's structure from its code and keeps it, so the agent follows the structure the
// project has rather than inventing one, and the decisions the person made of what could change are not lost.
var architectureTool = Define(Spec[architectureInput]{
	Check: func(ctx context.Context, input architectureInput, tc *Context) Check {
		folder, problem := resolveTarget(ctx, tc, orHere(input.Path))
		if problem != "" {
			return Refuse(problem)
		}
		if info, err := tc.Host.FileInfo(ctx, folder); err != nil || info.Kind != hosts.KindDirectory {
			return Refuse(orHere(input.Path) + " is not a folder.")
		}
		return Ready(func(ctx context.Context) Outcome {
			store := structureOf(tc)
			before, had := store.Load(ctx)
			// The whole project is read whatever folder is asked about: a folder read alone has no users outside it,
			// and its parts would read as orphans and its folders as unstable.
			report, err := architecture.Scan(ctx, tc.Host, architecture.ScanOptions{
				Workspace: tc.Workspace, Folder: tc.Workspace, Choices: before.Choices,
			})
			if err != nil {
				return Failure(err.Error(), "failed")
			}
			kept := architecture.Keep(report, before, time.Now())
			relative := WorkspacePath(tc.Host.Paths(), tc.Workspace, folder)
			within := relative
			if within == hereName {
				within = ""
			}
			output := kept.Text(architecture.Scope{Root: reportName(relative), Within: within, Before: before, Had: had})
			if err := store.Save(ctx, kept); err != nil {
				output += "\n[the structure could not be kept: " + err.Error() + "]"
			}
			return Outcome{Display: Text(output), Meta: counted(len(report.Folders), "folder", "folders"), OK: true, Output: output}
		}, nil)
	},
	Description: "Reads the project’s structure from its code and keeps it: which folder reaches into which, by the imports its source files make. It lists the folders and what each uses, how many problems are left and what changed since it was last read, and the problems to look at first, each with its id and what could be done about it. With a path, the whole project is still read, and the report keeps to that folder. Use it before you add a folder or make one folder reach into another, so you follow the structure the project has and the decisions it keeps rather than inventing one.",
	Input: Object(
		Optional("path", searchRoot.Describe("A folder of the project to report on; the whole project when left out.")),
	),
	// The model calls it by what it checks; the app and the sessions' events keep the tool's first name.
	Function: codeHealthName,
	Name:     protocol.ToolNameArchitecture,
	Subject:  reads[architectureInput],
	Summarize: func(input architectureInput) string {
		if input.Path == "" {
			return "the project"
		}
		return input.Path
	},
})

// structureOf is where the session's project keeps its structure: the daemon's folder, by its host and folder.
func structureOf(tc *Context) architecture.Store {
	return architecture.Store{Host: tc.Host, Workspace: tc.Workspace, Folder: tc.ArchitectureFolder, Place: tc.HostRef}
}

// reportName is the folder as the report names it: the project's own folder is "the project".
func reportName(relative string) string {
	if relative == hereName {
		return "the project"
	}
	return relative
}

type acceptProblemInput struct {
	// ProblemID is the problem's own id, as the codehealth report prints it.
	ProblemID string `json:"problemId"`
	// Reason says why it is accepted: a false positive, or a problem the person chose to live with.
	Reason string `json:"reason"`
}

// acceptProblemTool keeps one problem the codehealth report found as accepted, with its reason, so neither this
// session nor a later one proposes it again.
var acceptProblemTool = Define(Spec[acceptProblemInput]{
	Check: func(_ context.Context, input acceptProblemInput, tc *Context) Check {
		if strings.TrimSpace(input.Reason) == "" {
			return Refuse("Say why the problem is accepted.")
		}
		return Ready(func(ctx context.Context) Outcome {
			store := structureOf(tc)
			kept, _ := store.Load(ctx)
			problem, found := kept.FindProblem(input.ProblemID)
			if !found {
				// A problem an edit brought is not in the kept report until the code is read again.
				kept = readAgain(ctx, tc, kept)
				problem, found = kept.FindProblem(input.ProblemID)
			}
			if !found {
				return Failure(fmt.Sprintf("There is no problem %q among what the project's analyses find: the report's folders alone do not make one. Read the report again with codehealth.", input.ProblemID), "not found")
			}
			reason := strings.TrimSpace(input.Reason)
			kept.Accept(input.ProblemID, reason, architecture.ByAgent)
			if err := store.Save(ctx, kept); err != nil {
				return Failure("The acceptance could not be kept: "+err.Error(), "failed")
			}
			said := fmt.Sprintf("Accepted %q (%s). The project keeps it accepted, so it is not proposed again, and the person sees that you accepted it. Why: %s", problem.Said, architecture.Label(problem.Rule), reason)
			return Outcome{Display: Text(said), Meta: "accepted", OK: true, Output: said}
		}, nil)
	},
	Description: "Accepts one problem the project’s code health analyses found, with the reason: a false positive, or code that is right as it is. The project keeps it accepted, marked as yours for the person to see, and neither this session nor a later one proposes it again. The ids are in the codehealth report and in an edit’s result. Never accept a problem only to silence it: fix what you can.",
	Input: Object(
		Required("problemId", String().Describe("The problem's id, as the codehealth report or an edit's result prints it.")),
		Required("reason", String().Trimmed().Min(1).Describe("Why it is accepted: a false positive, or a problem the person chose to live with.")),
	),
	Name:    protocol.ToolNameAcceptproblem,
	Subject: reads[acceptProblemInput],
	Summarize: func(input acceptProblemInput) string {
		return input.ProblemID
	},
})

const (
	// architectureNotes is how many edits of one turn are told what they brought: past it the turn's end lists the rest,
	// so a turn spent fixing does not become a turn spent answering notes.
	architectureNotes = 3
	// architectureLater is what the edit past the last note is told, once.
	architectureLater = "[The project's code health analyses say nothing more to this turn's edits: what the turn brings is listed when it ends.]"
)

// ArchitectureTurn is what one turn has told the model of the architecture: the problems it named, each once, and how
// many edits were told.
type ArchitectureTurn struct {
	mu    sync.Mutex
	told  map[string]bool
	notes int
}

// NewArchitectureTurn is a turn that told nothing yet.
func NewArchitectureTurn() *ArchitectureTurn { return &ArchitectureTurn{told: map[string]bool{}} }

// note is what an edit is told of what it did to the problems: the ones it brought that this turn has not named, and
// nothing past the turn's last note but, once, that the turn's end tells the rest.
func (t *ArchitectureTurn) note(change architecture.EditChange) string {
	t.mu.Lock()
	defer t.mu.Unlock()
	change.Brought = slices.DeleteFunc(change.Brought, func(problem architecture.Problem) bool { return t.told[problem.ID] })
	if len(change.Brought) == 0 {
		return architecture.EditText(change)
	}
	t.notes++
	if t.notes > architectureNotes {
		if t.notes == architectureNotes+1 {
			return architectureLater
		}
		return ""
	}
	for _, problem := range change.Brought {
		t.told[problem.ID] = true
	}
	return architecture.EditText(change)
}

// architectureNote is what an edit's result tells the model of what the edit did to the problems: a function it
// pushed past a threshold, an import that makes a circle or goes against the project's rules, and how many it fixed.
// Nothing where the project does not read its architecture, or for a file outside the workspace.
func architectureNote(ctx context.Context, tc *Context, path, before, after string) string {
	if tc.Architecture == nil || tc.Workspace == "" {
		return ""
	}
	name := WorkspacePath(tc.Host.Paths(), tc.Workspace, path)
	if strings.HasPrefix(name, "..") {
		return ""
	}
	kept, _ := structureOf(tc).Load(ctx)
	if text := tc.Architecture.note(kept.EditProblems(name, before, after)); text != "" {
		return "\n\n" + text
	}
	return ""
}

// readAgain is what was kept with the code read again, so a problem one of the session's edits brought is found;
// what was kept, when the code cannot be read.
func readAgain(ctx context.Context, tc *Context, kept architecture.Kept) architecture.Kept {
	report, err := architecture.Scan(ctx, tc.Host, architecture.ScanOptions{Workspace: tc.Workspace, Folder: tc.Workspace, Choices: kept.Choices})
	if err != nil {
		return kept
	}
	return architecture.Keep(report, kept, time.Now())
}
