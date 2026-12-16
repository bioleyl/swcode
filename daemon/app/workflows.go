package app

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"swcode/daemon/agent"
	"sync"

	"swcode/daemon/protocol"
	"swcode/daemon/sessions"
	"swcode/daemon/workflows"
)

const (
	workflowHandoffFolder = ".swcode"
	workflowHandoffs      = "workflows"
	workflowInterrupted   = "swcode stopped while this run worked: its steps stopped too."
	// maxWorkflowRunSteps is how many step sessions a run may open: a loop that never says it is done stops here.
	maxWorkflowRunSteps = 100
)

// workflowRunner runs the workflows: a run session, and one session for each step it takes, each handed the previous
// step's report in a file. A step says which step it goes on to, so a workflow may loop until a step says it is done.
type workflowRunner struct {
	app *App
	// queued is what the runner has left to handle, oldest first: a session's event is added with the sessions'
	// lock held, so adding never waits, and the one goroutine of work handles them in the order they came.
	queued struct {
		sync.Mutex
		commands []workflowCommand
	}
	wake chan struct{}
	// steps finds the run step a session works on. Only the worker reads and writes it.
	steps  map[string]workflowStepRef
	states map[string]*workflowState
}

type workflowStepRef struct {
	runID  string
	stepID string
	// index is the run step in the run's steps: a step taken again has one of its own.
	index int
}

// workflowStepRun is what a step's session said before its turn ended.
type workflowStepRun struct {
	answer string
	report string
	exit   string
	chose  bool
}

type workflowState struct {
	run      protocol.WorkflowRun
	settings workflowSettings
	workflow protocol.Workflow
	project  protocol.Project
	// steps is each run step's answer and choice, by its index in the run.
	steps   map[int]*workflowStepRun
	stopped bool
}

type workflowCommand struct {
	run      protocol.WorkflowRun
	settings workflowSettings
	workflow protocol.Workflow
	project  protocol.Project
	message  *protocol.ServerMessage
	runID    string
	kind     string
}

// workflowSettings are how the run's sessions ask and think, as the person's composer picked them.
type workflowSettings struct {
	concise  bool
	mode     protocol.PermissionMode
	preset   string
	thinking protocol.ThinkingMode
}

const (
	commandStart  = "start"
	commandEvent  = "event"
	commandStop   = "stop"
	commandForget = "forget"
)

func newWorkflowRunner(app *App) *workflowRunner {
	runner := &workflowRunner{
		app: app, states: map[string]*workflowState{}, steps: map[string]workflowStepRef{}, wake: make(chan struct{}, 1),
	}
	runner.stopInterrupted()
	go runner.work()
	return runner
}

// stopInterrupted marks the runs the last daemon left working as stopped: their turns are stopped with it, and a run
// starts again when the person asks for it.
func (r *workflowRunner) stopInterrupted() {
	_, runs := r.app.Workflows.List()
	for _, run := range runs {
		if run.Status != protocol.WorkflowRunStatusRunning && run.Status != protocol.WorkflowRunStatusWaiting {
			continue
		}
		run.Status = protocol.WorkflowRunStatusStopped
		run.Problem = workflowInterrupted
		for index, step := range run.Steps {
			if step.Status == protocol.WorkflowStepStatusRunning || step.Status == protocol.WorkflowStepStatusWaiting {
				run.Steps[index].Status = protocol.WorkflowStepStatusStopped
			}
		}
		if problem := r.app.Workflows.UpdateRun(run); problem != "" {
			r.app.logger.Warn("a run the last daemon left working could not be marked stopped", "problem", problem, "run", run.ID)
		}
	}
}

// observe hears the sessions' events; it only queues them, since it runs with the sessions' lock held.
func (r *workflowRunner) observe(message protocol.ServerMessage) {
	if _, ok := message.Value.(protocol.ServerMessageSessionEvent); !ok {
		return
	}
	r.enqueue(workflowCommand{kind: commandEvent, message: &message})
}

// enqueue adds a command to the queue, without waiting: the caller may hold the sessions' lock.
func (r *workflowRunner) enqueue(command workflowCommand) {
	r.queued.Lock()
	r.queued.commands = append(r.queued.commands, command)
	r.queued.Unlock()
	select {
	case r.wake <- struct{}{}:
	default:
	}
}

