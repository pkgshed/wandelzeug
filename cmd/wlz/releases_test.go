package main

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/pkgshed/wandelzeug/internal/changelog"
	"github.com/pkgshed/wandelzeug/internal/jsontext"
)

func TestBatchLabelsABreakingChangeAndRecordsItInTheDataBlock(t *testing.T) {
	w := newWorkspace(t)
	w.write("CHANGELOG.md", "# History\n\n## [1.2.0]\n")
	w.mustRun("init")
	w.mustRun("new", "-k", "Fixed", "--breaking", "-b", "* Strict parsing")
	w.mustRun("new", "-k", "Fixed", "--no-breaking", "-b", "* Crash")
	w.mustRun("new", "-k", "Removed", "-b", "* Old option")
	w.mustRun("batch", "auto", "--date", "2026-11-17")

	text := w.read("CHANGELOG.md")
	notes := strings.Join([]string{"## [2.0.0] (2026-11-17)", "", "### Removed", "", "* Old option", "", "### Fixed", "", "* **Breaking:** Strict parsing", "* Crash", ""}, "\n")
	data := strings.Join([]string{"Removed:", "  - breaking: true", `    body: "* Old option"`, "Fixed:", "  - breaking: true", `    body: "* Strict parsing"`, `  - body: "* Crash"`}, "\n")
	if !strings.Contains(text, notes) || !strings.Contains(text, data) {
		t.Errorf("changelog =\n%s", text)
	}
	w.mustRun("render")
	if after := w.read("CHANGELOG.md"); after != text {
		t.Errorf("render changed the changelog:\n%s", after)
	}
}

func TestAnExplicitBumpBelowTheFloorFailsWithStatus6(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	w.write("CHANGELOG.md", strings.Replace(w.read("CHANGELOG.md"), "<!-- wlz:releases -->", "<!-- wlz:releases baseline=1.2.0 -->", 1))
	w.mustRun("new", "-k", "Added", "-b", "* Feature")

	got := w.run("batch", "patch", "--date", "2026-11-17")
	want := "wlz: error: batch: the bump patch is below minor, which .changes/unreleased/001-<id>-added-feature.md needs as a change of kind \"Added\"\n" +
		"  help: leave the bump out for the bump that the changes need, or pass --force to apply the bump anyway\n"
	if got.status != 6 || masked(got.stderr) != want {
		t.Errorf("batch patch = %d, stderr %q, want 6 and %q", got.status, got.stderr, want)
	}
	if strings.Contains(w.read("CHANGELOG.md"), "1.2.1") {
		t.Error("the failed batch wrote the changelog")
	}
	assertResult(t, w.run("batch", "major", "--date", "2026-11-17", "--dry-run", "--keep"), 0, w.mustRun("batch", "2.0.0", "--date", "2026-11-17", "--dry-run").stdout)
}

func TestTheFloorFollowsTheBumpStrategyBelow100(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	w.mustRun("new", "-k", "Changed", "--breaking", "-b", "* New format")

	// With minor-capped, a breaking change before 1.0.0 needs a minor bump.
	assertFails(t, w.run("batch", "patch", "--dry-run"), 6, "which .changes/unreleased/")
	assertFails(t, w.run("batch", "patch", "--dry-run"), 6, "as a breaking change")
	w.mustRun("batch", "minor", "--dry-run")
}

func TestAReleaseIsDatedTodayInUTC(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	w.mustRun("new", "-k", "Added", "-b", "* Feature")
	// 23:30 west of Greenwich is the next day in UTC.
	w.now = time.Date(2026, 11, 17, 23, 30, 0, 0, time.FixedZone("UTC-5", -5*60*60))

	got := w.mustRun("batch", "minor", "--dry-run")
	if !strings.Contains(got.stdout, "## [0.1.0] (2026-11-18)") {
		t.Errorf("batch --dry-run = %q, want the date 2026-11-18", got.stdout)
	}
}

