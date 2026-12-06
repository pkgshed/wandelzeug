package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestNewRecordsAChangeFromOptions(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	got := w.run("new", "-k", "fixed", "--no-breaking", "-b", "* Crash on start", "-m", "pr=7", "-m", "mr=")
	assertResult(t, result{masked(got.stdout), got.stderr, got.status}, 0, "created .changes/unreleased/001-<id>-fixed-crash-on-start.md\n")
	if text := w.read(w.createdPath(got.stdout)); text != "---\nkind: Fixed\npr: 7\n---\n* Crash on start\n" {
		t.Errorf("change file = %q", text)
	}
}

func TestNewRecordsWhetherAChangeBreaksAsItsKindAllows(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"-k", "Fixed", "--breaking", "-b", "* A"}, "---\nkind: Fixed\nbreaking: true\n---\n* A\n"},
		{[]string{"-k", "Fixed", "--no-breaking", "-b", "* B"}, "---\nkind: Fixed\n---\n* B\n"},
		{[]string{"-k", "Removed", "-b", "* C"}, "---\nkind: Removed\nbreaking: true\n---\n* C\n"},
	}
	for _, test := range tests {
		got := w.mustRun(append([]string{"new"}, test.args...)...)
		if text := w.read(w.createdPath(got.stdout)); text != test.want {
			t.Errorf("new %q wrote %q, want %q", test.args, text, test.want)
		}
	}
}

func TestNewWithoutATerminalNeedsWhatItWouldAsk(t *testing.T) {
	tests := []struct {
		args    []string
		message string
	}{
		{[]string{"new", "-k", "Fixed", "-b", "* Crash"}, `missing --breaking or --no-breaking for kind "Fixed", and stdin is not a terminal to ask for it`},
		{[]string{"new"}, "missing --kind, and stdin is not a terminal to ask for it"},
		{[]string{"new", "-C", "."}, "missing --kind, and stdin is not a terminal to ask for it"},
		{[]string{"new", "-b", "* Crash"}, "missing --kind"},
		{[]string{"new", "-k", "Added", "--breaking", "-b", "* A"}, `--breaking contradicts kind "Added", which never breaks`},
		{[]string{"new", "-k", "Removed", "--no-breaking", "-b", "* A"}, `--no-breaking contradicts kind "Removed", which always breaks`},
		{[]string{"new", "-k", "Added", "--empty"}, "wlz: error: new: --empty takes no --kind\n"},
		{[]string{"new", "--reason", "x"}, "wlz: error: new: --reason goes with --empty only\n"},
		{[]string{"new", "--resume", "-k", "fixed"}, "wlz: error: new: --resume takes no --kind\n"},
		{[]string{"new", "--breaking", "--no-breaking", "-k", "Fixed"}, "--breaking and --no-breaking can't be used together"},
		{[]string{"new", "-m", "pr"}, `--meta: expected KEY=VALUE, but got "pr"`},
		{[]string{"new", "-m", "=7"}, `--meta: expected KEY=VALUE, but got "=7"`},
		{[]string{"new", "--edit", "-b", "-"}, "wlz: error: new: the editor needs the terminal, so --body cannot read stdin\n"},
	}
	for _, test := range tests {
		w := newWorkspace(t)
		w.mustRun("init")
		assertFails(t, w.run(test.args...), 2, test.message)
		if files := w.unreleasedFiles(); !reflect.DeepEqual(files, []string{".gitkeep"}) {
			t.Errorf("wlz %q recorded %q", test.args, files)
		}
	}
}

func TestNewReadsTheBodyFromStdin(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	w.stdin = "* One\n* Two\n"
	got := w.mustRun("new", "-k", "Added", "-b", "-")
	if text := w.read(w.createdPath(got.stdout)); text != "---\nkind: Added\n---\n* One\n* Two\n" {
		t.Errorf("change file = %q", text)
	}
}

func TestNewWithoutATerminalNeedsEveryRequiredField(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	w.write(".changes/wandelzeug.yaml", prFieldConfig)
	assertFails(t, w.run("new", "-k", "fixed", "--no-breaking", "-b", "* Crash"), 2, `missing required field "pr"`)

	got := w.mustRun("new", "-k", "fixed", "--no-breaking", "-b", "* Crash", "-m", "pr=#42")
	if text := w.read(w.createdPath(got.stdout)); text != "---\nkind: Fixed\npr: 42\n---\n* Crash\n" {
		t.Errorf("change file = %q", text)
	}
}