// take is every command queued so far, in order.
func (r *workflowRunner) take() []workflowCommand {
	r.queued.Lock()
	defer r.queued.Unlock()
	taken := r.queued.commands
	r.queued.commands = nil
	return taken
}

func (r *workflowRunner) start(run protocol.WorkflowRun, workflow protocol.Workflow, project protocol.Project, settings workflowSettings) {
	r.enqueue(workflowCommand{kind: commandStart, run: run, settings: settings, workflow: workflow, project: project})
}

func (r *workflowRunner) stop(runID string) {
	r.enqueue(workflowCommand{kind: commandStop, runID: runID})
}

// forget drops what a run kept in memory, once its sessions are gone: it handles nothing of it any more.
func (r *workflowRunner) forget(runID string) {
	r.enqueue(workflowCommand{kind: commandForget, runID: runID})
}

func (r *workflowRunner) work() {
	for {
		commands := r.take()
		if len(commands) == 0 {
			<-r.wake
			continue
		}
		for _, command := range commands {
			r.handle(command)
		}
	}
}

func (r *workflowRunner) handle(command workflowCommand) {
	switch command.kind {
	case commandStart:
		state := &workflowState{
			project: command.project, run: command.run, settings: command.settings,
			steps: map[int]*workflowStepRun{}, workflow: command.workflow,
		}
		r.states[state.run.ID] = state
		step, ok := firstStep(state.workflow)
		if !ok {
			r.fail(state, "This workflow has no step to start.")
			return
		}
		r.startStep(state, step, "")
	case commandEvent:
		if command.message != nil {
			r.event(*command.message)
		}
	case commandStop:
		state := r.states[command.runID]
		if state != nil {
			r.stopRun(state)
		}
	case commandForget:
		r.forgetRun(command.runID)
	}
}

// forgetRun drops a run's state and the step sessions that pointed at it; the caller is the worker.
func (r *workflowRunner) forgetRun(runID string) {
	delete(r.states, runID)
	for sessionID, ref := range r.steps {
		if ref.runID == runID {
			delete(r.steps, sessionID)
		}
	}
}

func (r *workflowRunner) event(message protocol.ServerMessage) {
	event, ok := message.Value.(protocol.ServerMessageSessionEvent)
	if !ok {
		return
	}
	ref, ok := r.steps[event.SessionID]
	if !ok {
		return
	}
	state := r.states[ref.runID]
	if state == nil || state.stopped {
		return
	}
	switch value := event.Event.Value.(type) {
	case protocol.SessionEventAssistantMessage:
		r.note(state, ref.index, value)
	case protocol.SessionEventTurnFinished:
		r.finish(state, ref, value)
	case protocol.SessionEventQuestionAsked, protocol.SessionEventPermissionRequested, protocol.SessionEventPasswordRequested:
		r.mark(state, ref.index, protocol.WorkflowStepStatusWaiting, protocol.WorkflowRunStatusWaiting)
	case protocol.SessionEventQuestionAnswered, protocol.SessionEventPermissionAnswered, protocol.SessionEventPasswordAnswered:
		r.mark(state, ref.index, protocol.WorkflowStepStatusRunning, protocol.WorkflowRunStatusRunning)
	}
}

// note keeps what a step's session answered and the handoff tool call it made, if one: the last one of a reply counts.
func (r *workflowRunner) note(state *workflowState, index int, message protocol.SessionEventAssistantMessage) {
	step := state.steps[index]
	if step == nil {
		step = &workflowStepRun{}
		state.steps[index] = step
	}
	step.answer = message.Text
	for _, call := range message.ToolCalls {
		if call.Name != string(protocol.ToolNameHandoff) {
			continue
		}
		var handoff struct {
			Exit   string `json:"exit"`
			Report string `json:"report"`
		}
		if json.Unmarshal([]byte(call.Arguments), &handoff) != nil {
			continue
		}
		step.exit = handoff.Exit
		step.report = handoff.Report
		step.chose = true
	}
}

