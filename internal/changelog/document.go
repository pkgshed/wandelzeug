package changelog

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/versions"
)

// KnownReleases lists the marked releases and the baseline, newest first.
func (d Document) KnownReleases() []Release {
	releases := make([]Release, 0, len(d.Releases)+1)
	for _, section := range d.Releases {
		releases = append(releases, section.Release)
	}
	if d.Baseline != nil {
		releases = append(releases, *d.Baseline)
	}
	slices.SortStableFunc(releases, func(a, b Release) int {
		return versions.Compare(b.Version, a.Version)
	})
	return releases
}

// Section returns the marked release of a version.
func (d Document) Section(version versions.Version) (ReleaseSection, bool) {
	for _, section := range d.Releases {
		if versions.Compare(section.Version, version) == 0 {
			return section, true
		}
	}
	return ReleaseSection{}, false
}

// ReleaseNotes returns the text between the markers of a release, and
// whether a marked release has the version.
func (d Document) ReleaseNotes(version versions.Version) (string, bool) {
	section, found := d.Section(version)
	if !found {
		return "", false
	}
	return d.CurrentNotes(section) + "\n", true
}

// CurrentNotes returns the notes of a release as the changelog holds them
// now, without surrounding blank lines.
func (d Document) CurrentNotes(section ReleaseSection) string {
	return strings.TrimSpace(strings.Join(d.Lines[section.Begin+1:section.NotesEnd], "\n"))
}

// insertLinks inserts link definitions right below the BEGIN wlz:links
// marker, so the definitions of the newest release come first.
func (d Document) insertLinks(links []string) ([]string, error) {
	if len(links) == 0 {
		return d.Lines, nil
	}
	if d.Links == nil {
		return nil, errors.New("no " + LinksBegin + " marker for the link definitions")
	}
	begin := d.Links.Begin
	lines := slices.Clone(d.Lines[:begin+1])
	lines = append(lines, links...)
	return append(lines, d.Lines[begin+1:]...), nil
}

// InsertRelease inserts a release section right below the release anchor,
// so the newest release comes first, and its link definitions below the
// BEGIN wlz:links marker. Every other line of the changelog stays as it
// is. The link markers sit below the release anchor, so the links leave
// that index valid.
func (d Document) InsertRelease(section string, links []string) (string, error) {
	withLinks, err := d.insertLinks(links)
	if err != nil {
		return "", err
	}
	before := withLinks[:d.Anchor+1]
	after := withLinks[d.Anchor+1:]
	needsGap := len(after) == 0 || strings.TrimSpace(after[0]) != ""

	lines := slices.Clone(before)
	lines = append(lines, "")
	lines = append(lines, strings.Split(section, "\n")...)
	if needsGap {
		lines = append(lines, "")
	}
	lines = append(lines, after...)
	return strings.Join(lines, d.Newline), nil
}

var definitionLabel = regexp.MustCompile(`^\s*\[([^\]]+)\]:`)

// LinkDefinition is a link definition between the link markers, such as
// "[`1.0.0`]: https://...".
type LinkDefinition struct {
	Label string
	Line  string
}

// LinkDefinitions lists the link definitions between the link markers.
func (d Document) LinkDefinitions() []LinkDefinition {
	if d.Links == nil {
		return nil
	}
	var definitions []LinkDefinition
	for _, line := range d.Lines[d.Links.Begin+1 : d.Links.End] {
		if match := definitionLabel.FindStringSubmatch(line); match != nil {
			definitions = append(definitions, LinkDefinition{Label: match[1], Line: line})
		}
	}
	return definitions
}

// LineReplacement replaces the lines of the changelog from Start to End.
// An End right before the Start inserts at the Start.
type LineReplacement struct {
	Start int
	End   int
	Lines []string
}

// ReplaceLines replaces parts of the changelog that do not overlap, and
// returns its text.
func (d Document) ReplaceLines(replacements []LineReplacement) string {
	lastFirst := slices.Clone(replacements)
	slices.SortStableFunc(lastFirst, func(a, b LineReplacement) int { return b.Start - a.Start })

	lines := slices.Clone(d.Lines)
	for _, replacement := range lastFirst {
		replaced := slices.Clone(lines[:replacement.Start])
		replaced = append(replaced, replacement.Lines...)
		lines = append(replaced, lines[replacement.End+1:]...)
	}
	return strings.Join(lines, d.Newline)
}

// Stripped is what StripMarkers made of a changelog.
type Stripped struct {
	Text string
	// Markers counts the marker lines that it removed.
	Markers int
	// DataBlocks counts the data blocks that it removed.
	DataBlocks int
}

// markerLines finds every marker line and data block, whether or not the
// markers pair up. A data block without its closing line is an error,
// because the rest of the file would go with it.
func markerLines(lines []string) (map[int]bool, Stripped, error) {
	removed := map[int]bool{}
	var counts Stripped
	for index := 0; index < len(lines); {
		found, ok := classifyLine(lines[index])
		switch {
		case !ok:
			index++
		case found.kind != dataMarker:
			removed[index] = true
			counts.Markers++
			index++
		default:
			closing := dataBlockEnd(lines, index)
			if closing < 0 {
				return nil, Stripped{}, errors.New(lineProblem(index, "the data block lacks its closing "+dataEnd+" line"))
			}
			for line := index; line <= closing; line++ {
				removed[line] = true
			}
			counts.DataBlocks++
			index = closing + 1
		}
	}
	return removed, counts, nil
}

func lineProblem(index int, problem string) string {
	return fmt.Sprintf("line %d: %s", index+1, problem)
}

func isBlankLine(line string) bool {
	return strings.TrimSpace(line) == ""
}

// keepLines keeps the lines that are not removed. Where a removal leaves a
// blank line right after another one, or at the top of the file, that
// blank line goes too, so the notes keep the spacing that they had around
// the markers.
func keepLines(lines []string, removed map[int]bool) []string {
	var kept []string
	afterRemoval := false
	for index, line := range lines {
		if removed[index] {
			afterRemoval = true
			continue
		}
		followsBlank := len(kept) == 0 || isBlankLine(kept[len(kept)-1])
		doublesBlank := afterRemoval && isBlankLine(line) && followsBlank
		afterRemoval = false
		if !doublesBlank {
			kept = append(kept, line)
		}
	}
	return kept
}

// StripMarkers removes every wandelzeug marker and data block from a
// changelog, for a project that stops using wandelzeug. The notes and the
// link definitions stay. Unlike Parse, it does not need the markers to
// pair up, so it also cleans a changelog with marker problems.
func StripMarkers(text string) (Stripped, error) {
	lines := SplitLines(text)
	removed, counts, err := markerLines(lines)
	if err != nil {
		return Stripped{}, err
	}
	counts.Text = strings.Join(keepLines(lines, removed), newlineOf(text))
	return counts, nil
}
