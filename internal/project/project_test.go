package project

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/pkgshed/wandelzeug/internal/config"
	"github.com/pkgshed/wandelzeug/internal/files"
	"github.com/pkgshed/wandelzeug/internal/templates"
	"github.com/pkgshed/wandelzeug/internal/yamlvalue"
)

// projectWith builds a project in a directory from YAML settings.
func projectWith(t *testing.T, root, settings string) (*Project, error) {
	t.Helper()
	raw, err := yamlvalue.Parse(settings)
	if err != nil {
		t.Fatalf("parse YAML %q: %v", settings, err)
	}
	return New(root, raw)
}

func mustProject(t *testing.T, root, settings string) *Project {
	t.Helper()
	project, err := projectWith(t, root, settings)
	if err != nil {
		t.Fatal(err)
	}
	return project
}

func TestInvalidTemplatesAndPathsAreRejected(t *testing.T) {
	tests := []struct {
		settings string
		message  string
	}{
		{"fragmentName: '{{kind}}/{{title}}'", "must not contain path separators"},
		{"versionFormat: '## {{verison}}'", "versionFormat: unknown value {{verison}}, expected one of: version, date"},
		{"kindFormat: '### {{kind'", `kindFormat: template "### {{kind": unclosed tag at 10`},
		{"changeFormat: '{{> change}}'", "changeFormat: the partial {{> change}} belongs in releaseTemplate"},
		{"releaseTemplate: '{{> heading}}'", "releaseTemplate: unknown partial {{> heading}}, expected one of: version, kind, change"},
		{"releaseTemplate: '{{#kinds}}'", `releaseTemplate: template "{{#kinds}}": unclosed section "kinds"`},
		{"tagTemplate: '{{> notes}}'", "tagTemplate: unknown partial {{> notes}}, expected one of: version, kind, change"},
		{"extraFields: [{key: pr, type: int, url: 'https://x/{{id}}'}]", "extraFields[0].url: unknown value {{id}}, expected one of: pr, repositoryUrl"},
		{"extraFields: [{key: pr, type: int, url: 'https://x/{{pr}}', label: '#{{id}}'}]", "extraFields[0].label: unknown value {{id}}, expected one of: pr"},
		{"extraFields: [{key: pr, type: int, url: 'https://x/{{pr}}', label: PR}]", "extraFields[0].label: must place {{pr}} exactly once between fixed text"},
		{"tagHelper: {create: [git, '{{nope}}']}", "tagHelper.create[1]: unknown value {{nope}}"},
		{"tagHelper: {check: [x, '{{commit}}'], create: [x]}", "tagHelper.check[1]: unknown value {{commit}}"},
		{"tagHelper: {create: [x], env: {NOTE: '{{commit}}'}}", "tagHelper.env.NOTE: unknown value {{commit}}"},
		{"replacements: [{path: package.json, find: '(', replace: ''}]", "replacements[0].find: invalid regular expression"},
		{"replacements: [{path: p, find: x, replace: '{{verison}}'}]", "replacements[0].replace: unknown value {{verison}}, expected one of: version"},
		{"replacements: [{path: ./CHANGELOG.md, find: x, replace: ''}]", "replacements[0].path: the changelog takes no replacements"},
	}
	for _, test := range tests {
		_, err := projectWith(t, "/project", test.settings)
		if err == nil || !strings.Contains(err.Error(), test.message) {
			t.Errorf("New(%q) = %v, want %q", test.settings, err, test.message)
		}
	}
}

func TestPathsResolveAgainstTheRoot(t *testing.T) {
	project := mustProject(t, "/project", "changelogPath: docs/CHANGES.md\n")
	if got := project.UnreleasedPath(); got != filepath.Join("/project", ".changes", "unreleased") {
		t.Errorf("UnreleasedPath = %s", got)
	}
	if got := project.ChangelogPath(); got != filepath.Join("/project", "docs", "CHANGES.md") {
		t.Errorf("ChangelogPath = %s", got)
	}
	if got := project.DraftPath(); got != filepath.Join("/project", ".changes", ".draft.md") {
		t.Errorf("DraftPath = %s", got)
	}
}

