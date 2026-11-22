package templates

import (
	"regexp"
	"strings"
)

// context is one level of the stack of views that a section pushes.
type context struct {
	view   any
	parent *context
}

func (c *context) push(view any) *context {
	return &context{view: view, parent: c}
}

// lookup finds a name in the innermost view that has it. A dotted name,
// such as "a.b", walks into nested views. The name "." is the current view.
func (c *context) lookup(name string) any {
	if name == "." {
		return c.view
	}
	for level := c; level != nil; level = level.parent {
		if value, found := level.find(name); found {
			return value
		}
	}
	return nil
}

// find looks a name up in this level only.
func (c *context) find(name string) (any, bool) {
	isDotted := strings.Index(name, ".") > 0
	if !isDotted {
		return property(c.view, name)
	}

	parts := strings.Split(name, ".")
	current := c.view
	for index, part := range parts {
		if current == nil {
			return nil, false
		}
		isLast := index == len(parts)-1
		value, exists := property(current, part)
		if isLast {
			if !exists {
				value, exists = primitiveProperty(current, part)
			}
			return value, exists
		}
		current = value
	}
	return nil, false
}

// renderer renders tokens with the partials of one render call.
type renderer struct {
	partials map[string]string
}

func (r *renderer) render(tokens []*token, ctx *context) (string, error) {
	var output strings.Builder
	for _, current := range tokens {
		rendered, err := r.renderToken(current, ctx)
		if err != nil {
			return "", err
		}
		output.WriteString(rendered)
	}
	return output.String(), nil
}

func (r *renderer) renderToken(current *token, ctx *context) (string, error) {
	switch current.kind {
	case textToken:
		return current.value, nil
	case nameToken, rawToken:
		return text(ctx.lookup(current.value)), nil
	case sectionToken:
		return r.renderSection(current, ctx)
	case invertedToken:
		return r.renderInverted(current, ctx)
	case partialToken:
		return r.renderPartial(current, ctx)
	}
	return "", nil
}

// renderSection repeats a section for each item of a list, renders it once
// with a view or text pushed, and once in place for any other true value.
func (r *renderer) renderSection(section *token, ctx *context) (string, error) {
	value := ctx.lookup(section.value)
	if !isTruthy(value) {
		return "", nil
	}

	if list, ok := asList(value); ok {
		var output strings.Builder
		for _, item := range list {
			rendered, err := r.render(section.children, ctx.push(item))
			if err != nil {
				return "", err
			}
			output.WriteString(rendered)
		}
		return output.String(), nil
	}

	if _, isBool := value.(bool); isBool {
		return r.render(section.children, ctx)
	}
	return r.render(section.children, ctx.push(value))
}

// renderInverted renders a section for a false value or an empty list.
func (r *renderer) renderInverted(section *token, ctx *context) (string, error) {
	value := ctx.lookup(section.value)
	list, isList := asList(value)
	isEmptyList := isList && len(list) == 0
	if isTruthy(value) && !isEmptyList {
		return "", nil
	}
	return r.render(section.children, ctx)
}

var notIndentation = regexp.MustCompile(`[^ \t]`)

// indentPartial indents the lines of a partial by the whitespace before its
// tag. The first line keeps its place when text precedes the tag.
func indentPartial(source, indentation string, lineHasNonSpace bool) string {
	indent := notIndentation.ReplaceAllString(indentation, "")
	lines := strings.Split(source, "\n")
	for index, line := range lines {
		if line != "" && (index > 0 || !lineHasNonSpace) {
			lines[index] = indent + line
		}
	}
	return strings.Join(lines, "\n")
}

// renderPartial renders a partial with the current views. A partial that
// stands first on its line takes the indentation of its tag.
func (r *renderer) renderPartial(partial *token, ctx *context) (string, error) {
	source, ok := r.partials[partial.value]
	if !ok {
		return "", nil
	}
	if partial.tagIndex == 0 && partial.indentation != "" {
		source = indentPartial(source, partial.indentation, partial.lineHasNonSpace)
	}

	tokens, err := parseTokens(source)
	if err != nil {
		return "", err
	}
	return r.render(tokens, ctx)
}