func (r *workflowRunner) startStep(state *workflowState, step protocol.WorkflowStep, handoff string) {
	if state.stopped {
		return
	}
	if step.Kind == protocol.WorkflowStepKindStart {
		next := outgoingSteps(state.workflow, step.ID)
		if len(next) == 0 {
			r.fail(state, "The Start leads to no step.")
			return
		}
		r.startStep(state, next[0], handoff)
		return
	}
	if step.Kind == protocol.WorkflowStepKindEnd {
		state.run.Status = protocol.WorkflowRunStatusDone
		r.save(state)
		return
	}
	if len(state.run.Steps) >= maxWorkflowRunSteps {
		r.fail(state, fmt.Sprintf("The workflow ran %d steps: it may loop for good.", maxWorkflowRunSteps))
		return
	}
	request := stepRequest(state, step, handoff)
	session, refused := r.app.Sessions.Create(context.Background(), request)
	if refused != "" {
		r.fail(state, refused)
		return
	}
	if problem := r.app.Sessions.Rename(session.ID, step.Name); problem != "" {
		r.app.logger.Warn("the step's session could not be named", "problem", problem, "session", session.ID)
	}
	r.recordStep(state, step, session.ID)
	state.run.Status = protocol.WorkflowRunStatusRunning
	r.save(state)
}

// recordStep keeps a started step's session in the run, and where a report of it goes.
func (r *workflowRunner) recordStep(state *workflowState, step protocol.WorkflowStep, sessionID string) {
	index := len(state.run.Steps)
	state.run.Steps = append(state.run.Steps, protocol.WorkflowRunStep{
		Name: step.Name, SessionID: sessionID, StartedAt: protocol.Timestamp(r.app.options.Now()),
		Status: protocol.WorkflowStepStatusRunning, StepID: step.ID,
	})
	state.steps[index] = &workflowStepRun{}
	r.steps[sessionID] = workflowStepRef{runID: state.run.ID, stepID: step.ID, index: index}
}

func (r *workflowRunner) finish(state *workflowState, ref workflowStepRef, event protocol.SessionEventTurnFinished) {
	index, open := r.openStep(state, ref, event)
	if !open {
		return
	}
	if state.stopped {
		r.closeStep(state, index, protocol.WorkflowStepStatusStopped)
		r.save(state)
		return
	}
	state.run.Steps[index].FinishedAt = protocol.Timestamp(r.app.options.Now())
	if event.Outcome != protocol.TurnOutcomeDone {
		r.finishFailed(state, index, event)
		return
	}
	r.finishDone(state, ref, index)
}

// openStep is the step this turn ends, when it is the run's current step and this is the turn that ends it.
func (r *workflowRunner) openStep(state *workflowState, ref workflowStepRef, event protocol.SessionEventTurnFinished) (int, bool) {
	index := ref.index
	if index < 0 || index >= len(state.run.Steps) {
		return 0, false
	}
	// A step's session can have more turns than the one that ends the step: one that only started subagents, whose
	// reports wake it for the turn that counts, and any a person starts in it later. Only the turn that ends the
	// run's current step, still open, moves the run on; another would start the next step a second time.
	if event.Message == agent.WaitingForReports {
		return 0, false
	}
	status := state.run.Steps[index].Status
	if index != len(state.run.Steps)-1 ||
		(status != protocol.WorkflowStepStatusRunning && status != protocol.WorkflowStepStatusWaiting) {
		return 0, false
	}
	return index, true
}

// finishFailed ends the run on a turn that did not finish, as stopped when the person stopped it.
func (r *workflowRunner) finishFailed(state *workflowState, index int, event protocol.SessionEventTurnFinished) {
	status := protocol.WorkflowStepStatusFailed
	runStatus := protocol.WorkflowRunStatusFailed
	if event.Outcome == protocol.TurnOutcomeStopped {
		status = protocol.WorkflowStepStatusStopped
		runStatus = protocol.WorkflowRunStatusStopped
	}
	state.run.Steps[index].Status = status
	state.run.Status = runStatus
	state.run.Problem = event.Message
	if state.run.Problem == "" {
		state.run.Problem = fmt.Sprintf("%s did not finish.", state.run.Steps[index].Name)
	}
	r.save(state)
}

