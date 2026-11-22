package changelog

import (
	"slices"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/markdown"
	"github.com/pkgshed/wandelzeug/internal/project"
)

// definitionCandidate is a link definition that notes may use.
type definitionCandidate struct {
	label string
	line  string
}

// UsedDefinitions lists the link definitions that notes use, in the order
// of the notes: those between the link markers, such as the link of the
// release, and those of the references that the link fields recognize. A
// definition in the changelog wins over a generated one with the same
// label. "wlz show" ends the notes with them, because the changelog keeps
// them at its bottom.
func UsedDefinitions(p *project.Project, document Document, notes string) []string {
	var candidates []definitionCandidate
	for _, definition := range document.LinkDefinitions() {
		candidates = append(candidates, definitionCandidate{definition.Label, definition.Line})
	}
	for _, reference := range p.FindReferences(notes) {
		candidates = append(candidates, definitionCandidate{reference.Label, reference.DefinitionLine()})
	}

	lines := map[string]string{}
	allLines := make([]string, len(candidates))
	for index, candidate := range candidates {
		label := project.NormalizeLabel(candidate.label)
		if _, seen := lines[label]; !seen {
			lines[label] = candidate.line
		}
		allLines[index] = candidate.line
	}

	var used []string
	var definitions []string
	for _, label := range markdown.ReferencedLabels(notes, allLines) {
		normalized := project.NormalizeLabel(label)
		line, found := lines[normalized]
		if !found || slices.Contains(used, normalized) {
			continue
		}
		used = append(used, normalized)
		definitions = append(definitions, line)
	}
	return definitions
}

// WithDefinitions appends link definitions to notes after a blank line, if
// there are any.
func WithDefinitions(notes string, definitions []string) string {
	if len(definitions) == 0 {
		return notes
	}
	return strings.TrimRight(notes, " \t\r\n") + "\n\n" + strings.Join(definitions, "\n")
}
