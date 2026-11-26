package changelog

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/files"
	"github.com/pkgshed/wandelzeug/internal/jsontext"
	"github.com/pkgshed/wandelzeug/internal/project"
	"github.com/pkgshed/wandelzeug/internal/versions"
)

// Release is a released version, named as the changelog writes it.
type Release struct {
	Name    string
	Version versions.Version
}

// ReleaseSection is a release that the changelog wraps in BEGIN and END
// markers.
type ReleaseSection struct {
	Release
	// Begin is the index of the BEGIN line. The notes start on the line
	// after it.
	Begin int
	// NotesEnd is the index of the line after the notes: the first line of
	// the data block, or the END line.
	NotesEnd int
	// End is the index of the END line.
	End int
	// Data is the data block, which releases without embedded data lack.
	Data *ReleaseData
}

// LinksRegion holds the lines of the BEGIN and END pair around the link
// definitions.
type LinksRegion struct {
	Begin int
	End   int
}

// Document is a changelog whose markers parsed without problems.
type Document struct {
	Lines   []string
	Newline string
	// Anchor is the index of the line that holds the release anchor.
	Anchor int
	// Baseline is the newest release from before wandelzeug, as the anchor
	// records it, or nil.
	Baseline *Release
	// Releases holds the marked releases in the order of the file.
	Releases []ReleaseSection
	// Links holds the markers around the link definitions, or nil.
	Links *LinksRegion
}

// AnchorMarker formats the anchor below which "batch" inserts new releases.
// An empty baseline leaves the attribute out.
func AnchorMarker(baseline string) string {
	if baseline == "" {
		return "<!-- wlz:releases -->"
	}
	return "<!-- wlz:releases baseline=" + baseline + " -->"
}

// LinksBegin is the marker below which "batch" inserts the link definition
// of a new release.
const LinksBegin = "<!-- BEGIN wlz:links -->"

// LinksEnd ends the link definitions of wandelzeug. Definitions below it
// belong to the project.
const LinksEnd = "<!-- END wlz:links -->"

// BeginMarker formats the marker before a release.
func BeginMarker(name string) string {
	return "<!-- BEGIN wlz:release " + name + " -->"
}

// EndMarker formats the marker after a release.
func EndMarker(name string) string {
	return "<!-- END wlz:release " + name + " -->"
}

// dataEnd is the line that closes the comment of a data block.
const dataEnd = "-->"

// dataComment formats the comment that holds the data block of a release.
func dataComment(data ReleaseData) []string {
	lines := []string{"<!-- wlz:data " + formatDataAttributes(data)}
	lines = append(lines, formatDataChanges(data.Changes)...)
	return append(lines, dataEnd)
}

// FormatReleaseSection formats a release as batch inserts it: the BEGIN
// marker, the notes, the data block if there is one, and the END marker.
// The data block comes last, so a reader of the file meets the notes
// first, and a blank line sets it apart from the notes.
func FormatReleaseSection(name string, data *ReleaseData, notes string) string {
	lines := []string{BeginMarker(name), notes}
	if data != nil {
		lines = append(lines, "")
		lines = append(lines, dataComment(*data)...)
	}
	lines = append(lines, EndMarker(name))
	return strings.Join(lines, "\n")
}

var (
	anchorPattern     = regexp.MustCompile(`^<!--\s*wlz:releases\b(.*?)-->$`)
	beginPattern      = regexp.MustCompile(`^<!--\s*BEGIN\s+wlz:release\s+(\S+)\s*-->$`)
	dataPattern       = regexp.MustCompile(`^<!--\s*wlz:data\b(.*)$`)
	endPattern        = regexp.MustCompile(`^<!--\s*END\s+wlz:release\s+(\S+)\s*-->$`)
	linksBeginPattern = regexp.MustCompile(`^<!--\s*BEGIN\s+wlz:links\s*-->$`)
	linksEndPattern   = regexp.MustCompile(`^<!--\s*END\s+wlz:links\s*-->$`)
	// oldLinksPattern is the single links anchor of wandelzeug 0.1, which
	// the BEGIN and END pair replaced.
	oldLinksPattern = regexp.MustCompile(`^<!--\s*wlz:links\s*-->$`)
	// anyMarkerPattern matches any comment with the wlz: prefix, so a
	// mistyped marker fails instead of passing as text.
	anyMarkerPattern = regexp.MustCompile(`^<!--\s*(?:BEGIN\s+|END\s+)?wlz:`)
)

type markerKind int

const (
	anchorMarker markerKind = iota
	beginMarker
	dataMarker
	endMarker
	linksBeginMarker
	linksEndMarker
	oldLinksMarker
	unknownMarker
)

