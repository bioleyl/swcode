package tools

import (
	"context"
	"strings"
	"testing"

	"swcode/daemon/architecture"
)

func TestTheArchitectureToolReadsTheProjectFromItsCode(t *testing.T) {
	f := setUp(t)
	f.put("go.mod", "module example.test\n\ngo 1.27\n")
	f.put("main.go", "package main\n\nimport \"example.test/one\"\n\nvar _ = one.ID(0)\n")
	f.put("one/one.go", "package one\n\ntype ID int\n")
	got := f.call("architecture", "{}")
	if got.refused != "" {
		t.Fatalf("refused: %s", got.refused)
	}
	for _, wanted := range []string{"- one: uses 0, used by 1", "- .: uses 1, used by 0", "Nothing here is a rule"} {
		if !strings.Contains(got.Output, wanted) {
			t.Fatalf("the report does not say %q:\n%s", wanted, got.Output)
		}
	}
}

func TestTheArchitectureToolReportsAFolderOfTheProject(t *testing.T) {
	f := setUp(t)
	f.put("go.mod", "module example.test\n\ngo 1.27\n")
	f.put("main.go", "package main\n\nimport \"example.test/one\"\n\nvar _ = one.ID(0)\n")
	f.put("one/one.go", "package one\n\ntype ID int\n")
	got := f.call("architecture", `{"path":"one"}`)
	if got.refused != "" {
		t.Fatalf("refused: %s", got.refused)
	}
	if !strings.Contains(got.Output, "Architecture of one,") {
		t.Fatalf("the report says:\n%s", got.Output)
	}
}

func TestTheArchitectureToolRefusesAFolderThatIsNotThere(t *testing.T) {
	f := setUp(t)
	f.refused("architecture", `{"path":"nope"}`, "is not a folder")
}

func TestTheArchitectureToolKeepsWhatItReadsAndWhatThePersonDecided(t *testing.T) {
	f := setUp(t)
	f.put("go.mod", "module example.test\n\ngo 1.27\n")
	f.put("web/a.go", "package web\n\nimport \"example.test/store\"\n\nvar _ = store.ID\n")
	f.put("store/b.go", "package store\n\nimport \"example.test/web\"\n\nvar _ = web.ID\n")
	got := f.call("architecture", "{}")
	if got.refused != "" {
		t.Fatalf("refused: %s", got.refused)
	}
	if !strings.Contains(got.Output, "use each other") {
		t.Fatalf("the report does not say the circle:\n%s", got.Output)
	}
	// The project keeps what was read, in a folder of its own, so the next session reads it without reading the code.
	store := architecture.Store{Host: f.tc.Host, Workspace: f.workspace}
	stored, kept := store.Load(context.Background())
	if !kept || len(stored.Problems()) == 0 {
		t.Fatal("the project keeps nothing of its structure, or nothing worth a decision")
	}
	// What the person makes of a problem is kept beside it, and the next read says so.
	problems := stored.Problems()
	stored.Decisions[problems[0].ID] = architecture.Agreed
	if err := store.Save(context.Background(), stored); err != nil {
		t.Fatal(err)
	}
	again := f.call("architecture", "{}")
	if !strings.Contains(again.Output, "The person agreed to this.") {
		t.Fatalf("the report does not say what the person decided:\n%s", again.Output)
	}
}
