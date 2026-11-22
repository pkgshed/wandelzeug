package changes

import (
	"reflect"
	"strings"
	"testing"

	"github.com/pkgshed/wandelzeug/internal/config"
)

var defaultKinds = config.Default().Kinds

const example = "---\nkind: Added\npr: 42\n---\n* Support for TOML config\n"

func mustParseChange(t *testing.T, text string) Change {
	t.Helper()
	parsed, err := ParseChange(text, defaultKinds)
	if err != nil {
		t.Fatalf("ParseChange(%q): %v", text, err)
	}
	return parsed
}

func TestParseChangeReadsTheDocumentedFormat(t *testing.T) {
	want := change("Added", "* Support for TOML config", meta("pr", 42))
	if got := mustParseChange(t, example); !reflect.DeepEqual(got, want) {
		t.Errorf("ParseChange = %+v, want %+v", got, want)
	}
}

func TestSerializeChangeWritesWhatParseChangeReads(t *testing.T) {
	original := change("Fixed", "* Crash on start\n* Hang on exit", meta("mr", "!7", "pr", 3))
	if got := mustParseChange(t, SerializeChange(original)); !reflect.DeepEqual(got, original) {
		t.Errorf("round trip = %+v, want %+v", got, original)
	}
	if got := SerializeChange(change("Added", "* Support for TOML config", meta("pr", 42))); got != example {
		t.Errorf("SerializeChange = %q, want %q", got, example)
	}
}

func TestSerializeChangeWritesTextWithLineBreaksAsALiteralBlock(t *testing.T) {
	original := change("Changed", "* Rename a flag", meta(
		"notes", "Use -n instead.\n\nScripts: need an update.",
		"n", " indented\nsecond",
	))
	text := SerializeChange(original)
	want := strings.Join([]string{
		"---",
		"kind: Changed",
		"notes: |-",
		"  Use -n instead.",
		"",
		"  Scripts: need an update.",
		`"n": |2-`,
		"   indented",
		"  second",
		"---",
		"* Rename a flag",
		"",
	}, "\n")
	if text != want {
		t.Errorf("SerializeChange =\n%s\nwant\n%s", text, want)
	}
	if got := mustParseChange(t, text); !reflect.DeepEqual(got, original) {
		t.Errorf("round trip = %+v, want %+v", got, original)
	}
}

func TestParseChangeMatchesKindsWithoutRegardToCase(t *testing.T) {
	if got := mustParseChange(t, "---\nkind: fixed\n---\n* Crash\n").Kind; got != "Fixed" {
		t.Errorf("kind = %q", got)
	}
}

func TestParseChangeLeavesOutEmptyFrontMatterValues(t *testing.T) {
	if got := mustParseChange(t, "---\nkind: Fixed\npr:\n---\n* Crash\n").Metadata; len(got) != 0 {
		t.Errorf("metadata = %+v", got)
	}
}

func TestParseChangeRejectsMalformedFiles(t *testing.T) {
	tests := map[string]string{
		"* Crash\n":                                      "missing front matter",
		"---\nkind: Fixed\n* Crash\n":                    "unterminated front matter",
		"---\npr: 1\n---\n* Crash\n":                     "kind is missing",
		"---\nkind: Improved\n---\n* Crash\n":            `unknown kind "Improved"`,
		"---\nkind: Fixed\n---\n\n":                      "body is empty",
		"---\nkind: Fixed\n---\n* \n":                    "body is empty",
		"---\nkind: Fixed\ntitle: Crash\n---\n* Crash\n": `metadata key "title" is reserved`,
		"---\nkind: Fixed\nprs: [1, 2]\n---\n* Crash\n":  `metadata "prs" must be a string`,
		"---\n- a list\n---\n* Crash\n":                  "front matter must be a mapping",
	}
	for text, message := range tests {
		_, err := ParseChange(text, defaultKinds)
		if err == nil || !strings.Contains(err.Error(), message) {
			t.Errorf("ParseChange(%q) = %v, want %q", text, err, message)
		}
	}
}

