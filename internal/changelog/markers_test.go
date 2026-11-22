package changelog

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/pkgshed/wandelzeug/internal/changes"
	"github.com/pkgshed/wandelzeug/internal/versions"
)

var anchor = AnchorMarker("")

func lines(parts ...string) string {
	return strings.Join(parts, "\n")
}

// document parses a changelog that the test expects to be free of marker
// problems.
func document(t *testing.T, text string) Document {
	t.Helper()
	parsed, problems := Parse(text)
	if len(problems) > 0 {
		t.Fatalf("Parse: %q", problems)
	}
	return parsed
}

func version(t *testing.T, text string) versions.Version {
	t.Helper()
	parsed, ok := versions.Parse(text)
	if !ok {
		t.Fatalf("version %q is invalid", text)
	}
	return parsed
}

var sample = lines(
	"# Changelog",
	"",
	AnchorMarker("1.4.2"),
	"",
	BeginMarker("v1.6.0"),
	"## v1.6.0",
	EndMarker("v1.6.0"),
	"",
	BeginMarker("v1.5.0"),
	"## v1.5.0",
	"",
	"* Fix",
	EndMarker("v1.5.0"),
	"",
	"## 1.4.2",
	"",
)

func TestParseFindsTheAnchorTheBaselineAndTheReleases(t *testing.T) {
	parsed := document(t, sample)
	if parsed.Anchor != 2 || parsed.Baseline == nil || parsed.Baseline.Name != "1.4.2" {
		t.Errorf("anchor = %d, baseline = %+v", parsed.Anchor, parsed.Baseline)
	}
	type span struct {
		name       string
		begin, end int
	}
	var got []span
	for _, section := range parsed.Releases {
		got = append(got, span{section.Name, section.Begin, section.End})
	}
	if want := []span{{"v1.6.0", 4, 6}, {"v1.5.0", 8, 12}}; !reflect.DeepEqual(got, want) {
		t.Errorf("releases = %+v", got)
	}
}

func TestKnownReleasesListTheReleasesAndTheBaselineNewestFirst(t *testing.T) {
	var names []string
	for _, release := range document(t, sample).KnownReleases() {
		names = append(names, release.Name)
	}
	if want := []string{"v1.6.0", "v1.5.0", "1.4.2"}; !reflect.DeepEqual(names, want) {
		t.Errorf("names = %q", names)
	}
}

func TestReleaseNotesReturnTheTextBetweenTheMarkers(t *testing.T) {
	parsed := document(t, sample)
	if notes, found := parsed.ReleaseNotes(version(t, "1.5.0")); !found || notes != "## v1.5.0\n\n* Fix\n" {
		t.Errorf("notes = %q, %v", notes, found)
	}
	if _, found := parsed.ReleaseNotes(version(t, "1.4.2")); found {
		t.Error("the baseline has notes")
	}
}

func assertProblem(t *testing.T, text, problem string) {
	t.Helper()
	_, problems := Parse(text)
	if !slices.Contains(problems, problem) {
		t.Errorf("Parse(%q) = %q, want %q", text, problems, problem)
	}
}

func TestParseRejectsBrokenMarkers(t *testing.T) {
	begin, end := BeginMarker, EndMarker
	tests := []struct {
		text    string
		problem string
	}{
		{"# Changelog", `no <!-- wlz:releases --> anchor, run "wlz init" to add it`},
		{lines(anchor, anchor), "line 2: second release anchor, the first is on line 1"},
		{"<!-- wlz:releases since=1.0.0 -->", `line 1: unknown anchor attribute "since=1.0.0"`},
		{"<!-- wlz:releases baseline=1.0 -->", `line 1: invalid version "1.0"`},
		{lines(anchor, begin("v1.0.0")), "line 2: release v1.0.0 lacks its END marker"},
		{lines(anchor, end("v1.0.0")), "line 2: END of v1.0.0 without a BEGIN"},
		{lines(anchor, begin("v1.0.0"), end("v1.1.0")), "line 3: END of v1.1.0 closes release v1.0.0"},
		{lines(anchor, begin("v1.0.0"), begin("v1.1.0")), "line 3: BEGIN of v1.1.0 inside release v1.0.0, which lacks its END"},
		{lines(anchor, begin("v1.0.0"), end("v1.0.0"), begin("1.0.0"), end("1.0.0")), "line 4: release 1.0.0 appears twice, first on line 2"},
		{lines(anchor, begin("latest")), `line 2: invalid version "latest"`},
		{lines(anchor, "<!-- wlz:relase v1.0.0 -->"), "line 2: " + errUnknownMarker.Error()},
		{lines(anchor, LinksBegin, LinksEnd, LinksBegin, LinksEnd), "line 4: second BEGIN wlz:links marker, the first is on line 2"},
		{lines(LinksBegin, LinksEnd, anchor), "line 1: the link definitions must come after the release anchor"},
		{lines(anchor, begin("v1.0.0"), LinksBegin, LinksEnd, end("v1.0.0")), "line 3: BEGIN wlz:links marker inside release v1.0.0"},
		{lines(anchor, LinksBegin), "line 2: BEGIN wlz:links lacks its END marker"},
		{lines(anchor, LinksEnd), "line 2: END wlz:links marker without a BEGIN"},
		{lines(anchor, LinksBegin, begin("v1.0.0"), end("v1.0.0"), LinksEnd), "line 3: BEGIN of v1.0.0 inside the link definitions"},
		{lines(anchor, "<!-- wlz:links -->"), "line 2: the links anchor of wandelzeug 0.1 is now a pair of markers: replace this line with <!-- BEGIN wlz:links -->, and put <!-- END wlz:links --> after the link definitions that wandelzeug added"},
	}
	for _, test := range tests {
		assertProblem(t, test.text, test.problem)
	}
}

