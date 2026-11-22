package changes

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/pkgshed/wandelzeug/internal/config"
	"github.com/pkgshed/wandelzeug/internal/jsontext"
	"github.com/pkgshed/wandelzeug/internal/yamlvalue"
)

// Change is one change. Its kind holds the label of a configured kind.
type Change struct {
	Kind string
	// Breaking says whether the change breaks compatibility, which bumps
	// the major version.
	Breaking bool
	Metadata Metadata
	Body     string
}

// BreakingAnswer is what a change file or the command line says about
// whether a change breaks, which may be nothing.
type BreakingAnswer int

const (
	// Unanswered leaves the decision to whoever reads the change: a
	// change file takes the policy of its kind, and a data block means
	// that the change does not break.
	Unanswered BreakingAnswer = iota
	Breaks
	DoesNotBreak
)

// answerOf turns a boolean into an answer.
func answerOf(breaking bool) BreakingAnswer {
	if breaking {
		return Breaks
	}
	return DoesNotBreak
}

// StatedChange is a change as its fields state it.
type StatedChange struct {
	Kind     string
	Breaking BreakingAnswer
	Metadata Metadata
	Body     string
}

// ChangeFile is what a change file holds: a Change, or an EmptyChange.
type ChangeFile interface {
	isChangeFile()
}

func (Change) isChangeFile() {}

// EmptyChange states that a branch has nothing notable for the changelog,
// so that "wlz check --since" passes. Its optional reason never renders.
type EmptyChange struct {
	Reason string
}

func (EmptyChange) isChangeFile() {}

var bareListMarker = regexp.MustCompile(`^\s*(?:[*+-]|\d+[.)])(?:\s|$)`)

// IsBlankBody reports whether a body holds no text besides list markers,
// such as a lone "* ".
func IsBlankBody(body string) bool {
	for line := range strings.SplitSeq(body, "\n") {
		rest := line
		if marker := bareListMarker.FindStringIndex(line); marker != nil {
			rest = line[marker[1]:]
		}
		if strings.TrimSpace(rest) != "" {
			return false
		}
	}
	return true
}

// FrontMatterDocument is a change file split into its front matter and
// its body.
type FrontMatterDocument struct {
	FrontMatter string
	Body        string
}

var lineBreak = regexp.MustCompile(`\r?\n`)

// SplitFrontMatter splits a change file at the "---" lines around its
// front matter. The body comes without surrounding whitespace.
func SplitFrontMatter(text string) (FrontMatterDocument, error) {
	lines := lineBreak.Split(strings.TrimPrefix(text, "\ufeff"), -1)
	if lines[0] != "---" {
		return FrontMatterDocument{}, errors.New(`missing front matter, the first line must be "---"`)
	}
	closing := -1
	for index := 1; index < len(lines); index++ {
		if lines[index] == "---" {
			closing = index
			break
		}
	}
	if closing < 0 {
		return FrontMatterDocument{}, errors.New(`unterminated front matter, no closing "---" line`)
	}
	return FrontMatterDocument{
		FrontMatter: strings.Join(lines[1:closing], "\n"),
		Body:        strings.TrimSpace(strings.Join(lines[closing+1:], "\n")),
	}, nil
}

// parseBreaking reads a "breaking" entry. An empty YAML value, as in
// "breaking:", leaves the question unanswered.
func parseBreaking(raw any, present bool) (BreakingAnswer, error) {
	if !present || raw == nil {
		return Unanswered, nil
	}
	breaking, ok := raw.(bool)
	if !ok {
		return Unanswered, errors.New("breaking must be true or false")
	}
	return answerOf(breaking), nil
}

// parseMetadata reads front matter entries. An empty YAML value, as in
// "pr:", leaves the entry out.
func parseMetadata(fields *yamlvalue.Mapping) (Metadata, error) {
	var metadata Metadata
	for _, key := range fields.Keys() {
		raw, _ := fields.Get(key)
		if raw == nil {
			continue
		}
		entry, err := CheckMetadataEntry(key, raw)
		if err != nil {
			return nil, err
		}
		metadata = append(metadata, entry)
	}
	return metadata, nil
}

// ChangeFromFields builds a change from its fields and its body, as a
// change file or the data block of a release holds them. The kind stays
// as written, for the caller to resolve against the configured kinds.
func ChangeFromFields(fields *yamlvalue.Mapping, body string) (StatedChange, error) {
	rawKind, _ := fields.Get("kind")
	kind, ok := rawKind.(string)
	if !ok {
		return StatedChange{}, errors.New("kind is missing")
	}
	if IsBlankBody(body) {
		return StatedChange{}, errors.New("body is empty")
	}
	rawBreaking, present := fields.Get("breaking")
	breaking, err := parseBreaking(rawBreaking, present)
	if err != nil {
		return StatedChange{}, err
	}
	metadata, err := parseMetadata(fields.Without("kind", "breaking"))
	if err != nil {
		return StatedChange{}, err
	}
	return StatedChange{Kind: kind, Breaking: breaking, Metadata: metadata, Body: body}, nil
}

