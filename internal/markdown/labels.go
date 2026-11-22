package markdown

import (
	"regexp"
	"strings"

	"github.com/yuin/goldmark/ast"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/util"
)

// NormalizeLabel turns a label into the form in which Markdown matches it
// to a link definition: without regard to case and to runs of spaces, so
// "[foo-1]" and "[FOO-1]" share one definition.
func NormalizeLabel(label string) string {
	return util.ToLinkReference([]byte(label))
}

// opaqueKinds are inline nodes whose text cannot hold a reference: code,
// links that have a target already, and raw HTML.
var opaqueKinds = map[ast.NodeKind]bool{
	ast.KindCodeSpan:                true,
	ast.KindLink:                    true,
	ast.KindImage:                   true,
	ast.KindAutoLink:                true,
	ast.KindRawHTML:                 true,
	ast.KindLinkReferenceDefinition: true,
	extast.KindTaskCheckBox:         true,
}

// textRuns collects the source of the text that may hold references, as
// runs of neighbouring text nodes. A line break ends a run.
func textRuns(node ast.Node, source []byte) []string {
	var runs []string
	start, stop := -1, -1
	flush := func() {
		if start >= 0 {
			runs = append(runs, string(source[start:stop]))
		}
		start, stop = -1, -1
	}

	for child := node.FirstChild(); child != nil; child = child.NextSibling() {
		text, isText := child.(*ast.Text)
		if !isText {
			flush()
			if !opaqueKinds[child.Kind()] {
				runs = append(runs, textRuns(child, source)...)
			}
			continue
		}

		if start < 0 || stop != text.Segment.Start {
			flush()
			start = text.Segment.Start
		}
		stop = text.Segment.Stop
		if text.SoftLineBreak() || text.HardLineBreak() {
			flush()
		}
	}
	flush()
	return runs
}

// escapedPunctuation matches a backslash escape, which keeps the character
// after it from taking part in a bracket.
var escapedPunctuation = regexp.MustCompile("\\\\[!-/:-@\\[-`{-~]")

var bracketed = regexp.MustCompile(`\[([^\[\]\n]+)\]`)

// BracketedLabels finds the labels in square brackets that may reference
// a link definition, such as "FOO-1" in "Fixes [FOO-1].", in the order of
// the text. Brackets in code, in links with a target, and escaped brackets
// do not count.
func BracketedLabels(markdown string) []string {
	src := newSource(markdown)
	var labels []string
	for _, run := range textRuns(parse(src), src.text) {
		for _, piece := range escapedPunctuation.Split(run, -1) {
			for _, match := range bracketed.FindAllStringSubmatch(piece, -1) {
				labels = append(labels, match[1])
			}
		}
	}
	return labels
}

// lookupRecorder notes each label that resolves to a link definition while
// goldmark parses the reference links.
type lookupRecorder struct {
	parser.Context
	found []string
}

func (r *lookupRecorder) Reference(label string) (parser.Reference, bool) {
	reference, ok := r.Context.Reference(label)
	if ok {
		r.found = append(r.found, label)
	}
	return reference, ok
}

// ReferencedLabels finds the reference links in Markdown that resolve to
// one of the given link definitions, in the order of the text, and returns
// their labels in normalized form. goldmark resolves them, so code, escaped
// brackets and inline links count as Markdown says.
func ReferencedLabels(markdown string, definitions []string) []string {
	text := markdown + "\n\n" + strings.Join(definitions, "\n") + "\n"
	recorder := &lookupRecorder{Context: parser.NewContext()}
	parse(newSource(text), parser.WithContext(recorder))
	return recorder.found
}
