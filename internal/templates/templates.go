// Package templates parses and renders the Mustache templates of the
// configuration, without HTML escaping, because the output is Markdown and
// plain text. It follows mustache.js 4.2.0, which the TypeScript versions
// of wandelzeug used, so existing configurations render the same.
package templates

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Template is a Mustache template whose syntax parsed, with the names
// that it uses.
type Template struct {
	// Source is the text of the template.
	Source string
	// Names lists the names of values and sections, such as "body" in
	// {{body}}, in the order of their first appearance.
	Names []string
	// Partials lists the names of partials, such as "change" in {{> change}}.
	Partials []string
	// LiteralText is the text outside the tags, joined together.
	LiteralText string

	tokens []*token
}

// Parse parses a template, so a syntax error surfaces before anything
// renders.
func Parse(source string) (*Template, error) {
	tokens, err := parseTokens(source)
	if err != nil {
		return nil, fmt.Errorf("template %q: %w", source, err)
	}

	template := &Template{Source: source, tokens: tokens}
	template.describe(tokens)
	return template, nil
}

// describe collects the names, the partials and the literal text of the
// tokens, sections first and then their children.
func (t *Template) describe(tokens []*token) {
	var literal strings.Builder
	var walk func(tokens []*token)
	walk = func(tokens []*token) {
		for _, current := range tokens {
			switch current.kind {
			case textToken:
				literal.WriteString(current.value)
			case nameToken, rawToken, sectionToken, invertedToken:
				t.Names = appendUnique(t.Names, current.value)
			case partialToken:
				t.Partials = appendUnique(t.Partials, current.value)
			}
			walk(current.children)
		}
	}
	walk(tokens)
	t.LiteralText = literal.String()
}

func appendUnique(values []string, value string) []string {
	if slices.Contains(values, value) {
		return values
	}
	return append(values, value)
}

// Render renders a template that uses no partials. A missing value renders
// empty, as Mustache defines.
func (t *Template) Render(view View) string {
	r := &renderer{}
	output, _ := r.render(t.tokens, &context{view: view})
	return output
}

// RenderWithPartials renders a template whose {{> name}} tags place the
// partials of the same name. Each partial renders with the values at its
// place. A partial that does not parse fails the render.
func (t *Template) RenderWithPartials(view View, partials map[string]string) (string, error) {
	r := &renderer{partials: partials}
	return r.render(t.tokens, &context{view: view})
}

var fieldName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// IsFieldName reports whether text can serve as a value name in templates.
func IsFieldName(text string) bool {
	return fieldName.MatchString(text)
}