// ResolveBreaking decides whether a change of a kind breaks compatibility.
// A kind that always or never breaks answers for its changes, and a stated
// answer must agree with it. A kind that asks takes the stated answer, and
// a change without one does not break.
func ResolveBreaking(kind config.Kind, stated BreakingAnswer) (bool, error) {
	label := jsontext.Quote(kind.Label)
	switch kind.Breaking {
	case config.AlwaysBreaks:
		if stated == DoesNotBreak {
			return false, fmt.Errorf("breaking: false contradicts kind %s, which always breaks", label)
		}
		return true, nil
	case config.NeverBreaks:
		if stated == Breaks {
			return false, fmt.Errorf("breaking: true contradicts kind %s, which never breaks", label)
		}
		return false, nil
	}
	return stated == Breaks, nil
}

// parseEmptyChange reads an empty change from front matter that holds
// "empty: true". It reports false when the front matter has no "empty"
// entry. The body is the reason, which may be empty.
func parseEmptyChange(fields *yamlvalue.Mapping, body string) (EmptyChange, bool, error) {
	empty, present := fields.Get("empty")
	if !present || empty == nil {
		return EmptyChange{}, false, nil
	}
	if empty != true {
		return EmptyChange{}, false, errors.New("empty must be true")
	}

	others := fields.Without("empty").Keys()
	if len(others) > 0 {
		quoted := make([]string, len(others))
		for index, key := range others {
			quoted[index] = jsontext.Quote(key)
		}
		return EmptyChange{}, false, fmt.Errorf("an empty change holds nothing besides its reason, found %s", strings.Join(quoted, ", "))
	}
	return EmptyChange{Reason: body}, true, nil
}

// changeOfKind builds a change from front matter and resolves its kind
// against the configured kinds, which also decides whether it breaks.
func changeOfKind(fields *yamlvalue.Mapping, body string, kinds []config.Kind) (Change, error) {
	stated, err := ChangeFromFields(fields, body)
	if err != nil {
		return Change{}, err
	}
	kind, err := config.ResolveKind(kinds, stated.Kind)
	if err != nil {
		return Change{}, err
	}
	breaking, err := ResolveBreaking(kind, stated.Breaking)
	if err != nil {
		return Change{}, err
	}
	return Change{Kind: kind.Label, Breaking: breaking, Metadata: stated.Metadata, Body: body}, nil
}

// ParseChangeFile parses the text of a change file: a change, or an empty
// change.
func ParseChangeFile(text string, kinds []config.Kind) (ChangeFile, error) {
	document, err := SplitFrontMatter(text)
	if err != nil {
		return nil, err
	}
	raw, err := yamlvalue.Parse(document.FrontMatter)
	if err != nil {
		return nil, err
	}
	fields, ok := raw.(*yamlvalue.Mapping)
	if !ok {
		return nil, errors.New("front matter must be a mapping")
	}

	empty, isEmpty, err := parseEmptyChange(fields, document.Body)
	if err != nil {
		return nil, err
	}
	if isEmpty {
		return empty, nil
	}
	return changeOfKind(fields, document.Body, kinds)
}

// ParseChange parses the text of a change file that must hold a change,
// such as a draft.
func ParseChange(text string, kinds []config.Kind) (Change, error) {
	file, err := ParseChangeFile(text, kinds)
	if err != nil {
		return Change{}, err
	}
	change, isChange := file.(Change)
	if !isChange {
		return Change{}, errors.New(`empty: true marks an empty change, which "wlz new --empty" records`)
	}
	return change, nil
}

// YAMLEntry formats one front matter entry. Text with line breaks becomes a
// literal block, which reads better in a hand-edited file than an escaped
// string.
func YAMLEntry(key string, value Value) string {
	text, isText := value.AsText()
	if !isText || !strings.Contains(text, "\n") {
		return yamlvalue.FormatText(key) + ": " + value.YAML()
	}

	// An explicit indentation indicator keeps the leading spaces of a first line.
	indicator := "|-"
	if startsWithSpace(text) {
		indicator = "|2-"
	}
	lines := strings.Split(text, "\n")
	for index, line := range lines {
		if line != "" {
			lines[index] = "  " + line
		}
	}
	return yamlvalue.FormatText(key) + ": " + indicator + "\n" + strings.Join(lines, "\n")
}

func startsWithSpace(text string) bool {
	first, size := utf8.DecodeRuneInString(text)
	return size > 0 && unicode.IsSpace(first)
}

// SerializeEmptyChange formats an empty change as the text of a change
// file, with its reason as the body.
func SerializeEmptyChange(empty EmptyChange) string {
	body := ""
	if empty.Reason != "" {
		body = empty.Reason + "\n"
	}
	return "---\nempty: true\n---\n" + body
}

// SerializeChange formats a change as the text of a change file. Only a
// breaking change says so.
func SerializeChange(change Change) string {
	entries := []string{YAMLEntry("kind", Text(change.Kind))}
	if change.Breaking {
		entries = append(entries, YAMLEntry("breaking", Bool(true)))
	}
	for _, entry := range change.Metadata {
		entries = append(entries, YAMLEntry(entry.Key, entry.Value))
	}
	return "---\n" + strings.Join(entries, "\n") + "\n---\n" + change.Body + "\n"
}