func TestParseFindsTheLinkMarkersBelowTheReleaseAnchor(t *testing.T) {
	parsed := document(t, lines(anchor, "", "## 1.0.0", "", LinksBegin, LinksEnd, "[1]: x"))
	if parsed.Links == nil || *parsed.Links != (LinksRegion{Begin: 4, End: 5}) {
		t.Errorf("links = %+v", parsed.Links)
	}
	if document(t, anchor).Links != nil {
		t.Error("a changelog without link markers has links")
	}
}

func TestInsertReleaseAddsTheLinkBelowTheBeginLinkMarkerNewestFirst(t *testing.T) {
	parsed := document(t, lines(anchor, "", LinksBegin, "[`1.0.0`]: old", LinksEnd, ""))
	inserted, err := parsed.InsertRelease("S", []string{"[`1.1.0`]: new", "[FOO-2]: ticket"})
	want := lines(anchor, "", "S", "", LinksBegin, "[`1.1.0`]: new", "[FOO-2]: ticket", "[`1.0.0`]: old", LinksEnd, "")
	if err != nil || inserted != want {
		t.Errorf("InsertRelease = %q, %v", inserted, err)
	}
}

func TestInsertReleaseNeedsTheLinkMarkersForALink(t *testing.T) {
	_, err := document(t, anchor).InsertRelease("S", []string{"[x]: y"})
	if err == nil || err.Error() != "no <!-- BEGIN wlz:links --> marker for the link definitions" {
		t.Errorf("InsertRelease = %v", err)
	}
}

func TestInsertReleasePlacesTheReleaseBelowTheAnchor(t *testing.T) {
	section := "S1\nS2"
	tests := []struct{ name, text, want string }{
		{"the anchor ends the file", "# C\n\n" + anchor + "\n", "# C\n\n" + anchor + "\n\nS1\nS2\n"},
		{"the anchor lacks a final newline", "# C\n" + anchor, "# C\n" + anchor + "\n\nS1\nS2\n"},
		{"an older release follows", anchor + "\n\n" + BeginMarker("v1.0.0") + "\n" + EndMarker("v1.0.0") + "\n", anchor + "\n\nS1\nS2\n\n" + BeginMarker("v1.0.0") + "\n" + EndMarker("v1.0.0") + "\n"},
		{"older text follows directly", anchor + "\n## 1.0.0\n", anchor + "\n\nS1\nS2\n\n## 1.0.0\n"},
		{"the file uses CRLF", "# C\r\n" + anchor + "\r\n", "# C\r\n" + anchor + "\r\n\r\nS1\r\nS2\r\n"},
	}
	for _, test := range tests {
		got, err := document(t, test.text).InsertRelease(section, nil)
		if err != nil || got != test.want {
			t.Errorf("when %s: InsertRelease = %q, %v, want %q", test.name, got, err, test.want)
		}
	}
}

func TestLinkDefinitionsListTheDefinitionsBetweenTheLinkMarkers(t *testing.T) {
	parsed := document(t, lines(anchor, "[outside]: x", LinksBegin, "[`1.0.0`]: a", "[FOO-1]: b", LinksEnd))
	want := []LinkDefinition{{"`1.0.0`", "[`1.0.0`]: a"}, {"FOO-1", "[FOO-1]: b"}}
	if got := parsed.LinkDefinitions(); !reflect.DeepEqual(got, want) {
		t.Errorf("LinkDefinitions = %+v", got)
	}
}

const dataNotes = "## 1.0.0\n\n### Added\n\n* Feature"

func sampleData() ReleaseData {
	return ReleaseData{
		Date: "2026-11-17",
		Hash: HashNotes(dataNotes),
		Changes: []changes.Change{{
			Kind:     "Added",
			Metadata: changes.Metadata{{Key: "pr", Value: changes.Number(7)}},
			Body:     "* Feature",
		}},
	}
}