func TestOpenFindsTheNearestProjectAbove(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".changes"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".changes", "wandelzeug.yaml"), []byte("tagPrefix: release-\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(root, "src", "deep")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}

	project, err := Open(nested)
	if err != nil {
		t.Fatal(err)
	}
	if project.Root != root || project.Config.TagPrefix != "release-" {
		t.Errorf("Open = %s with %q", project.Root, project.Config.TagPrefix)
	}
}

func TestOpenAsksForInitOutsideAProject(t *testing.T) {
	directory := t.TempDir()
	t.Chdir(directory)
	_, err := Open(directory)
	want := `find .changes/wandelzeug.yaml: none in . or above, run "wlz init" first`
	if err == nil || err.Error() != want {
		t.Errorf("Open = %v, want %q", err, want)
	}
}

func TestOpenNamesTheRenameForAConfigurationUnderItsOldName(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	if err := os.MkdirAll(filepath.Join(root, ".changes", "unreleased"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".changes", "config.yaml"), []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := Open(filepath.Join(root, ".changes", "unreleased"))
	var oldName *config.OldNameError
	if !errors.As(err, &oldName) {
		t.Fatalf("Open = %v, want an old name error", err)
	}
	wantError := "find .changes/wandelzeug.yaml: .changes/config.yaml is the old name of the configuration"
	wantHelp := `rename it with "git mv .changes/config.yaml .changes/wandelzeug.yaml"`
	if err.Error() != wantError || oldName.Help() != wantHelp {
		t.Errorf("Open = %q with help %q, want %q with help %q", err, oldName.Help(), wantError, wantHelp)
	}
}

func TestLoadNamesTheFileOfAProblem(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	if err := os.MkdirAll(filepath.Join(root, ".changes"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".changes", "wandelzeug.yaml"), []byte("colour: red\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Load(root)
	want := `load .changes/wandelzeug.yaml: unknown setting "colour"`
	if err == nil || err.Error() != want {
		t.Errorf("Load = %v, want %q", err, want)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

var releaseView = templates.View{"version": "1.2.0", "tag": "v1.2.0"}

const packageVersion = `{path: package.json, find: '"version": "[^"]*"', replace: '"version": "{{version}}"'}`

func TestEveryMatchTakesTheRenderedTemplate(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "versions.txt"), "version = 1.1.0\nname = demo\nversion = 1.1.0\n")
	project := mustProject(t, root, "replacements: [{path: versions.txt, find: '^version = .*$', replace: 'version = {{version}}'}]")

	updates, err := PlanReplacements(project.Replacements, releaseView, files.ReadOptional)
	want := []FileUpdate{{Path: filepath.Join(root, "versions.txt"), Content: "version = 1.2.0\nname = demo\nversion = 1.2.0\n"}}
	if err != nil || !reflect.DeepEqual(updates, want) {
		t.Errorf("PlanReplacements = %+v, %v", updates, err)
	}
}

func TestReplacementsOfOneFileApplyInOrderAndYieldOneUpdate(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "package.json"), "{\n  \"version\": \"1.1.0\",\n  \"tag\": \"v1.1.0\"\n}\n")
	project := mustProject(t, root, "replacements: ["+packageVersion+`, {path: package.json, find: '"tag": "[^"]*"', replace: '"tag": "{{tag}}"'}]`)

	updates, err := PlanReplacements(project.Replacements, releaseView, files.ReadOptional)
	want := []FileUpdate{{Path: filepath.Join(root, "package.json"), Content: "{\n  \"version\": \"1.2.0\",\n  \"tag\": \"v1.2.0\"\n}\n"}}
	if err != nil || !reflect.DeepEqual(updates, want) {
		t.Errorf("PlanReplacements = %+v, %v", updates, err)
	}
}

func TestADollarSignInTheTemplateStaysLiteral(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "price.txt"), "cost: 1\n")
	project := mustProject(t, root, "replacements: [{path: price.txt, find: '1', replace: '$& ${1} {{version}}'}]")

	updates, err := PlanReplacements(project.Replacements, releaseView, files.ReadOptional)
	if err != nil || updates[0].Content != "cost: $& ${1} 1.2.0\n" {
		t.Errorf("PlanReplacements = %+v, %v", updates, err)
	}
}

