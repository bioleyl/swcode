package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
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

func TestTheArchitectureToolReportsAFolderOfTheProjectReadAsAWhole(t *testing.T) {
	f := setUp(t)
	f.put("go.mod", "module example.test\n\ngo 1.27\n")
	f.put("main.go", "package main\n\nimport \"example.test/one/two\"\n\nvar _ = two.ID(0)\n")
	f.put("one/two/two.go", "package two\n\ntype ID int\n")
	f.put("lost/lost.go", "package lost\n\nimport \"example.test/other\"\n\nvar X = other.X\n")
	f.put("other/other.go", "package other\n\nvar X = 0\n")
	forbid(t, f, "lost -> other")
	got := f.call("architecture", `{"path":"one"}`)
	if got.refused != "" {
		t.Fatalf("refused: %s", got.refused)
	}
	if !strings.Contains(got.Output, "Code health of one,") || !strings.Contains(got.Output, "- one/two: uses 0, used by 1") {
		t.Fatalf("the report says:\n%s", got.Output)
	}
	// The problem outside the folder is not its report's.
	if strings.Contains(got.Output, "forbidden:") || strings.Contains(got.Output, "lost") || strings.Contains(got.Output, "- .:") {
		t.Fatalf("the report of a folder went outside it, or read it alone:\n%s", got.Output)
	}
	// A folder's count names the folder and the whole project's beside it: a folder's "0 left" read as the project's.
	if !strings.Contains(got.Output, "0 problems left in one, by the analyses the project reads (1 in the whole project)") {
		t.Fatalf("the report does not count what is left:\n%s", got.Output)
	}
	whole := f.call("architecture", "{}")
	if !strings.Contains(whole.Output, "forbidden:lost->other") || !strings.Contains(whole.Output, "1 problems left") {
		t.Fatalf("the whole project's report says:\n%s", whole.Output)
	}
}

func TestTheArchitectureToolSaysWhatChangedSinceItLastRead(t *testing.T) {
	f := setUp(t)
	forbid(t, f, "store -> web")
	f.put("go.mod", "module example.test\n\ngo 1.27\n")
	f.put("web/a.go", "package web\n\nimport \"example.test/store\"\n\nvar _ = store.ID\n")
	f.put("store/b.go", "package store\n\nimport \"example.test/web\"\n\nvar _ = web.ID\n")
	if first := f.call("architecture", "{}"); !strings.Contains(first.Output, "1 problems left") {
		t.Fatalf("the first report says:\n%s", first.Output)
	}
	f.put("store/b.go", "package store\n\nvar ID = 0\n")
	again := f.call("architecture", "{}")
	if !strings.Contains(again.Output, "0 problems left") || !strings.Contains(again.Output, "1 fixed, 0 new") {
		t.Fatalf("the report does not say the problem was fixed:\n%s", again.Output)
	}
}

func TestTheArchitectureToolExplainsAProblemByItsID(t *testing.T) {
	f := setUp(t)
	forbid(t, f, "store -> web")
	f.put("go.mod", "module example.test\n\ngo 1.27\n")
	f.put("web/a.go", "package web\n\nvar X = 0\n")
	f.put("store/b.go", "package store\n\nimport \"example.test/web\"\n\nvar ID = web.X\n")
	f.call("architecture", "{}")
	got := f.call("architecture", `{"problem":"forbidden:store->web"}`)
	if got.refused != "" {
		t.Fatalf("refused: %s", got.refused)
	}
	if !strings.Contains(got.Output, "store reaches into web, which the project forbids.") || !strings.Contains(got.Output, "Suggest:") {
		t.Fatalf("the explanation says:\n%s", got.Output)
	}
	if missing := f.call("architecture", `{"problem":"coupling:nothing+here"}`); !strings.Contains(missing.Output, "There is no problem") {
		t.Fatalf("an unknown problem is not said to be unknown:\n%s", missing.Output)
	}
}