func TestParseReadsTheDataBlockAtTheBottomOfARelease(t *testing.T) {
	data := sampleData()
	parsed := document(t, lines(anchor, "", FormatReleaseSection("1.0.0", &data, dataNotes), ""))
	section := parsed.Releases[0]
	if section.Name != "1.0.0" || section.Begin != 2 || section.NotesEnd != 9 || section.End != 14 {
		t.Errorf("section = %+v", section)
	}
	if section.Data == nil || !reflect.DeepEqual(*section.Data, data) {
		t.Errorf("data = %+v, want %+v", section.Data, data)
	}
	if notes, _ := parsed.ReleaseNotes(version(t, "1.0.0")); notes != dataNotes+"\n" {
		t.Errorf("notes = %q", notes)
	}
}

func TestTheDataBlockMatchesTheFormatOfEarlierVersions(t *testing.T) {
	data := sampleData()
	want := lines(
		BeginMarker("1.0.0"),
		dataNotes,
		"",
		"<!-- wlz:data date=2026-11-17 hash="+string(data.Hash),
		"Added:",
		"  - pr: 7",
		`    body: "* Feature"`,
		"-->",
		EndMarker("1.0.0"),
	)
	if got := FormatReleaseSection("1.0.0", &data, dataNotes); got != want {
		t.Errorf("FormatReleaseSection =\n%s\nwant\n%s", got, want)
	}
}

func TestAReleaseWithoutDataHasNoDataBlock(t *testing.T) {
	section := FormatReleaseSection("1.0.0", nil, dataNotes)
	if section != BeginMarker("1.0.0")+"\n"+dataNotes+"\n"+EndMarker("1.0.0") {
		t.Errorf("section = %q", section)
	}
	parsed := document(t, lines(anchor, section)).Releases[0]
	if parsed.NotesEnd != 7 || parsed.End != 7 || parsed.Data != nil {
		t.Errorf("parsed = %+v", parsed)
	}
}

func TestADataBlockKeepsTheCommentClosedWhenAValueHoldsACommentEnd(t *testing.T) {
	data := sampleData()
	data.Changes = []changes.Change{{Kind: "Added", Body: "* A --> B --!> C"}}
	section := FormatReleaseSection("1.0.0", &data, dataNotes)

	var commentEnds []string
	for line := range strings.SplitSeq(section, "\n") {
		if strings.Contains(line, "-->") {
			commentEnds = append(commentEnds, line)
		}
	}
	if want := []string{BeginMarker("1.0.0"), "-->", EndMarker("1.0.0")}; !reflect.DeepEqual(commentEnds, want) {
		t.Errorf("lines with --> = %q", commentEnds)
	}
	if !strings.Contains(section, `body: "* A -\x2D> B -\x2D!> C"`) {
		t.Errorf("section = %s", section)
	}
	parsed := document(t, lines(anchor, section)).Releases[0]
	if body := parsed.Data.Changes[0].Body; body != "* A --> B --!> C" {
		t.Errorf("body = %q", body)
	}
}

func TestParseRejectsBrokenDataBlocks(t *testing.T) {
	data := sampleData()
	hash := string(HashNotes("x"))
	attributes := "date=2026-11-17 hash=" + hash
	comment := strings.Join(dataComment(data), "\n")
	tests := []struct{ text, problem string }{
		{lines(anchor, BeginMarker("1.0.0"), "## 1.0.0", "<!-- wlz:data "+attributes, "Added:"), "line 4: the data block lacks its closing --> line"},
		{lines(anchor, BeginMarker("1.0.0"), "<!-- wlz:data date=soon hash="+hash, "Added:", `  - body: "* x"`, "-->", EndMarker("1.0.0")), "line 3: release 1.0.0: the data block needs date=YYYY-MM-DD"},
		{lines(anchor, BeginMarker("1.0.0"), "<!-- wlz:data "+attributes, "Added:", "  - pr: 1", "-->", EndMarker("1.0.0")), "line 3: release 1.0.0: Added[0]: body is missing"},
		{lines(anchor, BeginMarker("1.0.0"), "<!-- wlz:data "+attributes+" -->", EndMarker("1.0.0")), "line 3: " + errUnknownMarker.Error()},
		{lines(anchor, "<!-- wlz:data "+attributes, "Added:", "-->"), "line 2: data block outside a release"},
		{lines(anchor, BeginMarker("1.0.0"), comment, "## 1.0.0", EndMarker("1.0.0")), "line 3: the data block of release 1.0.0 must come right before its END marker"},
		{lines(anchor, BeginMarker("1.0.0"), comment, comment, EndMarker("1.0.0")), "line 8: second data block in release 1.0.0"},
	}
	for _, test := range tests {
		assertProblem(t, test.text, test.problem)
	}
}