// finishDone ends a step on the turn that did it: its handoff, and the step after it.
func (r *workflowRunner) finishDone(state *workflowState, ref workflowStepRef, index int) {
	step, ok := stepByID(state.workflow, ref.stepID)
	if !ok {
		state.run.Steps[index].Status = protocol.WorkflowStepStatusFailed
		r.fail(state, fmt.Sprintf("The workflow has no step %s.", ref.stepID))
		return
	}
	answer := ""
	if said := state.steps[index]; said != nil {
		answer = said.report
		if answer == "" {
			answer = said.answer
		}
	}
	handoff, problem := r.writeHandoff(state, step, index, answer)
	if problem != "" {
		state.run.Steps[index].Status = protocol.WorkflowStepStatusFailed
		r.fail(state, problem)
		return
	}
	state.run.Steps[index].Status = protocol.WorkflowStepStatusDone
	state.run.Steps[index].Handoff = handoff
	next, more, problem := r.nextOf(state, step, index)
	if problem != "" {
		state.run.Steps[index].Status = protocol.WorkflowStepStatusFailed
		r.fail(state, problem)
		return
	}
	if !more {
		state.run.Status = protocol.WorkflowRunStatusDone
		r.save(state)
		return
	}
	state.run.Status = protocol.WorkflowRunStatusRunning
	r.save(state)
	r.startStep(state, next, handoff)
}

// nextOf is the step after this one: the one its handoff chose, or its only step after it when it chose none.
func (r *workflowRunner) nextOf(state *workflowState, step protocol.WorkflowStep, index int) (protocol.WorkflowStep, bool, string) {
	said := state.steps[index]
	if len(step.Exits) > 0 {
		return r.nextByExit(state, step, said)
	}
	return nextWithoutExit(state, step, said)
}

// nextByExit is the step a role's chosen output leads to, when it chose one of its outputs.
func (r *workflowRunner) nextByExit(state *workflowState, step protocol.WorkflowStep, said *workflowStepRun) (protocol.WorkflowStep, bool, string) {
	if said == nil || !said.chose || said.exit == "" {
		return protocol.WorkflowStep{}, false, fmt.Sprintf("%s did not choose one of its outputs.", step.Name)
	}
	chosen := exitIDOf(step, said.exit)
	if chosen == "" {
		return protocol.WorkflowStep{}, false, fmt.Sprintf("%s chose %q, which is not one of its outputs.", step.Name, said.exit)
	}
	for _, edge := range state.workflow.Edges {
		if edge.From != step.ID || edge.Port != chosen {
			continue
		}
		next, ok := stepByID(state.workflow, edge.To)
		if !ok {
			continue
		}
		if next.Kind == protocol.WorkflowStepKindEnd {
			return protocol.WorkflowStep{}, false, ""
		}
		return next, true, ""
	}
	return protocol.WorkflowStep{}, false, fmt.Sprintf("%s chose the output %s, which goes nowhere.", step.Name, chosen)
}

// nextWithoutExit is the one step after a role that has no outputs, or the end when there is none.
func nextWithoutExit(state *workflowState, step protocol.WorkflowStep, said *workflowStepRun) (protocol.WorkflowStep, bool, string) {
	if said != nil && said.chose && said.exit != "" {
		return protocol.WorkflowStep{}, false, fmt.Sprintf("%s has no output %s.", step.Name, said.exit)
	}
	outgoing := outgoingSteps(state.workflow, step.ID)
	if len(outgoing) == 0 || (len(outgoing) == 1 && outgoing[0].Kind == protocol.WorkflowStepKindEnd) {
		return protocol.WorkflowStep{}, false, ""
	}
	if len(outgoing) > 1 {
		return protocol.WorkflowStep{}, false, fmt.Sprintf("%s did not choose where to go next.", step.Name)
	}
	return outgoing[0], true, ""
}

func (r *workflowRunner) mark(state *workflowState, index int, stepStatus protocol.WorkflowStepStatus, runStatus protocol.WorkflowRunStatus) {
	if index < 0 || index >= len(state.run.Steps) {
		return
	}
	state.run.Steps[index].Status = stepStatus
	state.run.Status = runStatus
	r.save(state)
}

// writeHandoff keeps a step's report in the project, where the next step reads it: a step taken again has its own file.
func (r *workflowRunner) writeHandoff(state *workflowState, step protocol.WorkflowStep, index int, answer string) (string, string) {
	if strings.TrimSpace(answer) == "" {
		answer = "This step ended without a report."
	}
	host := r.app.hosts.HostOf(state.project.Host)
	paths := host.Paths()
	folder := paths.Join(state.project.Path, workflowHandoffFolder, workflowHandoffs, state.run.ID)
	file := paths.Join(folder, fmt.Sprintf("%s-%d.md", step.ID, index+1))
	content := fmt.Sprintf("# %s\n\n%s\n", step.Name, answer)
	if err := host.WriteFile(context.Background(), file, []byte(content)); err != nil {
		return "", fmt.Sprintf("The handoff of %s could not be written: %s", step.Name, err.Error())
	}
	return paths.Rel(state.project.Path, file), ""
}

