package changelog

import (
	"errors"
	"fmt"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/versions"
)

// openRelease is a BEGIN marker whose END the scan has not reached yet.
type openRelease struct {
	release Release
	begin   int
	data    *ReleaseData
	// dataBegin is the index of the first line of the data block, once the
	// scan has seen it, or -1.
	dataBegin int
}

// scan holds what the scan of a changelog has seen so far.
type scan struct {
	lines    []string
	problems []string

	anchor   int
	baseline *Release
	open     *openRelease
	releases []ReleaseSection
	// linksBegin is the index of a BEGIN wlz:links marker whose END the
	// scan has not reached yet, or -1.
	linksBegin int
	links      *LinksRegion
}

func (s *scan) report(index int, err error) {
	s.problems = append(s.problems, fmt.Sprintf("line %d: %s", index+1, err))
}

func (s *scan) scanAnchor(attributes string, index int) error {
	if s.anchor >= 0 {
		return fmt.Errorf("second release anchor, the first is on line %d", s.anchor+1)
	}
	if s.open != nil {
		return fmt.Errorf("release anchor inside release %s", s.open.release.Name)
	}
	baseline, err := parseAnchorBaseline(attributes)
	if err != nil {
		return err
	}
	s.anchor = index
	s.baseline = baseline
	return nil
}

func (s *scan) scanLinksBegin(index int) error {
	first := s.linksBegin
	if s.links != nil {
		first = s.links.Begin
	}
	if first >= 0 {
		return fmt.Errorf("second BEGIN wlz:links marker, the first is on line %d", first+1)
	}
	if s.open != nil {
		return fmt.Errorf("BEGIN wlz:links marker inside release %s", s.open.release.Name)
	}
	s.linksBegin = index
	return nil
}

func (s *scan) scanLinksEnd(index int) error {
	if s.linksBegin < 0 {
		return errors.New("END wlz:links marker without a BEGIN")
	}
	s.links = &LinksRegion{Begin: s.linksBegin, End: index}
	s.linksBegin = -1
	return nil
}

func (s *scan) scanBegin(name string, begin int) error {
	if s.open != nil {
		return fmt.Errorf("BEGIN of %s inside release %s, which lacks its END", name, s.open.release.Name)
	}
	if s.linksBegin >= 0 {
		return fmt.Errorf("BEGIN of %s inside the link definitions", name)
	}

	release, err := parseReleaseName(name)
	if err != nil {
		return err
	}
	for _, section := range s.releases {
		if versions.Compare(section.Version, release.Version) == 0 {
			return fmt.Errorf("release %s appears twice, first on line %d", name, section.Begin+1)
		}
	}
	s.open = &openRelease{release: release, begin: begin, dataBegin: -1}
	return nil
}

func (s *scan) scanEnd(name string, index int) error {
	if s.open == nil {
		return fmt.Errorf("END of %s without a BEGIN", name)
	}
	if s.open.release.Name != name {
		return fmt.Errorf("END of %s closes release %s", name, s.open.release.Name)
	}
	notesEnd := index
	if s.open.dataBegin >= 0 {
		notesEnd = s.open.dataBegin
	}
	s.releases = append(s.releases, ReleaseSection{
		Release:  s.open.release,
		Begin:    s.open.begin,
		NotesEnd: notesEnd,
		End:      index,
		Data:     s.open.data,
	})
	s.open = nil
	return nil
}

var errOldLinks = fmt.Errorf(
	"the links anchor of wandelzeug 0.1 is now a pair of markers: replace this line with %s, and put %s after the link definitions that wandelzeug added",
	LinksBegin, LinksEnd,
)

var errUnknownMarker = errors.New(
	"unknown wlz marker, expected an anchor, BEGIN or END wlz:release VERSION, BEGIN or END wlz:links, or a wlz:data block over several lines",
)

// scanMarker scans a marker that fits on its line, which every marker but
// a data block does.
func (s *scan) scanMarker(found marker, index int) error {
	switch found.kind {
	case anchorMarker:
		return s.scanAnchor(found.value, index)
	case beginMarker:
		return s.scanBegin(found.value, index)
	case endMarker:
		return s.scanEnd(found.value, index)
	case linksBeginMarker:
		return s.scanLinksBegin(index)
	case linksEndMarker:
		return s.scanLinksEnd(index)
	case oldLinksMarker:
		return errOldLinks
	}
	return errUnknownMarker
}

