package setup

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/pkgshed/wandelzeug/internal/changelog"
	"github.com/pkgshed/wandelzeug/internal/config"
	"github.com/pkgshed/wandelzeug/internal/yamlvalue"
)

func parseConfig(t *testing.T, text string) config.Config {
	t.Helper()
	raw, err := yamlvalue.Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := config.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

func TestTheConfigurationWrittenByInitSpellsOutTheDefaults(t *testing.T) {
	if got := parseConfig(t, InitConfig("")); !reflect.DeepEqual(got, config.Default()) {
		t.Errorf("InitConfig parses as %+v, want the defaults", got)
	}
}

func TestInitConfigRecordsTheRepositoryURL(t *testing.T) {
	if got := parseConfig(t, InitConfig("https://codeberg.org/o/r")).RepositoryURL; got != "https://codeberg.org/o/r" {
		t.Errorf("repositoryUrl = %q", got)
	}
}

func TestTheMarkersGoAboveTheFirstReleaseHeadingAndTheFirstVersionLink(t *testing.T) {
	text := strings.Join([]string{
		"# Changelog",
		"",
		"## [Unreleased]",
		"",
		"## [1.4.2] - 2025-03-02",
		"- Fix",
		"",
		"## [1.10.0-rc.1] - 2025-01-01",
		"",
		"## [1.4.1] - 2025-02-01",
		"",
		"[unreleased]: https://example.invalid/compare/v1.4.2...HEAD",
		"[1.4.2]: https://example.invalid/compare/v1.4.1...v1.4.2",
		"",
	}, "\n")
	wantText := strings.Replace(text, "## [1.4.2]", "<!-- wlz:releases baseline=1.4.2 -->\n\n## [1.4.2]", 1)
	wantText = strings.Replace(wantText, "[1.4.2]: ", "<!-- BEGIN wlz:links -->\n<!-- END wlz:links -->\n[1.4.2]: ", 1)

	onboarding := OnboardChangelog(text, "")
	want := Onboarding{Text: wantText, AnchorLine: 5, LinksLine: 15, Baseline: "1.4.2"}
	if onboarding != want {
		t.Errorf("OnboardChangelog = %+v, want %+v", onboarding, want)
	}
	document, problems := changelog.Parse(onboarding.Text)
	if len(problems) > 0 || document.Baseline.Name != "1.4.2" || *document.Links != (changelog.LinksRegion{Begin: 14, End: 15}) {
		t.Errorf("document = %+v, %q", document, problems)
	}
}

func TestHeadingsAndLinksWithAMonospacedVersionCountAsReleases(t *testing.T) {
	onboarding := OnboardChangelog("## [`2.1.0`] (2024-09-27)\n\n[`2.1.0`]: https://x.invalid\n", "")
	want := "<!-- wlz:releases baseline=2.1.0 -->\n\n## [`2.1.0`] (2024-09-27)\n\n<!-- BEGIN wlz:links -->\n<!-- END wlz:links -->\n[`2.1.0`]: https://x.invalid\n"
	if onboarding.Text != want || onboarding.Baseline != "2.1.0" {
		t.Errorf("OnboardChangelog = %+v", onboarding)
	}
}

func TestAGivenBaselineWinsOverTheHeadings(t *testing.T) {
	onboarding := OnboardChangelog("## 1.0.0\n", "v1.2.0")
	want := "<!-- wlz:releases baseline=v1.2.0 -->\n\n## 1.0.0\n\n<!-- BEGIN wlz:links -->\n<!-- END wlz:links -->\n"
	if onboarding.Text != want {
		t.Errorf("text = %q", onboarding.Text)
	}
}

func TestAPrereleaseIsTheBaselineOnlyWithoutAStableRelease(t *testing.T) {
	if got := OnboardChangelog("## 2.0.0-rc.1\n", "").Baseline; got != "2.0.0-rc.1" {
		t.Errorf("baseline = %q", got)
	}
}

func TestWithoutReleaseHeadingsTheMarkersGoToTheEnd(t *testing.T) {
	tests := map[string]string{
		"# History\n\nSome text\n": "# History\n\nSome text\n\n<!-- wlz:releases -->\n\n<!-- BEGIN wlz:links -->\n<!-- END wlz:links -->\n",
		"# History":                "# History\n\n<!-- wlz:releases -->\n\n<!-- BEGIN wlz:links -->\n<!-- END wlz:links -->\n",
		"# History\r\n":            "# History\r\n\r\n<!-- wlz:releases -->\r\n\r\n<!-- BEGIN wlz:links -->\r\n<!-- END wlz:links -->\r\n",
	}
	for text, want := range tests {
		onboarding := OnboardChangelog(text, "")
		if onboarding.Text != want || onboarding.Baseline != "" {
			t.Errorf("OnboardChangelog(%q) = %+v", text, onboarding)
		}
	}
}

func TestOtherLinesAreNoReleaseHeadings(t *testing.T) {
	for _, heading := range []string{"## 1.4.2.1", "## Version 1.4.2", "1.4.2", "## 01.4.2"} {
		if baseline := OnboardChangelog(heading+"\n", "").Baseline; baseline != "" {
			t.Errorf("%q has the baseline %q", heading, baseline)
		}
	}
}

func TestOnboardingFactsKeepTheLinesAndTheBaselineApartAsNumbers(t *testing.T) {
	tests := []struct {
		onboarding Onboarding
		texts      []string
		numbers    []string
	}{
		{
			Onboarding{AnchorLine: 3, LinksLine: 11, Baseline: "1.4.2"},
			[]string{"release anchor on line 3, with baseline 1.4.2", "link markers on line 11"},
			[]string{"3", "1.4.2", "11"},
		},
		{
			Onboarding{AnchorLine: 1, LinksLine: 4},
			[]string{"release anchor on line 1, without a baseline", "link markers on line 4"},
			[]string{"1", "4"},
		},
	}
	for _, test := range tests {
		var texts, numbers []string
		for _, fact := range describeOnboarding(test.onboarding) {
			texts = append(texts, fact.String())
			for _, part := range fact {
				if part.Kind == Number {
					numbers = append(numbers, part.Text)
				}
			}
		}
		if !reflect.DeepEqual(texts, test.texts) || !reflect.DeepEqual(numbers, test.numbers) {
			t.Errorf("describeOnboarding(%+v) = %q with numbers %q, want %q with numbers %q", test.onboarding, texts, numbers, test.texts, test.numbers)
		}
	}
}

func TestInitProjectSetsUpAProjectOnce(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	results, err := InitProject(root, Options{RepositoryURL: "https://example.com/o/r"})
	if err != nil {
		t.Fatal(err)
	}
	var actions []string
	for _, result := range results {
		relative, _ := filepath.Rel(root, result.Path)
		actions = append(actions, string(result.Action)+" "+relative)
	}
	want := []string{
		"created .changes/wandelzeug.yaml",
		"created .changes/unreleased/.gitkeep",
		"created .changes/.gitignore",
		"created CHANGELOG.md",
	}
	if !reflect.DeepEqual(actions, want) {
		t.Errorf("actions = %q", actions)
	}
	content, _ := os.ReadFile(filepath.Join(root, "CHANGELOG.md"))
	if !strings.HasPrefix(string(content), InitHeader+"\n<!-- wlz:releases -->\n") {
		t.Errorf("changelog =\n%s", content)
	}

	_, err = InitProject(root, Options{})
	if err == nil || err.Error() != "init: .changes/wandelzeug.yaml exists already" {
		t.Errorf("second InitProject = %v", err)
	}
}
