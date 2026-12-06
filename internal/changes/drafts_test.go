package changes

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/pkgshed/wandelzeug/internal/config"
)

const draftSettings = `kinds: [Added, {label: Fixed, bump: patch}]
extraFields:
  - {key: pr, prompt: Pull request, type: int, required: true}
  - {key: ticket, prompt: Ticket}
  - {key: area, type: enum, enumOptions: [cli, docs]}
  - {key: notes, prompt: Notes, type: block}
`

func TestADraftFillsInTheOptionsAndMarksTheMissingFields(t *testing.T) {
	settings := configWith(t, draftSettings)
	kind := config.Kind{Label: "Fixed", Bump: "patch", Breaking: config.NeverBreaks}
	body := "* Crash on start\n"
	draft := RenderDraft(settings, ChangeOptions{Kind: &kind, Body: &body, Metadata: meta("pr", 7)})
	want := strings.Join([]string{
		"---",
		"# Kinds: Added, Fixed",
		"# Leave the body empty to cancel the change.",
		"kind: Fixed",
		"pr: 7",
		"ticket: # Ticket (string, optional)",
		"area: # area (one of cli, docs, optional)",
		`notes: # Notes (block, optional, write "|" and indent the lines)`,
		"---",
		"* Crash on start",
		"",
	}, "\n")
	if draft != want {
		t.Errorf("RenderDraft =\n%s\nwant\n%s", draft, want)
	}
}

func TestADraftWithoutOptionsLeavesTheKindAndTheBodyOpen(t *testing.T) {
	draft := RenderDraft(configWith(t, draftSettings), ChangeOptions{})
	if !strings.Contains(draft, "\nkind:\npr: # Pull request (int, required)\n") || !strings.HasSuffix(draft, "---\n* \n") {
		t.Errorf("RenderDraft =\n%s", draft)
	}
}

const askingSettings = `kinds:
  - {label: Changed, bump: minor, breaking: ask}
  - {label: Removed, breaking: yes}
  - {label: Fixed, bump: patch, breaking: ask}
  - {label: Added, bump: minor}
`

func breakingLine(draft string) string {
	for line := range strings.SplitSeq(draft, "\n") {
		if strings.HasPrefix(line, "breaking:") {
			return line
		}
	}
	return ""
}

func TestTheBreakingLineOfADraft(t *testing.T) {
	settings := configWith(t, askingSettings)
	kindOf := func(label string) *config.Kind {
		kind, _ := config.FindKind(settings.Kinds, label)
		return &kind
	}
	tests := []struct {
		kind     *config.Kind
		breaking BreakingAnswer
		want     string
	}{
		{nil, Unanswered, "breaking: # true if the change breaks compatibility (Changed, Fixed)"},
		{kindOf("Fixed"), Unanswered, "breaking: # true if the change breaks compatibility"},
		{kindOf("Added"), Unanswered, ""},
		{kindOf("Removed"), Unanswered, ""},
		{kindOf("Fixed"), Breaks, "breaking: true"},
		{nil, DoesNotBreak, "breaking: false"},
	}
	for _, test := range tests {
		got := breakingLine(RenderDraft(settings, ChangeOptions{Kind: test.kind, Breaking: test.breaking}))
		if got != test.want {
			t.Errorf("breaking line = %q, want %q", got, test.want)
		}
	}
}

func TestAnUntouchedBreakingLineLeavesTheDecisionToTheKind(t *testing.T) {
	settings := configWith(t, askingSettings)
	body := "* Option"
	draft := RenderDraft(settings, ChangeOptions{Body: &body})
	openKind := regexp.MustCompile(`(?m)^kind:$`)

	removed := InterpretDraft(settings, openKind.ReplaceAllString(draft, "kind: Removed"))
	if removed.Status != ValidDraft || removed.Change.Kind != "Removed" || !removed.Change.Breaking {
		t.Errorf("Removed = %+v", removed)
	}
	fixed := InterpretDraft(settings, openKind.ReplaceAllString(draft, "kind: Fixed"))
	if fixed.Status != ValidDraft || fixed.Change.Kind != "Fixed" || fixed.Change.Breaking {
		t.Errorf("Fixed = %+v", fixed)
	}
}

