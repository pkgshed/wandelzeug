package changelog

import (
	"reflect"
	"strings"
	"testing"

	"github.com/pkgshed/wandelzeug/internal/changes"
)

func TestHashNotesIsH1AndTheBase64OfTheFirst128BitsOfSHA256(t *testing.T) {
	// The first 16 bytes of SHA-256("x") are 2d711642b726b04401627ca9fbac32f5.
	if hash := HashNotes("x"); hash != "h1:LXEWQrcmsEQBYnyp+6wy9Q" {
		t.Errorf("hash = %s", hash)
	}
	if HashNotes("* Fix") == HashNotes("* Fixed") {
		t.Error("different notes share a hash")
	}
}

func TestAHashWithThePaddingOfVersion021ParsesIntoTheShortForm(t *testing.T) {
	short := HashNotes("x")
	parsed, err := parseReleaseData("date=2026-11-17 hash="+string(short)+"==", "Fixed:\n  - body: \"* Crash\"")
	if err != nil || parsed.Hash != short {
		t.Errorf("hash = %s, %v", parsed.Hash, err)
	}
}

func roundTrip(t *testing.T, data ReleaseData) ReleaseData {
	t.Helper()
	parsed, err := parseReleaseData(formatDataAttributes(data), strings.Join(formatDataChanges(data.Changes), "\n"))
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

func richData() ReleaseData {
	return ReleaseData{
		Date: "2026-11-17",
		Hash: HashNotes("notes"),
		Changes: []changes.Change{
			{
				Kind:     "Added",
				Breaking: true,
				Metadata: changes.Metadata{
					{Key: "pr", Value: changes.Number(42)},
					{Key: "draft", Value: changes.Bool(true)},
					{Key: "team", Value: changes.Text("core")},
				},
				Body: "* Support for TOML config\n\n  ```toml\n  key = 1\n  ```",
			},
			change("Fixed", "  * Indented first line"),
			{Kind: "Fixed", Metadata: changes.Metadata{{Key: "note", Value: changes.Text("a --> b")}}, Body: "* A --!> B"},
		},
	}
}

func TestADataBlockParsesBackIntoTheSameData(t *testing.T) {
	data := richData()
	if got := roundTrip(t, data); !reflect.DeepEqual(got, data) {
		t.Errorf("round trip = %+v, want %+v", got, data)
	}
}

func TestADataBlockNeverHoldsTheEndOfAnHTMLComment(t *testing.T) {
	text := strings.Join(formatDataChanges(richData().Changes), "\n")
	if commentEnd.MatchString(text) || !strings.Contains(text, `note: "a -\x2D> b"`) {
		t.Errorf("text =\n%s", text)
	}
}

func TestTheChangesGroupByKindInTheOrderOfTheirFirstChange(t *testing.T) {
	got := formatDataChanges([]changes.Change{
		{Kind: "Added", Metadata: changes.Metadata{{Key: "pr", Value: changes.Number(7)}}, Body: "* One\n* Two"},
		change("Fixed", "* Crash"),
		{Kind: "Added", Breaking: true, Metadata: changes.Metadata{{Key: "pr", Value: changes.Number(8)}}, Body: "* Three"},
	})
	want := []string{
		"Added:",
		"  - pr: 7",
		"    body: |-",
		"      * One",
		"      * Two",
		"  - breaking: true",
		"    pr: 8",
		`    body: "* Three"`,
		"Fixed:",
		`  - body: "* Crash"`,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("formatDataChanges =\n%s", strings.Join(got, "\n"))
	}
}

func TestAChangeWithoutBreakingTrueDoesNotBreakWhateverItsKind(t *testing.T) {
	parsed, err := parseReleaseData("date=2026-11-17 hash="+string(HashNotes("x")), "Removed:\n  - body: \"* Option\"")
	if err != nil || !reflect.DeepEqual(parsed.Changes, []changes.Change{change("Removed", "* Option")}) {
		t.Errorf("changes = %+v, %v", parsed.Changes, err)
	}
}

func TestAKindThatHoldsACommentEndStaysInsideTheComment(t *testing.T) {
	data := richData()
	data.Changes = []changes.Change{change("A --> B", "* x")}
	if lines := formatDataChanges(data.Changes); lines[0] != `"A -\x2D> B":` {
		t.Errorf("kind line = %s", lines[0])
	}
	if kind := roundTrip(t, data).Changes[0].Kind; kind != "A --> B" {
		t.Errorf("kind = %q", kind)
	}
}

func TestBrokenDataBlocksFail(t *testing.T) {
	attributes := "date=2026-11-17 hash=" + string(HashNotes("x"))
	const fixed = "Fixed:\n  - body: \"* Crash\""
	tests := []struct{ head, yaml, message string }{
		{"", fixed, "the data block needs date=YYYY-MM-DD"},
		{"date=2026-13-01 hash=" + string(HashNotes("x")), fixed, "needs date=YYYY-MM-DD"},
		{"date=2026-11-17 hash=h1:short", fixed, `needs hash= with "h1:"`},
		{attributes + " author=me", fixed, `unknown data attribute "author=me"`},
		{attributes + " date=2026-11-18", fixed, "date appears twice"},
		{attributes, "", "the data block must map each kind to a list of changes"},
		{attributes, `- body: "* Fix"`, "the data block must map each kind to a list of changes"},
		{attributes, "Fixed: []", "Fixed must hold a non-empty list of changes"},
		{attributes, "Fixed:\n  - pr: 1", "Fixed[0]: body is missing"},
		{attributes, "Fixed:\n  - body: \"* \"", "Fixed[0]: body is empty"},
		{attributes, "Fixed:\n  - kind: Added\n    body: \"* x\"", "Fixed[0]: kind comes from the group that holds the change"},
	}
	for _, test := range tests {
		_, err := parseReleaseData(test.head, test.yaml)
		if err == nil || !strings.Contains(err.Error(), test.message) {
			t.Errorf("parseReleaseData(%q, %q) = %v, want %q", test.head, test.yaml, err, test.message)
		}
	}
}

func TestUsedDefinitionsFollowTheNotesInTheirOrderOnceEach(t *testing.T) {
	p := projectWith(t, `extraFields: [{key: issue, pattern: 'FOO-\d+', url: 'https://jira.corp.com/browse/{{issue}}'}]`)
	parsed := document(t, lines(
		anchor, "", LinksBegin,
		"[`1.1.0`]: https://example.com/compare/v1.0.0...v1.1.0",
		"[`1.0.0`]: https://example.com/releases/tag/v1.0.0",
		"[FOO-1]: https://tracker.example.com/FOO-1",
		LinksEnd, "",
	))
	notes := "## [`1.1.0`] (2026-11-18)\n\n* Fixes [FOO-2] and [FOO-1]\n* Again [FOO-2]"
	want := []string{
		"[`1.1.0`]: https://example.com/compare/v1.0.0...v1.1.0",
		"[FOO-2]: https://jira.corp.com/browse/FOO-2",
		"[FOO-1]: https://tracker.example.com/FOO-1",
	}
	if got := UsedDefinitions(p, parsed, notes); !reflect.DeepEqual(got, want) {
		t.Errorf("UsedDefinitions = %q", got)
	}
	if got := UsedDefinitions(p, parsed, "## 1.1.0\n\n* Fix"); len(got) != 0 {
		t.Errorf("UsedDefinitions without references = %q", got)
	}
}

func TestWithDefinitionsAppendsTheDefinitionsAfterABlankLine(t *testing.T) {
	if got := WithDefinitions("## 1.0.0\n\n* [FOO-1]\n", []string{"[FOO-1]: https://x"}); got != "## 1.0.0\n\n* [FOO-1]\n\n[FOO-1]: https://x" {
		t.Errorf("WithDefinitions = %q", got)
	}
	if got := WithDefinitions("## 1.0.0\n", nil); got != "## 1.0.0\n" {
		t.Errorf("WithDefinitions without definitions = %q", got)
	}
}
