package changes

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"testing"
)

const id FragmentID = "k7m2q"

func TestTheDefaultFileNameJoinsSequenceIDKindAndTitle(t *testing.T) {
	p := projectWith(t, "/project", "")
	got := FragmentFileName(p, 1, id, change("Added", "* Support for TOML config", nil))
	if got != "001-k7m2q-added-support-for-toml-config.md" {
		t.Errorf("FragmentFileName = %q", got)
	}
}

func TestAnEmptyFragmentNameLeavesSequenceAndID(t *testing.T) {
	p := projectWith(t, "/project", "fragmentName: ''")
	if got := FragmentFileName(p, 12, id, change("Fixed", "* A", nil)); got != "012-k7m2q.md" {
		t.Errorf("FragmentFileName = %q", got)
	}
}

func TestAnOptionalPullRequestAppearsOnlyWhenGiven(t *testing.T) {
	p := projectWith(t, "/project", "fragmentName: '{{#pr}}{{pr}}-{{/pr}}{{kind}}-{{title}}'\ntitleMaxLength: 11\n")
	withPR := change("Fixed", "* Crash on empty input", meta("pr", 42))
	withoutPR := change("Fixed", "* Crash on empty input", nil)
	if got := FragmentFileName(p, 7, id, withPR); got != "007-k7m2q-42-fixed-crash-on.md" {
		t.Errorf("with a pull request = %q", got)
	}
	if got := FragmentFileName(p, 7, id, withoutPR); got != "007-k7m2q-fixed-crash-on.md" {
		t.Errorf("without a pull request = %q", got)
	}
}

func TestAnEmptyChangeGetsAFileNameOfItsOwn(t *testing.T) {
	if got := EmptyFileName(3, id); got != "003-k7m2q-empty.md" {
		t.Errorf("EmptyFileName = %q", got)
	}
}

func TestEncodeFragmentIDMapsTheLowFiveBitsOfEachByte(t *testing.T) {
	tests := map[string][]byte{
		"09az1": {0, 9, 10, 31, 0b1110_0001},
		"jkmnv": {18, 19, 20, 21, 27},
	}
	for want, input := range tests {
		if got, err := EncodeFragmentID(input); err != nil || string(got) != want {
			t.Errorf("EncodeFragmentID(%v) = %q, %v, want %q", input, got, err, want)
		}
	}
}

func TestEncodeFragmentIDNeedsFiveBytes(t *testing.T) {
	for _, length := range []int{0, 4, 6} {
		_, err := EncodeFragmentID(make([]byte, length))
		want := "a fragment ID needs 5 bytes, got " + string(rune('0'+length))
		if err == nil || err.Error() != want {
			t.Errorf("EncodeFragmentID of %d bytes = %v, want %q", length, err, want)
		}
	}
}

func TestRandomFragmentIDDrawsFiveCharactersOfCrockfordsBase32(t *testing.T) {
	pattern := regexp.MustCompile(`^[0-9a-hjkmnp-tv-z]{5}$`)
	if got := RandomFragmentID(); !pattern.MatchString(string(got)) {
		t.Errorf("RandomFragmentID = %q", got)
	}
}

func TestNextSequenceFollowsTheHighestNumberedFragment(t *testing.T) {
	if got := NextSequence(nil); got != 1 {
		t.Errorf("NextSequence of none = %d", got)
	}
	names := []string{".gitkeep", "001-a.md", "010-k7m2q-b.md", "notes.txt", "x.md", "011.txt"}
	if got := NextSequence(names); got != 11 {
		t.Errorf("NextSequence = %d, want 11", got)
	}
}

func TestRecordedChangesLoadInSequenceOrder(t *testing.T) {
	root := t.TempDir()
	p := projectWith(t, root, "")
	first, err := RecordChange(p, change("Fixed", "* First", nil))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RecordChangeFile(p, EmptyChange{Reason: "CI only"}); err != nil {
		t.Fatal(err)
	}
	if _, err := RecordChange(p, breakingChange("Removed", "* Second", nil)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p.UnreleasedPath(), "manual.md"), []byte("---\nkind: Added\n---\n* Last\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	unreleased, err := LoadUnreleased(p)
	if err != nil {
		t.Fatal(err)
	}
	var bodies []string
	for _, fragment := range unreleased.Fragments {
		bodies = append(bodies, fragment.Body)
	}
	if want := []string{"* First", "* Second", "* Last"}; !reflect.DeepEqual(bodies, want) {
		t.Errorf("bodies = %q, want %q", bodies, want)
	}
	if unreleased.Fragments[0].Path != first || unreleased.Fragments[0].Sequence != 1 {
		t.Errorf("first fragment = %+v", unreleased.Fragments[0])
	}
	if len(unreleased.Empty) != 1 || unreleased.Empty[0].Reason != "CI only" {
		t.Errorf("empty changes = %+v", unreleased.Empty)
	}
}

func TestLoadUnreleasedNamesTheFileOfAProblem(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	p := projectWith(t, root, "")
	if err := os.MkdirAll(p.UnreleasedPath(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p.UnreleasedPath(), "001-bad.md"), []byte("* no front matter\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := LoadUnreleased(p)
	want := `parse .changes/unreleased/001-bad.md: missing front matter, the first line must be "---"`
	if err == nil || err.Error() != want {
		t.Errorf("LoadUnreleased = %v, want %q", err, want)
	}
}