// marker is a marker on a line, with its attributes or release name.
type marker struct {
	kind markerKind
	// value holds the attributes of an anchor or a data block, or the
	// release name of a BEGIN or END marker.
	value string
}

// classifyLine reads the marker on a line, if any.
func classifyLine(line string) (marker, bool) {
	text := strings.TrimSpace(line)
	if match := anchorPattern.FindStringSubmatch(text); match != nil {
		return marker{kind: anchorMarker, value: match[1]}, true
	}
	if match := beginPattern.FindStringSubmatch(text); match != nil {
		return marker{kind: beginMarker, value: match[1]}, true
	}
	if match := dataPattern.FindStringSubmatch(text); match != nil && !strings.HasSuffix(text, dataEnd) {
		return marker{kind: dataMarker, value: match[1]}, true
	}
	if match := endPattern.FindStringSubmatch(text); match != nil {
		return marker{kind: endMarker, value: match[1]}, true
	}
	switch {
	case linksBeginPattern.MatchString(text):
		return marker{kind: linksBeginMarker}, true
	case linksEndPattern.MatchString(text):
		return marker{kind: linksEndMarker}, true
	case oldLinksPattern.MatchString(text):
		return marker{kind: oldLinksMarker}, true
	case anyMarkerPattern.MatchString(text):
		return marker{kind: unknownMarker}, true
	}
	return marker{}, false
}

// SplitLines splits text at its line breaks, "\n" or "\r\n".
func SplitLines(text string) []string {
	return strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
}

// newlineOf returns the line break that text uses.
func newlineOf(text string) string {
	if strings.Contains(text, "\r\n") {
		return "\r\n"
	}
	return "\n"
}

// HasAnyMarker reports whether a changelog holds any wandelzeug marker or
// data block.
func HasAnyMarker(text string) bool {
	return slices.ContainsFunc(SplitLines(text), func(line string) bool {
		_, found := classifyLine(line)
		return found
	})
}

// HasAnchor reports whether a changelog holds the release anchor.
func HasAnchor(text string) bool {
	return hasMarkerOf(text, anchorMarker)
}

// HasLinksMarker reports whether a changelog holds the BEGIN marker of the
// link definitions.
func HasLinksMarker(text string) bool {
	return hasMarkerOf(text, linksBeginMarker)
}

func hasMarkerOf(text string, kind markerKind) bool {
	return slices.ContainsFunc(SplitLines(text), func(line string) bool {
		found, ok := classifyLine(line)
		return ok && found.kind == kind
	})
}

func parseReleaseName(name string) (Release, error) {
	version, ok := versions.Parse(name)
	if !ok {
		return Release{}, fmt.Errorf("invalid version %s", jsontext.Quote(name))
	}
	return Release{Name: name, Version: version}, nil
}

// parseAnchorBaseline reads the attributes of the anchor, of which
// "baseline=VERSION" is the only one.
func parseAnchorBaseline(attributes string) (*Release, error) {
	entries := strings.Fields(attributes)
	for _, entry := range entries {
		if !strings.HasPrefix(entry, "baseline=") {
			return nil, fmt.Errorf("unknown anchor attribute %s", jsontext.Quote(entry))
		}
	}
	if len(entries) > 1 {
		return nil, errors.New("the anchor holds more than one baseline")
	}
	if len(entries) == 0 {
		return nil, nil
	}
	baseline, err := parseReleaseName(strings.TrimPrefix(entries[0], "baseline="))
	if err != nil {
		return nil, err
	}
	return &baseline, nil
}

// MissingChangelog explains a changelog that does not exist.
const MissingChangelog = `no such file, run "wlz init" to create it`

// Read reads and parses the changelog of a project. Any marker problem is
// an error.
func Read(p *project.Project) (Document, error) {
	content, err := files.ReadContent(p.ChangelogPath())
	if err != nil {
		return Document{}, err
	}
	return ParseDocument(content)
}

// ParseDocument parses a changelog that was read into memory. A missing
// changelog and any marker problem are errors.
func ParseDocument(content files.Content) (Document, error) {
	path := content.Path
	if !content.Found {
		return Document{}, fmt.Errorf("read %s: %s", files.Display(path), MissingChangelog)
	}

	document, problems := Parse(content.Text)
	if len(problems) > 0 {
		lines := make([]string, len(problems))
		for index, problem := range problems {
			lines[index] = files.Display(path) + ": " + problem
		}
		return Document{}, errors.New(strings.Join(lines, "\n"))
	}
	return document, nil
}