func TestAnUntouchedDraftCancelsTheChange(t *testing.T) {
	settings := configWith(t, draftSettings)
	for _, text := range []string{RenderDraft(settings, ChangeOptions{}), "\n"} {
		if outcome := InterpretDraft(settings, text); outcome.Status != EmptyDraft {
			t.Errorf("InterpretDraft(%q) = %+v", text, outcome)
		}
	}
}

func TestAValidDraftYieldsAChangeWithTypedFields(t *testing.T) {
	text := strings.Join([]string{
		"---",
		"# comment",
		"kind: fixed",
		"pr: '#42'",
		"ticket:",
		"area: CLI",
		"notes: |",
		"  First line",
		"  Second line",
		"---",
		"* Crash on start",
		"",
	}, "\n")
	outcome := InterpretDraft(configWith(t, draftSettings), text)
	want := change("Fixed", "* Crash on start", meta("pr", 42, "area", "cli", "notes", "First line\nSecond line"))
	if outcome.Status != ValidDraft || !reflect.DeepEqual(outcome.Change, want) {
		t.Errorf("InterpretDraft = %+v, want %+v", outcome, want)
	}
}

func TestTheProblemsOfADraftShowOnlyBeforeTheQuestionToEditItAgain(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".draft.md")
	if err := os.WriteFile(path, []byte("---\nkind: Nope\n---\n* Crash\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, interactive := range []bool{true, false} {
		var shown [][]string
		asker := &scriptedAsker{interactive: interactive, answers: []any{false}}
		editing := Editing{Editor: "true", Asker: asker, ShowProblems: func(problems []string) {
			shown = append(shown, problems)
		}}

		outcome, err := editing.editDraft(config.Default(), path)
		if err != nil || outcome.Status != InvalidDraft {
			t.Fatalf("interactive %v: editDraft = %+v, %v", interactive, outcome, err)
		}
		wantShown := 0
		if interactive {
			wantShown = 1
		}
		if len(shown) != wantShown || len(asker.questions) != wantShown {
			t.Errorf("interactive %v: shown %q and asked %q, want %d of each", interactive, shown, asker.questions, wantShown)
		}
		if wantShown == 1 && !reflect.DeepEqual(shown[0], outcome.Problems) {
			t.Errorf("shown %q, want the problems %q", shown[0], outcome.Problems)
		}
	}
}

func TestInvalidDraftsNameTheirProblems(t *testing.T) {
	tests := map[string]string{
		"---\nkind: Improved\npr: 1\n---\n* Crash\n": `unknown kind "Improved"`,
		"---\nkind: Fixed\n---\n* Crash\n":           `missing required field "pr"`,
		"kind: Fixed\n* Crash\n":                     "missing front matter",
	}
	for text, problem := range tests {
		outcome := InterpretDraft(configWith(t, draftSettings), text)
		if outcome.Status != InvalidDraft || !strings.Contains(strings.Join(outcome.Problems, "\n"), problem) {
			t.Errorf("InterpretDraft(%q) = %+v, want %q", text, outcome, problem)
		}
	}
}

func TestEditorCommandTreatsAnEmptyVariableAsUnset(t *testing.T) {
	env := map[string]string{"VISUAL": " ", "EDITOR": "vim"}
	if editor, err := EditorCommand(func(name string) string { return env[name] }); err != nil || editor != "vim" {
		t.Errorf("EditorCommand = %q, %v", editor, err)
	}
	_, err := EditorCommand(func(string) string { return "" })
	if err == nil || err.Error() != "set VISUAL or EDITOR to choose an editor" {
		t.Errorf("EditorCommand without editor = %v", err)
	}
}
