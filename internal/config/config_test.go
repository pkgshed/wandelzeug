package config

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/pkgshed/wandelzeug/internal/versions"
	"github.com/pkgshed/wandelzeug/internal/yamlvalue"
)

func parseYAML(t *testing.T, text string) (Config, error) {
	t.Helper()
	raw, err := yamlvalue.Parse(text)
	if err != nil {
		t.Fatalf("parse YAML %q: %v", text, err)
	}
	return Parse(raw)
}

func mustParseYAML(t *testing.T, text string) Config {
	t.Helper()
	config, err := parseYAML(t, text)
	if err != nil {
		t.Fatalf("Parse(%q): %v", text, err)
	}
	return config
}

func TestAnEmptyConfigurationUsesTheDefaults(t *testing.T) {
	if got := mustParseYAML(t, ""); !reflect.DeepEqual(got, Default()) {
		t.Errorf("Parse of an empty file = %+v, want the defaults", got)
	}
}

func TestEmptyValuesTakeTheDefaults(t *testing.T) {
	config := mustParseYAML(t, "repositoryUrl:\nextraFields:\n")
	if config.RepositoryURL != "" || len(config.ExtraFields) != 0 {
		t.Errorf("config = %+v", config)
	}
}

func TestEveryProblemIsReportedOnePerLine(t *testing.T) {
	_, err := parseYAML(t, "titleMaxLength: 0\nkinds: [7]\ncolour: red\n")
	want := strings.Join([]string{
		"titleMaxLength: must be a positive integer",
		"kinds[0]: must be a label or a mapping",
		`unknown setting "colour"`,
	}, "\n")
	if err == nil || err.Error() != want {
		t.Errorf("error = %v, want %q", err, want)
	}
}

func TestARemovedSettingNamesWhyAndHowToFixIt(t *testing.T) {
	_, err := parseYAML(t, "unreleasedDir: unreleased\ncolour: red\n")
	var parseError *ParseError
	if !errors.As(err, &parseError) {
		t.Fatalf("error = %v, want a parse error", err)
	}
	wantError := strings.Join([]string{
		"unreleasedDir: removed, unreleased changes always live in .changes/unreleased",
		`unknown setting "colour"`,
	}, "\n")
	wantHelp := "delete the unreleasedDir line"
	if err.Error() != wantError || parseError.Help() != wantHelp {
		t.Errorf("error = %q with help %q, want %q with help %q", err, parseError.Help(), wantError, wantHelp)
	}
}

func TestKindsMayBeBareLabels(t *testing.T) {
	config := mustParseYAML(t, "kinds:\n  - Added\n  - label: Fixed\n    bump: patch\n")
	want := []Kind{
		{Label: "Added", Breaking: NeverBreaks},
		{Label: "Fixed", Bump: versions.Patch, Breaking: NeverBreaks},
	}
	if !reflect.DeepEqual(config.Kinds, want) {
		t.Errorf("kinds = %+v, want %+v", config.Kinds, want)
	}
}

func TestKindsSettleTheirBumpAndBreakingPolicy(t *testing.T) {
	tests := []struct {
		kind     string
		bump     versions.Bump
		breaking BreakingPolicy
	}{
		{"{label: Removed, breaking: yes}", versions.Major, AlwaysBreaks},
		{"{label: Removed, bump: major}", versions.Major, AlwaysBreaks},
		{"{label: Removed, bump: major, breaking: yes}", versions.Major, AlwaysBreaks},
		{"{label: Removed, breaking: true}", versions.Major, AlwaysBreaks},
		{"{label: Fixed, bump: patch, breaking: ask}", versions.Patch, AskBreaking},
		{"{label: Fixed, bump: patch, breaking: false}", versions.Patch, NeverBreaks},
		{"{label: Noted, breaking: ask}", "", AskBreaking},
	}
	for _, test := range tests {
		config := mustParseYAML(t, "kinds: ["+test.kind+"]")
		kind := config.Kinds[0]
		if kind.Bump != test.bump || kind.Breaking != test.breaking {
			t.Errorf("%s settles as %+v, want %s and %s", test.kind, kind, test.bump, test.breaking)
		}
	}
}

func TestTheDefaultKindsAskWhetherChangesAndFixesBreak(t *testing.T) {
	var policies []string
	for _, kind := range Default().Kinds {
		bump := string(kind.Bump)
		if bump == "" {
			bump = "none"
		}
		policies = append(policies, kind.Label+": "+bump+", "+string(kind.Breaking))
	}
	want := []string{
		"Added: minor, no",
		"Changed: minor, ask",
		"Deprecated: minor, no",
		"Removed: major, yes",
		"Fixed: patch, ask",
		"Security: patch, no",
	}
	if !reflect.DeepEqual(policies, want) {
		t.Errorf("policies = %q", policies)
	}
}

