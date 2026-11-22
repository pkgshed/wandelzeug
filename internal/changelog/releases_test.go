package changelog

import (
	"reflect"
	"strings"
	"testing"

	"github.com/pkgshed/wandelzeug/internal/changes"
	"github.com/pkgshed/wandelzeug/internal/project"
	"github.com/pkgshed/wandelzeug/internal/versions"
	"github.com/pkgshed/wandelzeug/internal/yamlvalue"
)

func projectWith(t *testing.T, settings string) *project.Project {
	t.Helper()
	raw, err := yamlvalue.Parse(settings)
	if err != nil {
		t.Fatal(err)
	}
	p, err := project.New("/project", raw)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func release(t *testing.T, name string) Release {
	return Release{Name: name, Version: version(t, name)}
}

func change(kind, body string) changes.Change {
	return changes.Change{Kind: kind, Body: body}
}

func breakingChange(kind, body string) changes.Change {
	return changes.Change{Kind: kind, Breaking: true, Body: body}
}

func mustRender(t *testing.T, p *project.Project, values ReleaseValues, all []changes.Change) string {
	t.Helper()
	notes, err := RenderRelease(p, values, all)
	if err != nil {
		t.Fatal(err)
	}
	return notes
}

func TestTheDefaultLabelsBreakingChangesUnlessTheirKindAlwaysBreaks(t *testing.T) {
	p := projectWith(t, "")
	values := NewReleaseValues(p.Config, version(t, "2.0.0"), "2026-11-17", nil)
	all := []changes.Change{breakingChange("Removed", "* Old option"), breakingChange("Fixed", "* Strict parsing"), change("Fixed", "* Crash")}
	notes := mustRender(t, p, values, all)
	if !strings.Contains(notes, "### Removed\n\n* Old option\n") || !strings.Contains(notes, "### Fixed\n\n* **Breaking:** Strict parsing\n* Crash") {
		t.Errorf("notes =\n%s", notes)
	}
}

func TestAChangeFormatWithoutKindBreaksLabelsEveryBreakingChange(t *testing.T) {
	p := projectWith(t, "changeFormat: '{{marker}}{{#breaking}}**Breaking:** {{/breaking}}{{text}}'")
	values := NewReleaseValues(p.Config, version(t, "2.0.0"), "2026-11-17", nil)
	all := []changes.Change{breakingChange("Removed", "* Old option"), breakingChange("Fixed", "* Strict parsing"), change("Fixed", "* Crash")}
	notes := mustRender(t, p, values, all)
	if !strings.Contains(notes, "### Removed\n\n* **Breaking:** Old option\n") || !strings.Contains(notes, "* **Breaking:** Strict parsing\n* Crash") {
		t.Errorf("notes =\n%s", notes)
	}
}

func TestTheDefaultReleaseLayout(t *testing.T) {
	p := projectWith(t, "repositoryUrl: https://example.com/o/r")
	values := NewReleaseValues(p.Config, version(t, "1.2.0"), "2026-11-17", []Release{release(t, "1.1.0")})
	all := []changes.Change{change("Added", "* One\n* Two"), change("Fixed", "A paragraph\nover two lines")}
	want := strings.Join([]string{
		"## [`1.2.0`] (2026-11-17)",
		"",
		"### Added",
		"",
		"* One",
		"* Two",
		"",
		"### Fixed",
		"",
		"A paragraph",
		"over two lines",
	}, "\n")
	if notes := mustRender(t, p, values, all); notes != want {
		t.Errorf("notes =\n%s\nwant\n%s", notes, want)
	}
}

func TestAutoBumpsFollowTheBumpStrategy(t *testing.T) {
	breaking := []changes.Change{change("Fixed", "* Crash"), breakingChange("Changed", "* Format")}
	added := []changes.Change{change("Fixed", "* Crash"), change("Added", "* Option")}
	tests := []struct {
		strategy string
		releases []Release
		changes  []changes.Change
		want     versions.Bump
	}{
		{"minor-capped", []Release{release(t, "0.3.0")}, breaking, versions.Minor},
		{"minor-capped", nil, breaking, versions.Minor},
		{"minor-capped", []Release{release(t, "0.3.0")}, added, versions.Minor},
		{"shifted", []Release{release(t, "0.3.0")}, breaking, versions.Minor},
		{"shifted", []Release{release(t, "0.3.0")}, added, versions.Patch},
		{"literal", []Release{release(t, "0.3.0")}, breaking, versions.Major},
		{"minor-capped", []Release{release(t, "1.2.0"), release(t, "0.9.0")}, breaking, versions.Major},
		{"shifted", []Release{release(t, "1.2.0")}, added, versions.Minor},
	}
	for _, test := range tests {
		p := projectWith(t, "bumpStrategy: "+test.strategy)
		got, err := AutoReleaseBump(test.releases, test.changes, p.Config)
		if err != nil || got != test.want {
			t.Errorf("%s after %+v = %s, %v, want %s", test.strategy, test.releases, got, err, test.want)
		}
	}
}

func TestAutoBumpPicksTheMostSignificantBump(t *testing.T) {
	kinds := projectWith(t, "").Config.Kinds
	if bump, _ := AutoBump([]changes.Change{change("Fixed", "* A"), change("Added", "* B")}, kinds); bump != versions.Minor {
		t.Errorf("bump = %s", bump)
	}
	if bump, _ := AutoBump([]changes.Change{change("Fixed", "* A")}, kinds); bump != versions.Patch {
		t.Errorf("bump = %s", bump)
	}
	if bump, _ := AutoBump([]changes.Change{change("Added", "* A"), breakingChange("Fixed", "* B")}, kinds); bump != versions.Major {
		t.Errorf("bump = %s", bump)
	}

	noted := projectWith(t, "kinds: [{label: Noted, breaking: ask}]").Config.Kinds
	if _, err := AutoBump([]changes.Change{change("Noted", "* A")}, noted); err == nil || err.Error() != "auto bump: no unreleased change has a kind with a bump" {
		t.Errorf("AutoBump = %v", err)
	}
	if bump, _ := AutoBump([]changes.Change{breakingChange("Noted", "* A")}, noted); bump != versions.Major {
		t.Errorf("bump = %s", bump)
	}
	if _, err := AutoBump(nil, kinds); err == nil || err.Error() != "auto bump: no unreleased changes" {
		t.Errorf("AutoBump of none = %v", err)
	}
}

func TestNextVersionSkipsPrereleasesAndStartsFromZero(t *testing.T) {
	if got := NextVersion(nil, versions.Minor).Format("v"); got != "v0.1.0" {
		t.Errorf("first = %s", got)
	}
	releases := []Release{release(t, "v2.0.0-rc.1"), release(t, "v1.4.0")}
	if got := NextVersion(releases, versions.Patch).Format("v"); got != "v1.4.1" {
		t.Errorf("next = %s", got)
	}
}

func TestPreviousReleaseIsTheHighestBelow(t *testing.T) {
	releases := []Release{release(t, "1.5.0"), release(t, "1.4.2"), release(t, "1.4.1")}
	tests := map[string]string{"1.6.0": "1.5.0", "1.4.3": "1.4.2", "2.0.0-rc.1": "1.5.0", "1.0.0": ""}
	for next, want := range tests {
		previous, _ := PreviousRelease(releases, version(t, next))
		if previous.Name != want {
			t.Errorf("before %s = %q, want %q", next, previous.Name, want)
		}
	}
}

func TestNamesAndTagsCarryTheirOwnPrefixes(t *testing.T) {
	settings := projectWith(t, "versionPrefix: ''\ntagPrefix: v").Config
	releases := []Release{release(t, "1.5.0"), release(t, "1.4.2")}
	got := NewReleaseValues(settings, version(t, "1.4.3"), "2026-11-17", releases)
	want := ReleaseValues{Version: "1.4.3", Date: "2026-11-17", Tag: "v1.4.3", PreviousVersion: "1.4.2", PreviousTag: "v1.4.2"}
	if got != want {
		t.Errorf("values = %+v", got)
	}
	first := NewReleaseValues(settings, version(t, "0.1.0"), "2026-11-17", nil).View()
	if first["previousVersion"] != nil || first["previousTag"] != nil {
		t.Errorf("first release view = %+v", first)
	}
}

var linkValues = ReleaseValues{Version: "1.1.2", Date: "2024-09-27", Tag: "v1.1.2", PreviousVersion: "1.1.1", PreviousTag: "v1.1.1"}

func TestTheDefaultLinkComparesWithThePreviousTag(t *testing.T) {
	link, on := RenderLink(projectWith(t, "repositoryUrl: https://codeberg.org/o/r/"), linkValues)
	if !on || link != "[`1.1.2`]: https://codeberg.org/o/r/compare/v1.1.1...v1.1.2" {
		t.Errorf("link = %q, %v", link, on)
	}
	first := linkValues
	first.PreviousVersion, first.PreviousTag = "", ""
	link, _ = RenderLink(projectWith(t, "repositoryUrl: https://codeberg.org/o/r"), first)
	if link != "[`1.1.2`]: https://codeberg.org/o/r/releases/tag/v1.1.2" {
		t.Errorf("first link = %q", link)
	}
}

func TestLinksAreOffWithoutARepositoryOrALinkFormat(t *testing.T) {
	for _, settings := range []string{"", "repositoryUrl: https://x.invalid\nlinkFormat: ''"} {
		if link, on := RenderLink(projectWith(t, settings), linkValues); on {
			t.Errorf("with %q: link = %q", settings, link)
		}
	}
}

func TestALinkFormatWithItsOwnAddressWorksWithoutARepositoryURL(t *testing.T) {
	link, on := RenderLink(projectWith(t, "linkFormat: '[`{{version}}`]: https://example.invalid/tags/{{tag}}'"), linkValues)
	if !on || link != "[`1.1.2`]: https://example.invalid/tags/v1.1.2" {
		t.Errorf("link = %q, %v", link, on)
	}
}

func TestParseTargetReadsBumpsAndVersions(t *testing.T) {
	if target, ok := ParseTarget("auto"); !ok || target.Bump != Auto {
		t.Errorf("auto = %+v", target)
	}
	if target, ok := ParseTarget("v1.4.0"); !ok || target.Bump != "" || target.Version.String() != "1.4.0" {
		t.Errorf("v1.4.0 = %+v", target)
	}
	if _, ok := ParseTarget("latest"); ok {
		t.Error("latest parsed")
	}
}

func TestInKindOrderKeepsTheOrderWithinEachKind(t *testing.T) {
	kinds := projectWith(t, "").Config.Kinds
	all := []changes.Change{change("Fixed", "* 1"), change("Gone", "* 2"), change("Added", "* 3"), change("fixed", "* 4")}
	var bodies []string
	for _, ordered := range InKindOrder(all, kinds) {
		bodies = append(bodies, ordered.Body)
	}
	if want := []string{"* 3", "* 1", "* 4", "* 2"}; !reflect.DeepEqual(bodies, want) {
		t.Errorf("bodies = %q", bodies)
	}
}
