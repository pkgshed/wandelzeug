package changelog

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/pkgshed/wandelzeug/internal/changes"
	"github.com/pkgshed/wandelzeug/internal/problems"
	"github.com/pkgshed/wandelzeug/internal/project"
	"github.com/pkgshed/wandelzeug/internal/snapshot"
)

// releaseProject sets up a project in a temporary directory with the
// configuration, a changelog with the anchor and the given lines below it,
// and the changes as change files.
func releaseProject(t *testing.T, settings string, changelogLines []string, recorded ...changes.Change) *project.Project {
	t.Helper()
	root := t.TempDir()
	t.Chdir(root)
	if err := os.MkdirAll(filepath.Join(root, ".changes"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".changes", "wandelzeug.yaml"), []byte(settings), 0o644); err != nil {
		t.Fatal(err)
	}
	text := strings.Join(append([]string{"# Changelog", "", AnchorMarker(""), ""}, append(changelogLines, "")...), "\n")
	if err := os.WriteFile(filepath.Join(root, "CHANGELOG.md"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}

	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, change := range recorded {
		if _, err := changes.RecordChange(p, change); err != nil {
			t.Fatal(err)
		}
	}
	return p
}

// planFromDisk plans a release from a snapshot of the project's files.
func planFromDisk(t *testing.T, p *project.Project, target Target) (ReleasePlan, error) {
	t.Helper()
	inputs, err := snapshot.Read(p)
	if err != nil {
		t.Fatal(err)
	}
	return PlanRelease(p, inputs, ReleaseRequest{Target: target, Date: "2026-11-17"})
}

func planFor(t *testing.T, p *project.Project, target string) ReleasePlan {
	t.Helper()
	parsed, ok := ParseTarget(target)
	if !ok {
		t.Fatalf("target %q is invalid", target)
	}
	plan, err := planFromDisk(t, p, parsed)
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

func withMeta(change changes.Change, key string, value changes.Value) changes.Change {
	change.Metadata = change.Metadata.With(key, value)
	return change
}

func TestTheChangeFormatCanLinkFrontMatterValues(t *testing.T) {
	p := releaseProject(t, `changeFormat: "{{body}}{{#pr}} (#{{pr}}){{/pr}}"`, nil,
		withMeta(change("Fixed", "* Crash"), "pr", changes.Number(7)),
		change("Fixed", "* Hang"),
	)
	if plan := planFor(t, p, "1.0.0"); !strings.Contains(plan.Section, "### Fixed\n\n* Crash (#7)\n* Hang\n") {
		t.Errorf("section =\n%s", plan.Section)
	}
}

func TestTheChangeFormatAppliesToEachItemOfAListBody(t *testing.T) {
	p := releaseProject(t, `changeFormat: "{{marker}}{{#issue}}[{{issue}}] {{/issue}}{{text}}"`, nil,
		withMeta(change("Fixed", "* Crash on start\n* Hang on exit\n  for good"), "issue", changes.Text("FOO-7")),
		withMeta(change("Fixed", "A paragraph instead of a list"), "issue", changes.Text("FOO-8")),
	)
	want := strings.Join([]string{"### Fixed", "", "* [FOO-7] Crash on start", "* [FOO-7] Hang on exit", "  for good", "[FOO-8] A paragraph instead of a list"}, "\n")
	if plan := planFor(t, p, "1.0.0"); !strings.HasSuffix(plan.Notes, want) {
		t.Errorf("notes =\n%s", plan.Notes)
	}
}

func TestATagTemplateCanListTheEntriesAndTheirLinksAsPlainText(t *testing.T) {
	settings := `repositoryUrl: https://gitlab.corp.com/project-url
changeFormat: "{{marker}}{{#issue}}[{{issue}}] {{/issue}}{{text}}{{#mr}} ([!{{mr}}]){{/mr}}"
tagTemplate: |
  release {{tag}}

  {{#kinds}}
  {{#changes}}
  {{> change}}
  {{/changes}}
  {{/kinds}}

  {{#references}}
  [{{label}}]: <{{url}}>
  {{/references}}
extraFields:
  - {key: issue, pattern: 'FOO-\d{1,9}', url: 'https://jira.corp.com/browse/{{issue}}'}
  - {key: mr, type: int, label: '!{{mr}}', url: '{{repositoryUrl}}/-/merge_requests/{{mr}}'}
`
	added := withMeta(withMeta(change("Added", "* Added the thing."), "issue", changes.Text("FOO-1234")), "mr", changes.Number(19))
	p := releaseProject(t, settings, []string{LinksBegin, LinksEnd}, added)
	want := strings.Join([]string{
		"release v1.0.0",
		"",
		"* [FOO-1234] Added the thing. ([!19])",
		"",
		"[FOO-1234]: <https://jira.corp.com/browse/FOO-1234>",
		"[!19]: <https://gitlab.corp.com/project-url/-/merge_requests/19>",
	}, "\n")
	plan := planFor(t, p, "1.0.0")
	message, err := RenderTagMessage(p, plan.Values, []changes.Change{added}, p.FindReferences(plan.Notes))
	if err != nil || message != want {
		t.Errorf("tag message =\n%s\nwant\n%s\nerror: %v", message, want, err)
	}
}

func TestAReleaseTemplateCanReplaceTheWholeLayout(t *testing.T) {
	settings := `releaseTemplate: |
  # Release {{version}}
  {{#kinds}}
  {{#changes}}
  - [{{kind}}] {{body}}{{#breaking}} (breaking){{/breaking}}
  {{/changes}}
  {{/kinds}}
`
	p := releaseProject(t, settings, nil, breakingChange("Changed", "API renamed"), change("Fixed", "Crash"))
	want := "# Release 2.0.0\n- [Changed] API renamed (breaking)\n- [Fixed] Crash"
	if plan := planFor(t, p, "2.0.0"); plan.Notes != want {
		t.Errorf("notes =\n%s", plan.Notes)
	}
}

func TestAReleaseTemplateCanKeepTheFormatsAsPartials(t *testing.T) {
	settings := "releaseTemplate: \"{{> version}}\\n{{#kinds}}\\n{{#changes}}\\n{{> change}}\\n{{/changes}}\\n{{/kinds}}\\n\"\nchangeFormat: \"- {{body}}\"\n"
	p := releaseProject(t, settings, nil, change("Added", "Feature"), change("Fixed", "Crash"))
	if plan := planFor(t, p, "1.1.0"); plan.Notes != "## [1.1.0] (2026-11-17)\n- Feature\n- Crash" {
		t.Errorf("notes = %q", plan.Notes)
	}
}

func TestBatchRefusesAVersionThatTheChangelogHasAlready(t *testing.T) {
	tests := map[string][]string{
		"a marked release": {BeginMarker("v1.0.0"), EndMarker("v1.0.0")},
	}
	for name, changelogLines := range tests {
		p := releaseProject(t, "", changelogLines, change("Fixed", "* Crash"))
		parsed, _ := ParseTarget("1.0.0")
		_, err := planFromDisk(t, p, parsed)
		if err == nil || !regexp.MustCompile(`release v?1\.0\.0 exists already`).MatchString(err.Error()) {
			t.Errorf("%s: PlanRelease = %v", name, err)
		}
	}
}

func TestBatchNeedsTheAnchorInTheChangelog(t *testing.T) {
	p := releaseProject(t, "", nil, change("Fixed", "* Crash"))
	if err := os.WriteFile(p.ChangelogPath(), []byte("# Changelog\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	parsed, _ := ParseTarget("patch")
	_, err := planFromDisk(t, p, parsed)
	inFile, ok := errors.AsType[*problems.Error](err)
	if !ok || !strings.Contains(strings.Join(inFile.Lines(), "\n"), "CHANGELOG.md: no <!-- wlz:releases --> anchor") {
		t.Errorf("PlanRelease = %v, want the problem of the missing anchor", err)
	}
}

func TestBatchRefusesAnEmptyUnreleasedDirectory(t *testing.T) {
	p := releaseProject(t, "", nil)
	parsed, _ := ParseTarget("patch")
	_, err := planFromDisk(t, p, parsed)
	if err == nil || !strings.Contains(err.Error(), "no unreleased changes") {
		t.Errorf("PlanRelease = %v", err)
	}
}

func TestTheFloorNamesTheFirstChangeThatNeedsIt(t *testing.T) {
	p := releaseProject(t, "", []string{BeginMarker("1.2.0"), EndMarker("1.2.0")}, change("Fixed", "* Crash"), change("Added", "* Feature"))
	parsed, _ := ParseTarget("patch")
	_, err := planFromDisk(t, p, parsed)
	var belowFloor *BelowFloorError
	if !errors.As(err, &belowFloor) {
		t.Fatalf("PlanRelease = %v, want a floor error", err)
	}
	if belowFloor.Floor != "minor" || belowFloor.Fragment.Kind != "Added" {
		t.Errorf("floor = %s from a change of kind %s, want minor from Added", belowFloor.Floor, belowFloor.Fragment.Kind)
	}
	for _, target := range []string{"minor", "major", "auto"} {
		parsed, _ := ParseTarget(target)
		if _, err := planFromDisk(t, p, parsed); err != nil {
			t.Errorf("%s: PlanRelease = %v", target, err)
		}
	}
}

func TestKindsWithoutABumpSetNoFloor(t *testing.T) {
	p := releaseProject(t, "kinds: [Notes]\n", nil, change("Notes", "* A note"))
	parsed, _ := ParseTarget("patch")
	if _, err := planFromDisk(t, p, parsed); err != nil {
		t.Errorf("PlanRelease = %v", err)
	}
}
