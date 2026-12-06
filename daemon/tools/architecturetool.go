package tools

import (
	"context"
	"time"

	"swcode/daemon/architecture"
	"swcode/daemon/hosts"
	"swcode/daemon/protocol"
)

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
			report, err := architecture.Scan(ctx, tc.Host, tc.Workspace, folder)
			if err != nil {
				return Failure(err.Error(), "failed")
			}
			store := architecture.Store{Host: tc.Host, Workspace: tc.Workspace}
			kept, _ := store.Load(ctx)
			kept = architecture.Keep(report, kept.Decisions, kept.Choices, time.Now())
			relative := WorkspacePath(tc.Host.Paths(), tc.Workspace, folder)
			output := kept.Text(reportName(relative))
			// Only the project's own structure is kept: a report of one of its folders is a detail of it, and the
			// project keeps the one of the whole.
			if relative == hereName {
				if err := store.Save(ctx, kept); err != nil {
					output += "\n[the structure could not be kept: " + err.Error() + "]"
				}
			}
			return Outcome{Display: Text(output), Meta: counted(len(report.Folders), "folder", "folders"), OK: true, Output: output}
		}, nil)
	},
	Description: "Reads the project’s structure from its code and keeps it: which folder reaches into which, by the imports its source files make. It lists the folders and what each uses, the circles, and the folders that reach into too many others, each with what could be done about it and what the person decided. Use it before you add a folder or make one folder reach into another, so you follow the structure the project has and the decisions it keeps rather than inventing one.",
	Input: Object(
		Optional("path", searchRoot.Describe("A folder of the project to report on; the whole project when left out.")),
	),
	Name:    protocol.ToolNameArchitecture,
	Subject: reads[architectureInput],
	Summarize: func(input architectureInput) string {
		if input.Path == "" {
			return "the project"
		}
		return input.Path
	},
})

// reportName is the folder as the report names it: the project's own folder is "the project".
func reportName(relative string) string {
	if relative == hereName {
		return "the project"
	}
	return relative
}
