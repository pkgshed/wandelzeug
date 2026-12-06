package changes

import (
	"errors"
	"slices"
	"strings"

	"github.com/pkgshed/grundzeug/cliapp"
	"github.com/pkgshed/wandelzeug/internal/config"
	"github.com/pkgshed/wandelzeug/internal/jsontext"
	"github.com/pkgshed/wandelzeug/internal/slugs"
)

// Asker asks questions on the terminal. A question that the user cancels,
// such as with Ctrl+C, returns an error, so nothing gets recorded.
type Asker interface {
	// Interactive reports whether there is a terminal to ask questions on.
	Interactive() bool
	// Text asks for one line of text.
	Text(message, placeholder string, validate func(string) error) (string, error)
	// Lines asks for several lines of text.
	Lines(message string, validate func(string) error) (string, error)
	// Choice asks for one of the labels and returns its index.
	Choice(message string, labels []string) (int, error)
	// Choices asks for any number of the labels and returns their indices.
	// A required question needs one at least.
	Choices(message string, labels []string, required bool) ([]int, error)
	// YesNo asks a yes or no question with the given answer preselected.
	YesNo(message string, initial bool) (bool, error)
}

// givesContent reports whether the options give content that only a
// change with a kind can use, which rules out an empty change.
func givesContent(options ChangeOptions) bool {
	return options.Body != nil || len(options.GivenKeys) > 0 || options.Breaking != Unanswered
}

// askKind asks for the kind. Unless the options give content for a change,
// the list ends with a choice for no notable change, so the empty change
// is easy to find. Choosing it returns no kind.
func askKind(asker Asker, kinds []config.Kind, options ChangeOptions) (*config.Kind, error) {
	if err := requireTerminal(asker, "--kind"); err != nil {
		return nil, err
	}
	labels := make([]string, 0, len(kinds)+1)
	for _, kind := range kinds {
		labels = append(labels, kind.Label)
	}
	if !givesContent(options) {
		labels = append(labels, "No notable change")
	}

	index, err := asker.Choice("Kind", labels)
	if err != nil {
		return nil, err
	}
	if index >= len(kinds) {
		return nil, nil
	}
	return &kinds[index], nil
}

// askReason asks for the optional reason of an empty change.
func askReason(asker Asker) (EmptyChange, error) {
	answer, err := asker.Text("Reason (optional)", "Refactoring only", func(string) error { return nil })
	if err != nil {
		return EmptyChange{}, err
	}
	return EmptyChange{Reason: strings.TrimSpace(answer)}, nil
}

// askBody asks for a one-line change. A line without a list marker
// becomes a "* " item.
func askBody(asker Asker) (string, error) {
	if err := requireTerminal(asker, "--body"); err != nil {
		return "", err
	}
	validate := func(text string) error {
		if strings.TrimSpace(text) == "" {
			return errors.New("a change needs a body")
		}
		return nil
	}
	answer, err := asker.Text("Change", "Support for TOML config", validate)
	if err != nil {
		return "", err
	}
	line := strings.TrimSpace(answer)
	if slugs.ListMarker.MatchString(line) {
		return line, nil
	}
	return "* " + line, nil
}

// askBreaking decides whether a change breaks. A kind that always or never
// breaks answers without a question. A kind that asks gets a question,
// which defaults to no. Without a terminal, such a kind needs --breaking or
// --no-breaking, so a script cannot skip the decision by accident.
func askBreaking(asker Asker, kind config.Kind) (bool, error) {
	if kind.Breaking != config.AskBreaking {
		return kind.Breaking == config.AlwaysBreaks, nil
	}
	if err := requireTerminal(asker, "--breaking or --no-breaking for kind "+jsontext.Quote(kind.Label)); err != nil {
		return false, err
	}
	return asker.YesNo("Breaking change?", false)
}

// validateField accepts an answer that the field accepts.
func validateField(field config.ExtraField) func(string) error {
	return func(answer string) error {
		_, _, err := CheckField(field, Text(answer), true)
		return err
	}
}

// fieldAnswer reads an accepted answer in the type of its field.
func fieldAnswer(field config.ExtraField, answer string) (Value, bool) {
	value, hasValue, err := CheckField(field, Text(answer), true)
	return value, hasValue && err == nil
}