func TestTheModelCallsTheArchitectureToolCodeHealth(t *testing.T) {
	if name := architectureTool.functionName(); name != "codehealth" {
		t.Fatalf("the model calls it %q", name)
	}
}

func TestAStructureAnOlderSwcodeKeptInTheProjectMovesToTheDaemon(t *testing.T) {
	f := setUp(t)
	f.put("go.mod", "module example.test\n\ngo 1.27\n")
	f.put("main.go", "package main\n\nvar _ = 0\n")
	f.put(".swcode/architecture.json", `{"decisions":{"circle:a+b":"accepted"},"reasons":{"circle:a+b":"one thing"}}`)
	store := structureOf(f.tc)
	legacy, found := store.Load(context.Background())
	if !found || legacy.Reasons["circle:a+b"] != "one thing" {
		t.Fatalf("the project's own structure was not read: %v %v", found, legacy)
	}
	if err := store.Save(context.Background(), legacy); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(f.workspace, ".swcode", "architecture.json")); !os.IsNotExist(err) {
		t.Fatalf("the project still holds its structure: %v", err)
	}
	if moved, found := store.Load(context.Background()); !found || moved.Reasons["circle:a+b"] != "one thing" {
		t.Fatalf("the daemon does not keep it: %v %v", found, moved)
	}
}

func TestTheArchitectureToolRefusesAPathThatIsNotThere(t *testing.T) {
	f := setUp(t)
	f.refused("architecture", `{"path":"nope"}`, "is not in the project")
}

func TestTheArchitectureToolReportsAFileOfTheProject(t *testing.T) {
	f := setUp(t)
	f.put("go.mod", "module example.test\n\ngo 1.27\n")
	f.put("one/a.go", "package one\n\n"+decidingGo("busy", 20))
	f.put("one/b.go", "package one\n\n"+decidingGo("other", 20))
	got := f.call("architecture", `{"path":"one/a.go"}`)
	if got.refused != "" {
		t.Fatalf("refused: %s", got.refused)
	}
	if !strings.Contains(got.Output, "Code health of one/a.go,") || !strings.Contains(got.Output, "- one: uses 0") {
		t.Fatalf("the report says:\n%s", got.Output)
	}
	if !strings.Contains(got.Output, "complexity:one/a.go:busy") || strings.Contains(got.Output, "complexity:one/b.go:other") {
		t.Fatalf("the report of a file does not keep to its problems:\n%s", got.Output)
	}
}

func TestTheArchitectureToolKeepsWhatItReadsAndWhatThePersonDecided(t *testing.T) {
	f := setUp(t)
	forbid(t, f, "store -> web")
	f.put("go.mod", "module example.test\n\ngo 1.27\n")
	f.put("web/a.go", "package web\n\nimport \"example.test/store\"\n\nvar _ = store.ID\n")
	f.put("store/b.go", "package store\n\nimport \"example.test/web\"\n\nvar _ = web.ID\n")
	got := f.call("architecture", "{}")
	if got.refused != "" {
		t.Fatalf("refused: %s", got.refused)
	}
	if !strings.Contains(got.Output, "which the project forbids") {
		t.Fatalf("the report does not say the forbidden dependency:\n%s", got.Output)
	}
	// The daemon keeps what was read, so the next session reads it without reading the code; nothing goes into the
	// project.
	store := structureOf(f.tc)
	stored, kept := store.Load(context.Background())
	if !kept || len(stored.Problems()) == 0 {
		t.Fatal("the project keeps nothing of its structure, or nothing worth a decision")
	}
	if _, err := os.Stat(filepath.Join(f.workspace, ".swcode")); !os.IsNotExist(err) {
		t.Fatalf("the structure was written into the project: %v", err)
	}
	// What the person makes of a problem is kept beside it, and the next read says so.
	problems := stored.Problems()
	if stored.Reasons == nil {
		stored.Reasons = map[string]string{}
	}
	stored.Decisions[problems[0].ID] = architecture.Accepted
	stored.Reasons[problems[0].ID] = "a false positive"
	if err := store.Save(context.Background(), stored); err != nil {
		t.Fatal(err)
	}
	// A problem decided on is counted, not listed again.
	again := f.call("architecture", "{}")
	if strings.Contains(again.Output, "which the project forbids") || !strings.Contains(again.Output, "0 problems left in the whole project, by the analyses it reads; 1 accepted.") {
		t.Fatalf("the report does not keep to what the person decided:\n%s", again.Output)
	}
}

