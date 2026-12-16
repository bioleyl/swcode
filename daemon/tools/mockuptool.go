package tools

import (
	"context"
	"fmt"

	"swcode/daemon/hosts"
	"swcode/daemon/permissions"
	"swcode/daemon/protocol"
)

const (
	// MockupsFolder is where a session's proposals live, in its workspace: the side panel's Mockup lists them there.
	MockupsFolder = "mockups"
	// MockupExtension is what each proposal is: one HTML page.
	MockupExtension = ".html"
)

type mockupInput struct {
	HTML string `json:"html"`
	Name string `json:"name"`
}

// mockupLabel is a proposal's path as people read it: from the workspace.
func mockupLabel(paths hosts.Paths, input mockupInput) string {
	return paths.Join(MockupsFolder, input.Name+MockupExtension)
}

var mockupTool = Define(Spec[mockupInput]{
	Check: func(ctx context.Context, input mockupInput, tc *Context) Check {
		if tc.Workspace == "" {
			return Refuse("This session works in no workspace folder: a proposal is a page in one.")
		}
		path, problem := resolveTarget(ctx, tc, mockupLabel(tc.Host.Paths(), input))
		if problem != "" {
			return Refuse(problem)
		}
		info, err := tc.Host.FileInfo(ctx, path)
		if err != nil {
			return Refuse(err.Error())
		}
		if info.Kind == hosts.KindDirectory {
			return Refuse(input.Name + " is a folder.")
		}
		before := ""
		if info.Kind == hosts.KindFile {
			if before, err = readText(ctx, tc.Host, path); err != nil {
				return Refuse(err.Error())
			}
		}
		label := WorkspacePath(tc.Host.Paths(), tc.Workspace, path)
		diff := diffDisplay(FileDiff(label, before, input.HTML))
		return Ready(func(ctx context.Context) Outcome {
			if problem := saveFile(ctx, tc, fileWrite{path: path, data: []byte(input.HTML), checked: info, label: label}); problem != "" {
				return Failure(problem, "")
			}
			output := fmt.Sprintf("Drew the proposal %s (%s) at %s: the side panel shows it under Mockup.", input.Name, linesLabel(lineCount(input.HTML)), label)
			return Outcome{Display: diff, OK: true, Output: output + afterEdit(ctx, tc, path, []byte(input.HTML))}
		}, diff)
	},
	Description: "Draws a UI/UX proposal as one HTML page, which the session's side panel lists under Mockup and opens in a dialog. Use it when the person asks how a screen or a flow should look, or for a few proposals, each under its own name. The page draws itself alone: keep its CSS in a style element, with data: pictures, and write no script, which the dialog does not run.",
	Input: Object(
		Required("html", String().Describe("The whole HTML page of the proposal, its CSS inline.")),
		Required("name", String().Trimmed().Min(1).Max(60).Matching(`^[a-z0-9][a-z0-9-]*$`).Describe("The proposal's name, in lowercase letters, digits and dashes: it names the page under Mockup, e.g. dashboard.")),
	),
	Name: protocol.ToolNameMockup,
	Subject: func(input mockupInput, tc *Context) permissions.Subject {
		return edits(mockupLabel(tc.Host.Paths(), input))
	},
	Summarize: func(input mockupInput) string { return input.Name },
})
