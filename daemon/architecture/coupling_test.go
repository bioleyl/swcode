package architecture

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// changedTogether is a project in git whose two files were changed in the same commit as often as the analysis asks.
func changedTogether(t *testing.T, files map[string]string, one, two string) Facts {
	t.Helper()
	host, folder := committedProject(t, files)
	for index := range togetherTimes {
		for _, name := range []string{one, two} {
			path := filepath.Join(folder, filepath.FromSlash(name))
			if err := os.WriteFile(path, []byte(fmt.Sprintf("%s\n// change %d\n", files[name], index)), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		git(t, folder, "add", "-A")
		git(t, folder, "commit", "-q", "-m", "together")
	}
	return scan(t, host, folder)
}

func TestAFolderChangingWithWhatItUsesIsNoProblem(t *testing.T) {
	facts := changedTogether(t, map[string]string{
		"go.mod":    "module example.test\n\ngo 1.27\n",
		"app/a.go":  "package app\n\nimport \"example.test/mid\"\n\nvar _ = mid.X\n",
		"mid/m.go":  "package mid\n\nimport \"example.test/base\"\n\nvar X = base.X\n",
		"base/b.go": "package base\n\nvar X = 0\n",
	}, "app/a.go", "base/b.go")
	if len(facts.Together) != 1 {
		t.Fatalf("the history read %v", facts.Together)
	}
	if problems := facts.problems(reading(CouplingRule)); len(problems) != 0 {
		t.Fatalf("a change going down to what app uses is a problem:\n%s", said(problems))
	}
}

func TestFoldersThatUseEachOtherAndChangeTogetherAreAProblemWithTheirPaths(t *testing.T) {
	facts := changedTogether(t, map[string]string{
		"go.mod":    "module example.test\n\ngo 1.27\n",
		"app/a.go":  "package app\n\nimport \"example.test/mid\"\n\nvar X = mid.X\n",
		"mid/m.go":  "package mid\n\nimport \"example.test/base\"\n\nvar X = base.X\n",
		"base/b.go": "package base\n\nimport \"example.test/app\"\n\nvar X = 0\n\nvar _ = app.X\n",
	}, "app/a.go", "base/b.go")
	problems := facts.problems(reading(CouplingRule))
	if len(problems) != 1 || problems[0].ID != "coupling:app/a.go+base/b.go" {
		t.Fatalf("problems:\n%s", said(problems))
	}
	if want := "and use each other: app/a.go → mid/m.go → base/b.go, and back base/b.go → app/a.go."; !strings.Contains(problems[0].Said, want) {
		t.Fatalf("said %q, want %q", problems[0].Said, want)
	}
	explained := facts.Explain(problems[0])
	for _, want := range []string{"app/a.go reaches base/b.go: app/a.go → mid/m.go → base/b.go", "- mid/m.go → base/b.go: m.go:3 imports base", "base/b.go reaches app/a.go: base/b.go → app/a.go", "- base/b.go → app/a.go: b.go:3 imports app"} {
		if !strings.Contains(explained, want) {
			t.Fatalf("the explanation lacks %q:\n%s", want, explained)
		}
	}
}

func TestFoldersNotJoinedThatChangeTogetherAreExplainedAsSuch(t *testing.T) {
	facts := changedTogether(t, map[string]string{
		"go.mod":   "module example.test\n\ngo 1.27\n",
		"one/a.go": "package one\n\nvar _ = 0\n",
		"two/a.go": "package two\n\nvar _ = 0\n",
	}, "one/a.go", "two/a.go")
	problems := facts.problems(reading(CouplingRule))
	if len(problems) != 1 || !strings.Contains(problems[0].Said, "neither uses the other") {
		t.Fatalf("problems:\n%s", said(problems))
	}
	if explained := facts.Explain(problems[0]); !strings.Contains(explained, "one/a.go does not use two/a.go, directly or through other files.") {
		t.Fatalf("the explanation:\n%s", explained)
	}
}

func TestAProblemIsExplainedByTheCommitsThatChangedIt(t *testing.T) {
	facts := Facts{Commits: []Commit{
		{Hash: "c3", Date: "2026-12-03", Subject: "Check the creator role", Files: []string{"rules/check.go", "web/role.ts"}},
		{Hash: "c2", Date: "2026-12-02", Subject: "Rename the docs", Files: []string{"docs/a.go"}},
		{Hash: "c1", Date: "2026-12-01", Subject: "Check the event role", Files: []string{"rules/check.go"}},
	}}
	explained := facts.Explain(problem(HotspotRule, "rules/check.go", "`rules/check.go` changes often.", "Split it."))
	for _, want := range []string{"(2 of the 2 read, newest first)", "- 2026-12-03 c3 Check the creator role (also web/role.ts)", "- 2026-12-01 c1 Check the event role"} {
		if !strings.Contains(explained, want) {
			t.Fatalf("the explanation lacks %q:\n%s", want, explained)
		}
	}
	if strings.Contains(explained, "Rename the docs") {
		t.Fatalf("a commit that did not change the file is listed:\n%s", explained)
	}
	// A pair's commits are the ones that changed both files.
	pair := facts.Explain(problem(CouplingRule, "rules/check.go+web/role.ts", "They change together.", "Read both."))
	if !strings.Contains(pair, "(1 of the 1 read") || strings.Contains(pair, "Check the event role") {
		t.Fatalf("the pair's commits:\n%s", pair)
	}
}

// commitEach writes each named file with a new line and commits them together.
func commitEach(t *testing.T, folder string, names ...string) {
	t.Helper()
	for _, name := range names {
		path := filepath.Join(folder, filepath.FromSlash(name))
		text, err := os.ReadFile(path)
		if err != nil {
			text = nil
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, append(text, []byte("// more\n")...), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git(t, folder, "add", "-A")
	git(t, folder, "commit", "-q", "-m", "change")
}

func TestFilesThatChangeTogetherInFewOfTheirCommitsAreNoPair(t *testing.T) {
	host, folder := committedProject(t, map[string]string{
		"go.mod":   "module example.test\n\ngo 1.27\n",
		"one/a.go": "package one\n",
		"two/a.go": "package two\n",
	})
	for range togetherTimes {
		commitEach(t, folder, "one/a.go", "two/a.go")
	}
	// Each changes on its own as often again: they changed together in half of the commits of either.
	for range togetherTimes {
		commitEach(t, folder, "one/a.go")
		commitEach(t, folder, "two/a.go")
	}
	if facts := scan(t, host, folder); len(facts.Together) != 0 {
		t.Fatalf("the history kept %v", facts.Together)
	}
}

func TestACommitOfManyFilesSaysNothingOfWhichBelongTogether(t *testing.T) {
	files := map[string]string{"go.mod": "module example.test\n\ngo 1.27\n"}
	many := []string{}
	for index := range pairedCommitFiles + 1 {
		name := fmt.Sprintf("part%d/a.go", index)
		files[name] = fmt.Sprintf("package part%d\n", index)
		many = append(many, name)
	}
	host, folder := committedProject(t, files)
	for range togetherTimes {
		commitEach(t, folder, many...)
	}
	if facts := scan(t, host, folder); len(facts.Together) != 0 {
		t.Fatalf("a sweep of %d files made pairs: %v", len(many), facts.Together[:1])
	}
}

func TestAGeneratedFileIsNoPartOfTheStructureNorOfAPair(t *testing.T) {
	files := map[string]string{
		"src/model.ts":           "export const model = 1;\n",
		"generated/contract.ts":  "// Generated by typegen. Do not edit.\nexport const contract = 1;\n",
		"generated/contract2.ts": "/* @generated */\nexport const other = 1;\n",
	}
	host, folder := committedProject(t, files)
	for range togetherTimes {
		commitEach(t, folder, "src/model.ts", "generated/contract.ts")
	}
	facts := scan(t, host, folder)
	if len(facts.Together) != 0 {
		t.Fatalf("a generated file made a pair: %v", facts.Together)
	}
	for _, each := range facts.Folders {
		if each.Path == "generated" {
			t.Fatal("a folder of generated files is part of the structure")
		}
	}
}