func (r *workflowRunner) fail(state *workflowState, problem string) {
	state.run.Status = protocol.WorkflowRunStatusFailed
	state.run.Problem = problem
	r.save(state)
}

func (r *workflowRunner) stopRun(state *workflowState) {
	state.stopped = true
	for index, step := range state.run.Steps {
		if step.Status != protocol.WorkflowStepStatusRunning && step.Status != protocol.WorkflowStepStatusWaiting {
			continue
		}
		if step.SessionID != "" {
			r.app.Sessions.Stop(step.SessionID)
		}
		r.closeStep(state, index, protocol.WorkflowStepStatusStopped)
	}
	state.run.Status = protocol.WorkflowRunStatusStopped
	r.save(state)
}

func (r *workflowRunner) closeStep(state *workflowState, index int, status protocol.WorkflowStepStatus) {
	state.run.Steps[index].Status = status
	state.run.Steps[index].FinishedAt = protocol.Timestamp(r.app.options.Now())
}

// save keeps the run as it is now; a run removed with its workflow leaves nothing to save. A run that ended is let go
// of: its record keeps what it did, and no event of its steps is handled any more.
func (r *workflowRunner) save(state *workflowState) {
	if problem := r.app.Workflows.UpdateRun(state.run); problem != "" {
		state.stopped = true
		return
	}
	if ended(state.run.Status) {
		r.forgetRun(state.run.ID)
	}
}

// ended tells whether nothing follows a run in that status.
func ended(status protocol.WorkflowRunStatus) bool {
	return status == protocol.WorkflowRunStatusDone || status == protocol.WorkflowRunStatusFailed ||
		status == protocol.WorkflowRunStatusStopped
}

// workflowStart is a confirmed workflow a session may run, and the brief it starts from.
type workflowStart struct {
	project  protocol.Project
	workflow protocol.Workflow
	brief    string
}

// workflowStartOf finds the workflow a session asks to run, and checks it can: a confirmed one of the project, whose
// graph is sound and whose brief is written.
func (a *App) workflowStartOf(message protocol.ClientMessageCreateSession) (workflowStart, string) {
	host := protocol.LocalHost()
	if message.Host != nil {
		host = *message.Host
	}
	workspace := message.Workspace
	if workspace == "" {
		workspace = a.workspace
	}
	project, ok := a.Projects.Find(workspace, host)
	if !ok {
		return workflowStart{}, "A workflow runs in one of this computer’s projects."
	}
	workflow, ok := a.Workflows.Workflow(message.WorkflowID)
	if !ok {
		return workflowStart{}, "There is no such workflow."
	}
	if workflow.Draft {
		return workflowStart{}, "This workflow is a draft: confirm it before a session uses it."
	}
	if workflow.ProjectID != "" && workflow.ProjectID != project.ID {
		return workflowStart{}, "This workflow belongs to another project."
	}
	if problem := workflows.GraphProblem(workflow.Steps, workflow.Edges); problem != "" {
		return workflowStart{}, problem
	}
	brief := strings.TrimSpace(message.Prompt)
	if brief == "" {
		return workflowStart{}, "A workflow starts from a brief: write what the team has to do."
	}
	return workflowStart{project: project, workflow: workflow, brief: brief}, ""
}

// workflowSettingsOf reads the settings a run starts with: what its session says, and its project's own otherwise.
func workflowSettingsOf(message protocol.ClientMessageCreateSession, project protocol.Project) workflowSettings {
	settings := workflowSettings{concise: message.Concise, mode: message.Mode, preset: message.Preset, thinking: message.Thinking}
	if settings.mode == "" {
		settings.mode = modeOf(project)
	}
	if settings.thinking == "" {
		settings.thinking = thinkingOf(project)
	}
	if settings.preset == "" {
		settings.preset = presetOf(project)
	}
	return settings
}

