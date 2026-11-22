package project

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/config"
	"github.com/pkgshed/wandelzeug/internal/markdown"
	"github.com/pkgshed/wandelzeug/internal/templates"
)

// LinkField is an extra field whose values link somewhere. References to
// its values are labels in square brackets, such as "[FOO-1234]" or
// "[#42]". wandelzeug finds them in the rendered notes, so a reference
// counts whether a change format placed it from the front matter or the
// text of a change holds it.
type LinkField struct {
	Key string
	// Label is the label of a value, such as "#{{pr}}".
	Label *templates.Template
	// URL is the web address of a value, such as "{{repositoryUrl}}/pull/{{pr}}".
	URL *templates.Template
	// Recognizer matches a label of the field and captures its value.
	Recognizer *regexp.Regexp
}

// LabelRecognizer builds the pattern that recognizes the labels of a field
// and captures their value. The label must place the value exactly once,
// between fixed text, as "#{{pr}}" does.
func LabelRecognizer(label *templates.Template, key, valuePattern string) (*regexp.Regexp, error) {
	const marker = "\x00"
	parts := strings.Split(label.Render(templates.View{key: marker}), marker)
	placesValueOnce := len(parts) == 2 && parts[0]+parts[1] == label.LiteralText
	if !placesValueOnce {
		return nil, fmt.Errorf("must place {{%s}} exactly once between fixed text", key)
	}

	pattern := "^" + regexp.QuoteMeta(parts[0]) + "(" + valuePattern + ")" + regexp.QuoteMeta(parts[1]) + "$"
	return regexp.Compile(pattern)
}

// intValuePattern matches the digits of an int value, as references write
// it, such as "42" in "[#42]".
const intValuePattern = `\d+`

// compileLinkField compiles the link settings of an extra field. The label
// defaults to the value itself, and the url may also use repositoryUrl.
func compileLinkField(field config.ExtraField, index int) (LinkField, error) {
	setting := fmt.Sprintf("extraFields[%d]", index)
	labelSource := field.Label
	if labelSource == "" {
		labelSource = "{{" + field.Key + "}}"
	}
	label, err := parseTemplateWithNames(setting+".label", labelSource, []string{field.Key})
	if err != nil {
		return LinkField{}, err
	}
	url, err := parseTemplateWithNames(setting+".url", field.URL, []string{field.Key, "repositoryUrl"})
	if err != nil {
		return LinkField{}, err
	}

	valuePattern := field.Pattern
	if field.Type == config.IntField {
		valuePattern = intValuePattern
	}
	recognizer, err := LabelRecognizer(label, field.Key, valuePattern)
	if err != nil {
		return LinkField{}, fmt.Errorf("%s.label: %w", setting, err)
	}
	return LinkField{Key: field.Key, Label: label, URL: url, Recognizer: recognizer}, nil
}

func compileLinkFields(fields []config.ExtraField) ([]LinkField, error) {
	var linkFields []LinkField
	for index, field := range fields {
		makesLinks := (field.Type == config.StringField || field.Type == config.IntField) && field.URL != ""
		if !makesLinks {
			continue
		}
		linkField, err := compileLinkField(field, index)
		if err != nil {
			return nil, err
		}
		linkFields = append(linkFields, linkField)
	}
	return linkFields, nil
}

// Reference is a label in the notes with the web address that it links to.
type Reference struct {
	Label string
	URL   string
}

// DefinitionLine formats the Markdown link definition of a reference.
func (r Reference) DefinitionLine() string {
	return "[" + r.Label + "]: " + r.URL
}

// NormalizeLabel turns a label into the form in which Markdown matches it,
// so "[foo-1]" and "[FOO-1]" share one definition.
func NormalizeLabel(label string) string {
	return markdown.NormalizeLabel(label)
}

// resolveLabel matches a label against the link fields in their configured
// order.
func (p *Project) resolveLabel(label string) (Reference, bool) {
	repositoryURL := strings.TrimRight(p.Config.RepositoryURL, "/")
	for _, field := range p.LinkFields {
		match := field.Recognizer.FindStringSubmatch(label)
		if match == nil {
			continue
		}
		url := field.URL.Render(templates.View{field.Key: match[1], "repositoryUrl": repositoryURL})
		return Reference{Label: label, URL: strings.TrimSpace(url)}, true
	}
	return Reference{}, false
}

// FindReferences finds the references in notes, in the order of their first
// appearance, once per label. A label in brackets that no link field
// recognizes stays plain text and yields no reference.
func (p *Project) FindReferences(notes string) []Reference {
	var references []Reference
	var seen []string
	for _, label := range markdown.BracketedLabels(notes) {
		reference, ok := p.resolveLabel(label)
		normalized := NormalizeLabel(label)
		if !ok || slices.Contains(seen, normalized) {
			continue
		}
		seen = append(seen, normalized)
		references = append(references, reference)
	}
	return references
}
