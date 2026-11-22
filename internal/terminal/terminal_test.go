package terminal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPaintGivesTextItsAttributesWhenActive(t *testing.T) {
	tests := []struct {
		name       string
		painter    Painter
		text       string
		attributes []Attribute
		want       string
	}{
		{"one attribute", ActivePainter(), "kept", []Attribute{Faint}, "\x1b[2mkept\x1b[0m"},
		{"several attributes", ActivePainter(), "created", []Attribute{Bold, Green}, "\x1b[1;32mcreated\x1b[0m"},
		{"no attributes", ActivePainter(), "plain", nil, "plain"},
		{"empty text", ActivePainter(), "", []Attribute{Cyan}, ""},
		{"zero painter", Painter{}, "created", []Attribute{Bold, Green}, "created"},
	}
	for _, test := range tests {
		got := test.painter.Paint(test.text, test.attributes...)
		if got != test.want {
			t.Errorf("%s: Paint(%q) = %q, want %q", test.name, test.text, got, test.want)
		}
	}
}

func TestPaintingFollowsNoColorAndDumbTerminals(t *testing.T) {
	tests := []struct {
		env  map[string]string
		want bool
	}{
		{map[string]string{}, true},
		{map[string]string{"TERM": "xterm-256color"}, true},
		{map[string]string{"NO_COLOR": ""}, true},
		{map[string]string{"NO_COLOR": "1"}, false},
		{map[string]string{"TERM": "dumb"}, false},
	}
	for _, test := range tests {
		getenv := func(name string) string { return test.env[name] }
		if got := paintingAllowed(getenv); got != test.want {
			t.Errorf("paintingAllowed with %v = %t, want %t", test.env, got, test.want)
		}
	}
}

func TestPainterForAFileThatIsNoTerminalPaintsNothing(t *testing.T) {
	file, err := os.Create(filepath.Join(t.TempDir(), "output"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	allowAll := func(string) string { return "" }
	if got := PainterFor(file, allowAll); got != (Painter{}) {
		t.Errorf("PainterFor(regular file) = %+v, want the zero painter", got)
	}
}
