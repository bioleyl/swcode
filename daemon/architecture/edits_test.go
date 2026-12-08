package architecture

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// deciding is a Go function that makes the given number of decisions.
func deciding(name string, decisions int) string {
	return "func " + name + "(n int) int {\n\ttotal := 0\n" + strings.Repeat("\tif n > 0 {\n\t\ttotal++\n\t}\n", decisions) + "\treturn total\n}\n"
}

// kept is what a project keeps once its code was read, by the given choices.
func keptOf(t *testing.T, files map[string]string, choices Choices) Kept {
	t.Helper()
	host, folder := project(t, files)
	return Keep(scanWith(t, host, folder, choices), Kept{Choices: choices}, time.Now())
}

func TestAnEditThatPushesAFunctionPastAThresholdBringsAProblem(t *testing.T) {
	before := "package main\n\n" + deciding("small", 2) + deciding("old", complexPoints)
	kept := keptOf(t, map[string]string{"go.mod": "module example.test\n\ngo 1.27\n", "main.go": before}, reading(ComplexityRule))
	after := "package main\n\n" + deciding("small", complexPoints) + deciding("old", complexPoints+1)
	change := kept.EditProblems("main.go", before, after)
	problems := change.Brought
	// The function that was already complex is no news of this edit's: only the one it pushed past the limit is.
	if len(problems) != 1 || problems[0].ID != "complexity:main.go:small" {
		t.Fatalf("problems:\n%s", said(problems))
	}
	if !strings.Contains(EditText(change), "id complexity:main.go:small") {
		t.Fatalf("the note does not give the id:\n%s", EditText(change))
	}
}

func TestAnEditThatMakesACircleBringsAProblem(t *testing.T) {
	files := map[string]string{
		"go.mod":     "module example.test\n\ngo 1.27\n",
		"web/web.go": "package web\n\nimport \"example.test/store\"\n\nvar _ = store.ID(0)\n",
		"store/s.go": "package store\n\ntype ID int\n",
	}
	kept := keptOf(t, files, reading(CircleRule))
	after := "package store\n\nimport \"example.test/web\"\n\ntype ID int\n\nvar _ = web.X\n"
	problems := kept.EditProblems("store/s.go", files["store/s.go"], after).Brought
	if len(problems) != 1 || problems[0].Rule != CircleRule {
		t.Fatalf("problems:\n%s", said(problems))
	}
	// A problem the person accepted is not named again, whatever edit brings it.
	kept.Accept(problems[0].ID, "known", ByPerson)
	if again := kept.EditProblems("store/s.go", files["store/s.go"], after).Brought; len(again) != 0 {
		t.Fatalf("an accepted problem was named:\n%s", said(again))
	}
}

func TestAnEditOfATestOrOfAFileNoGrammarReadsBringsNothing(t *testing.T) {
	kept := Kept{Choices: reading(ComplexityRule)}
	body := "package main\n\n" + deciding("many", complexPoints)
	if problems := kept.EditProblems("main_test.go", "", body).Brought; len(problems) != 0 {
		t.Fatalf("a test brought:\n%s", said(problems))
	}
	if problems := kept.EditProblems("notes.md", "", body).Brought; len(problems) != 0 {
		t.Fatalf("a text file brought:\n%s", said(problems))
	}
	// A project whose structure was never kept still hears of its functions.
	if problems := kept.EditProblems("main.go", "", body).Brought; len(problems) != 1 {
		t.Fatalf("a new file's complex function brought:\n%s", said(problems))
	}
}

func TestTwoMethodsOfOneNameInOneFolderAreTwoProblems(t *testing.T) {
	files := map[string]string{
		"go.mod": "module example.test\n\ngo 1.27\n",
		"a.go":   "package main\n\ntype A struct{}\n\nfunc (a *A) " + deciding("Close", complexPoints)[len("func "):],
		"b.go":   "package main\n\ntype B struct{}\n\nfunc (b B) " + deciding("Close", complexPoints)[len("func "):],
	}
	host, folder := project(t, files)
	problems := scan(t, host, folder).problems(reading(ComplexityRule))
	ids := map[string]bool{}
	for _, problem := range problems {
		ids[problem.ID] = true
	}
	if !ids["complexity:a.go:A.Close"] || !ids["complexity:b.go:B.Close"] {
		t.Fatalf("problems:\n%s", said(problems))
	}
	if !strings.Contains(problems[0].Said, ".Close` in ") {
		t.Fatalf("the problem does not name the method by its type: %s", problems[0].Said)
	}
}

func TestADecisionKeptUnderAnOlderIdMovesToTheNewOne(t *testing.T) {
	files := map[string]string{"go.mod": "module example.test\n\ngo 1.27\n", "main.go": "package main\n\n" + deciding("many", complexPoints)}
	host, folder := project(t, files)
	facts := scanWith(t, host, folder, reading(ComplexityRule))
	before := Kept{
		Choices:   reading(ComplexityRule),
		Decisions: map[string]Decision{"complexity:/many": Accepted},
		Reasons:   map[string]string{"complexity:/many": "a parser"},
	}
	kept := Keep(facts, before, time.Now())
	if kept.Decisions["complexity:main.go:many"] != Accepted || kept.Reasons["complexity:main.go:many"] != "a parser" {
		t.Fatalf("the decision was lost: %v %v", kept.Decisions, kept.Reasons)
	}
}

