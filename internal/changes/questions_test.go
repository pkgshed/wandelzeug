package changes

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/pkgshed/wandelzeug/internal/config"
	"github.com/pkgshed/wandelzeug/internal/usage"
)

// scriptedAsker answers questions from a script and records them.
type scriptedAsker struct {
	interactive bool
	answers     []any
	questions   []string
	// choices records the labels of each list question.
	choices [][]string
}

func (a *scriptedAsker) Interactive() bool { return a.interactive }

func (a *scriptedAsker) next(message string) any {
	a.questions = append(a.questions, message)
	if len(a.answers) == 0 {
		panic("no answer for " + message)
	}
	answer := a.answers[0]
	a.answers = a.answers[1:]
	return answer
}

func (a *scriptedAsker) Text(message, _ string, validate func(string) error) (string, error) {
	answer := a.next(message).(string)
	return answer, validate(answer)
}

func (a *scriptedAsker) Lines(message string, validate func(string) error) (string, error) {
	answer := a.next(message).(string)
	return answer, validate(answer)
}

func (a *scriptedAsker) Choice(message string, labels []string) (int, error) {
	a.choices = append(a.choices, labels)
	answer := a.next(message)
	if err, ok := answer.(error); ok {
		return 0, err
	}
	return slices.Index(labels, answer.(string)), nil
}

func (a *scriptedAsker) Choices(message string, labels []string, _ bool) ([]int, error) {
	var indices []int
	for _, label := range a.next(message).([]string) {
		indices = append(indices, slices.Index(labels, label))
	}
	return indices, nil
}

func (a *scriptedAsker) YesNo(message string, _ bool) (bool, error) {
	return a.next(message).(bool), nil
}

func TestABareNewAsksForTheKindTheBodyAndWhetherAFixBreaks(t *testing.T) {
	asker := &scriptedAsker{interactive: true, answers: []any{"Fixed", "Crash on start", true}}
	file, err := AskChange(asker, config.Default(), ChangeOptions{})
	want := breakingChange("Fixed", "* Crash on start", nil)
	if err != nil || !reflect.DeepEqual(file, want) {
		t.Errorf("AskChange = %+v, %v", file, err)
	}
	if !reflect.DeepEqual(asker.questions, []string{"Kind", "Change", "Breaking change?"}) {
		t.Errorf("questions = %q", asker.questions)
	}
	if labels := asker.choices[0]; labels[len(labels)-1] != "No notable change" {
		t.Errorf("kinds = %q", labels)
	}
}

func TestAKindThatNeverBreaksAsksNoBreakingQuestion(t *testing.T) {
	asker := &scriptedAsker{interactive: true, answers: []any{"Added", "- Support for TOML config"}}
	file, err := AskChange(asker, config.Default(), ChangeOptions{})
	if err != nil || !reflect.DeepEqual(file, change("Added", "- Support for TOML config", nil)) {
		t.Errorf("AskChange = %+v, %v", file, err)
	}
}

func TestNoNotableChangeRecordsAnEmptyChangeWithItsReason(t *testing.T) {
	asker := &scriptedAsker{interactive: true, answers: []any{"No notable change", " CI only "}}
	file, err := AskChange(asker, config.Default(), ChangeOptions{})
	if err != nil || file != (EmptyChange{Reason: "CI only"}) {
		t.Errorf("AskChange = %+v, %v", file, err)
	}
}

func TestContentOptionsLeaveNoNotableChangeOutOfTheKinds(t *testing.T) {
	cancelled := errors.New("new: cancelled, nothing recorded")
	asker := &scriptedAsker{interactive: true, answers: []any{cancelled}}
	body := "* Feature"
	_, err := AskChange(asker, config.Default(), ChangeOptions{Body: &body})
	if !errors.Is(err, cancelled) {
		t.Errorf("AskChange = %v", err)
	}
	if slices.Contains(asker.choices[0], "No notable change") {
		t.Errorf("kinds = %q", asker.choices[0])
	}
}

func TestExtraFieldsAreAskedInTheirTypes(t *testing.T) {
	settings := configWith(t, `extraFields:
  - {key: pr, prompt: Pull request number, type: int, required: true}
  - {key: area, type: enum, enumOptions: [cli, docs]}
  - {key: areas, type: enums, enumOptions: [cli, docs, tests]}
  - {key: notes, type: block}
`)
	kind := config.Kind{Label: "Added", Bump: "minor", Breaking: config.NeverBreaks}
	body := "* Feature"
	asker := &scriptedAsker{interactive: true, answers: []any{"#42", "(none)", []string{"docs", "cli"}, ""}}
	file, err := AskChange(asker, settings, ChangeOptions{Kind: &kind, Body: &body})
	want := change("Added", "* Feature", meta("pr", 42, "areas", "cli, docs"))
	if err != nil || !reflect.DeepEqual(file, want) {
		t.Errorf("AskChange = %+v, %v, want %+v", file, err, want)
	}
	wantQuestions := []string{"Pull request number", "area (optional)", "areas (optional)", "notes (optional)"}
	if !reflect.DeepEqual(asker.questions, wantQuestions) {
		t.Errorf("questions = %q", asker.questions)
	}
}

func TestWithoutATerminalTheOptionsMustSaySoUp(t *testing.T) {
	changed, _ := config.FindKind(config.Default().Kinds, "Changed")
	body := "* Format"
	tests := []struct {
		options ChangeOptions
		message string
	}{
		{ChangeOptions{}, "missing --kind, and stdin is not a terminal to ask for it"},
		{ChangeOptions{Kind: &changed}, "missing --body, and stdin is not a terminal to ask for it"},
		{ChangeOptions{Kind: &changed, Body: &body}, `missing --breaking or --no-breaking for kind "Changed", and stdin is not a terminal to ask for it`},
	}
	for _, test := range tests {
		_, err := AskChange(&scriptedAsker{}, config.Default(), test.options)
		if err == nil || err.Error() != test.message || !usage.Is(err) {
			t.Errorf("AskChange = %v, want the usage error %q", err, test.message)
		}
	}
}

func TestABlankBodyRecordsNothing(t *testing.T) {
	added, _ := config.FindKind(config.Default().Kinds, "Added")
	body := "* "
	_, err := AskChange(&scriptedAsker{}, config.Default(), ChangeOptions{Kind: &added, Body: &body})
	if err == nil || err.Error() != "empty change body" {
		t.Errorf("AskChange = %v", err)
	}
}
