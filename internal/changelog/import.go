package changelog

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/changes"
	"github.com/pkgshed/wandelzeug/internal/config"
	"github.com/pkgshed/wandelzeug/internal/markdown"
	"github.com/pkgshed/wandelzeug/internal/versions"
)

// Importing gives a data block to releases that lack one: "wlz import" and
// "wlz init --import". Releases from before wandelzeug, and marked releases
// without a data block, get one when their Markdown has the shape that
// wandelzeug renders: a heading with the version and a date, a heading for
// each kind, and lists below those. Their notes stay as they are, and the
// hash covers the original text. The import stops at the first release
// that does not fit. A function that reads a release reports why it does
// not fit as its error.

var (
	versionHeading = regexp.MustCompile("^\\[?`?(v?\\d+\\.\\d+\\.\\d+(?:-[0-9A-Za-z.-]+)?(?:\\+[0-9A-Za-z.-]+)?)`?\\]?(?:\\s|$)")
	headingDate    = regexp.MustCompile(`\b(\d{4}-\d{2}-\d{2})\b`)
	yanked         = regexp.MustCompile(`(?i)\[YANKED\]`)
)

// headingRelease reads the release that a heading names, such as
// "[1.4.2] - 2025-03-02".
func headingRelease(heading markdown.Block) (Release, bool) {
	match := versionHeading.FindStringSubmatch(heading.Text)
	if match == nil {
		return Release{}, false
	}
	version, ok := versions.Parse(match[1])
	return Release{Name: match[1], Version: version}, ok
}

var blockNames = map[string]string{
	"paragraph":  "a paragraph",
	"code":       "a code block",
	"blockquote": "a quote",
	"table":      "a table",
	"html":       "HTML",
	"hr":         "a horizontal rule",
}

func describeBlock(block markdown.Block) string {
	switch block.Kind {
	case markdown.Definition:
		return "a link definition"
	case markdown.Heading:
		return "a heading"
	case markdown.List:
		return "a list"
	}
	if name, ok := blockNames[block.Name]; ok {
		return name
	}
	return "a " + block.Name
}

// readChanges reads the changes from the blocks below a release heading:
// kind headings with lists below them.
func readChanges(blocks []markdown.Block, kinds []config.Kind) ([]changes.Change, error) {
	var section *config.Kind
	var read []changes.Change
	for _, block := range blocks {
		if block.Kind == markdown.Heading {
			kind, found := config.FindKind(kinds, block.Text)
			if !found {
				return nil, fmt.Errorf(`its section "%s" matches no configured kind`, block.Text)
			}
			section = &kind
			continue
		}
		if block.Kind != markdown.List {
			place := "before its first kind heading"
			if section != nil {
				place = fmt.Sprintf(`under "%s"`, section.Label)
			}
			return nil, fmt.Errorf("it holds %s %s, which a data block cannot record", describeBlock(block), place)
		}
		if section == nil {
			return nil, errors.New("it has a list before its first kind heading")
		}
		// The notes stay as they are, and they mark no change as breaking.
		for _, body := range block.Items {
			read = append(read, changes.Change{Kind: section.Label, Body: body})
		}
	}
	if len(read) == 0 {
		return nil, errors.New("it lists no changes")
	}
	return read, nil
}

// releaseContent is the date and the changes of a release.
type releaseContent struct {
	date    versions.IsoDate
	changes []changes.Change
}

// dateInHeading reads the date that a release heading names, such as
// "2025-03-02" in "[1.4.2] - 2025-03-02".
func dateInHeading(heading markdown.Block) (versions.IsoDate, bool) {
	match := headingDate.FindStringSubmatch(heading.Text)
	if match == nil {
		return "", false
	}
	return versions.ParseIsoDate(match[1])
}

// readRelease reads a release from its heading and the blocks below it.
func readRelease(heading markdown.Block, blocks []markdown.Block, kinds []config.Kind) (releaseContent, error) {
	if yanked.MatchString(heading.Text) {
		return releaseContent{}, errors.New("its heading marks it as yanked, which a data block cannot record")
	}
	date, ok := dateInHeading(heading)
	if !ok {
		return releaseContent{}, errors.New("its heading names no date as YYYY-MM-DD")
	}
	read, err := readChanges(blocks, kinds)
	if err != nil {
		return releaseContent{}, err
	}
	return releaseContent{date: date, changes: InKindOrder(read, kinds)}, nil
}