func TestBatchDryRunPrintsTheReleaseAndKeepsTheChanges(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init", "--repository", "https://codeberg.org/o/r/")
	w.mustRun("new", "-k", "Added", "-b", "* Feature")

	notes := "## [0.1.0] (2026-11-17)\n\n### Added\n\n* Feature"
	want := strings.Join([]string{
		"<!-- BEGIN wlz:release 0.1.0 -->",
		"## [0.1.0] (2026-11-17)",
		"",
		"### Added",
		"",
		"* Feature",
		"",
		"<!-- wlz:data date=2026-11-17 hash=" + string(changelog.HashNotes(notes)),
		"Added:",
		`  - body: "* Feature"`,
		"-->",
		"<!-- END wlz:release 0.1.0 -->",
		"",
		"[0.1.0]: https://codeberg.org/o/r/releases/tag/v0.1.0",
		"",
	}, "\n")
	assertResult(t, w.run("batch", "minor", "--dry-run"), 0, want)
	if strings.Contains(w.read("CHANGELOG.md"), "0.1.0") || len(w.unreleasedFiles()) != 2 {
		t.Error("the dry run changed something")
	}
}

func TestBatchUpdatesTheFilesOfTheReplacements(t *testing.T) {
	w := newWorkspace(t)
	w.projectWithPackageVersion()
	w.mustRun("new", "-k", "Added", "-b", "* Feature")
	assertResult(t, w.run("batch", "minor"), 0, "updated CHANGELOG.md from 1 change\nupdated package.json\n")
	if got := w.read("package.json"); got != packageJSON("0.1.0") {
		t.Errorf("package.json = %q", got)
	}
}

func TestBatchChangesNothingWhenAReplacementFindsNoMatch(t *testing.T) {
	w := newWorkspace(t)
	w.projectWithPackageVersion()
	w.write("package.json", "{}\n")
	w.mustRun("new", "-k", "Added", "-b", "* Feature")
	assertFails(t, w.run("batch", "minor"), 1, "replace in package.json: replacements[0].find: no match")
	if strings.Contains(w.read("CHANGELOG.md"), "0.1.0") || len(w.unreleasedFiles()) != 2 {
		t.Error("batch changed something")
	}
}

func TestBatchKeepLeavesTheChangeFiles(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	w.mustRun("new", "-k", "Added", "-b", "* Feature")
	w.mustRun("batch", "minor", "--keep")
	if len(w.unreleasedFiles()) != 2 || !strings.Contains(w.read("CHANGELOG.md"), "0.1.0") {
		t.Error("batch --keep removed the change or added no release")
	}
}

// projectWithReleases has init set up a project with links, and releases
// 0.1.0 and 0.1.1.
func (w *workspace) projectWithReleases() {
	w.mustRun("init", "--repository", "https://codeberg.org/o/r")
	w.mustRun("new", "-k", "Added", "-b", "* Feature", "-m", "pr=42")
	w.mustRun("batch", "minor", "--date", "2026-11-17")
	w.mustRun("new", "-k", "Fixed", "--no-breaking", "-b", "* Crash")
	w.mustRun("batch", "patch", "--date", "2026-11-18")
}

// setSetting replaces the line of a setting in the configuration.
func (w *workspace) setSetting(key, value string) {
	line := regexp.MustCompile(`(?m)^` + key + `: .*$`)
	config := w.read(".changes/wandelzeug.yaml")
	w.write(".changes/wandelzeug.yaml", line.ReplaceAllLiteralString(config, key+": "+jsontext.Quote(value)))
}

func (w *workspace) changeTemplates() {
	w.setSetting("changeFormat", "{{body}}{{#pr}} (#{{pr}}){{/pr}}")
	w.setSetting("linkFormat", "[`{{version}}`]: {{repositoryUrl}}/releases/tag/{{tag}}")
}

func TestRenderRendersPastReleasesAndTheirLinksWithNewTemplates(t *testing.T) {
	w := newWorkspace(t)
	w.projectWithReleases()
	w.changeTemplates()

	before := w.read("CHANGELOG.md")
	dryRun := w.mustRun("render", "--dry-run")
	if !strings.Contains(dryRun.stdout, "\n* Feature (#42)\n") || w.read("CHANGELOG.md") != before {
		t.Errorf("dry run = %q", dryRun.stdout)
	}

	assertResult(t, w.run("render"), 0, "rendered 2 releases in CHANGELOG.md\n")
	text := w.read("CHANGELOG.md")
	if !strings.Contains(text, "\n* Feature (#42)\n") || !strings.Contains(text, "\n[`0.1.1`]: https://codeberg.org/o/r/releases/tag/v0.1.1\n") {
		t.Errorf("changelog =\n%s", text)
	}
	w.mustRun("check")
}

