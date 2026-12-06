package changes

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/config"
	"github.com/pkgshed/wandelzeug/internal/files"
	"github.com/pkgshed/wandelzeug/internal/problems"
	"github.com/pkgshed/wandelzeug/internal/project"
	"github.com/pkgshed/wandelzeug/internal/usage"
)

// describeField says what a field accepts, for the comment in a draft.
func describeField(field config.ExtraField) string {
	necessity := "optional"
	if field.Required {
		necessity = "required"
	}
	switch field.Type {
	case config.BlockField:
		return fmt.Sprintf(`block, %s, write "|" and indent the lines`, necessity)
	case config.EnumField:
		return fmt.Sprintf("one of %s, %s", strings.Join(field.EnumOptions, ", "), necessity)
	case config.EnumsField:
		return fmt.Sprintf("any of %s, comma-separated, %s", strings.Join(field.EnumOptions, ", "), necessity)
	}
	return fmt.Sprintf("%s, %s", field.Type, necessity)
}

// fieldPlaceholder renders an empty field whose YAML comment says what to
// fill in.
func fieldPlaceholder(field config.ExtraField) string {
	return fmt.Sprintf("%s: # %s (%s)", field.Key, field.Prompt, describeField(field))
}

// breakingLines returns the "breaking" line of a draft: the answer of
// --breaking or --no-breaking, or else an empty entry with a hint when the
// kind of the change, or any kind while the kind is open, asks for one.
func breakingLines(settings config.Config, options ChangeOptions) []string {
	if options.Breaking != Unanswered {
		return []string{YAMLEntry("breaking", Bool(options.Breaking == Breaks))}
	}
	const hint = "breaking: # true if the change breaks compatibility"
	if options.Kind != nil {
		if options.Kind.Breaking == config.AskBreaking {
			return []string{hint}
		}
		return nil
	}

	var asking []string
	for _, kind := range settings.Kinds {
		if kind.Breaking == config.AskBreaking {
			asking = append(asking, kind.Label)
		}
	}
	if len(asking) == 0 {
		return nil
	}
	return []string{hint + " (" + strings.Join(asking, ", ") + ")"}
}

// RenderDraft renders the draft that "new --edit" opens, filled in from
// the options.
func RenderDraft(settings config.Config, options ChangeOptions) string {
	labels := make([]string, len(settings.Kinds))
	for index, kind := range settings.Kinds {
		labels[index] = kind.Label
	}
	kindLine := "kind:"
	if options.Kind != nil {
		kindLine = YAMLEntry("kind", Text(options.Kind.Label))
	}

	lines := []string{
		"---",
		"# Kinds: " + strings.Join(labels, ", "),
		"# Leave the body empty to cancel the change.",
		kindLine,
	}
	lines = append(lines, breakingLines(settings, options)...)
	for _, entry := range options.Metadata {
		lines = append(lines, YAMLEntry(entry.Key, entry.Value))
	}
	for _, field := range settings.ExtraFields {
		if _, given := options.Metadata.Get(field.Key); !given {
			lines = append(lines, fieldPlaceholder(field))
		}
	}

	body := "* "
	if options.Body != nil {
		body = strings.TrimSpace(*options.Body)
	}
	lines = append(lines, "---", body)
	return strings.Join(lines, "\n") + "\n"
}

// DraftStatus says what an edited draft holds.
type DraftStatus int

const (
	// ValidDraft holds a change.
	ValidDraft DraftStatus = iota
	// EmptyDraft holds no body text, which cancels the change.
	EmptyDraft
	// InvalidDraft holds a change with problems.
	InvalidDraft
)

// DraftOutcome is what an edited draft holds: a change for a valid draft,
// and problems for an invalid one.
type DraftOutcome struct {
	Status   DraftStatus
	Change   Change
	Problems []string
}

func isEmptyDraft(text string) bool {
	if strings.TrimSpace(text) == "" {
		return true
	}
	document, err := SplitFrontMatter(text)
	return err == nil && IsBlankBody(document.Body)
}

// InterpretDraft reads an edited draft. A draft without body text cancels
// the change.
func InterpretDraft(settings config.Config, text string) DraftOutcome {
	if isEmptyDraft(text) {
		return DraftOutcome{Status: EmptyDraft}
	}
	change, err := ParseChange(text, settings.Kinds)
	if err != nil {
		return DraftOutcome{Status: InvalidDraft, Problems: []string{err.Error()}}
	}
	metadata, problems := ApplyExtraFields(settings.ExtraFields, change.Metadata)
	if len(problems) > 0 {
		return DraftOutcome{Status: InvalidDraft, Problems: problems}
	}
	change.Metadata = metadata
	return DraftOutcome{Status: ValidDraft, Change: change}
}

