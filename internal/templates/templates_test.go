package templates

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

// fixtures holds what mustache.js 4.2.0 made of templates, as the
// TypeScript versions of wandelzeug rendered them, so the Go engine stays
// compatible with existing configurations.
type fixtures struct {
	Renders []struct {
		Name     string            `json:"name"`
		Template string            `json:"template"`
		View     View              `json:"view"`
		Partials map[string]string `json:"partials"`
		Output   string            `json:"output"`
	} `json:"renders"`
	Parses []struct {
		Template    string   `json:"template"`
		Names       []string `json:"names"`
		Partials    []string `json:"partials"`
		LiteralText string   `json:"literalText"`
	} `json:"parses"`
	Errors []struct {
		Source string  `json:"source"`
		Error  *string `json:"error"`
	} `json:"errors"`
}

func loadFixtures(t *testing.T) fixtures {
	t.Helper()
	content, err := os.ReadFile("testdata/mustachejs.json")
	if err != nil {
		t.Fatal(err)
	}
	var loaded fixtures
	if err := json.Unmarshal(content, &loaded); err != nil {
		t.Fatal(err)
	}
	return loaded
}

func mustParse(t *testing.T, source string) *Template {
	t.Helper()
	template, err := Parse(source)
	if err != nil {
		t.Fatalf("Parse(%q): %v", source, err)
	}
	return template
}

func TestRenderMatchesMustacheJS(t *testing.T) {
	for _, fixture := range loadFixtures(t).Renders {
		t.Run(fixture.Name, func(t *testing.T) {
			template := mustParse(t, fixture.Template)
			got, err := template.RenderWithPartials(fixture.View, fixture.Partials)
			if err != nil {
				t.Fatal(err)
			}
			if got != fixture.Output {
				t.Errorf("render = %q, want %q", got, fixture.Output)
			}
		})
	}
}

func TestParseDescribesTemplatesAsMustacheJS(t *testing.T) {
	for _, fixture := range loadFixtures(t).Parses {
		template := mustParse(t, fixture.Template)
		if !slices.Equal(template.Names, fixture.Names) {
			t.Errorf("names of %q = %q, want %q", fixture.Template, template.Names, fixture.Names)
		}
		if !slices.Equal(template.Partials, fixture.Partials) {
			t.Errorf("partials of %q = %q, want %q", fixture.Template, template.Partials, fixture.Partials)
		}
		if template.LiteralText != fixture.LiteralText {
			t.Errorf("literal text of %q = %q, want %q", fixture.Template, template.LiteralText, fixture.LiteralText)
		}
	}
}

// TestParseFailsAsMustacheJS compares the messages without regard to case,
// because Go error messages start in lower case.
func TestParseFailsAsMustacheJS(t *testing.T) {
	for _, fixture := range loadFixtures(t).Errors {
		_, err := Parse(fixture.Source)
		switch {
		case fixture.Error == nil && err != nil:
			t.Errorf("Parse(%q) failed: %v", fixture.Source, err)
		case fixture.Error != nil && err == nil:
			t.Errorf("Parse(%q) succeeded, want %q", fixture.Source, *fixture.Error)
		case fixture.Error != nil && !strings.EqualFold(err.Error(), *fixture.Error):
			t.Errorf("Parse(%q) = %q, want %q", fixture.Source, err, *fixture.Error)
		}
	}
}

func TestRenderTakesGoValues(t *testing.T) {
	template := mustParse(t, "{{#changes}}{{n}}{{text}};{{/changes}}{{count}}")
	view := View{
		"changes": []View{{"n": 1, "text": "a"}, {"n": int64(2), "text": "b"}},
		"count":   2,
	}
	if got := template.Render(view); got != "1a;2b;2" {
		t.Errorf("Render = %q", got)
	}
}

func TestIsFieldName(t *testing.T) {
	tests := map[string]bool{"pr": true, "_private2": true, "2nd": false, "pr-id": false, "": false}
	for text, want := range tests {
		if got := IsFieldName(text); got != want {
			t.Errorf("IsFieldName(%q) = %v, want %v", text, got, want)
		}
	}
}
