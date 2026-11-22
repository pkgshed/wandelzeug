package changelog

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/pkgshed/wandelzeug/internal/changes"
	"github.com/pkgshed/wandelzeug/internal/config"
)

var importKinds = config.Default().Kinds

func imported(t *testing.T, changelogLines []string) ImportPlan {
	t.Helper()
	return PlanImport(document(t, strings.Join(changelogLines, "\n")), importKinds)
}

var (
	release120 = []string{"## [1.2.0] - 2025-04-01", "", "### Added", "", "- Support for TOML config", "  with a second line", "", "### Fixed", "", "- Crash"}
	release110 = []string{"## [1.1.0] - 2025-03-01", "", "### Misc", "", "- Tidied up"}
	release100 = []string{"## [1.0.0] - 2025-01-01", "", "### Added", "", "- First"}

	legacyDefinitions = []string{
		"[1.2.0]: https://example.com/compare/v1.1.0...v1.2.0",
		"[1.1.0]: https://example.com/compare/v1.0.0...v1.1.0",
		"[1.0.0]: https://example.com/releases/tag/v1.0.0",
	}
)

// onboarded is a changelog that init onboarded, with the given releases
// from before wandelzeug.
func onboarded(releases ...[]string) []string {
	result := []string{"# Changelog", "", AnchorMarker("1.2.0"), ""}
	for _, release := range releases {
		result = append(result, release...)
		result = append(result, "")
	}
	result = append(result, "[unreleased]: https://example.com/compare/v1.2.0...HEAD", LinksBegin, LinksEnd)
	result = append(result, legacyDefinitions...)
	return append(result, "")
}

func names(releases []Release) []string {
	var result []string
	for _, release := range releases {
		result = append(result, release.Name)
	}
	return result
}

func TestReleasesFromBeforeWandelzeugGetDataBlocksAndKeepTheirNotes(t *testing.T) {
	plan := imported(t, onboarded(release120, release100))
	if got := names(plan.Converted); !reflect.DeepEqual(got, []string{"1.2.0", "1.0.0"}) {
		t.Errorf("converted = %q", got)
	}
	if plan.Stop != nil || plan.BaselineAfter != nil {
		t.Errorf("stop = %+v, baseline = %+v", plan.Stop, plan.BaselineAfter)
	}

	parsed := document(t, plan.Content)
	if parsed.Baseline != nil {
		t.Errorf("baseline = %+v", parsed.Baseline)
	}
	newest, oldest := parsed.Releases[0], parsed.Releases[1]
	if newest.Data.Date != "2025-04-01" {
		t.Errorf("date = %s", newest.Data.Date)
	}
	wantChanges := []changes.Change{
		{Kind: "Added", Body: "- Support for TOML config\n  with a second line"},
		{Kind: "Fixed", Body: "- Crash"},
	}
	if !reflect.DeepEqual(newest.Data.Changes, wantChanges) {
		t.Errorf("changes = %+v", newest.Data.Changes)
	}
	for _, section := range []ReleaseSection{newest, oldest} {
		if HashNotes(parsed.CurrentNotes(section)) != section.Data.Hash {
			t.Errorf("the hash of %s does not cover its notes", section.Name)
		}
	}
	if notes := parsed.CurrentNotes(oldest); notes != strings.Join(release100, "\n") {
		t.Errorf("notes = %q", notes)
	}
}

func TestTheDataBlockGroupsKindsInTheConfiguredOrder(t *testing.T) {
	fixedFirst := []string{"## [1.2.0] - 2025-04-01", "", "### Fixed", "", "- Crash", "", "### Added", "", "- Feature"}
	plan := imported(t, onboarded(fixedFirst))
	if !strings.Contains(plan.Content, "\nAdded:\n  - body: \"- Feature\"\nFixed:\n  - body: \"- Crash\"\n-->") {
		t.Errorf("content =\n%s", plan.Content)
	}
}

func TestTheLinkDefinitionsOfImportedReleasesMoveInsideTheMarkers(t *testing.T) {
	plan := imported(t, onboarded(release120, release100))
	want := strings.Join([]string{
		"[unreleased]: https://example.com/compare/v1.2.0...HEAD",
		LinksBegin,
		"[1.2.0]: https://example.com/compare/v1.1.0...v1.2.0",
		"[1.0.0]: https://example.com/releases/tag/v1.0.0",
		LinksEnd,
		"[1.1.0]: https://example.com/compare/v1.0.0...v1.1.0",
		"",
	}, "\n")
	if plan.MovedLinks != 2 || !strings.HasSuffix(plan.Content, want) {
		t.Errorf("moved = %d, content =\n%s", plan.MovedLinks, plan.Content)
	}
}

func TestTheFirstReleaseThatDoesNotFitStopsTheImportAndBecomesTheBaseline(t *testing.T) {
	plan := imported(t, onboarded(release120, release110, release100))
	if got := names(plan.Converted); !reflect.DeepEqual(got, []string{"1.2.0"}) {
		t.Errorf("converted = %q", got)
	}
	if plan.Stop == nil || plan.Stop.Release.Name != "1.1.0" || plan.Stop.Reason != `its section "Misc" matches no configured kind` || !plan.Stop.Legacy {
		t.Fatalf("stop = %+v", plan.Stop)
	}
	if plan.BaselineAfter == nil || plan.BaselineAfter.Name != "1.1.0" {
		t.Errorf("baseline = %+v", plan.BaselineAfter)
	}
	if line := strings.Split(plan.Content, "\n")[plan.Stop.Line]; line != "## [1.1.0] - 2025-03-01" {
		t.Errorf("line of the stop = %q", line)
	}
	parsed := document(t, plan.Content)
	if parsed.Baseline.Name != "1.1.0" || !reflect.DeepEqual(names(parsed.KnownReleases()), []string{"1.2.0", "1.1.0"}) {
		t.Errorf("parsed = %+v", parsed)
	}
}