// EditorCommand picks the editor from VISUAL, then EDITOR. Like git, it
// treats an empty variable as unset.
func EditorCommand(getenv func(string) string) (string, error) {
	for _, name := range []string{"VISUAL", "EDITOR"} {
		if editor := getenv(name); strings.TrimSpace(editor) != "" {
			return editor, nil
		}
	}
	return "", errors.New("set VISUAL or EDITOR to choose an editor")
}

// runEditor opens a file in the editor and waits for it to close. Like
// git, it runs the editor through the shell, so the variable may carry
// arguments, such as "code --wait".
func runEditor(editor, path string) error {
	command := exec.Command("sh", "-c", editor+` "$@"`, editor, path)
	command.Stdin = os.Stdin
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("run editor %q: %w", editor, err)
	}
	return nil
}

// Editing holds what editing a draft needs besides the project.
type Editing struct {
	Editor string
	Asker  Asker
	// ShowProblems shows the problems of a draft before the question
	// whether to edit it again.
	ShowProblems func(problems []string)
}

// askToEditAgain shows the problems of a draft and asks whether to reopen
// it. Without a terminal, the answer is no, and the error that ends new
// lists the problems instead.
func (e Editing) askToEditAgain(problems []string) (bool, error) {
	if !e.Asker.Interactive() {
		return false, nil
	}
	e.ShowProblems(problems)
	return e.Asker.YesNo("Edit the change again?", true)
}

// editDraft opens the draft until it holds a valid change, the user
// cancels it, or gives up.
func (e Editing) editDraft(settings config.Config, path string) (DraftOutcome, error) {
	for {
		if err := runEditor(e.Editor, path); err != nil {
			return DraftOutcome{}, err
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return DraftOutcome{}, err
		}
		outcome := InterpretDraft(settings, string(content))
		if outcome.Status != InvalidDraft {
			return outcome, nil
		}

		again, err := e.askToEditAgain(outcome.Problems)
		if err != nil || !again {
			return outcome, err
		}
	}
}

func resumeHint(path string) string {
	return fmt.Sprintf(`the draft stays in %s, continue it with "wlz new --resume"`, files.Display(path))
}

// KeptDraftError is a step of new that failed after the draft was
// written. The draft stays, and the help says how to continue it.
type KeptDraftError struct {
	Err  error
	Path string
}

func (e *KeptDraftError) Error() string { return e.Err.Error() }
func (e *KeptDraftError) Unwrap() error { return e.Err }
func (e *KeptDraftError) Help() string  { return resumeHint(e.Path) }

// keepingDraft points to the kept draft when a step fails.
func keepingDraft(path string, err error) error {
	if err == nil {
		return nil
	}
	return &KeptDraftError{Err: err, Path: path}
}

// StartDraft starts a draft from the options. It never replaces a draft
// that an earlier run kept.
func StartDraft(p *project.Project, options ChangeOptions) (string, error) {
	path := p.DraftPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	created, err := files.WriteNew(path, RenderDraft(p.Config, options))
	if err != nil {
		return "", err
	}
	if !created {
		return "", usage.Errorf("an earlier draft waits in %s, continue it with --resume or delete it", files.Display(path))
	}
	return path, nil
}

// FindKeptDraft finds the draft that an earlier run kept.
func FindKeptDraft(p *project.Project) (string, error) {
	path := p.DraftPath()
	exists, err := files.Exists(path)
	if err != nil {
		return "", err
	}
	if !exists {
		return "", usage.Errorf("--resume: no draft in %s", files.Display(path))
	}
	return path, nil
}

// RecordFromDraft edits a draft until it holds a valid change, records the
// change, and only then removes the draft. Whenever a step fails, the
// draft stays for "new --resume", so nothing written in the editor gets
// lost.
func RecordFromDraft(p *project.Project, editing Editing, path string) (string, error) {
	outcome, err := editing.editDraft(p.Config, path)
	if err != nil {
		return "", keepingDraft(path, err)
	}

	switch outcome.Status {
	case InvalidDraft:
		return "", &problems.Error{Path: files.Display(path), Problems: outcome.Problems, Hint: resumeHint(path)}
	case EmptyDraft:
		if err := os.Remove(path); err != nil {
			return "", err
		}
		return "", errors.New("empty change, nothing recorded")
	}

	recorded, err := RecordChange(p, outcome.Change)
	if err != nil {
		return "", keepingDraft(path, err)
	}
	return recorded, os.Remove(path)
}
