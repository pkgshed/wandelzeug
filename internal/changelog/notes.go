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
	return usedOf(notes, candidates)
}

// generatedDefinitions lists the link definitions that rendered notes use,
// generated from the configuration instead of read from the changelog: the
// link of the release, and the definitions of its references.
func generatedDefinitions(p *project.Project, values ReleaseValues, notes string) []string {
	var candidates []definitionCandidate
	if link, on := RenderLink(p, values); on {
		if match := definitionLabel.FindStringSubmatch(link); match != nil {
			candidates = append(candidates, definitionCandidate{match[1], link})
		}
	}
	for _, reference := range p.FindReferences(notes) {
		candidates = append(candidates, definitionCandidate{reference.Label, reference.DefinitionLine()})
	}
	return usedOf(notes, candidates)
}

// usedOf picks the candidates that the notes use, in the order of the
// notes. The first candidate of a label wins.
func usedOf(notes string, candidates []definitionCandidate) []string {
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

// NotesFormat is a form of the notes of a released version.
type NotesFormat string

const (
	// MarkdownNotes renders through releaseTemplate and ends with the link
	// definitions that the notes use, as for the description of a release
	// on a forge.
	MarkdownNotes NotesFormat = "markdown"
	// TagNotes renders through tagTemplate, as for the message of a tag.
	TagNotes NotesFormat = "tag"
)

// MissingKindsError is a release with changes of kinds that the
// configuration no longer lists, whose notes would leave those changes out.
type MissingKindsError struct {
	Problems []string
}

func (e *MissingKindsError) Error() string {
	return strings.Join(e.Problems, "\n")
}

// RenderNotes renders the notes of a release with a data block from that
// data block alone, through the rendering of "wlz render", with the
// current configuration. It never reads the notes as the changelog shows
// them. A change of a kind that the configuration lacks fails, because the
// notes would leave it out.
func RenderNotes(p *project.Project, document Document, section ReleaseSection, format NotesFormat) (string, error) {
	if problems := missingKindProblems(p, section); len(problems) > 0 {
		return "", &MissingKindsError{Problems: problems}
	}
	fromData, err := RenderFromData(p, section, document.KnownReleases())
	if err != nil {
		return "", err
	}
	if format == TagNotes {
		return RenderTagMessage(p, fromData.Values, fromData.Changes, p.FindReferences(fromData.Notes))
	}
	return WithDefinitions(fromData.Notes, generatedDefinitions(p, fromData.Values, fromData.Notes)), nil
}

// WithDefinitions appends link definitions to notes after a blank line, if
// there are any.
func WithDefinitions(notes string, definitions []string) string {
	if len(definitions) == 0 {
		return notes
	}
	return strings.TrimRight(notes, " \t\r\n") + "\n\n" + strings.Join(definitions, "\n")
}