func (c releaseContent) dataComment(hash NotesHash) []string {
	return dataComment(ReleaseData{Date: c.date, Hash: hash, Changes: c.changes})
}

// candidate is a release that might get a data block, and the way to give
// it one.
type candidate struct {
	release Release
	// line is the index of the first line of the release.
	line int
	// legacy says whether the release comes from before wandelzeug, as
	// plain text below the marked releases.
	legacy  bool
	convert func() (LineReplacement, error)
}

// convertMarked gives a marked release without a data block one, right
// before its END marker and after a blank line.
func convertMarked(document Document, section ReleaseSection, kinds []config.Kind) (LineReplacement, error) {
	notes := strings.Join(document.Lines[section.Begin+1:section.NotesEnd], "\n")
	blocks := markdown.Blocks(notes)
	if len(blocks) == 0 || blocks[0].Kind != markdown.Heading {
		return LineReplacement{}, errors.New("its notes do not start with a heading that names its version")
	}
	named, ok := headingRelease(blocks[0])
	if !ok || versions.Compare(named.Version, section.Version) != 0 {
		return LineReplacement{}, errors.New("its notes do not start with a heading that names its version")
	}

	content, err := readRelease(blocks[0], blocks[1:], kinds)
	if err != nil {
		return LineReplacement{}, err
	}
	hash := HashNotes(document.CurrentNotes(section))
	var lines []string
	if strings.TrimSpace(document.Lines[section.End-1]) != "" {
		lines = append(lines, "")
	}
	lines = append(lines, content.dataComment(hash)...)
	return LineReplacement{Start: section.End, End: section.End - 1, Lines: lines}, nil
}

// legacyRelease is a release from before wandelzeug: its heading and the
// blocks up to the next release.
type legacyRelease struct {
	release Release
	heading markdown.Block
	blocks  []markdown.Block
	first   int
	last    int
}

// legacyLines finds the lines that hold the releases from before
// wandelzeug: after the anchor and the marked releases, up to the link
// markers.
func legacyLines(document Document) (int, int) {
	lastEnd := document.Anchor
	for _, section := range document.Releases {
		lastEnd = max(lastEnd, section.End)
	}
	start := lastEnd + 1
	end := len(document.Lines)
	if document.Links != nil && document.Links.Begin > start {
		end = document.Links.Begin
	}
	return start, end
}

// blocksOf reads the blocks of some lines of the changelog, with the line
// indices of the whole changelog.
func blocksOf(document Document, start, end int) []markdown.Block {
	if start >= end {
		return nil
	}
	blocks := markdown.Blocks(strings.Join(document.Lines[start:end], "\n"))
	for index := range blocks {
		blocks[index].First += start
		blocks[index].Last += start
	}
	return blocks
}

// splitReleases splits blocks into releases. A release starts at a heading
// that names a version, at the depth of the first such heading, and ends
// before the next heading as deep or shallower, or before a link
// definition.
func splitReleases(blocks []markdown.Block) []legacyRelease {
	depth := 0
	for _, block := range blocks {
		if _, named := headingRelease(block); block.Kind == markdown.Heading && named {
			depth = block.Depth
			break
		}
	}
	if depth == 0 {
		return nil
	}
	endsRelease := func(block markdown.Block) bool {
		return block.Kind == markdown.Definition || (block.Kind == markdown.Heading && block.Depth <= depth)
	}

	var releases []legacyRelease
	for index, block := range blocks {
		if block.Kind != markdown.Heading || block.Depth != depth {
			continue
		}
		release, named := headingRelease(block)
		if !named {
			continue
		}
		rest := blocks[index+1:]
		if boundary := slices.IndexFunc(rest, endsRelease); boundary >= 0 {
			rest = rest[:boundary]
		}
		last := block.Last
		if len(rest) > 0 {
			last = rest[len(rest)-1].Last
		}
		releases = append(releases, legacyRelease{release: release, heading: block, blocks: rest, first: block.First, last: last})
	}
	return releases
}