func TestAHandEditStopsRenderUntilForceRendersOverIt(t *testing.T) {
	w := newWorkspace(t)
	w.projectWithReleases()
	w.write("CHANGELOG.md", strings.Replace(w.read("CHANGELOG.md"), "\n* Crash\n", "\n* Crash, by hand\n", 1))
	edited := w.read("CHANGELOG.md")
	const problem = "release 0.1.1 was edited by hand since wandelzeug rendered it"

	assertFails(t, w.run("check"), 1, problem)
	refused := w.run("render")
	want := "wlz: error: render: 1 problem\n" +
		"  CHANGELOG.md: line 9: " + problem + "\n" +
		"  help: to keep a hand edit, put it into the data block of the release, then pass --force to render over the edited notes\n"
	if refused.status != 1 || refused.stderr != want {
		t.Errorf("render = %d, stderr %q, want 1 and %q", refused.status, refused.stderr, want)
	}
	if w.read("CHANGELOG.md") != edited {
		t.Error("the refused render changed the changelog")
	}

	w.mustRun("render", "--force")
	if strings.Contains(w.read("CHANGELOG.md"), "by hand") {
		t.Error("the hand edit stays")
	}
	w.mustRun("check")
}

func TestAKindThatTheConfigurationLacksStopsRenderAndCheck(t *testing.T) {
	w := newWorkspace(t)
	w.projectWithReleases()
	w.editConfig("  - label: Fixed", "  - label: Repaired")
	const problem = `release 0.1.1 has changes of kind "Fixed", which the configuration lacks`
	assertFails(t, w.run("render", "--force"), 1, problem)
	assertFails(t, w.run("check"), 1, problem)
}

func TestReleaseDataOffLeavesTheDataBlockOutUntilAnImport(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	w.editConfig("releaseData: true", "releaseData: false")
	w.mustRun("new", "-k", "Added", "-b", "* Feature")
	w.mustRun("batch", "minor", "--date", "2026-11-17")
	if strings.Contains(w.read("CHANGELOG.md"), "<!-- wlz:data") {
		t.Error("a data block despite releaseData: false")
	}

	assertFails(t, w.run("import"), 1, "wlz: error: import: releaseData is off in .changes/wandelzeug.yaml, turn it on to give releases data blocks\n")
	w.editConfig("releaseData: false", "releaseData: true")
	assertResult(t, w.run("import"), 0, "imported 1 release: 0.1.0\n")
	if !strings.Contains(w.read("CHANGELOG.md"), "* Feature\n\n<!-- wlz:data date=2026-11-17 hash=") {
		t.Errorf("changelog =\n%s", w.read("CHANGELOG.md"))
	}
	w.mustRun("check")
}

func TestHashesWithThePaddingOfVersion021StayValidUntilRenderShortensThem(t *testing.T) {
	w := newWorkspace(t)
	w.projectWithReleases()
	padded := regexp.MustCompile(`(?m)hash=(h1:[A-Za-z0-9+/]{22})$`).ReplaceAllString(w.read("CHANGELOG.md"), "hash=$1==")
	w.write("CHANGELOG.md", padded)

	w.mustRun("check")
	w.mustRun("render")
	if regexp.MustCompile(`hash=h1:\S*=`).MatchString(w.read("CHANGELOG.md")) {
		t.Error("render kept the padding")
	}
}

func TestAnEmptyRepositoryURLKeepsTheLinkDefinitions(t *testing.T) {
	w := newWorkspace(t)
	w.projectWithReleases()
	w.setSetting("repositoryUrl", "")
	before := w.read("CHANGELOG.md")
	assertResult(t, w.run("render"), 0, "rendered 2 releases in CHANGELOG.md\nkept the link definitions as they are, because repositoryUrl is empty\n")
	if w.read("CHANGELOG.md") != before {
		t.Error("render changed the changelog")
	}
}

