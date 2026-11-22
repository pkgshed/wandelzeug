package changes

import (
	"reflect"
	"strings"
	"testing"

	"github.com/pkgshed/wandelzeug/internal/config"
)

// extraField parses one extra field the way a configuration declares it.
func extraField(t *testing.T, settings string) config.ExtraField {
	t.Helper()
	return configWith(t, "extraFields: ["+settings+"]").ExtraFields[0]
}

func TestExtraFieldsReadValuesInTheirTypes(t *testing.T) {
	prField := extraField(t, "{key: pr, type: int, minInt: 1, required: true}")
	offsetField := extraField(t, "{key: offset, type: int}")
	nameField := extraField(t, "{key: name, minLength: 2, maxLength: 5}")
	notesField := extraField(t, "{key: notes, type: block}")
	ticketField := extraField(t, `{key: ticket, pattern: 'FOO-\d{1,9}'}`)
	areaField := extraField(t, "{key: area, type: enum, enumOptions: [cli, docs]}")
	areasField := extraField(t, "{key: areas, type: enums, enumOptions: [cli, docs, tests]}")

	tests := []struct {
		field    config.ExtraField
		metadata Metadata
		want     Metadata
	}{
		{prField, meta("pr", "#42"), meta("pr", 42)},
		{prField, meta("pr", "!7"), meta("pr", 7)},
		{prField, meta("pr", 12), meta("pr", 12)},
		{offsetField, meta("offset", "-3"), meta("offset", -3)},
		{nameField, meta("name", 123), meta("name", "123")},
		{nameField, meta("name", "  ann "), meta("name", "ann")},
		{notesField, meta("notes", "line one\nline two\n"), meta("notes", "line one\nline two")},
		{ticketField, meta("ticket", " FOO-1234 "), meta("ticket", "FOO-1234")},
		{areaField, meta("area", "Docs"), meta("area", "docs")},
		{areasField, meta("areas", "tests, CLI"), meta("areas", "cli, tests")},
		{areasField, meta("areas", "docs,docs"), meta("areas", "docs")},
		{offsetField, meta("offset", ""), nil},
		{areaField, meta("team", "core"), meta("team", "core")},
	}
	for _, test := range tests {
		got, problems := ApplyExtraFields([]config.ExtraField{test.field}, test.metadata)
		if len(problems) > 0 || !reflect.DeepEqual(got, test.want) {
			t.Errorf("%s reads %+v as %+v, %q, want %+v", test.field.Key, test.metadata, got, problems, test.want)
		}
	}
}

func TestExtraFieldsRejectValuesThatDoNotFit(t *testing.T) {
	prField := extraField(t, "{key: pr, type: int, minInt: 1, required: true}")
	nameField := extraField(t, "{key: name, minLength: 2, maxLength: 5}")
	ticketField := extraField(t, `{key: ticket, pattern: 'FOO-\d{1,9}'}`)
	areaField := extraField(t, "{key: area, type: enum, enumOptions: [cli, docs]}")
	areasField := extraField(t, "{key: areas, type: enums, enumOptions: [cli, docs, tests]}")

	tests := []struct {
		field    config.ExtraField
		metadata Metadata
		problem  string
	}{
		{prField, nil, `missing required field "pr"`},
		{prField, meta("pr", " "), `missing required field "pr"`},
		{prField, meta("pr", "abc"), `field "pr" expects an integer, got "abc"`},
		{prField, meta("pr", 1.5), `field "pr" expects an integer, got 1.5`},
		{prField, meta("pr", 0), `field "pr" must be at least 1, got 0`},
		{nameField, meta("name", "a"), `field "name" needs at least 2 characters, got 1`},
		{nameField, meta("name", "abcdef"), `field "name" allows at most 5 characters, got 6`},
		{nameField, meta("name", "a\nb"), `field "name" must be a single line, type block allows more`},
		{ticketField, meta("ticket", "BAR-1"), `field "ticket" must match FOO-\d{1,9}, got "BAR-1"`},
		{ticketField, meta("ticket", "xFOO-1"), `field "ticket" must match FOO-\d{1,9}, got "xFOO-1"`},
		{areaField, meta("area", "web"), `field "area" must be one of cli, docs, got "web"`},
		{areasField, meta("areas", "cli, web"), `field "areas" accepts only cli, docs, tests, got "web"`},
	}
	for _, test := range tests {
		_, problems := ApplyExtraFields([]config.ExtraField{test.field}, test.metadata)
		if !reflect.DeepEqual(problems, []string{test.problem}) {
			t.Errorf("%s rejects %+v with %q, want %q", test.field.Key, test.metadata, problems, test.problem)
		}
	}
}

func TestReadChangeOptionsRemembersKeysGivenWithoutAValue(t *testing.T) {
	kind := "fixed"
	input := NewChangeInput{
		Kind: &kind,
		Meta: []MetaEntry{{"pr", "7"}, {"ticket", ""}, {" team", " core "}},
	}
	options, err := ReadChangeOptions(defaultKinds, input, strings.NewReader(""))
	if err != nil {
		t.Fatal(err)
	}
	wantKind := config.Kind{Label: "Fixed", Bump: "patch", Breaking: config.AskBreaking}
	if options.Kind == nil || *options.Kind != wantKind {
		t.Errorf("kind = %+v", options.Kind)
	}
	if !reflect.DeepEqual(options.Metadata, meta("pr", 7, "team", "core")) {
		t.Errorf("metadata = %+v", options.Metadata)
	}
	if !reflect.DeepEqual(options.GivenKeys, []string{"pr", "ticket", "team"}) {
		t.Errorf("given keys = %q", options.GivenKeys)
	}
	if options.Body != nil || options.Breaking != Unanswered {
		t.Errorf("options = %+v", options)
	}
}

func TestReadChangeOptionsReadsTheBodyFromStdin(t *testing.T) {
	body := "-"
	options, err := ReadChangeOptions(defaultKinds, NewChangeInput{Body: &body}, strings.NewReader("* From stdin\n"))
	if err != nil || options.Body == nil || *options.Body != "* From stdin\n" {
		t.Errorf("options = %+v, %v", options, err)
	}
}

func TestReadChangeOptionsChecksTheBreakingOptionAgainstTheKind(t *testing.T) {
	tests := []struct {
		kind     string
		breaking BreakingAnswer
		message  string
	}{
		{"Added", Breaks, `--breaking contradicts kind "Added", which never breaks`},
		{"Removed", DoesNotBreak, `--no-breaking contradicts kind "Removed", which always breaks`},
	}
	for _, test := range tests {
		_, err := ReadChangeOptions(defaultKinds, NewChangeInput{Kind: &test.kind, Breaking: test.breaking}, strings.NewReader(""))
		if err == nil || err.Error() != test.message {
			t.Errorf("ReadChangeOptions = %v, want %q", err, test.message)
		}
	}
}