// convertLegacy wraps a release from before wandelzeug in markers, with a
// data block and its notes as they are.
func convertLegacy(document Document, legacy legacyRelease, kinds []config.Kind) (LineReplacement, error) {
	if _, marked := document.Section(legacy.release.Version); marked {
		return LineReplacement{}, fmt.Errorf("a marked release has the version %s already", legacy.release.Name)
	}
	content, err := readRelease(legacy.heading, legacy.blocks, kinds)
	if err != nil {
		return LineReplacement{}, err
	}

	notes := document.Lines[legacy.first : legacy.last+1]
	hash := HashNotes(strings.Join(notes, "\n"))
	lines := []string{BeginMarker(legacy.release.Name)}
	lines = append(lines, notes...)
	lines = append(lines, "")
	lines = append(lines, content.dataComment(hash)...)
	lines = append(lines, EndMarker(legacy.release.Name))
	return LineReplacement{Start: legacy.first, End: legacy.last, Lines: lines}, nil
}

// conversion is a candidate that got its data block.
type conversion struct {
	candidate   candidate
	replacement LineReplacement
}

// stopped is the candidate that stopped the import, and why.
type stopped struct {
	candidate candidate
	reason    string
}

// convertUntilMisfit converts candidates in order until the first that
// does not fit.
func convertUntilMisfit(candidates []candidate) ([]conversion, *stopped) {
	var converted []conversion
	for _, next := range candidates {
		replacement, err := next.convert()
		if err != nil {
			return converted, &stopped{candidate: next, reason: err.Error()}
		}
		converted = append(converted, conversion{candidate: next, replacement: replacement})
	}
	return converted, nil
}

// definitionVersion reads the version that a link definition names, such
// as "1.4.2" in "[`1.4.2`]: ...".
func definitionVersion(definition markdown.Block) (versions.Version, bool) {
	return versions.Parse(strings.TrimSpace(strings.ReplaceAll(definition.Label, "`", "")))
}

// linkMoves is what moving the link definitions of converted releases does.
type linkMoves struct {
	replacements []LineReplacement
	moved        int
	// unmoved counts the definitions that stay where they are because the
	// changelog lacks the link markers.
	unmoved int
}

// moveLinks moves the link definitions of converted releases to the end
// of the link markers, newest first, so render manages them. Other
// definitions stay.
func moveLinks(document Document, definitions []markdown.Block, converted []Release) linkMoves {
	var matching []markdown.Block
	for _, release := range converted {
		for _, definition := range definitions {
			version, ok := definitionVersion(definition)
			if ok && versions.Compare(version, release.Version) == 0 {
				matching = append(matching, definition)
			}
		}
	}
	if document.Links == nil {
		return linkMoves{unmoved: len(matching)}
	}
	if len(matching) == 0 {
		return linkMoves{}
	}

	var replacements []LineReplacement
	var moved []string
	for _, definition := range matching {
		replacements = append(replacements, LineReplacement{Start: definition.First, End: definition.Last})
		moved = append(moved, document.Lines[definition.First:definition.Last+1]...)
	}
	insertion := LineReplacement{Start: document.Links.End, End: document.Links.End - 1, Lines: moved}
	return linkMoves{replacements: append(replacements, insertion), moved: len(matching)}
}

// outsideDefinitions finds the link definitions outside the link markers
// that may belong to releases from before wandelzeug.
func outsideDefinitions(document Document, legacyBlocks []markdown.Block) []markdown.Block {
	blocks := slices.Clone(legacyBlocks)
	if document.Links != nil {
		blocks = append(blocks, blocksOf(document, document.Links.End+1, len(document.Lines))...)
	}
	return slices.DeleteFunc(blocks, func(block markdown.Block) bool { return block.Kind != markdown.Definition })
}

// baselineAfter picks the baseline after the import. A release from before
// wandelzeug that stops the import becomes the baseline. When every such
// release converts, the changelog needs no baseline anymore.
func baselineAfter(document Document, legacyCount int, stop *stopped) *Release {
	if stop != nil && stop.candidate.legacy {
		return &stop.candidate.release
	}
	if stop == nil && legacyCount > 0 {
		return nil
	}
	return document.Baseline
}