func TestBreakingFollowsTheKindAndTheStatedAnswer(t *testing.T) {
	tests := []struct {
		kind  string
		entry string
		want  bool
	}{
		{"Fixed", "", false},
		{"Fixed", "breaking: true\n", true},
		{"Fixed", "breaking: false\n", false},
		{"Fixed", "breaking:\n", false},
		{"Removed", "", true},
		{"Removed", "breaking: true\n", true},
		{"Added", "", false},
		{"Added", "breaking: false\n", false},
	}
	for _, test := range tests {
		text := "---\nkind: " + test.kind + "\n" + test.entry + "---\n* Change\n"
		if got := mustParseChange(t, text).Breaking; got != test.want {
			t.Errorf("a %s change with %q breaks: %v, want %v", test.kind, test.entry, got, test.want)
		}
	}
}

func TestAStatedAnswerMustAgreeWithTheKind(t *testing.T) {
	tests := []struct{ kind, entry, message string }{
		{"Added", "breaking: true", `breaking: true contradicts kind "Added", which never breaks`},
		{"Removed", "breaking: false", `breaking: false contradicts kind "Removed", which always breaks`},
		{"Fixed", "breaking: yes", "breaking must be true or false"},
	}
	for _, test := range tests {
		text := "---\nkind: " + test.kind + "\n" + test.entry + "\n---\n* Change\n"
		_, err := ParseChange(text, defaultKinds)
		if err == nil || err.Error() != test.message {
			t.Errorf("a %s change with %q = %v, want %q", test.kind, test.entry, err, test.message)
		}
	}
}

func TestParseChangeFileReadsEmptyChanges(t *testing.T) {
	tests := map[string]string{
		"---\nempty: true\n---\n":                     "",
		"---\nempty: true\n---\nRefactoring only\n":   "Refactoring only",
		"---\nempty: true\n---\nLine one\nLine two\n": "Line one\nLine two",
	}
	for text, reason := range tests {
		file, err := ParseChangeFile(text, defaultKinds)
		if err != nil || file != (EmptyChange{Reason: reason}) {
			t.Errorf("ParseChangeFile(%q) = %+v, %v", text, file, err)
		}
		if got := SerializeEmptyChange(EmptyChange{Reason: reason}); got != text {
			t.Errorf("SerializeEmptyChange = %q, want %q", got, text)
		}
	}
}

func TestParseChangeFileReadsAChangeAsAChange(t *testing.T) {
	file, err := ParseChangeFile(example, defaultKinds)
	want := change("Added", "* Support for TOML config", meta("pr", 42))
	if err != nil || !reflect.DeepEqual(file, want) {
		t.Errorf("ParseChangeFile = %+v, %v", file, err)
	}
}

func TestParseChangeFileRejectsMalformedEmptyChanges(t *testing.T) {
	tests := map[string]string{
		"---\nempty: false\n---\n":                    "empty must be true",
		"---\nempty: yes\n---\n":                      "empty must be true",
		"---\nempty: true\nkind: Added\npr: 7\n---\n": `an empty change holds nothing besides its reason, found "kind", "pr"`,
	}
	for text, message := range tests {
		_, err := ParseChangeFile(text, defaultKinds)
		if err == nil || err.Error() != message {
			t.Errorf("ParseChangeFile(%q) = %v, want %q", text, err, message)
		}
	}
}

func TestParseChangeRefusesAnEmptyChange(t *testing.T) {
	_, err := ParseChange("---\nempty: true\n---\n", defaultKinds)
	if err == nil || err.Error() != `empty: true marks an empty change, which "wlz new --empty" records` {
		t.Errorf("ParseChange = %v", err)
	}
}

func TestSerializeChangeWritesBreakingOnlyForABreakingChange(t *testing.T) {
	original := breakingChange("Fixed", "* Crash", meta("pr", 7))
	text := SerializeChange(original)
	if text != "---\nkind: Fixed\nbreaking: true\npr: 7\n---\n* Crash\n" {
		t.Errorf("SerializeChange = %q", text)
	}
	if got := mustParseChange(t, text); !reflect.DeepEqual(got, original) {
		t.Errorf("round trip = %+v", got)
	}
	if strings.Contains(SerializeChange(change("Fixed", "* Crash", nil)), "breaking") {
		t.Error("a change that does not break says breaking")
	}
}

func TestSplitFrontMatterToleratesABOMAndWindowsLineBreaks(t *testing.T) {
	document, err := SplitFrontMatter("\ufeff---\r\nkind: Fixed\r\n---\r\n\r\n* Crash\r\n")
	want := FrontMatterDocument{FrontMatter: "kind: Fixed", Body: "* Crash"}
	if err != nil || document != want {
		t.Errorf("SplitFrontMatter = %+v, %v", document, err)
	}
}