func TestReleasesWithoutADataBlockAndTheLinksStayAsTheyAre(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init", "--repository", "https://codeberg.org/o/r")
	legacy := "<!-- BEGIN wlz:release 0.1.0 -->\n## 0.1.0 by hand\n<!-- END wlz:release 0.1.0 -->"
	text := strings.Replace(w.read("CHANGELOG.md"), "<!-- wlz:releases -->\n", "<!-- wlz:releases -->\n\n"+legacy+"\n", 1)
	w.write("CHANGELOG.md", strings.Replace(text, "<!-- BEGIN wlz:links -->\n", "<!-- BEGIN wlz:links -->\n[`0.1.0`]: old\n", 1))
	w.mustRun("new", "-k", "Added", "-b", "* Feature", "-m", "pr=42")
	w.mustRun("batch", "minor", "--date", "2026-11-17")
	w.changeTemplates()

	assertResult(t, w.run("render"), 0, "rendered 1 release in CHANGELOG.md\nkept 1 release without a data block and the link definitions as they are\n")
	text = w.read("CHANGELOG.md")
	for _, part := range []string{legacy + "\n", "\n* Feature (#42)\n", "<!-- BEGIN wlz:links -->\n[0.2.0]: https://codeberg.org/o/r/compare/v0.1.0...v0.2.0\n[`0.1.0`]: old\n"} {
		if !strings.Contains(text, part) {
			t.Errorf("the changelog lacks %q:\n%s", part, text)
		}
	}
}

// projectWithLinks has init set up a project whose issues and pull
// requests link.
func (w *workspace) projectWithLinks() {
	w.mustRun("init", "--repository", "https://github.com/o/r")
	w.editConfig("extraFields: []", strings.Join([]string{
		"extraFields:",
		"  - key: issue",
		`    pattern: 'FOO-\d{1,9}'`,
		`    url: "https://jira.corp.com/browse/{{issue}}"`,
		"  - key: pr",
		"    type: int",
		`    label: "#{{pr}}"`,
		`    url: "{{repositoryUrl}}/pull/{{pr}}"`,
	}, "\n"))
	w.setSetting("changeFormat", "{{marker}}{{#issue}}[{{issue}}] {{/issue}}{{text}}{{#pr}} ([#{{pr}}]){{/pr}}")
}

func TestBatchAddsTheDefinitionsThatTheChangelogLacksAndRenderKeepsThem(t *testing.T) {
	w := newWorkspace(t)
	w.projectWithLinks()
	w.mustRun("new", "-k", "Added", "-b", "* Thing", "-m", "issue=FOO-1234")
	w.mustRun("new", "-k", "Fixed", "--no-breaking", "-b", "* Fixes [FOO-1]", "-m", "pr=42")
	w.mustRun("batch", "minor", "--date", "2026-11-17")
	w.mustRun("new", "-k", "Fixed", "--no-breaking", "-b", "* Fixes [FOO-1] and [FOO-9]")
	w.mustRun("batch", "patch", "--date", "2026-11-18")

	text := w.read("CHANGELOG.md")
	links := strings.Join([]string{
		"<!-- BEGIN wlz:links -->",
		"[0.1.1]: https://github.com/o/r/compare/v0.1.0...v0.1.1",
		"[FOO-9]: https://jira.corp.com/browse/FOO-9",
		"[0.1.0]: https://github.com/o/r/releases/tag/v0.1.0",
		"[FOO-1234]: https://jira.corp.com/browse/FOO-1234",
		"[FOO-1]: https://jira.corp.com/browse/FOO-1",
		"[#42]: https://github.com/o/r/pull/42",
		"<!-- END wlz:links -->",
	}, "\n")
	for _, part := range []string{"* [FOO-1234] Thing\n", "* Fixes [FOO-1] ([#42])\n", links} {
		if !strings.Contains(text, part) {
			t.Errorf("the changelog lacks %q:\n%s", part, text)
		}
	}
	w.mustRun("render")
	if w.read("CHANGELOG.md") != text {
		t.Errorf("render changed the changelog:\n%s", w.read("CHANGELOG.md"))
	}
}