func TestTheAcceptProblemToolKeepsAProblemAcceptedWithItsReason(t *testing.T) {
	f := setUp(t)
	forbid(t, f, "store -> web")
	f.put("go.mod", "module example.test\n\ngo 1.27\n")
	f.put("web/a.go", "package web\n\nimport \"example.test/store\"\n\nvar _ = store.ID\n")
	f.put("store/b.go", "package store\n\nimport \"example.test/web\"\n\nvar _ = web.ID\n")
	report := f.call("architecture", "{}")
	if report.refused != "" {
		t.Fatalf("refused: %s", report.refused)
	}
	store := structureOf(f.tc)
	stored, kept := store.Load(context.Background())
	if !kept || len(stored.Problems()) == 0 {
		t.Fatal("the project keeps no problem to accept")
	}
	problem := stored.Problems()[0]
	got := f.call("acceptproblem", `{"problemId":"`+problem.ID+`","reason":"the store may draw the web's ids"}`)
	if got.refused != "" {
		t.Fatalf("refused: %s", got.refused)
	}
	if !strings.Contains(got.Output, "not proposed again") {
		t.Fatalf("the answer says:\n%s", got.Output)
	}
	keptAgain, _ := store.Load(context.Background())
	if keptAgain.Decisions[problem.ID] != architecture.Accepted || keptAgain.Reasons[problem.ID] != "the store may draw the web's ids" {
		t.Fatalf("the project keeps %v and %v", keptAgain.Decisions, keptAgain.Reasons)
	}
	// The person sees which problems the agent let go.
	if keptAgain.Acceptor(problem.ID) != architecture.ByAgent {
		t.Fatalf("the acceptance is kept as the %s's", keptAgain.Acceptor(problem.ID))
	}
}

func TestTheAcceptProblemToolRefusesWithoutAReason(t *testing.T) {
	f := setUp(t)
	f.put("go.mod", "module example.test\n\ngo 1.27\n")
	f.put("main.go", "package main\n\nvar _ = 0\n")
	f.refused("acceptproblem", `{"problemId":"circle:a+b","reason":"  "}`, "Too small")
}

// decidingGo is a Go function that makes the given number of decisions.
func decidingGo(name string, decisions int) string {
	return "func " + name + "(n int) int {\n\ttotal := 0\n" + strings.Repeat("\tif n > 0 {\n\t\ttotal++\n\t}\n", decisions) + "\treturn total\n}\n"
}

func TestAnEditSaysWhatItBringsToTheArchitectureAndTheProblemCanBeAccepted(t *testing.T) {
	f := setUp(t)
	f.tc.Architecture = NewArchitectureTurn()
	f.put("go.mod", "module example.test\n\ngo 1.27\n")
	f.put("main.go", "package main\n\n"+decidingGo("grow", 2))
	f.call("read", `{"path":"main.go"}`)
	got := f.call("write", `{"path":"main.go","content":`+jsonText("package main\n\n"+decidingGo("grow", 20))+`}`)
	if !strings.Contains(got.Output, "[Complex functions]") || !strings.Contains(got.Output, "id complexity:main.go:grow") {
		t.Fatalf("the edit does not say what it brought:\n%s", got.Output)
	}
	// The project's structure was never read: accepting reads it, and keeps the decision as the agent's.
	accepted := f.call("acceptproblem", `{"problemId":"complexity:main.go:grow","reason":"a table of cases"}`)
	if accepted.refused != "" || !strings.Contains(accepted.Output, "not proposed again") {
		t.Fatalf("the acceptance says %q %q", accepted.refused, accepted.Output)
	}
	f.call("read", `{"path":"main.go"}`)
	again := f.call("edit", `{"path":"main.go","oldString":"total := 0","newString":"total := 1"}`)
	if strings.Contains(again.Output, "[Complex functions]") {
		t.Fatalf("an accepted problem was named again:\n%s", again.Output)
	}
}

