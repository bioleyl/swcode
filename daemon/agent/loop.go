package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"runtime/debug"
	"slices"
	"sync"

	"swcode/daemon/llm"
	"swcode/daemon/protocol"
	"swcode/daemon/tools"
)

const (
	// WaitingForReports ends a turn whose last reply started subagents: their reports wake the agent. Whoever
	// follows a session's turns (a workflow's runner) reads it as "not finished yet".
	WaitingForReports = "Waiting for the subagents' reports: they wake the agent."
	declinedOutput    = "The user declined this call. Wait for their instructions."
	declinedMessage   = "Stopped: a call was declined. Say how to go on."
	rawSummaryLength  = 80
	// answerRequest: a small model can end with its findings left in its thoughts, and is asked once to give them.
	answerRequest = "Your last reply was empty. Give your answer now, in a few lines, with file paths."
	// emptyReplyRetries: a thinking model can end its turn inside its thoughts (the Qwen3.8 Coder at low effort did
	// it once in about twenty at some steps). Sampled again, it goes on.
	emptyReplyRetries = 2
)

var stopped = Ending{Outcome: protocol.TurnOutcomeStopped}

func stepLimitRequest(steps int) string {
	return fmt.Sprintf("You have used all %d steps of this turn: stop here, without calling any more tools. Report what you did, what you measured, what worked and what did not, and which of your changes should be kept or undone.", steps)
}

func endingOfError(ctx context.Context, err error) Ending {
	if ctx.Err() != nil {
		return stopped
	}
	var model *llm.ModelError
	if errors.As(err, &model) {
		return Ending{Message: model.Message, Outcome: protocol.TurnOutcomeFailed}
	}
	return Ending{Message: "Something went wrong: " + err.Error(), Outcome: protocol.TurnOutcomeFailed}
}

func parseArguments(text string) (any, string) {
	if jsonBlank(text) {
		return map[string]any{}, ""
	}
	var value any
	if err := json.Unmarshal([]byte(text), &value); err != nil {
		return nil, "The arguments are not valid JSON: " + err.Error()
	}
	return value, ""
}

func jsonBlank(text string) bool {
	for _, char := range text {
		if char != ' ' && char != '\n' && char != '\t' && char != '\r' {
			return false
		}
	}
	return true
}

// UserMessage is the person's message as the session keeps it: its pictures named, when it has some.
func UserMessage(id string, message PromptMessage) protocol.SessionEventUserMessage {
	return protocol.SessionEventUserMessage{Concise: message.Concise, ID: id, Pictures: message.Pictures, Text: message.Text}
}

func finished(callID string, outcome tools.Outcome) protocol.SessionEventToolFinished {
	return protocol.SessionEventToolFinished{
		CallID: callID, Display: outcome.Display, Meta: outcome.Meta, OK: outcome.OK, Output: outcome.Output, Pictures: outcome.Pictures,
	}
}

// refusal is why a call cannot run, as the model reads it: the call's summary, the problem, and the tool it named.
type refusal struct {
	summary string
	problem string
	tool    protocol.ToolName
}

// recordRefusal records a call that cannot run: the model reads why, and the turn goes on so it can correct itself.
func recordRefusal(host TurnHost, call protocol.ToolCall, refused refusal) {
	host.Record(protocol.SessionEventToolCall{CallID: call.ID, Summary: refused.summary, Tool: refused.tool})
	host.Record(finished(call.ID, tools.Outcome{Meta: "refused", Output: refused.problem}))
}

// runOutcome runs a prepared call; a tool that breaks fails its call, never the turn. The break is kept in the log
// with the stack that caused it: the model reads only that it failed.
func runOutcome(ctx context.Context, call tools.PreparedCall, host TurnHost) (outcome tools.Outcome) {
	defer func() {
		if broken := recover(); broken != nil {
			host.LogProblem(fmt.Errorf("a tool broke: %v\n%s", broken, debug.Stack()))
			outcome = tools.Outcome{Output: fmt.Sprintf("The tool failed: %v", broken)}
		}
	}()
	return call.Run(ctx)
}

// execute asks a person first when the call needs one, then runs it: false when the person declined it.
func execute(ctx context.Context, callID string, call tools.PreparedCall, host TurnHost) bool {
	if host.NeedsPermission(call.Subject) {
		decision := host.AskPermission(ctx, PermissionAsk{CallID: callID, Preview: call.Preview, Subject: call.Subject})
		if decision == protocol.PermissionDecisionDeny {
			host.Record(finished(callID, tools.Outcome{Meta: "declined", Output: declinedOutput}))
			return false
		}
	}
	host.Record(protocol.SessionEventToolRunning{CallID: callID})
	host.Record(finished(callID, runOutcome(ctx, call, host)))
	return true
}