func TestADecisionOnAProblemPastWhatTheReportListsIsKept(t *testing.T) {
	source := "package main\n\n"
	for index := 0; index <= listedFunctions; index++ {
		source += deciding("f"+strings.Repeat("x", index), complexPoints+index)
	}
	files := map[string]string{"go.mod": "module example.test\n\ngo 1.27\n", "main.go": source}
	choices := reading(ComplexityRule)
	kept := keptOf(t, files, choices)
	if listed := kept.Problems(); len(listed) != listedFunctions {
		t.Fatalf("the report lists %d complex functions", len(listed))
	}
	// The least complex is past what the report lists: a decision on it is kept all the same, and stays the agent's.
	kept.Accept("complexity:main.go:f", "a table", ByAgent)
	host, folder := project(t, files)
	again := Keep(scanWith(t, host, folder, choices), kept, time.Now())
	if again.Decisions["complexity:main.go:f"] != Accepted || again.Acceptor("complexity:main.go:f") != ByAgent {
		t.Fatalf("the decision was lost: %v %v", again.Decisions, again.AcceptedBy)
	}
}

func TestOnlyTheProblemsAChangeBroughtAreNew(t *testing.T) {
	files := map[string]string{"go.mod": "module example.test\n\ngo 1.27\n", "main.go": "package main\n\n" + deciding("old", complexPoints)}
	choices := reading(ComplexityRule)
	before := keptOf(t, files, choices)
	files["main.go"] += deciding("brought", complexPoints) + deciding("accepted", complexPoints)
	host, folder := project(t, files)
	after := Keep(scanWith(t, host, folder, choices), before, time.Now())
	after.Accept("complexity:main.go:accepted", "known", ByPerson)
	brought := after.NewSince(before)
	if len(brought) != 1 || brought[0].ID != "complexity:main.go:brought" {
		t.Fatalf("new problems:\n%s", said(brought))
	}
}

func TestAClassAnAndroidManifestNamesIsAWayIn(t *testing.T) {
	files := map[string]string{
		"app/src/main/AndroidManifest.xml":                `<manifest><application><activity android:name=".MainActivity" /></application></manifest>`,
		"app/src/main/java/com/example/MainActivity.java": "package com.example;\n\npublic class MainActivity {}\n",
		"app/src/main/java/com/example/Unused/Thing.java": "package com.example.Unused;\n\npublic class Thing {}\n",
		"app/src/main/java/com/example/Unused/Other.java": "package com.example.Unused;\n\npublic class Other {}\n",
	}
	host, folder := project(t, files)
	problems := scan(t, host, folder).problems(reading(OrphanRule))
	if len(problems) != 1 || problems[0].ID != "orphan:app/src/main/java/com/example/Unused" {
		t.Fatalf("problems:\n%s", said(problems))
	}
}

// circleOf are Go files whose folders use each other in a ring: a uses b, b uses c… and the last uses a.
func circleOf(names ...string) map[string]string {
	files := map[string]string{"go.mod": "module example.test\n\ngo 1.27\n"}
	for index, name := range names {
		next := names[(index+1)%len(names)]
		files[name+"/"+name+".go"] = "package " + name + "\n\nimport \"example.test/" + next + "\"\n\nvar X = 0\n\nvar _ = " + next + ".X\n"
	}
	return files
}

func TestACircleThatGotSmallerIsNoNewProblemAndKeepsItsDecision(t *testing.T) {
	files := circleOf("a", "b", "c")
	choices := reading(CircleRule)
	before := keptOf(t, files, choices)
	before.Accept("circle:a+b+c", "one module", ByPerson)
	// b now reaches back into a: the ring a, b, c is broken, and a and b are what is left of it.
	files["b/b.go"] = "package b\n\nimport \"example.test/a\"\n\nvar X = 0\n\nvar _ = a.X\n"
	files["c/c.go"] = "package c\n\nvar X = 0\n"
	host, folder := project(t, files)
	after := Keep(scanWith(t, host, folder, choices), before, time.Now())
	if problems := after.Problems(); len(problems) != 1 || problems[0].ID != "circle:a+b" {
		t.Fatalf("problems:\n%s", said(problems))
	}
	if brought := after.NewSince(before); len(brought) != 0 {
		t.Fatalf("a smaller circle was new:\n%s", said(brought))
	}
	if after.Decisions["circle:a+b"] != Accepted || after.Reasons["circle:a+b"] != "one module" {
		t.Fatalf("the decision did not follow the circle: %v %v", after.Decisions, after.Reasons)
	}
	fixed, brought := Changes(before.Facts.allProblems(choices), after.Facts.allProblems(choices))
	if len(fixed) != 0 || len(brought) != 0 {
		t.Fatalf("a circle made smaller was fixed %s or brought %s", said(fixed), said(brought))
	}
}

func TestAFolderOfPagesIsNoHub(t *testing.T) {
	files := map[string]string{"go.mod": "module example.test\n\ngo 1.27\n"}
	imports, uses := "", ""
	for index := range hubFanOut {
		name := fmt.Sprintf("part%d", index)
		files[name+"/p.go"] = "package " + name + "\n\nvar X = 0\n"
		imports += "\t\"example.test/" + name + "\"\n"
		uses += "var _ = " + name + ".X\n"
	}
	for _, folder := range []string{"web/views", "web/shell"} {
		files[folder+"/v.go"] = "package " + pathBase(folder) + "\n\nimport (\n" + imports + ")\n\n" + uses
	}
	host, folder := project(t, files)
	problems := scan(t, host, folder).problems(reading(HubRule))
	if len(problems) != 1 || problems[0].ID != "hub:web/shell" {
		t.Fatalf("problems:\n%s", said(problems))
	}
}