func TestShowAppendsTheDefinitionsThatItsNotesUseTheReleaseLinkFirst(t *testing.T) {
	w := newWorkspace(t)
	w.projectWithLinks()
	w.mustRun("new", "-k", "Fixed", "--no-breaking", "-b", "* Fixes [FOO-1]", "-m", "pr=42")
	w.mustRun("batch", "minor", "--date", "2026-11-17")
	want := strings.Join([]string{
		"## [0.1.0] (2026-11-17)",
		"",
		"### Fixed",
		"",
		"* Fixes [FOO-1] ([#42])",
		"",
		"[0.1.0]: https://github.com/o/r/releases/tag/v0.1.0",
		"[FOO-1]: https://jira.corp.com/browse/FOO-1",
		"[#42]: https://github.com/o/r/pull/42",
		"",
	}, "\n")
	assertResult(t, w.run("show", "0.1.0"), 0, want)
}

const history = `# Changelog

## [1.1.0] - 2025-03-01

### Misc

- Tidied up

## [1.0.0] - 2025-01-01

### Added

- First release

[1.1.0]: https://example.com/compare/v1.0.0...v1.1.0
[1.0.0]: https://example.com/releases/tag/v1.0.0
`

func TestInitImportExplainsWhereItStoppedAndWhatToDoNext(t *testing.T) {
	w := newWorkspace(t)
	w.write("CHANGELOG.md", strings.Replace(history, "## [1.1.0]", "## [1.2.0] - 2025-04-01\n\n### Fixed\n\n- Crash\n\n## [1.1.0]", 1))
	got := w.mustRun("init", "--import")

	line := 0
	for index, text := range strings.Split(w.read("CHANGELOG.md"), "\n") {
		if text == "## [1.1.0] - 2025-03-01" {
			line = index + 1
		}
	}
	want := strings.Join([]string{
		"imported 1 release: 1.2.0",
		"stopped at release 1.1.0 on line " + strconv.Itoa(line) + `: its section "Misc" matches no configured kind`,
		"1.1.0 is now the baseline, and it and the releases below it stay as they are",
		`to import them too, change what stopped the import and run "wlz import" again`,
		"",
	}, "\n")
	if !strings.HasSuffix(got.stdout, want) {
		t.Errorf("stdout = %q, want the end %q", got.stdout, want)
	}
	assertResult(t, w.run("latest"), 0, "1.2.0\n")
}

func TestImportConvertsTheRestAfterAFixAndThenFindsNothing(t *testing.T) {
	w := newWorkspace(t)
	w.write("CHANGELOG.md", history)
	w.mustRun("init", "--import")
	w.write("CHANGELOG.md", strings.Replace(w.read("CHANGELOG.md"), "### Misc", "### Changed", 1))

	want := "imported 2 releases: 1.1.0, 1.0.0\nmoved 2 link definitions inside the wlz:links markers\nremoved the baseline, because every release has a data block now\n"
	assertResult(t, w.run("import"), 0, want)
	w.mustRun("check")
	assertResult(t, w.run("import"), 0, "found no releases without a data block\n")
}

func TestInitWithoutImportKeepsTheHistoryAsItIs(t *testing.T) {
	w := newWorkspace(t)
	w.write("CHANGELOG.md", history)
	got := w.mustRun("init")
	if strings.Contains(got.stdout, "imported") || strings.Contains(w.read("CHANGELOG.md"), "BEGIN wlz:release") {
		t.Errorf("init imported: %q", got.stdout)
	}
	assertFails(t, w.run("init", "--import", "--baseline", "1.0.0"), 2, "wlz: error: init: --import picks the baseline itself, so it takes no --baseline\n")
}

func TestRenderKeepsTheLinkDefinitionsWhileRepositoryURLIsEmpty(t *testing.T) {
	w := newWorkspace(t)
	w.write("CHANGELOG.md", strings.Replace(history, "### Misc", "### Changed", 1))
	w.mustRun("init", "--import")
	assertResult(t, w.run("render"), 0, "rendered 2 releases in CHANGELOG.md\nkept the link definitions as they are, because repositoryUrl is empty\n")
	want := "<!-- BEGIN wlz:links -->\n[1.1.0]: https://example.com/compare/v1.0.0...v1.1.0\n[1.0.0]: https://example.com/releases/tag/v1.0.0\n<!-- END wlz:links -->"
	if !strings.Contains(w.read("CHANGELOG.md"), want) {
		t.Errorf("changelog =\n%s", w.read("CHANGELOG.md"))
	}
}