// startWorkflowRun opens a run of a confirmed workflow: its run session, and the first step's session.
func (a *App) startWorkflowRun(ctx context.Context, message protocol.ClientMessageCreateSession) (protocol.SessionSummary, string) {
	start, problem := a.workflowStartOf(message)
	if problem != "" {
		return protocol.SessionSummary{}, problem
	}
	settings := workflowSettingsOf(message, start.project)
	runID := a.options.NewID()
	runSession, refused := a.Sessions.Create(ctx, sessions.Request{
		WorkflowRunID: runID, Workspace: start.project.Path, Host: &start.project.Host, Kind: protocol.SessionKindCode,
		Concise: settings.concise, Mode: settings.mode, Preset: settings.preset, Thinking: settings.thinking,
	})
	if refused != "" {
		return protocol.SessionSummary{}, refused
	}
	if problem := a.Sessions.Rename(runSession.ID, "Workflow · "+start.workflow.Name); problem != "" {
		a.logger.Warn("the run's session could not be named", "problem", problem, "session", runSession.ID)
	}
	run := a.Workflows.NewRun(protocol.WorkflowRun{
		Brief: start.brief, ID: runID, ProjectID: start.project.ID, SessionID: runSession.ID,
		WorkflowID: start.workflow.ID, WorkflowName: start.workflow.Name,
	})
	a.workflowRuns.start(run, start.workflow, start.project, settings)
	return runSession, ""
}

// forgetWorkflowRun removes a run's record and its handoff files: its sessions are removed before, by RemoveRun.
func (a *App) forgetWorkflowRun(runID string) {
	if run, ok := a.Workflows.Run(runID); ok {
		if project, found := a.Projects.ByID(run.ProjectID); found {
			host := a.hosts.HostOf(project.Host)
			folder := host.Paths().Join(project.Path, workflowHandoffFolder, workflowHandoffs, run.ID)
			if err := host.RemoveFolder(context.Background(), folder); err != nil {
				a.logger.Warn("a run's handoff folder could not be removed", "problem", err.Error(), "run", run.ID)
			}
		}
	}
	_ = a.Workflows.ForgetRun(runID)
	a.workflowRuns.forget(runID)
}

// stopWorkflowRun stops a run's step at work and starts no other.
func (a *App) stopWorkflowRun(runID string) {
	a.workflowRuns.stop(runID)
}

// proposeWorkflow keeps a workflow an agent proposed as a draft of its project, for the person to confirm.
func (a *App) proposeWorkflow(folder string, host protocol.HostRef, draft protocol.WorkflowDraft) (protocol.Workflow, string) {
	project, ok := a.Projects.Find(folder, host)
	if !ok {
		return protocol.Workflow{}, "This session’s folder is not a project."
	}
	if problem := workflows.GraphProblem(draft.Steps, draft.Edges); problem != "" {
		return protocol.Workflow{}, problem
	}
	draft.Draft = true
	draft.ProjectID = project.ID
	return a.Workflows.Save("", draft)
}

func stepRequest(state *workflowState, step protocol.WorkflowStep, handoff string) sessions.Request {
	preset := state.settings.preset
	if step.Preset != "" {
		preset = step.Preset
	}
	return sessions.Request{
		Concise: state.settings.concise, Host: &state.project.Host, Kind: protocol.SessionKindCode,
		Mode: state.settings.mode, Preset: preset, Thinking: state.settings.thinking,
		Workspace: state.project.Path, Prompt: stepPrompt(state.workflow, step, state.run.Brief, handoff),
		WorkflowRunID: state.run.ID, WorkflowStepID: step.ID,
	}
}

// exitTarget names the step an output leads to, as the step's prompt shows it; empty when it leads nowhere.
func exitTarget(workflow protocol.Workflow, stepID, portID string) string {
	for _, edge := range workflow.Edges {
		if edge.From != stepID || edge.Port != portID {
			continue
		}
		if next, ok := stepByID(workflow, edge.To); ok {
			return fmt.Sprintf(" → %s (%s)", next.Name, next.ID)
		}
	}
	return ""
}

// outputsText is what a step with outputs is told of them: each one, when to take it, and where it leads.
func outputsText(workflow protocol.Workflow, step protocol.WorkflowStep) string {
	var text strings.Builder
	text.WriteString("\n## Your outputs\nCall the `handoff` tool when you are done, with your report and `exit`, the output you take:\n")
	for _, exit := range step.Exits {
		fmt.Fprintf(&text, "- %s — %q: take it when %s.%s\n", exit.ID, exit.Label, exit.When, exitTarget(workflow, step.ID, exit.ID))
	}
	text.WriteString("\nChoose one of these outputs; the one that leads to End finishes the run.\n")
	return text.String()
}