// prepareCall checks a call and records it, ready to run: false when it cannot run, its refusal recorded for the
// model to read.
func prepareCall(ctx context.Context, call protocol.ToolCall, host TurnHost, setup Setup) (tools.PreparedCall, bool) {
	tool, found := setup.Tools.Find(call.Name)
	if !found {
		recordRefusal(host, call, refusal{summary: call.Name, problem: "There is no tool named " + call.Name + "."})
		return tools.PreparedCall{}, false
	}
	input, problem := parseArguments(call.Arguments)
	if problem != "" {
		recordRefusal(host, call, refusal{summary: clip(call.Arguments, rawSummaryLength), problem: problem, tool: tool.Name})
		return tools.PreparedCall{}, false
	}
	context := *host.ToolContext()
	context.CallID = call.ID
	prepared := tool.Prepare(ctx, input, &context)
	if !prepared.OK {
		recordRefusal(host, call, refusal{summary: prepared.Summary, problem: prepared.Problem, tool: tool.Name})
		return tools.PreparedCall{}, false
	}
	host.Record(protocol.SessionEventToolCall{CallID: call.ID, Summary: prepared.Call.Summary, Tool: tool.Name})
	return prepared.Call, true
}

// runCall runs one call; false when the person declined it.
func runCall(ctx context.Context, call protocol.ToolCall, host TurnHost, setup Setup) bool {
	prepared, ready := prepareCall(ctx, call, host, setup)
	if !ready {
		return true
	}
	return execute(ctx, call.ID, prepared, host)
}

// readsAtStart is how many calls at the start of a list only read, and so run together.
func readsAtStart(calls []protocol.ToolCall, box tools.Box) int {
	count := 0
	for count < len(calls) && box.RunsTogether(calls[count].Name) {
		count++
	}
	return count
}

// runTogether runs calls that only read at the same time: each mostly waits (a disk, a host over SSH, a page and
// the model that reads it), so three of them take the time of the longest. They are recorded in the order the
// model wrote them, and each result joins the conversation under its own call, whatever the order they end in.
func runTogether(ctx context.Context, calls []protocol.ToolCall, host TurnHost, setup Setup) {
	var running sync.WaitGroup
	for _, call := range calls {
		prepared, ready := prepareCall(ctx, call, host, setup)
		if !ready {
			continue
		}
		running.Go(func() { execute(ctx, call.ID, prepared, host) })
	}
	running.Wait()
}

// runCalls runs the calls of one reply in the order the model wrote them: those that only read and follow one
// another together, any other by itself. A declined call ends the turn, and the calls after it stay unrun: false
// then.
func runCalls(ctx context.Context, calls []protocol.ToolCall, host TurnHost, setup Setup) bool {
	for len(calls) > 0 {
		if ctx.Err() != nil {
			return true
		}
		if together := readsAtStart(calls, setup.Tools); together > 1 {
			runTogether(ctx, calls[:together], host, setup)
			calls = calls[together:]
			continue
		}
		if !runCall(ctx, calls[0], host, setup) {
			return false
		}
		calls = calls[1:]
	}
	return true
}

// fixedChars is what every request carries besides the conversation: the system prompt and the tools' definitions.
func fixedChars(setup Setup) int {
	data, _ := json.Marshal(setup.Tools.Definitions())
	return chars(setup.SystemPrompt) + chars(string(data))
}

// askModel asks the model for its next reply, compacting the conversation first when it is about to fill the
// context, and once more if llm-server still finds it too long.
func askModel(ctx context.Context, host TurnHost, setup Setup) (llm.Reply, error) {
	if NeedsCompaction(host.History(), fixedChars(setup), setup.ContextTokens) {
		if err := Compact(ctx, host, setup); err != nil {
			return llm.Reply{}, err
		}
	}
	reply, err := complete(ctx, host, setup)
	if err == nil || !llm.IsContextFull(err) || ctx.Err() != nil {
		return reply, err
	}
	if err := CompactFromTranscript(ctx, host, setup); err != nil {
		return llm.Reply{}, err
	}
	return complete(ctx, host, setup)
}