// askField asks for one field in the way that suits its type. It reports
// false when the answer leaves the field without a value.
func askField(asker Asker, field config.ExtraField) (Value, bool, error) {
	message := field.Prompt
	if !field.Required {
		message += " (optional)"
	}

	var answer string
	var err error
	switch field.Type {
	case config.BlockField:
		answer, err = asker.Lines(message, validateField(field))
	case config.EnumField:
		answer, err = askEnum(asker, message, field)
	case config.EnumsField:
		answer, err = askEnums(asker, message, field)
	default:
		answer, err = asker.Text(message, "", validateField(field))
	}
	if err != nil {
		return Value{}, false, err
	}
	value, hasValue := fieldAnswer(field, answer)
	return value, hasValue, nil
}

// askEnum asks for one option. An optional field offers "(none)" first.
func askEnum(asker Asker, message string, field config.ExtraField) (string, error) {
	labels := slices.Clone(field.EnumOptions)
	if !field.Required {
		labels = append([]string{"(none)"}, labels...)
	}
	index, err := asker.Choice(message, labels)
	if err != nil {
		return "", err
	}
	if !field.Required {
		if index == 0 {
			return "", nil
		}
		index--
	}
	return field.EnumOptions[index], nil
}

// askEnums asks for any number of options and joins them with commas.
func askEnums(asker Asker, message string, field config.ExtraField) (string, error) {
	indices, err := asker.Choices(message, field.EnumOptions, field.Required)
	if err != nil {
		return "", err
	}
	chosen := make([]string, len(indices))
	for position, index := range indices {
		chosen[position] = field.EnumOptions[index]
	}
	return strings.Join(chosen, ", "), nil
}

// askMissingFields asks for the fields that --meta left out, but only when
// there is a terminal to ask on.
func askMissingFields(asker Asker, fields []config.ExtraField, givenKeys []string) (Metadata, error) {
	var answers Metadata
	if !asker.Interactive() {
		return answers, nil
	}
	for _, field := range fields {
		if slices.Contains(givenKeys, field.Key) {
			continue
		}
		value, hasValue, err := askField(asker, field)
		if err != nil {
			return nil, err
		}
		if hasValue {
			answers = answers.With(field.Key, value)
		}
	}
	return answers, nil
}

// completeChange checks the extra fields of a change that the options and
// answers made up.
func completeChange(settings config.Config, change Change) (Change, error) {
	metadata, problems := ApplyExtraFields(settings.ExtraFields, change.Metadata)
	if len(problems) > 0 {
		return Change{}, cliapp.Usagef("%s", strings.Join(problems, ", "))
	}
	change.Metadata = metadata
	return change, nil
}

// AskChange builds a change from the options and asks for whatever they
// leave out. When the answer to the kind question is no notable change,
// it asks for the reason of an empty change instead.
func AskChange(asker Asker, settings config.Config, options ChangeOptions) (ChangeFile, error) {
	kind := options.Kind
	if kind == nil {
		answer, err := askKind(asker, settings.Kinds, options)
		if err != nil {
			return nil, err
		}
		if answer == nil {
			return askReason(asker)
		}
		kind = answer
	}
	return askChangeOfKind(asker, settings, options, *kind)
}

// askChangeOfKind asks for whatever the options leave out of a change of
// the given kind.
func askChangeOfKind(asker Asker, settings config.Config, options ChangeOptions, kind config.Kind) (Change, error) {
	if err := CheckBreakingOption(kind, options.Breaking); err != nil {
		return Change{}, err
	}

	body, err := bodyOf(asker, options)
	if err != nil {
		return Change{}, err
	}
	if IsBlankBody(body) {
		return Change{}, cliapp.Usagef("empty change body")
	}

	breaking := options.Breaking == Breaks
	if options.Breaking == Unanswered {
		if breaking, err = askBreaking(asker, kind); err != nil {
			return Change{}, err
		}
	}

	asked, err := askMissingFields(asker, settings.ExtraFields, options.GivenKeys)
	if err != nil {
		return Change{}, err
	}
	metadata := options.Metadata
	for _, entry := range asked {
		metadata = metadata.With(entry.Key, entry.Value)
	}
	return completeChange(settings, Change{Kind: kind.Label, Breaking: breaking, Metadata: metadata, Body: body})
}

// bodyOf returns the body of the options, or asks for one.
func bodyOf(asker Asker, options ChangeOptions) (string, error) {
	if options.Body != nil {
		return strings.TrimSpace(*options.Body), nil
	}
	body, err := askBody(asker)
	return strings.TrimSpace(body), err
}
