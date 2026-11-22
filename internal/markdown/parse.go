// Package markdown reads the structure of Markdown: the blocks of a
// document with the lines they span, the items of lists, and the labels in
// square brackets that may reference link definitions. It parses Markdown
// as GitHub does, with goldmark. This is the only package that imports
// goldmark.
package markdown

import (
	"slices"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// engine parses Markdown as GitHub does, with tables, task lists,
// strikethrough and bare links.
var engine = goldmark.New(goldmark.WithExtensions(extension.GFM))

// source is Markdown text with the offsets where its lines start.
type source struct {
	text       []byte
	lineStarts []int
}

func newSource(markdown string) *source {
	starts := []int{0}
	for offset := range len(markdown) {
		if markdown[offset] == '\n' {
			starts = append(starts, offset+1)
		}
	}
	return &source{text: []byte(markdown), lineStarts: starts}
}

// lineOf returns the index of the line that holds a byte offset.
func (s *source) lineOf(offset int) int {
	index, found := slices.BinarySearch(s.lineStarts, offset)
	if found {
		return index
	}
	return index - 1
}

// line returns a line without its line break.
func (s *source) line(index int) string {
	start := s.lineStarts[index]
	end := len(s.text)
	if index+1 < len(s.lineStarts) {
		end = s.lineStarts[index+1] - 1
	}
	return strings.TrimSuffix(string(s.text[start:end]), "\r")
}

// lines joins the lines from first to last, inclusive.
func (s *source) lines(first, last int) string {
	parts := make([]string, 0, last-first+1)
	for index := first; index <= last; index++ {
		parts = append(parts, s.line(index))
	}
	return strings.Join(parts, "\n")
}

func (s *source) lineCount() int {
	return len(s.lineStarts)
}

func (s *source) isBlank(index int) bool {
	return strings.TrimSpace(s.line(index)) == ""
}

// lastContentLine returns the last line before the end that is not blank,
// but never a line before start.
func (s *source) lastContentLine(start, end int) int {
	last := end - 1
	for last > start && s.isBlank(last) {
		last--
	}
	return last
}

// parse parses Markdown into its syntax tree, with an optional context.
func parse(markdown *source, options ...parser.ParseOption) ast.Node {
	return engine.Parser().Parse(text.NewReader(markdown.text), options...)
}