func complete(ctx context.Context, host TurnHost, setup Setup) (llm.Reply, error) {
	messageID := setup.NewID()
	messages := append([]llm.Message{{Content: setup.SystemPrompt, Role: llm.RoleSystem}}, ConversationOf(host.History(), setup.Pictures)...)
	reply, err := setup.Model.Complete(ctx, llm.Request{
		Messages: messages,
		Target:   llm.Target{Identity: setup.Agent, Slot: llm.NoSlot},
		Tools:    setup.Tools.Definitions(),
	}, func(part llm.Part) { streamPart(host, setup.Tools, messageID, part) })
	if err != nil {
		return llm.Reply{}, err
	}
	reply.ToolCalls = distinctCalls(reply, host.History())
	host.Record(protocol.SessionEventAssistantMessage{
		ID: messageID, Reasoning: reply.Reasoning, ResponseItems: reply.Items, Text: reply.Text, ToolCalls: reply.ToolCalls,
		Usage: reply.Usage,
	})
	return reply, nil
}

// distinctCalls gives a call an id of its own when an earlier call of the conversation already had its id: some
// servers number the calls of each reply from the start (call-0, call-1…), and a call is known by its id alone — to
// give the model each call's own result, and to draw each on its own row, whatever order their events come in. A
// reply the Responses API wrote keeps its ids: its items go back to the server as they came, and that server's ids
// are never repeated.
func distinctCalls(reply llm.Reply, history []protocol.SessionEvent) []protocol.ToolCall {
	if reply.Items != "" || len(reply.ToolCalls) == 0 {
		return reply.ToolCalls
	}
	used := map[string]bool{}
	for _, event := range history {
		if message, said := event.Value.(protocol.SessionEventAssistantMessage); said {
			for _, call := range message.ToolCalls {
				used[call.ID] = true
			}
		}
	}
	calls := slices.Clone(reply.ToolCalls)
	for index := range calls {
		if used[calls[index].ID] {
			calls[index].ID = llm.NewCallID()
		}
		used[calls[index].ID] = true
	}
	return calls
}

// streamPart shows a piece of the reply as it comes: its text, its reasoning, or the tool it started calling,
// when the agent has that tool.
func streamPart(host TurnHost, box tools.Box, messageID string, part llm.Part) {
	switch part.Kind {
	case llm.PartReasoning:
		host.StreamReasoning(messageID, part.Text)
	case llm.PartText:
		host.StreamText(messageID, part.Text)
	case llm.PartToolCall:
		if tool, found := box.Find(part.Text); found {
			host.StreamToolCall(messageID, tool.Name)
		}
	}
}

// nextReply is the model's next reply, asked for again while it comes back empty.
func nextReply(ctx context.Context, host TurnHost, setup Setup) (llm.Reply, error) {
	for retries := emptyReplyRetries; ; retries-- {
		reply, err := askModelAlone(ctx, host, setup)
		if err != nil || !IsEmptyReply(reply.Text, reply.ToolCalls) || retries == 0 || ctx.Err() != nil {
			return reply, err
		}
	}
}

// askModelAlone asks the model with no peek in between: a peek's question would take the agent's slot from under
// its compaction or its request, and their prompts would no longer be the one llm-server cached.
func askModelAlone(ctx context.Context, host TurnHost, setup Setup) (reply llm.Reply, err error) {
	host.UseModel(func() { reply, err = askModel(ctx, host, setup) })
	return reply, err
}

// takeInMessages has the reports of the subagents that finished, then what the person sent to come in now, join
// the conversation between two steps, after the results of the last calls: the model reads them with its next
// request. Whether anything came.
func takeInMessages(ctx context.Context, host TurnHost, setup Setup) bool {
	reports := host.TakeReports()
	for _, report := range reports {
		report.ID = setup.NewID()
		host.Record(report)
	}
	message := host.TakeMessages()
	if message != nil {
		host.Record(UserMessage(setup.NewID(), *message))
		LoadAskedSkill(ctx, host, setup, message.Text)
	}
	return len(reports) > 0 || message != nil
}

// delegates tells whether a reply's calls started subagents, at work or waiting their turn: the agent's turn then ends
// after them, for their reports to wake it, rather than it doing their work meanwhile or starting more.
func delegates(events []protocol.SessionEvent, calls []protocol.ToolCall) bool {
	ids := map[string]bool{}
	for _, call := range calls {
		ids[call.ID] = true
	}
	return slices.ContainsFunc(events, func(event protocol.SessionEvent) bool {
		switch value := event.Value.(type) {
		case protocol.SessionEventSubagentStarted:
			return ids[value.CallID]
		case protocol.SessionEventSubagentQueued:
			return ids[value.CallID]
		}
		return false
	})
}

// subagentsWorking tells whether subagents the agent started are still at work: it may end its turn to wait for
// their reports, which wake it.
func subagentsWorking(events []protocol.SessionEvent) bool {
	working := map[string]bool{}
	for _, event := range events {
		switch value := event.Value.(type) {
		case protocol.SessionEventSubagentStarted:
			working[value.AgentID] = true
		case protocol.SessionEventSubagentFinished:
			delete(working, value.AgentID)
		}
	}
	return len(working) > 0
}