func TestExtraFieldsTakeTheirKeyAsPromptAndKeepTheirSettings(t *testing.T) {
	config := mustParseYAML(t, strings.Join([]string{
		"extraFields:",
		"  - key: pr",
		"    type: int",
		"    required: true",
		"    minInt: 1",
		"    url: '{{repositoryUrl}}/pull/{{pr}}'",
		"    label: '#{{pr}}'",
		"  - key: area",
		"    type: enums",
		"    prompt: Areas",
		"    enumOptions: [cli, ' docs ', 2]",
	}, "\n"))
	minInt := 1
	want := []ExtraField{
		{Key: "pr", Type: IntField, Prompt: "pr", Required: true, MinInt: &minInt, URL: "{{repositoryUrl}}/pull/{{pr}}", Label: "#{{pr}}"},
		{Key: "area", Type: EnumsField, Prompt: "Areas", EnumOptions: []string{"cli", "docs", "2"}},
	}
	if !reflect.DeepEqual(config.ExtraFields, want) {
		t.Errorf("extra fields = %+v, want %+v", config.ExtraFields, want)
	}
}

func TestTheTagHelperKeepsTheOrderOfItsVariables(t *testing.T) {
	config := mustParseYAML(t, "tagHelper:\n  create: [x, '{{tag}}']\n  env:\n    B: one\n    A: two\n")
	want := TagHelper{Create: []string{"x", "{{tag}}"}, Env: []EnvVar{{"B", "one"}, {"A", "two"}}}
	if !reflect.DeepEqual(config.TagHelper, want) {
		t.Errorf("tag helper = %+v, want %+v", config.TagHelper, want)
	}
}

