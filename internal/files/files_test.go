package files

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestListSortsNamesAndTreatsAMissingDirectoryAsEmpty(t *testing.T) {
	directory := t.TempDir()
	for _, name := range []string{"b.md", "a.md", "C.md"} {
		if err := os.WriteFile(filepath.Join(directory, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	names, err := List(directory)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"C.md", "a.md", "b.md"}; !slices.Equal(names, want) {
		t.Errorf("List = %v, want %v", names, want)
	}

	missing, err := List(filepath.Join(directory, "missing"))
	if err != nil || len(missing) != 0 {
		t.Errorf("List of a missing directory = %v, %v", missing, err)
	}
}

func TestReadOptionalReportsAMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "notes.md")
	if _, found, err := ReadOptional(path); found || err != nil {
		t.Errorf("ReadOptional of a missing file = %v, %v", found, err)
	}

	if err := Write(path, "text"); err != nil {
		t.Fatal(err)
	}
	content, found, err := ReadOptional(path)
	if content != "text" || !found || err != nil {
		t.Errorf("ReadOptional = %q, %v, %v", content, found, err)
	}
}

func TestWriteNewKeepsAnExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "draft.md")
	created, err := WriteNew(path, "first")
	if !created || err != nil {
		t.Fatalf("first WriteNew = %v, %v", created, err)
	}

	created, err = WriteNew(path, "second")
	if created || err != nil {
		t.Errorf("second WriteNew = %v, %v, want false", created, err)
	}
	if content, _, _ := ReadOptional(path); content != "first" {
		t.Errorf("content = %q, want the first", content)
	}
}

func TestDisplayIsRelativeToTheWorkingDirectory(t *testing.T) {
	directory := t.TempDir()
	t.Chdir(directory)
	if got := Display(filepath.Join(directory, ".changes", "config.yaml")); got != filepath.Join(".changes", "config.yaml") {
		t.Errorf("Display = %q", got)
	}
	if got := Display(directory); got != "." {
		t.Errorf("Display of the working directory = %q, want .", got)
	}
}