func runSteps(ctx context.Context, host TurnHost, setup Setup) (Ending, error) {
	for step := 0; step < setup.MaxSteps; step++ {
		if ctx.Err() != nil {
			return stopped, nil
		}
		takeInMessages(ctx, host, setup)
		reply, err := nextReply(ctx, host, setup)
		if err != nil {
			return Ending{}, err
		}
		if len(reply.ToolCalls) > 0 {
			if !runCalls(ctx, reply.ToolCalls, host, setup) {
				return declinedEnding(ctx), nil
			}
			if delegates(host.History(), reply.ToolCalls) {
				return Ending{Message: WaitingForReports, Outcome: protocol.TurnOutcomeDone}, nil
			}
			continue
		}
		// A message that came while the model wrote its answer gets an answer in this turn.
		if takeInMessages(ctx, host, setup) {
			continue
		}
		history := host.History()
		reminder := PlanReminder(history)
		if reminder == "" || subagentsWorking(history) {
			return Ending{Outcome: protocol.TurnOutcomeDone}, nil
		}
		host.Record(protocol.SessionEventReminder{ID: setup.NewID(), Reason: protocol.ReminderReasonPlan, Text: reminder})
	}
	return reportAtLimit(ctx, host, setup)
}

func declinedEnding(ctx context.Context) Ending {
	if ctx.Err() != nil {
		return stopped
	}
	return Ending{Message: declinedMessage, Outcome: protocol.TurnOutcomeStopped}
}

// reportAtLimit has the model report at the step limit instead of stopping in silence with its changes left as
// they are. Its tools are still listed, so the prompt stays the one llm-server cached, but no call of this last
// reply runs.
func reportAtLimit(ctx context.Context, host TurnHost, setup Setup) (Ending, error) {
	host.Record(protocol.SessionEventReminder{ID: setup.NewID(), Reason: protocol.ReminderReasonStepLimit, Text: stepLimitRequest(setup.MaxSteps)})
	if _, err := nextReply(ctx, host, setup); err != nil {
		return Ending{}, err
	}
	return Ending{Message: fmt.Sprintf("Stopped after %d steps: the agent was asked for its report.", setup.MaxSteps), Outcome: protocol.TurnOutcomeLimit}, nil
}

// lastAnswer is what the agent said last, its tool calls aside.
func lastAnswer(events []protocol.SessionEvent) string {
	for index := len(events) - 1; index >= 0; index-- {
		if message, ok := events[index].Value.(protocol.SessionEventAssistantMessage); ok && message.Text != "" {
			return message.Text
		}
	}
	return ""
}

func steps(ctx context.Context, host TurnHost, setup Setup) Ending {
	ending, err := runSteps(ctx, host, setup)
	if err != nil {
		return endingOfError(ctx, err)
	}
	return ending
}

// RunTask runs a task without a person, for a subagent: the prompt, then steps until an answer, which comes back.
func RunTask(ctx context.Context, prompt string, host TurnHost, setup Setup) TaskResult {
	result := taskStep(ctx, prompt, host, setup)
	if result.Answer != "" || result.Ending.Outcome != protocol.TurnOutcomeDone {
		return result
	}
	return taskStep(ctx, answerRequest, host, setup)
}

func taskStep(ctx context.Context, text string, host TurnHost, setup Setup) TaskResult {
	host.Record(protocol.SessionEventUserMessage{ID: setup.NewID(), Text: text})
	ending := steps(ctx, host, setup)
	return TaskResult{Answer: lastAnswer(host.History()), Ending: ending}
}

// RunTurn runs one turn: the person's message, or none when the subagents' reports woke the agent, then the model
// and its tools in turns until it answers without a tool call.
func RunTurn(ctx context.Context, message *PromptMessage, host TurnHost, setup Setup) {
	turnID := setup.TurnID
	if turnID == "" {
		turnID = setup.NewID()
	}
	host.Record(protocol.SessionEventTurnStarted{ID: turnID})
	if message != nil {
		host.Record(UserMessage(setup.NewID(), *message))
	}
	ReadNotes(ctx, host, setup)
	ListSkills(ctx, host, setup)
	if message != nil {
		LoadAskedSkill(ctx, host, setup, message.Text)
	}
	ending := steps(ctx, host, setup)
	if files := host.TakeCheckpoint(); len(files) > 0 {
		host.Record(protocol.SessionEventCheckpointSaved{Files: files, TurnID: turnID})
	}
	host.Record(protocol.SessionEventTurnFinished{ID: turnID, Message: ending.Message, Outcome: ending.Outcome})
}