// openData gives the open release the data block that starts on a line.
func (s *scan) openData(attributes, yaml string, dataBegin int) error {
	if s.open == nil {
		return errors.New("data block outside a release")
	}
	if s.open.dataBegin >= 0 {
		return fmt.Errorf("second data block in release %s", s.open.release.Name)
	}
	data, err := parseReleaseData(attributes, yaml)
	if err != nil {
		return fmt.Errorf("release %s: %w", s.open.release.Name, err)
	}
	s.open.data = &data
	s.open.dataBegin = dataBegin
	return nil
}

// dataBlockEnd finds the line that closes the data block starting at a
// line, or -1.
func dataBlockEnd(lines []string, start int) int {
	for index := start + 1; index < len(lines); index++ {
		if strings.TrimSpace(lines[index]) == dataEnd {
			return index
		}
	}
	return -1
}

// nextContentLine returns the first line after the index that is not
// blank, or "" at the end.
func nextContentLine(lines []string, after int) string {
	for index := after + 1; index < len(lines); index++ {
		if strings.TrimSpace(lines[index]) != "" {
			return lines[index]
		}
	}
	return ""
}

// scanData scans a data block, up to the line that closes its comment, and
// returns the index of the line after it. Without that line, the rest of
// the file belongs to the comment. Only blank lines may follow the block
// before the END marker, so the notes stay in one piece.
func (s *scan) scanData(start int, attributes string) int {
	closing := dataBlockEnd(s.lines, start)
	if closing < 0 {
		s.report(start, fmt.Errorf("the data block lacks its closing %s line", dataEnd))
		return len(s.lines)
	}

	yaml := strings.Join(s.lines[start+1:closing], "\n")
	if err := s.openData(attributes, yaml, start); err != nil {
		s.report(start, err)
		return closing + 1
	}
	next, found := classifyLine(nextContentLine(s.lines, closing))
	if !found || next.kind != endMarker {
		s.report(start, fmt.Errorf("the data block of release %s must come right before its END marker", s.open.release.Name))
	}
	return closing + 1
}

// scanLine scans the marker on a line, if any, and returns the index of the
// line to scan next.
func (s *scan) scanLine(index int) int {
	found, ok := classifyLine(s.lines[index])
	if !ok {
		return index + 1
	}
	if found.kind == dataMarker {
		return s.scanData(index, found.value)
	}
	if err := s.scanMarker(found, index); err != nil {
		s.report(index, err)
	}
	return index + 1
}

// reportUnfinished reports what the scan left unfinished at the end.
func (s *scan) reportUnfinished() {
	if s.open != nil {
		s.report(s.open.begin, fmt.Errorf("release %s lacks its END marker", s.open.release.Name))
	}
	if s.linksBegin >= 0 {
		s.report(s.linksBegin, errors.New("BEGIN wlz:links lacks its END marker"))
	}
	if s.anchor < 0 {
		s.problems = append(s.problems, fmt.Sprintf(`no %s anchor, run "wlz init" to add it`, AnchorMarker("")))
	}
	linksAbove := s.anchor >= 0 && s.links != nil && s.links.Begin < s.anchor
	if linksAbove {
		s.report(s.links.Begin, errors.New("the link definitions must come after the release anchor"))
	}
}

// Parse parses the markers of a changelog and the data blocks of its
// releases. The notes between the markers stay opaque to the parse. It
// returns every problem with the markers, and a document only without
// problems.
func Parse(text string) (Document, []string) {
	s := &scan{lines: SplitLines(text), anchor: -1, linksBegin: -1}
	for index := 0; index < len(s.lines); {
		index = s.scanLine(index)
	}
	s.reportUnfinished()
	if len(s.problems) > 0 {
		return Document{}, s.problems
	}
	return Document{
		Lines:    s.lines,
		Newline:  newlineOf(text),
		Anchor:   s.anchor,
		Baseline: s.baseline,
		Releases: s.releases,
		Links:    s.links,
	}, nil
}
