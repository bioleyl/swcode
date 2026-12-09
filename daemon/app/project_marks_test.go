package app_test

import (
	"context"
	"testing"

	"swcode/daemon/protocol"
	. "swcode/daemon/testapp"
)

func TestAProjectKeepsTheColourAndThePinThePersonGaveIt(t *testing.T) {
	test := Start(t, Options{})
	project, problem := test.App.Projects.Create(context.Background(), test.Workspace, nil, "marked")
	if problem != "" {
		t.Fatal(problem)
	}
	if problem := test.App.Projects.SetColor(project.ID, protocol.ComputerColorTeal); problem != "" {
		t.Fatal(problem)
	}
	if problem := test.App.Projects.SetPinned(project.ID, true); problem != "" {
		t.Fatal(problem)
	}
	kept := test.App.Projects.List()[0]
	if kept.Color != protocol.ComputerColorTeal || !kept.Pinned {
		t.Fatalf("the project kept: %+v", kept)
	}

	// No colour gives back the one the page picks from its id; unpinned, it is no longer kept at the top.
	test.App.Projects.SetColor(project.ID, "")
	test.App.Projects.SetPinned(project.ID, false)
	if kept := test.App.Projects.List()[0]; kept.Color != "" || kept.Pinned {
		t.Fatalf("the project kept: %+v", kept)
	}
	if problem := test.App.Projects.SetPinned("nobody", true); problem == "" {
		t.Fatal("an unknown project was pinned")
	}
}
