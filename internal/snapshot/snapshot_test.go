package snapshot

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
	"time"

	"github.com/pkgshed/wandelzeug/internal/project"
)

const engine = "wandelzeug 1.2.3"

const settings = `replacements:
  - path: package.json
    find: '"version": "[^"]*"'
    replace: '"version": "{{version}}"'
`

// fixture lays out a project with a configuration, a changelog, two change
// files, a file that is no change file, and the target of a replacement.
func fixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write(t, root, ".changes/wandelzeug.yaml", settings)
	write(t, root, "CHANGELOG.md", "# Changelog\n\n<!-- wlz:releases -->\n")
	write(t, root, ".changes/unreleased/001-aaaaa-added-a.md", "---\nkind: Added\n---\n* A\n")
	write(t, root, ".changes/unreleased/002-bbbbb-fixed-b.md", "---\nkind: Fixed\n---\n* B\n")
	write(t, root, ".changes/unreleased/.gitkeep", "")
	write(t, root, "package.json", `{"version": "0.0.0"}`)
	return root
}

func write(t *testing.T, root, path, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func tokenOf(t *testing.T, root string) string {
	t.Helper()
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	inputs, err := Read(p)
	if err != nil {
		t.Fatal(err)
	}
	return inputs.Token(engine)
}

func TestTheTokenIsStableForTheSameInputs(t *testing.T) {
	root := fixture(t)
	first := tokenOf(t, root)
	if again := tokenOf(t, root); again != first {
		t.Errorf("token = %s, then %s", first, again)
	}
	if !regexp.MustCompile(`^wlz1:[A-Za-z0-9_-]{43}$`).MatchString(first) {
		t.Errorf("token %s lacks the form wlz1: and 43 characters of URL-safe base64", first)
	}
	// The same inputs in another directory give the same token, because
	// the paths count relative to the project root.
	if elsewhere := tokenOf(t, fixture(t)); elsewhere != first {
		t.Errorf("token in another directory = %s, want %s", elsewhere, first)
	}
}

func TestTheTokenPinsItsEncoding(t *testing.T) {
	// A change to this value changes every stored token, so it must come
	// with a new TokenPrefix. A script outside Go computed it from the
	// encoding that Token describes.
	const want = "wlz1:qtEpVgTE_UirTxJpA7s0pSapYsPXREawyYDdwqIBHH4"
	if got := tokenOf(t, fixture(t)); got != want {
		t.Errorf("token = %s, want %s", got, want)
	}
}

func TestEveryInputChangesTheToken(t *testing.T) {
	base := tokenOf(t, fixture(t))
	tests := []struct {
		name   string
		change func(t *testing.T, root string)
	}{
		{"configuration", func(t *testing.T, root string) {
			write(t, root, ".changes/wandelzeug.yaml", settings+"tagPrefix: release-\n")
		}},
		{"changelog", func(t *testing.T, root string) {
			write(t, root, "CHANGELOG.md", "# History\n\n<!-- wlz:releases -->\n")
		}},
		{"change file text", func(t *testing.T, root string) {
			write(t, root, ".changes/unreleased/001-aaaaa-added-a.md", "---\nkind: Added\n---\n* A, better\n")
		}},
		{"added change file", func(t *testing.T, root string) {
			write(t, root, ".changes/unreleased/003-ccccc-added-c.md", "---\nkind: Added\n---\n* C\n")
		}},
		{"removed change file", func(t *testing.T, root string) {
			if err := os.Remove(filepath.Join(root, ".changes/unreleased/002-bbbbb-fixed-b.md")); err != nil {
				t.Fatal(err)
			}
		}},
		{"renamed change file", func(t *testing.T, root string) {
			from := filepath.Join(root, ".changes/unreleased/002-bbbbb-fixed-b.md")
			if err := os.Rename(from, filepath.Join(root, ".changes/unreleased/002-bbbbb-fixed-c.md")); err != nil {
				t.Fatal(err)
			}
		}},
		{"replacement target", func(t *testing.T, root string) {
			write(t, root, "package.json", `{"version": "0.0.1"}`)
		}},
		{"missing replacement target", func(t *testing.T, root string) {
			if err := os.Remove(filepath.Join(root, "package.json")); err != nil {
				t.Fatal(err)
			}
		}},
	}
	for _, test := range tests {
		root := fixture(t)
		test.change(t, root)
		if got := tokenOf(t, root); got == base {
			t.Errorf("%s: the token stays %s", test.name, got)
		}
	}
}

func TestTheEngineChangesTheToken(t *testing.T) {
	p, err := project.Load(fixture(t))
	if err != nil {
		t.Fatal(err)
	}
	inputs, err := Read(p)
	if err != nil {
		t.Fatal(err)
	}
	if inputs.Token("wandelzeug 1.2.3") == inputs.Token("wandelzeug 1.2.4") {
		t.Error("two versions of the engine give the same token")
	}
}

func TestBytesThatMoveBetweenChangeFilesChangeTheToken(t *testing.T) {
	first := fixture(t)
	write(t, first, ".changes/unreleased/001-aaaaa-added-a.md", "---\nkind: Added\n---\n* A")
	write(t, first, ".changes/unreleased/002-bbbbb-fixed-b.md", "B\n")
	second := fixture(t)
	write(t, second, ".changes/unreleased/001-aaaaa-added-a.md", "---\nkind: Added\n---\n* AB")
	write(t, second, ".changes/unreleased/002-bbbbb-fixed-b.md", "\n")
	if tokenOf(t, first) == tokenOf(t, second) {
		t.Error("moving a byte from one change file into the other keeps the token")
	}
}

func TestTimesAndOtherFilesLeaveTheTokenAlone(t *testing.T) {
	root := fixture(t)
	base := tokenOf(t, root)
	later := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	for _, path := range []string{"CHANGELOG.md", ".changes/unreleased/001-aaaaa-added-a.md", "package.json"} {
		if err := os.Chtimes(filepath.Join(root, path), later, later); err != nil {
			t.Fatal(err)
		}
	}
	write(t, root, ".changes/unreleased/notes.txt", "not a change file")
	write(t, root, "README.md", "# aurora\n")
	// Other tools share .changes, and their entries stay out.
	write(t, root, ".changes/frz.yaml", "::: not even YAML")
	write(t, root, ".changes/frz/state.json", "{}")
	if got := tokenOf(t, root); got != base {
		t.Errorf("token = %s after touching files and adding others, want %s", got, base)
	}
}
