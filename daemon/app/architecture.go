package app

import (
	"context"
	"math"
	"net/http"
	"slices"
	"strings"
	"time"

	"swcode/daemon/architecture"
	"swcode/daemon/protocol"
)

// notReadYet is what the page hears when the project keeps no structure yet: nothing has read its code.
const notReadYet = "The project's structure has not been read yet: read the code first."

// noSuchProblem is what the page hears when the problem it names is not in the structure the project keeps.
const noSuchProblem = "There is no such problem in the project's structure."

// noSuchRule is what the page hears when the analysis it names is not one of those there are.
const noSuchRule = "There is no such analysis of a project's structure."

// noSuchThreshold is what the page hears when it names a threshold the analyses do not read by.
const noSuchThreshold = "There is no such threshold for a project's structure."

// missingReason is what the page hears when a problem is accepted without saying why.
const missingReason = "Say why the problem is accepted."

// badThreshold is what the page hears when a threshold is neither a whole number above zero nor a share from 0 to 1.
const badThreshold = "A threshold must be a whole number above zero, or a share above 0 and at most 1."

// architectureRoutes are a project's page's: what the project keeps of its structure, reading the code again to keep
// it, what the person made of each problem the report found, and which analyses the project reads.
func (a *App) architectureRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET "+protocol.EndpointArchitecture, func(response http.ResponseWriter, request *http.Request) {
		project, found := a.Projects.ByID(request.URL.Query().Get(protocol.ProjectParam))
		if !found {
			fail(response, http.StatusNotFound, noProject)
			return
		}
		answer(response, a.architectureOf(request.Context(), project, false))
	})
	mux.HandleFunc("POST "+protocol.EndpointArchitecture, func(response http.ResponseWriter, request *http.Request) {
		project, found := a.Projects.ByID(request.URL.Query().Get(protocol.ProjectParam))
		if !found {
			fail(response, http.StatusNotFound, noProject)
			return
		}
		answer(response, a.architectureOf(request.Context(), project, true))
	})
	mux.HandleFunc("POST "+protocol.EndpointArchitectureDecision, func(response http.ResponseWriter, request *http.Request) {
		project, found := a.Projects.ByID(request.URL.Query().Get(protocol.ProjectParam))
		if !found {
			fail(response, http.StatusNotFound, noProject)
			return
		}
		var asked protocol.ArchitectureDecisionAsked
		if readBody(response, request, &asked) != nil {
			fail(response, http.StatusBadRequest, unreadable)
			return
		}
		answer(response, a.decideArchitecture(request.Context(), project, asked))
	})
	mux.HandleFunc("POST "+protocol.EndpointArchitectureChoice, func(response http.ResponseWriter, request *http.Request) {
		project, found := a.Projects.ByID(request.URL.Query().Get(protocol.ProjectParam))
		if !found {
			fail(response, http.StatusNotFound, noProject)
			return
		}
		var asked protocol.ArchitectureChoiceAsked
		if readBody(response, request, &asked) != nil {
			fail(response, http.StatusBadRequest, unreadable)
			return
		}
		answer(response, a.chooseArchitecture(request.Context(), project, asked))
	})
}

// architectureOf is what the project keeps of its structure: the kept report, read again from the code when asked.
func (a *App) architectureOf(ctx context.Context, project protocol.Project, again bool) protocol.ArchitectureView {
	store := a.structureOf(project)
	stored, hasStored := store.Load(ctx)
	if hasStored && !again && !stored.Stale() {
		return viewOf(stored)
	}
	kept, err := store.Read(ctx, time.Now())
	if err != nil {
		return protocol.ArchitectureView{Problem: err.Error()}
	}
	return viewOf(kept)
}

// decideArchitecture is what the person made of one problem the report found: the kept report once it is made.
func (a *App) decideArchitecture(ctx context.Context, project protocol.Project, asked protocol.ArchitectureDecisionAsked) protocol.ArchitectureView {
	store := a.structureOf(project)
	stored, hasStored := store.Load(ctx)
	if !hasStored {
		return protocol.ArchitectureView{Problem: notReadYet}
	}
	if _, found := stored.FindProblem(asked.ProblemID); !found {
		return protocol.ArchitectureView{Problem: noSuchProblem}
	}
	if asked.Decision == protocol.ArchitectureAnswerUndecided {
		return forgetProblem(ctx, store, stored, asked.ProblemID)
	}
	return acceptProblem(ctx, store, stored, asked)
}