// lineAfter finds where a line that no replacement touches ends up after
// the replacements.
func lineAfter(line int, replacements []LineReplacement) int {
	shifted := line
	for _, replacement := range replacements {
		if replacement.End < line {
			shifted += len(replacement.Lines) - (replacement.End - replacement.Start + 1)
		}
	}
	return shifted
}

// ImportStop says why the import stopped at a release.
type ImportStop struct {
	Release Release
	// Line is the index of the first line of the release in the imported
	// changelog.
	Line   int
	Reason string
	// Legacy says whether the release comes from before wandelzeug, which
	// makes it the baseline.
	Legacy bool
}

// ImportPlan is what the import plans to write.
type ImportPlan struct {
	Content string
	// Converted lists the releases that got a data block, newest first.
	Converted []Release
	// Stop is nil when every candidate converted.
	Stop           *ImportStop
	BaselineBefore *Release
	BaselineAfter  *Release
	MovedLinks     int
	// UnmovedLinks counts the link definitions of converted releases that
	// stay where they are, because the changelog lacks the link markers.
	UnmovedLinks int
}

func baselineName(baseline *Release) string {
	if baseline == nil {
		return ""
	}
	return baseline.Name
}

// importCandidates lists the marked releases without a data block, newest
// first, and then the releases from before wandelzeug, in the order of the
// file.
func importCandidates(document Document, legacy []legacyRelease, kinds []config.Kind) []candidate {
	var marked []ReleaseSection
	for _, section := range document.Releases {
		if section.Data == nil {
			marked = append(marked, section)
		}
	}
	slices.SortStableFunc(marked, func(a, b ReleaseSection) int { return versions.Compare(b.Version, a.Version) })

	var candidates []candidate
	for _, section := range marked {
		candidates = append(candidates, candidate{
			release: section.Release,
			line:    section.Begin,
			convert: func() (LineReplacement, error) { return convertMarked(document, section, kinds) },
		})
	}
	for _, release := range legacy {
		candidates = append(candidates, candidate{
			release: release.release,
			line:    release.first,
			legacy:  true,
			convert: func() (LineReplacement, error) { return convertLegacy(document, release, kinds) },
		})
	}
	return candidates
}

// PlanImport plans to give data blocks to the marked releases without one,
// newest first, and then to the releases from before wandelzeug, in the
// order of the file. It stops at the first release that does not fit.
func PlanImport(document Document, kinds []config.Kind) ImportPlan {
	start, end := legacyLines(document)
	legacyBlocks := blocksOf(document, start, end)
	legacy := splitReleases(legacyBlocks)
	converted, stop := convertUntilMisfit(importCandidates(document, legacy, kinds))

	var convertedLegacy []Release
	var replacements []LineReplacement
	plan := ImportPlan{BaselineBefore: document.Baseline}
	for _, done := range converted {
		if done.candidate.legacy {
			convertedLegacy = append(convertedLegacy, done.candidate.release)
		}
		replacements = append(replacements, done.replacement)
		plan.Converted = append(plan.Converted, done.candidate.release)
	}

	plan.BaselineAfter = baselineAfter(document, len(legacy), stop)
	if baselineName(plan.BaselineAfter) != baselineName(document.Baseline) {
		anchorLine := AnchorMarker(baselineName(plan.BaselineAfter))
		replacements = append(replacements, LineReplacement{Start: document.Anchor, End: document.Anchor, Lines: []string{anchorLine}})
	}
	links := moveLinks(document, outsideDefinitions(document, legacyBlocks), convertedLegacy)
	replacements = append(replacements, links.replacements...)

	plan.Content = document.ReplaceLines(replacements)
	plan.MovedLinks = links.moved
	plan.UnmovedLinks = links.unmoved
	if stop != nil {
		plan.Stop = &ImportStop{
			Release: stop.candidate.release,
			Line:    lineAfter(stop.candidate.line, replacements),
			Reason:  stop.reason,
			Legacy:  stop.candidate.legacy,
		}
	}
	return plan
}