func TestAPatternWithoutAMatchStopsThePlan(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	writeFile(t, filepath.Join(root, "package.json"), "{\n  \"name\": \"demo\"\n}\n")
	project := mustProject(t, root, "replacements: ["+packageVersion+"]")

	_, err := PlanReplacements(project.Replacements, releaseView, files.ReadOptional)
	want := `replace in package.json: replacements[0].find: no match for /"version": "[^"]*"/`
	if err == nil || err.Error() != want {
		t.Errorf("PlanReplacements = %v, want %q", err, want)
	}
}

func TestAMissingFileStopsThePlan(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	project := mustProject(t, root, "replacements: ["+packageVersion+"]")

	_, err := PlanReplacements(project.Replacements, releaseView, files.ReadOptional)
	if err == nil || err.Error() != "replace in package.json: no such file" {
		t.Errorf("PlanReplacements = %v", err)
	}
}

func TestALabelRecognizesItsValuesBetweenItsFixedText(t *testing.T) {
	label, _ := templates.Parse("PR #{{pr}}.")
	recognizer, err := LabelRecognizer(label, "pr", `\d+`)
	if err != nil {
		t.Fatal(err)
	}
	if match := recognizer.FindStringSubmatch("PR #42."); match == nil || match[1] != "42" {
		t.Errorf("match = %q", match)
	}
	for _, text := range []string{"PR #42", "PR x42."} {
		if recognizer.MatchString(text) {
			t.Errorf("%q matched", text)
		}
	}
}

func TestALabelMustPlaceItsValueOnce(t *testing.T) {
	for _, source := range []string{"{{pr}}-{{pr}}", "#"} {
		label, _ := templates.Parse(source)
		_, err := LabelRecognizer(label, "pr", `\d+`)
		if err == nil || err.Error() != "must place {{pr}} exactly once between fixed text" {
			t.Errorf("LabelRecognizer(%q) = %v", source, err)
		}
	}
}

func TestReferencesComeOnceEachInTheOrderOfTheNotes(t *testing.T) {
	project := mustProject(t, "/project", strings.Join([]string{
		"repositoryUrl: https://github.com/o/r/",
		"extraFields:",
		`  - {key: issue, pattern: 'FOO-\d{1,9}', url: 'https://jira.corp.com/browse/{{issue}}'}`,
		"  - {key: pr, type: int, label: '#{{pr}}', url: '{{repositoryUrl}}/pull/{{pr}}'}",
	}, "\n"))
	notes := "* [FOO-1] and [#42]\n* Again [FOO-1], [FOO-2], and [BAR-3]"
	want := []Reference{
		{Label: "FOO-1", URL: "https://jira.corp.com/browse/FOO-1"},
		{Label: "#42", URL: "https://github.com/o/r/pull/42"},
		{Label: "FOO-2", URL: "https://jira.corp.com/browse/FOO-2"},
	}
	if got := project.FindReferences(notes); !reflect.DeepEqual(got, want) {
		t.Errorf("FindReferences = %+v, want %+v", got, want)
	}
}

func TestGitLabMergeRequestsAndIssuesDifferByTheirPrefix(t *testing.T) {
	project := mustProject(t, "/project", strings.Join([]string{
		"repositoryUrl: https://gitlab.com/o/r",
		"extraFields:",
		"  - {key: mr, type: int, label: '!{{mr}}', url: '{{repositoryUrl}}/-/merge_requests/{{mr}}'}",
		"  - {key: issue, type: int, label: '#{{issue}}', url: '{{repositoryUrl}}/-/issues/{{issue}}'}",
	}, "\n"))
	notes := "* Fixes [#7] in [!42], not ![!43](logo.png) or `[#8]`"
	want := []Reference{
		{Label: "#7", URL: "https://gitlab.com/o/r/-/issues/7"},
		{Label: "!42", URL: "https://gitlab.com/o/r/-/merge_requests/42"},
	}
	if got := project.FindReferences(notes); !reflect.DeepEqual(got, want) {
		t.Errorf("FindReferences = %+v, want %+v", got, want)
	}
}

func TestAFieldWithoutAURLMakesNoReferences(t *testing.T) {
	project := mustProject(t, "/project", `extraFields: [{key: issue, pattern: 'FOO-\d+'}]`)
	if got := project.FindReferences("* [FOO-1]"); len(got) != 0 {
		t.Errorf("FindReferences = %+v, want none", got)
	}
}