// acceptProblem keeps a problem accepted, with the reason the person gave.
func acceptProblem(ctx context.Context, store architecture.Store, kept architecture.Kept, asked protocol.ArchitectureDecisionAsked) protocol.ArchitectureView {
	reason := strings.TrimSpace(asked.Reason)
	if reason == "" {
		return protocol.ArchitectureView{Problem: missingReason}
	}
	kept.Accept(asked.ProblemID, reason, architecture.ByPerson)
	if err := store.Save(ctx, kept); err != nil {
		return protocol.ArchitectureView{Problem: err.Error()}
	}
	return viewOf(kept)
}

// forgetProblem leaves a problem undecided again, its reason going with the decision.
func forgetProblem(ctx context.Context, store architecture.Store, kept architecture.Kept, problemID string) protocol.ArchitectureView {
	kept.Forget(problemID)
	if err := store.Save(ctx, kept); err != nil {
		return protocol.ArchitectureView{Problem: err.Error()}
	}
	return viewOf(kept)
}

// chooseArchitecture is which analyses the project reads, the order of the layers it declares, the dependencies it
// forbids, or the thresholds it changes: the kept report once it is chosen. Only a threshold reads the code again,
// since a few of them decide what a scan keeps.
func (a *App) chooseArchitecture(ctx context.Context, project protocol.Project, asked protocol.ArchitectureChoiceAsked) protocol.ArchitectureView {
	store := a.structureOf(project)
	stored, hasStored := store.Load(ctx)
	if !hasStored {
		return protocol.ArchitectureView{Problem: notReadYet}
	}
	if asked.RuleID != "" {
		if !slices.ContainsFunc(architecture.Rules(), func(rule architecture.Rule) bool { return rule.ID == asked.RuleID }) {
			return protocol.ArchitectureView{Problem: noSuchRule}
		}
		if stored.Choices.Chosen == nil {
			stored.Choices.Chosen = map[string]bool{}
		}
		stored.Choices.Chosen[asked.RuleID] = asked.On
	}
	if asked.Layers != nil {
		stored.Choices.Layers = asked.Layers
	}
	if asked.Forbidden != nil {
		stored.Choices.Forbidden = asked.Forbidden
	}
	if problem := applyThresholds(&stored.Choices, asked.Thresholds); problem != "" {
		return protocol.ArchitectureView{Problem: problem}
	}
	if err := store.Save(ctx, stored); err != nil {
		return protocol.ArchitectureView{Problem: err.Error()}
	}
	if asked.Thresholds == nil {
		return viewOf(stored)
	}
	// A threshold the scan itself reads (a function's length, a clone's tokens) changes what a scan keeps: read the
	// code again, as the page's own button does.
	kept, err := store.Read(ctx, time.Now())
	if err != nil {
		return protocol.ArchitectureView{Problem: err.Error()}
	}
	return viewOf(kept)
}

// applyThresholds keeps the thresholds the person changed, or says which cannot be one.
func applyThresholds(choices *architecture.Choices, changed map[string]float64) string {
	if changed == nil {
		return ""
	}
	if choices.Thresholds == nil {
		choices.Thresholds = map[string]float64{}
	}
	for id, value := range changed {
		limit, known := architecture.LimitByID(id)
		if !known {
			return noSuchThreshold
		}
		if !validThreshold(limit, value) {
			return badThreshold
		}
		choices.Thresholds[id] = value
	}
	return ""
}

// validThreshold tells whether a value fits what a threshold counts: a whole number above zero, or a share from 0
// to 1.
func validThreshold(limit architecture.Limit, value float64) bool {
	if math.IsNaN(value) || math.IsInf(value, 0) || value <= 0 {
		return false
	}
	if limit.Whole {
		return value == math.Trunc(value) && value <= 1_000_000
	}
	return value <= 1
}