// nextText is what a step without outputs is told of where the workflow goes: the steps it leads to, or that it is
// the last one.
func nextText(workflow protocol.Workflow, step protocol.WorkflowStep) string {
	outgoing := outgoingSteps(workflow, step.ID)
	if len(outgoing) == 0 {
		return "\n## Where to go next\nThis is the last step. Call the `handoff` tool when you are done, with your report and no `exit`.\n"
	}
	var text strings.Builder
	text.WriteString("\n## Where to go next\nCall the `handoff` tool when you are done, with your report and no `exit`. The workflow goes on to:\n")
	for _, next := range outgoing {
		fmt.Fprintf(&text, "- %s (%s)\n", next.Name, next.ID)
	}
	return text.String()
}

// stepGoing is how a step is told to hand its work on: by one of its outputs, or by where it leads.
func stepGoing(workflow protocol.Workflow, step protocol.WorkflowStep) string {
	if len(step.Exits) > 0 {
		return outputsText(workflow, step)
	}
	return nextText(workflow, step)
}

// stepPrompt is what a step's session starts on: its role, its task, the brief, where the previous step left its
// report, and the steps it may go on to.
func stepPrompt(workflow protocol.Workflow, step protocol.WorkflowStep, brief, handoff string) string {
	var text strings.Builder
	fmt.Fprintf(&text, "You are %s, a step of the workflow %s.\n", step.Name, workflow.Name)
	if step.Role != "" {
		fmt.Fprintf(&text, "\n%s\n", step.Role)
	}
	fmt.Fprintf(&text, "\n## Your task\n%s\n", step.Prompt)
	fmt.Fprintf(&text, "\n## The brief from the person\n%s\n", brief)
	if handoff != "" {
		fmt.Fprintf(&text, "\n## The previous step’s handoff\nRead %s: it holds the report and what that step made.\n", handoff)
	}
	text.WriteString(stepGoing(workflow, step))
	text.WriteString("\nWork in the project’s folder. Your report is what the next step reads.\n")
	return text.String()
}

func firstStep(workflow protocol.Workflow) (protocol.WorkflowStep, bool) {
	for _, step := range workflow.Steps {
		if step.Kind == protocol.WorkflowStepKindStart {
			return step, true
		}
	}
	incoming := map[string]int{}
	for _, edge := range workflow.Edges {
		incoming[edge.To]++
	}
	for _, step := range workflow.Steps {
		if step.Kind == protocol.WorkflowStepKindStep && incoming[step.ID] == 0 {
			return step, true
		}
	}
	return protocol.WorkflowStep{}, false
}

func outgoingSteps(workflow protocol.Workflow, stepID string) []protocol.WorkflowStep {
	next := []protocol.WorkflowStep{}
	for _, edge := range workflow.Edges {
		if edge.From != stepID {
			continue
		}
		if step, ok := stepByID(workflow, edge.To); ok {
			next = append(next, step)
		}
	}
	return next
}

// exitIDOf is the output an agent named, by its id or by the label it reads; empty when it names neither.
func exitIDOf(step protocol.WorkflowStep, name string) string {
	for _, exit := range step.Exits {
		if exit.ID == name || strings.EqualFold(exit.Label, name) {
			return exit.ID
		}
	}
	return ""
}

func stepByID(workflow protocol.Workflow, stepID string) (protocol.WorkflowStep, bool) {
	for _, step := range workflow.Steps {
		if step.ID == stepID {
			return step, true
		}
	}
	return protocol.WorkflowStep{}, false
}

func presetOf(project protocol.Project) string {
	if project.Defaults == nil {
		return ""
	}
	return project.Defaults.Preset
}

func modeOf(project protocol.Project) protocol.PermissionMode {
	if project.Defaults == nil {
		return ""
	}
	return project.Defaults.Mode
}

func thinkingOf(project protocol.Project) protocol.ThinkingMode {
	if project.Defaults == nil {
		return ""
	}
	return project.Defaults.Thinking
}

func conciseOf(project protocol.Project) bool {
	return project.Defaults != nil && project.Defaults.Concise
}