func TestNewEditRecordsTheChangeWrittenInTheEditor(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	w.write(".changes/wandelzeug.yaml", prFieldConfig)
	w.editorWriting("---\nkind: Fixed\npr: '#7'\n---\n* Crash on start\n")

	got := w.run("new", "--edit", "-k", "fixed")
	assertResult(t, result{masked(got.stdout), got.stderr, got.status}, 0, "created .changes/unreleased/001-<id>-fixed-crash-on-start.md\n")
	wantDraft := strings.Join([]string{"kind: Fixed", "breaking: # true if the change breaks compatibility", "pr: # Pull request number (int, required)", "---", "* "}, "\n")
	if draft := w.read("seen-draft.md"); !strings.Contains(draft, wantDraft) {
		t.Errorf("draft =\n%s", draft)
	}
	if w.exists(".changes/.draft.md") {
		t.Error("the draft stays")
	}
	if text := w.read(w.createdPath(got.stdout)); text != "---\nkind: Fixed\npr: 7\n---\n* Crash on start\n" {
		t.Errorf("change file = %q", text)
	}
}

func TestNewEditRecordsNothingWhenTheBodyStaysEmpty(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	w.env["EDITOR"] = "true"
	assertFails(t, w.run("new", "--edit"), 1, "wlz: error: new: empty change, nothing recorded\n")
	if files := w.unreleasedFiles(); !reflect.DeepEqual(files, []string{".gitkeep"}) || w.exists(".changes/.draft.md") {
		t.Errorf("files = %q", files)
	}
}

func TestNewResumeRecoversADraftThatHadProblems(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	w.write(".changes/wandelzeug.yaml", prFieldConfig)
	w.editorWriting("---\nkind: Fixed\n---\n* Crash\n")

	failed := w.run("new", "--edit")
	want := "wlz: error: new: 1 problem\n" +
		"  .changes/.draft.md: missing required field \"pr\"\n" +
		"  help: the draft stays in .changes/.draft.md, continue it with \"wlz new --resume\"\n"
	if failed.status != 1 || failed.stderr != want {
		t.Errorf("new --edit = %d, stderr %q, want 1 and %q", failed.status, failed.stderr, want)
	}
	if draft := w.read(".changes/.draft.md"); draft != "---\nkind: Fixed\n---\n* Crash\n" {
		t.Errorf("draft = %q", draft)
	}
	assertFails(t, w.run("new", "--edit"), 2, "an earlier draft waits in .changes/.draft.md")

	w.env["EDITOR"] = `sed -i "s/^kind: Fixed$/kind: Fixed\npr: 9/"`
	resumed := w.run("new", "--resume")
	assertResult(t, result{masked(resumed.stdout), resumed.stderr, resumed.status}, 0, "created .changes/unreleased/001-<id>-fixed-crash.md\n")
	if text := w.read(w.createdPath(resumed.stdout)); text != "---\nkind: Fixed\npr: 9\n---\n* Crash\n" {
		t.Errorf("change file = %q", text)
	}
	if w.exists(".changes/.draft.md") {
		t.Error("the draft stays")
	}
}

func TestNewEditKeepsTheDraftWhenTheEditorFails(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	w.env["EDITOR"] = "false"
	got := w.run("new", "--edit", "-k", "fixed")
	want := "wlz: error: new: run editor \"false\": exit status 1\n" +
		"  help: the draft stays in .changes/.draft.md, continue it with \"wlz new --resume\"\n"
	if got.status != 1 || got.stderr != want {
		t.Errorf("new --edit = %d, stderr %q, want 1 and %q", got.status, got.stderr, want)
	}
	if draft := w.read(".changes/.draft.md"); !strings.Contains(draft, "kind: Fixed\n") {
		t.Errorf("draft = %q", draft)
	}
}

func TestNewResumeNeedsAKeptDraft(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	w.env["EDITOR"] = "true"
	assertFails(t, w.run("new", "--resume"), 2, "wlz: error: new: --resume: no draft in .changes/.draft.md\n")
}

func TestNewEditNeedsAnEditor(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	assertFails(t, w.run("new", "--edit"), 1, "set VISUAL or EDITOR")
}

func TestInitKeepsDraftsOutOfVersionControl(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	if ignore := w.read(".changes/.gitignore"); !strings.Contains(ignore, "/.draft.md\n") {
		t.Errorf(".gitignore = %q", ignore)
	}
}
