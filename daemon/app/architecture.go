package app

import (
	"context"
	"net/http"
	"slices"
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
	store := architecture.Store{Host: a.hosts.HostOf(project.Host), Workspace: project.Path}
	stored, hasStored := store.Load(ctx)
	if hasStored && !again {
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
	store := architecture.Store{Host: a.hosts.HostOf(project.Host), Workspace: project.Path}
	stored, hasStored := store.Load(ctx)
	if !hasStored {
		return protocol.ArchitectureView{Problem: notReadYet}
	}
	if !slices.ContainsFunc(stored.Problems(), func(problem architecture.Problem) bool { return problem.ID == asked.ProblemID }) {
		return protocol.ArchitectureView{Problem: noSuchProblem}
	}
	if stored.Decisions == nil {
		stored.Decisions = map[string]architecture.Decision{}
	}
	stored.Decisions[asked.ProblemID] = architecture.Decision(asked.Decision)
	if err := store.Save(ctx, stored); err != nil {
		return protocol.ArchitectureView{Problem: err.Error()}
	}
	return viewOf(stored)
}

// chooseArchitecture is which analyses the project reads, the order of the layers it declares, or the dependencies it
// forbids: the kept report once it is chosen. Nothing of the code is read again, since an analysis reads what the
// project already keeps.
func (a *App) chooseArchitecture(ctx context.Context, project protocol.Project, asked protocol.ArchitectureChoiceAsked) protocol.ArchitectureView {
	store := architecture.Store{Host: a.hosts.HostOf(project.Host), Workspace: project.Path}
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
	if err := store.Save(ctx, stored); err != nil {
		return protocol.ArchitectureView{Problem: err.Error()}
	}
	return viewOf(stored)
}

// viewOf is what the project keeps, as its page reads it.
func viewOf(stored architecture.Kept) protocol.ArchitectureView {
	folders := []protocol.ArchitectureFolder{}
	for _, folder := range stored.Folders {
		folders = append(folders, protocol.ArchitectureFolder{Path: folder.Path, UsedBy: folder.UsedBy, Uses: folder.Uses})
	}
	problems := []protocol.ArchitectureProblem{}
	for _, problem := range stored.Problems() {
		problems = append(problems, protocol.ArchitectureProblem{
			Decided: protocol.ArchitectureDecision(stored.Decisions[problem.ID]),
			ID:      problem.ID,
			Rule:    problem.Rule,
			Said:    problem.Said,
			Suggest: problem.Suggest,
		})
	}
	rules := []protocol.ArchitectureRule{}
	for _, rule := range architecture.Rules() {
		rules = append(rules, protocol.ArchitectureRule{ID: rule.ID, Label: rule.Label, Said: rule.Said, On: stored.Choices.On(rule.ID)})
	}
	view := protocol.ArchitectureView{
		Folders: folders, Forbidden: stored.Choices.Forbidden, Layers: stored.Choices.Layers, More: stored.More(),
		Problems: problems, Rules: rules, Read: stored.Read, Skipped: stored.Skipped,
	}
	if !stored.Derived.IsZero() {
		// The page parses the protocol's datetimes, which are written as JavaScript writes them: UTC and a Z.
		view.Derived = protocol.Timestamp(stored.Derived)
	}
	return view
}