func TestATurnNamesAProblemOnceAndTellsThreeEditsAtMost(t *testing.T) {
	f := setUp(t)
	f.tc.Architecture = NewArchitectureTurn()
	f.put("go.mod", "module example.test\n\ngo 1.27\n")
	f.put("main.go", "package main\n")
	write := func(source string) string {
		f.call("read", `{"path":"main.go"}`)
		return f.call("write", `{"path":"main.go","content":`+jsonText("package main\n\n"+source)+`}`).Output
	}
	if said := write(decidingGo("a", 20)); !strings.Contains(said, "id complexity:main.go:a") {
		t.Fatalf("the first edit is not told:\n%s", said)
	}
	// Undone and brought again, the same problem is not named a second time in the turn.
	write("")
	if said := write(decidingGo("a", 20)); strings.Contains(said, "complexity:main.go:a") {
		t.Fatalf("a problem was named twice:\n%s", said)
	}
	write(decidingGo("a", 20) + decidingGo("b", 20))
	write(decidingGo("a", 20) + decidingGo("b", 20) + decidingGo("c", 20))
	if said := write(decidingGo("a", 20) + decidingGo("b", 20) + decidingGo("c", 20) + decidingGo("d", 20)); !strings.Contains(said, "say nothing more to this turn") {
		t.Fatalf("the fourth edit that brings something is told:\n%s", said)
	}
	if said := write(decidingGo("a", 20) + decidingGo("b", 20) + decidingGo("c", 20) + decidingGo("d", 20) + decidingGo("e", 20)); strings.Contains(said, "architecture") {
		t.Fatalf("an edit past the last note is told:\n%s", said)
	}
}

func TestAnEditThatOnlyMovesAProblemIsToldSo(t *testing.T) {
	f := setUp(t)
	f.tc.Architecture = NewArchitectureTurn()
	f.put("go.mod", "module example.test\n\ngo 1.27\n")
	f.put("main.go", "package main\n\n"+decidingGo("a", 20)+decidingGo("b", 2))
	f.call("read", `{"path":"main.go"}`)
	said := f.call("write", `{"path":"main.go","content":`+jsonText("package main\n\n"+decidingGo("a", 2)+decidingGo("b", 20))+`}`).Output
	if !strings.Contains(said, "fixed 1 of what") || !strings.Contains(said, "brought 1: it only moved them") {
		t.Fatalf("the edit is not told it moved a problem:\n%s", said)
	}
}

func TestAnEditSaysNothingOfTheArchitectureWhereTheProjectDoesNotReadIt(t *testing.T) {
	f := setUp(t)
	f.put("main.go", "package main\n")
	f.call("read", `{"path":"main.go"}`)
	got := f.call("write", `{"path":"main.go","content":`+jsonText("package main\n\n"+decidingGo("grow", 20))+`}`)
	if strings.Contains(got.Output, "architecture") {
		t.Fatalf("the edit says:\n%s", got.Output)
	}
}

// jsonText is a text as a JSON string, for a call's input.
func jsonText(text string) string {
	data, _ := json.Marshal(text)
	return string(data)
}

// forbid has the project forbid one dependency, `from -> to`: a problem a test's few folders can make.
func forbid(t *testing.T, f *fixture, rule string) {
	t.Helper()
	choices := architecture.Choices{Forbidden: []string{rule}}
	if err := structureOf(f.tc).Save(context.Background(), architecture.Kept{Choices: choices}); err != nil {
		t.Fatal(err)
	}
}