// viewOf is what the project keeps, as its page reads it.
func viewOf(stored architecture.Kept) protocol.ArchitectureView {
	view := protocol.ArchitectureView{
		Folders: foldersOf(stored), Forbidden: stored.Choices.Forbidden, Layers: stored.Choices.Layers, More: stored.More(),
		Problems: problemsOf(stored), Rules: rulesOf(stored), Read: stored.Read, Skipped: stored.Skipped,
		Thresholds: thresholdsOf(stored.Choices),
	}
	if !stored.Derived.IsZero() {
		// The page parses the protocol's datetimes, which are written as JavaScript writes them: UTC and a Z.
		view.Derived = protocol.Timestamp(stored.Derived)
	}
	return view
}

// foldersOf is the project's folders, as its page reads them.
func foldersOf(stored architecture.Kept) []protocol.ArchitectureFolder {
	folders := []protocol.ArchitectureFolder{}
	for _, folder := range stored.Folders {
		folders = append(folders, protocol.ArchitectureFolder{Path: folder.Path, UsedBy: folder.UsedBy, Uses: folder.Uses})
	}
	return folders
}

// problemsOf is what the analyses found, with what the person made of each: every undecided problem up to the page's
// cap, and every accepted one, so the Code health tab and the side panel count the same list.
func problemsOf(stored architecture.Kept) []protocol.ArchitectureProblem {
	problems := []protocol.ArchitectureProblem{}
	for _, problem := range stored.Shown() {
		problems = append(problems, problemViewOf(stored, problem))
	}
	return problems
}

// acceptors are who accepted a problem, as the page reads it.
var acceptors = map[architecture.Acceptor]protocol.ArchitectureAcceptor{
	architecture.ByPerson: protocol.ArchitectureAcceptorPerson,
	architecture.ByAgent:  protocol.ArchitectureAcceptorAgent,
}

// problemViewOf is one problem, with what the person made of it.
func problemViewOf(stored architecture.Kept, problem architecture.Problem) protocol.ArchitectureProblem {
	found := protocol.ArchitectureProblem{
		ID:      problem.ID,
		Rule:    problem.Rule,
		Said:    problem.Said,
		Suggest: problem.Suggest,
	}
	if _, accepted := stored.Decisions[problem.ID]; accepted {
		found.Decided = protocol.ArchitectureDecisionAccepted
		found.Reason = stored.Reasons[problem.ID]
		found.AcceptedBy = acceptors[stored.Acceptor(problem.ID)]
	}
	return found
}

// rulesOf is the catalogue, each analysis with whether the project reads it.
func rulesOf(stored architecture.Kept) []protocol.ArchitectureRule {
	rules := []protocol.ArchitectureRule{}
	for _, rule := range architecture.Rules() {
		rules = append(rules, protocol.ArchitectureRule{
			Found: stored.Found(rule.ID), ID: rule.ID, Label: rule.Label, On: stored.Choices.On(rule.ID),
			Recommended: architecture.Recommended(rule.ID), Said: rule.Said,
		})
	}
	return rules
}

// thresholdsOf is every threshold, with the project's change and its default.
func thresholdsOf(choices architecture.Choices) []protocol.ArchitectureThreshold {
	thresholds := []protocol.ArchitectureThreshold{}
	for _, limit := range architecture.Limits() {
		thresholds = append(thresholds, protocol.ArchitectureThreshold{
			Default: limit.Default, ID: limit.ID, Label: limit.Label, Said: limit.Said,
			Rule: limit.Rule, Value: choices.Limit(limit.ID), Whole: limit.Whole,
		})
	}
	return thresholds
}

// structureOf is where a project keeps its structure: the daemon's own folder, by the project's host and folder.
func (a *App) structureOf(project protocol.Project) architecture.Store {
	return architecture.Store{
		Host: a.hosts.HostOf(project.Host), Workspace: project.Path, Folder: a.architectureFolder, Place: project.Host,
		Saved: func() { a.architectureSaved(project.Path, project.Host) },
	}
}

// architectureSaved tells every page that a project kept its structure anew, so a side panel or a Code health tab
// showing it reads it again: a turn's fix, an acceptance, or the agent's own read changes the counts it shows.
func (a *App) architectureSaved(path string, host protocol.HostRef) {
	project, found := a.Projects.Find(path, host)
	if !found || a.hub == nil {
		return
	}
	a.hub.broadcast(protocol.ServerMessage{Value: protocol.ServerMessageArchitectureChanged{ProjectID: project.ID}})
}