func TestInvalidConfigurationsAreRejected(t *testing.T) {
	tests := []struct {
		settings string
		message  string
	}{
		{"changesdir: .changes", `unknown setting "changesdir"`},
		{"titleMaxLength: 0", "titleMaxLength: must be a positive integer"},
		{"titleMaxLength: 1.5", "titleMaxLength: must be a positive integer"},
		{"kinds: [{label: Fixed, breaking: maybe}]", "kinds[0].breaking: must be one of: yes, no, ask"},
		{"kinds: [{label: Changed, bump: major, breaking: ask}]", "kinds[0]: bump: major and breaking: ask contradict"},
		{"kinds: [{label: Removed, bump: minor, breaking: yes}]", "kinds[0]: bump: minor and breaking: yes contradict"},
		{"kinds: [{bump: minor}]", "kinds[0].label: is required"},
		{"kinds: [{label: '  '}]", "kinds[0].label: must be a non-empty string"},
		{"kinds:", "kinds: must be a list"},
		{"extraFields: [{key: breaking, type: string}]", `"breaking" is reserved`},
		{"extraFields: [{key: kindBreaks}]", `"kindBreaks" is reserved`},
		{"bumpStrategy: cargo", "bumpStrategy: must be one of: minor-capped, shifted, literal"},
		{"kinds: []", "kinds: must be a non-empty list"},
		{"kinds: [Added, added]", `kinds: duplicate label "added"`},
		{"kinds: [{label: Added, bump: huge}]", "kinds[0].bump: must be one of: major, minor, patch"},
		{"kinds: [{label: Added, colour: red}]", `kinds[0]: unknown setting "colour"`},
		{"releaseTemplate: 7", "releaseTemplate: must be a string"},
		{"fields: []", `unknown setting "fields"`},
		{"extraFields: {key: pr}", "extraFields: must be a list"},
		{"extraFields: [{key: title}]", `extraFields[0].key: "title" is reserved`},
		{"extraFields: [{key: pr-id}]", "extraFields[0].key: must be letters, digits and underscores, not starting with a digit"},
		{"extraFields: [{type: int}]", "extraFields[0].key: is required"},
		{"extraFields: [{key: pr, type: integer}]", "extraFields[0].type: must be one of: string, block, int, enum, enums"},
		{"extraFields: [pr]", "extraFields[0]: must be one of: string, block, int, enum, enums"},
		{"extraFields: [{key: pr, required: yes}]", "extraFields[0].required: must be true or false"},
		{"extraFields: [{key: pr, prompt: \"Pull\\nrequest\"}]", "extraFields[0].prompt: must be a single line of text"},
		{"extraFields: [{key: pr, colour: red}]", `extraFields[0]: unknown setting "colour" for type string`},
		{"extraFields: [{key: pr, minInt: 1}]", `extraFields[0]: unknown setting "minInt" for type string`},
		{"extraFields: [{key: pr, type: int, minLength: 1}]", `extraFields[0]: unknown setting "minLength" for type int`},
		{"extraFields: [{key: pr, type: int, minInt: 1.5}]", "extraFields[0].minInt: must be a whole number"},
		{"extraFields: [{key: pr, type: int, minInt: 5, maxInt: 2}]", "extraFields[0]: minInt 5 exceeds maxInt 2"},
		{"extraFields: [{key: name, minLength: -1}]", "extraFields[0].minLength: must be at least 0"},
		{"extraFields: [{key: area, type: enum}]", "extraFields[0].enumOptions: is required"},
		{"extraFields: [{key: area, type: enum, enumOptions: [cli, CLI]}]", `extraFields[0].enumOptions: duplicate option "cli"`},
		{"extraFields: [{key: area, type: enum, enumOptions: []}]", "extraFields[0].enumOptions: must be a non-empty list"},
		{"extraFields: [{key: area, type: enum, enumOptions: [' ']}]", "extraFields[0].enumOptions[0]: must hold non-empty text"},
		{"extraFields: [{key: area, type: enums, enumOptions: ['a, b']}]", "options of an enums field may not contain commas"},
		{"extraFields: [{key: pr}, {key: pr}]", `extraFields: duplicate key "pr"`},
		{"extraFields: [{key: ticket, pattern: '('}]", "extraFields[0].pattern: invalid regular expression: missing closing )"},
		{"extraFields: [{key: ticket, pattern: '(?<=x)y'}]", "extraFields[0].pattern: invalid regular expression"},
		{"extraFields: [{key: ticket, pattern: ''}]", "extraFields[0].pattern: must be a non-empty regular expression"},
		{"extraFields: [{key: notes, type: block, pattern: x}]", `extraFields[0]: unknown setting "pattern" for type block`},
		{"extraFields: [{key: pr, type: int, pattern: x}]", `extraFields[0]: unknown setting "pattern" for type int`},
		{"extraFields: [{key: pr, type: int, label: '#{{pr}}'}]", "extraFields[0]: label needs url"},
		{"extraFields: [{key: issue, url: 'https://x/{{issue}}'}]", "extraFields[0]: url needs a pattern, which finds the references in the notes"},
		{"extraFields: [{key: notes, type: block, url: 'https://x'}]", `extraFields[0]: unknown setting "url" for type block`},
		{"releaseData: yes", "releaseData: must be true or false"},
		{"tagHelper: semverkzeug", "tagHelper: must be a mapping of the steps check and create, which replaced the command string of wandelzeug 0.1"},
		{"tagHelper: {check: [x]}", "tagHelper.create: is required"},
		{"tagHelper: {create: []}", "tagHelper.create: must be a non-empty list of arguments"},
		{"tagHelper: {create: [x], env: {1BAD: x}}", "tagHelper.env.1BAD: must be letters, digits and underscores, not starting with a digit"},
		{"replacements: {path: package.json}", "replacements: must be a list"},
		{"replacements: [{path: package.json, find: x}]", "replacements[0].replace: is required"},
		{"replacements: [{path: package.json, find: '', replace: ''}]", "replacements[0].find: must be a non-empty regular expression"},
		{"replacements: [{path: p, find: x, replace: '', flags: i}]", `replacements[0]: unknown setting "flags"`},
		{"- a list", "must be a mapping"},
	}
	for _, test := range tests {
		_, err := parseYAML(t, test.settings)
		if err == nil || !strings.Contains(err.Error(), test.message) {
			t.Errorf("Parse(%q) = %v, want %q", test.settings, err, test.message)
		}
	}
}

func TestResolveKindIgnoresCaseAndNamesTheKnownKinds(t *testing.T) {
	kinds := Default().Kinds
	if kind, err := ResolveKind(kinds, " fixed "); err != nil || kind.Label != "Fixed" {
		t.Errorf("ResolveKind = %+v, %v", kind, err)
	}
	_, err := ResolveKind(kinds, "Fix")
	want := `unknown kind "Fix", expected one of: Added, Changed, Deprecated, Removed, Fixed, Security`
	if err == nil || err.Error() != want {
		t.Errorf("error = %v, want %q", err, want)
	}
}
