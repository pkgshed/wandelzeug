package main

import (
	"slices"
	"strings"

	"github.com/pkgshed/grundzeug/cliapp"
	"github.com/pkgshed/wandelzeug/internal/changes"
	"github.com/pkgshed/wandelzeug/internal/project"
)

type newCmd struct {
	Kind       *string     `short:"k" placeholder:"KIND" help:"Kind of change, such as Added."`
	Body       *string     `short:"b" placeholder:"MARKDOWN" help:"Change body, or \"-\" to read it from stdin."`
	Meta       []metaValue `short:"m" placeholder:"KEY=VALUE" sep:"none" help:"Front matter entry, such as pr=42 (repeatable)."`
	Breaking   bool        `xor:"breaking" help:"Mark the change as breaking."`
	NoBreaking bool        `name:"no-breaking" xor:"breaking" help:"Mark the change as not breaking, without a question."`
	Edit       bool        `short:"e" help:"Write the change in $VISUAL or $EDITOR."`
	Resume     bool        `short:"r" help:"Continue the draft that an earlier --edit kept."`
	Empty      bool        `help:"Record that the branch has no notable change, so \"wlz check --since\" passes."`
	Reason     *string     `placeholder:"TEXT" help:"Why the change is not notable, which the changelog never shows."`
}

func (newCmd) Help() string {
	return "When stdin and stderr are a terminal, new asks for whatever the options leave out: the kind, or no notable change for an empty change, the body, whether the change breaks when its kind has breaking: ask, and each extra field. Without a terminal, such a kind needs --breaking or --no-breaking. To leave an optional field empty without a question, pass --meta with an empty value, such as pr=. With --edit, the draft stays in .changes/.draft.md until the change is recorded, so --resume can reopen it after a problem."
}

// contentOptions names the options that give the content of a change and
// that the command line holds.
func (c *newCmd) contentOptions() []string {
	var given []string
	if c.Kind != nil {
		given = append(given, "--kind")
	}
	if c.Body != nil {
		given = append(given, "--body")
	}
	if len(c.Meta) > 0 {
		given = append(given, "--meta")
	}
	if c.Breaking {
		given = append(given, "--breaking")
	}
	if c.NoBreaking {
		given = append(given, "--no-breaking")
	}
	if c.Edit {
		given = append(given, "--edit")
	}
	return given
}

// ExcludedFlags leaves out of the completion the modes of new that the
// given flags rule out.
func (*newCmd) ExcludedFlags(given []string) []string {
	modes := []string{"resume", "empty", "reason"}
	content := []string{"kind", "body", "meta", "breaking", "no-breaking", "edit"}
	switch {
	case slices.Contains(given, "resume"):
		return append(modes, content...)
	case slices.Contains(given, "empty") || slices.Contains(given, "reason"):
		return append([]string{"resume"}, content...)
	case slices.ContainsFunc(given, func(name string) bool { return slices.Contains(content, name) }):
		return modes
	}
	return nil
}

// Validate rejects options that do not go together. The message names
// new as its component, as any error of new does. A kept draft holds the
// whole change already, and an empty change has no content, so --resume
// and --empty take no content options.
func (c *newCmd) Validate() error {
	content := c.contentOptions()
	switch {
	case c.Resume && c.Empty:
		return cliapp.Usagef("--resume and --empty do not go together")
	case c.Resume && c.Reason != nil:
		return cliapp.Usagef("--resume takes no --reason")
	case c.Resume && len(content) > 0:
		return cliapp.Usagef("--resume takes no %s", content[0])
	case c.Empty && len(content) > 0:
		return cliapp.Usagef("--empty takes no %s", content[0])
	case c.Reason != nil && !c.Empty:
		return cliapp.Usagef("--reason goes with --empty only")
	case c.Edit && c.Body != nil && *c.Body == "-":
		return cliapp.Usagef("the editor needs the terminal, so --body cannot read stdin")
	}
	return nil
}

// input turns the options into what reading the change options needs.
func (c *newCmd) input() changes.NewChangeInput {
	input := changes.NewChangeInput{Kind: c.Kind, Body: c.Body}
	for _, meta := range c.Meta {
		input.Meta = append(input.Meta, meta.entry)
	}
	switch {
	case c.Breaking:
		input.Breaking = changes.Breaks
	case c.NoBreaking:
		input.Breaking = changes.DoesNotBreak
	}
	return input
}

func (c *newCmd) Run(rt *runtime) error {
	p, err := rt.openProject()
	if err != nil {
		return err
	}
	path, err := c.record(rt, p)
	if err != nil {
		return err
	}
	paint := rt.palette()
	rt.Println(paint.Success("created") + " " + paint.path(path))
	return nil
}

// record records the change that the options describe and returns the
// path of its file.
func (c *newCmd) record(rt *runtime, p *project.Project) (string, error) {
	switch {
	case c.Resume:
		return c.resumeDraft(rt, p)
	case c.Empty:
		return c.recordEmptyChange(p)
	case c.Edit:
		return c.recordWithEditor(rt, p)
	}
	return c.recordWithQuestions(rt, p)
}

func (c *newCmd) editing(rt *runtime) (changes.Editing, error) {
	editor, err := changes.EditorCommand(rt.Getenv)
	if err != nil {
		return changes.Editing{}, err
	}
	showProblems := func(problems []string) {
		rt.Note("the draft has problems", problems...)
	}
	return changes.Editing{Editor: editor, Asker: rt.asker, ShowProblems: showProblems}, nil
}

func (c *newCmd) resumeDraft(rt *runtime, p *project.Project) (string, error) {
	editing, err := c.editing(rt)
	if err != nil {
		return "", err
	}
	draft, err := changes.FindKeptDraft(p)
	if err != nil {
		return "", err
	}
	return changes.RecordFromDraft(p, editing, draft)
}

func (c *newCmd) recordWithEditor(rt *runtime, p *project.Project) (string, error) {
	editing, err := c.editing(rt)
	if err != nil {
		return "", err
	}
	options, err := changes.ReadChangeOptions(p.Config.Kinds, c.input(), rt.Stdin)
	if err != nil {
		return "", err
	}
	draft, err := changes.StartDraft(p, options)
	if err != nil {
		return "", err
	}
	return changes.RecordFromDraft(p, editing, draft)
}

func (c *newCmd) recordWithQuestions(rt *runtime, p *project.Project) (string, error) {
	options, err := changes.ReadChangeOptions(p.Config.Kinds, c.input(), rt.Stdin)
	if err != nil {
		return "", err
	}
	file, err := changes.AskChange(rt.asker, p.Config, options)
	if err != nil {
		return "", err
	}
	return changes.RecordChangeFile(p, file)
}

func (c *newCmd) recordEmptyChange(p *project.Project) (string, error) {
	reason := ""
	if c.Reason != nil {
		reason = strings.TrimSpace(*c.Reason)
	}
	return changes.RecordChangeFile(p, changes.EmptyChange{Reason: reason})
}