func TestReplaceLinesReplacesAndInsertsLinesKeepingTheLineBreaks(t *testing.T) {
	parsed := document(t, strings.Join([]string{anchor, "a", "b", "c"}, "\r\n"))
	text := parsed.ReplaceLines([]LineReplacement{
		{Start: 1, End: 1, Lines: []string{"A1", "A2"}},
		{Start: 3, End: 2, Lines: []string{"inserted"}},
	})
	if want := strings.Join([]string{anchor, "A1", "A2", "b", "inserted", "c"}, "\r\n"); text != want {
		t.Errorf("ReplaceLines = %q", text)
	}
}

func TestTextBetweenTheMarkersStaysOpaque(t *testing.T) {
	_, problems := Parse(lines(anchor, BeginMarker("v1.0.0"), "<!-- a comment -->", "## Notes", EndMarker("v1.0.0")))
	if len(problems) > 0 {
		t.Errorf("problems = %q", problems)
	}
}

func TestHashNotesIgnoresLineBreaksAndSurroundingBlankLines(t *testing.T) {
	hash := HashNotes("\n## 1.0.0\r\n\r\n* A\n\n")
	if hash != HashNotes("## 1.0.0\n\n* A") || len(hash) != len("h1:")+22 {
		t.Errorf("hash = %s", hash)
	}
}

func markedChangelog() string {
	notes := "## 1.1.0\n\n### Fixed\n\n* Crash"
	data := ReleaseData{Date: "2026-11-18", Hash: HashNotes(notes), Changes: []changes.Change{{Kind: "Fixed", Body: "* Crash"}}}
	return lines(
		"# Changelog",
		"",
		"Intro.",
		"",
		AnchorMarker("1.0.0"),
		"",
		FormatReleaseSection("1.1.0", &data, notes),
		"",
		FormatReleaseSection("1.0.1", nil, "## 1.0.1\n\n* Typo"),
		"",
		"## 1.0.0",
		"",
		"* First",
		"",
		LinksBegin,
		"[1.1.0]: https://example.com/1.1.0",
		LinksEnd,
		"[1.0.0]: https://example.com/1.0.0",
		"",
	)
}

func TestStripMarkersKeepsTheNotesAndTheLinkDefinitionsWithTheirSpacing(t *testing.T) {
	stripped, err := StripMarkers(markedChangelog())
	want := Stripped{
		Text: lines(
			"# Changelog", "", "Intro.", "",
			"## 1.1.0", "", "### Fixed", "", "* Crash", "",
			"## 1.0.1", "", "* Typo", "",
			"## 1.0.0", "", "* First", "",
			"[1.1.0]: https://example.com/1.1.0",
			"[1.0.0]: https://example.com/1.0.0",
			"",
		),
		Markers:    7,
		DataBlocks: 1,
	}
	if err != nil || stripped != want {
		t.Errorf("StripMarkers = %+v, %v", stripped, err)
	}
}

func TestStripMarkersKeepsWindowsLineBreaks(t *testing.T) {
	unix, _ := StripMarkers(markedChangelog())
	windows, _ := StripMarkers(strings.ReplaceAll(markedChangelog(), "\n", "\r\n"))
	if windows.Text != strings.ReplaceAll(unix.Text, "\n", "\r\n") {
		t.Errorf("text = %q", windows.Text)
	}
}

func TestStripMarkersLeavesAChangelogWithoutMarkersAsItIs(t *testing.T) {
	plain := "# Changelog\n\n## 1.0.0\n\n* First\n"
	if stripped, err := StripMarkers(plain); err != nil || stripped != (Stripped{Text: plain}) {
		t.Errorf("StripMarkers = %+v, %v", stripped, err)
	}
}

func TestStripMarkersStripsMarkersThatDoNotPairUp(t *testing.T) {
	broken := lines("<!-- wlz:releases -->", "", "<!-- BEGIN wlz:release 1.0.0 -->", "## 1.0.0", "", "<!-- wlz:links -->", "")
	if _, problems := Parse(broken); len(problems) == 0 {
		t.Error("the broken changelog parsed")
	}
	if stripped, err := StripMarkers(broken); err != nil || stripped != (Stripped{Text: "## 1.0.0\n", Markers: 3}) {
		t.Errorf("StripMarkers = %+v, %v", stripped, err)
	}
}

func TestStripMarkersRefusesADataBlockWithoutItsClosingLine(t *testing.T) {
	_, err := StripMarkers(lines("## 1.0.0", "", "<!-- wlz:data date=2026-11-18", "Fixed: []"))
	if err == nil || err.Error() != "line 3: the data block lacks its closing --> line" {
		t.Errorf("StripMarkers = %v", err)
	}
}