func TestReleasesThatDoNotFit(t *testing.T) {
	tests := []struct {
		release []string
		reason  string
	}{
		{[]string{"## [1.2.0]", "", "### Added", "", "- x"}, "its heading names no date as YYYY-MM-DD"},
		{[]string{"## [1.2.0] - 2025-04-01 [YANKED]", "", "### Added", "", "- x"}, "its heading marks it as yanked, which a data block cannot record"},
		{[]string{"## [1.2.0] - 2025-04-01", "", "A summary.", "", "### Added", "", "- x"}, "it holds a paragraph before its first kind heading, which a data block cannot record"},
		{[]string{"## [1.2.0] - 2025-04-01", "", "### Added", "", "- x", "", "More."}, `it holds a paragraph under "Added", which a data block cannot record`},
		{[]string{"## [1.2.0] - 2025-04-01", "", "### Added", "", "```", "code", "```"}, `it holds a code block under "Added", which a data block cannot record`},
		{[]string{"## [1.2.0] - 2025-04-01", "", "- x"}, "it has a list before its first kind heading"},
		{[]string{"## [1.2.0] - 2025-04-01", "", "### Added"}, "it lists no changes"},
	}
	for _, test := range tests {
		plan := imported(t, onboarded(test.release))
		if plan.Stop == nil || plan.Stop.Reason != test.reason {
			t.Errorf("%q: stop = %+v, want %q", test.release, plan.Stop, test.reason)
		}
	}
}

func marked(name string, notes []string) []string {
	result := []string{BeginMarker(name)}
	result = append(result, notes...)
	return append(result, EndMarker(name))
}

var markedNotes = []string{"## [`0.1.0`] (2026-11-17)", "", "### Added", "", "* Feature"}

func TestAMarkedReleaseWithoutADataBlockGetsOne(t *testing.T) {
	changelogLines := append([]string{AnchorMarker(""), ""}, marked("0.1.0", markedNotes)...)
	plan := imported(t, append(changelogLines, ""))
	if got := names(plan.Converted); !reflect.DeepEqual(got, []string{"0.1.0"}) {
		t.Errorf("converted = %q", got)
	}
	parsed := document(t, plan.Content)
	section := parsed.Releases[0]
	if !reflect.DeepEqual(section.Data.Changes, []changes.Change{{Kind: "Added", Body: "* Feature"}}) {
		t.Errorf("changes = %+v", section.Data.Changes)
	}
	if notes := parsed.CurrentNotes(section); notes != strings.Join(markedNotes, "\n") {
		t.Errorf("notes = %q", notes)
	}
}

func TestADataBlockFollowsTheNotesAfterExactlyOneBlankLine(t *testing.T) {
	for _, ending := range [][]string{nil, {""}} {
		notes := append(slices.Clone(markedNotes), ending...)
		changelogLines := append([]string{AnchorMarker(""), ""}, marked("0.1.0", notes)...)
		plan := imported(t, append(changelogLines, ""))
		if !strings.Contains(plan.Content, "* Feature\n\n<!-- wlz:data date=") {
			t.Errorf("content =\n%s", plan.Content)
		}
	}
}

func TestAMarkedReleaseThatDoesNotFitStopsBeforeTheOlderReleases(t *testing.T) {
	changelogLines := []string{AnchorMarker("1.2.0"), ""}
	changelogLines = append(changelogLines, marked("2.0.0", []string{"## 2.0.0", "", "### Added", "", "* Feature"})...)
	changelogLines = append(changelogLines, "")
	changelogLines = append(changelogLines, release120...)
	plan := imported(t, append(changelogLines, ""))
	if len(plan.Converted) != 0 {
		t.Errorf("converted = %q", names(plan.Converted))
	}
	if plan.Stop == nil || plan.Stop.Release.Name != "2.0.0" || plan.Stop.Reason != "its heading names no date as YYYY-MM-DD" || plan.Stop.Legacy {
		t.Errorf("stop = %+v", plan.Stop)
	}
	if plan.BaselineAfter == nil || plan.BaselineAfter.Name != "1.2.0" {
		t.Errorf("baseline = %+v", plan.BaselineAfter)
	}
}

func TestWithoutLinkMarkersTheLinkDefinitionsStayWhereTheyAre(t *testing.T) {
	changelogLines := append([]string{AnchorMarker("1.0.0"), ""}, release100...)
	plan := imported(t, append(changelogLines, "", "[1.0.0]: https://example.com/releases/tag/v1.0.0", ""))
	if plan.MovedLinks != 0 || plan.UnmovedLinks != 1 {
		t.Errorf("moved = %d, unmoved = %d", plan.MovedLinks, plan.UnmovedLinks)
	}
	if !strings.HasSuffix(plan.Content, "<!-- END wlz:release 1.0.0 -->\n\n[1.0.0]: https://example.com/releases/tag/v1.0.0\n") {
		t.Errorf("content =\n%s", plan.Content)
	}
}
