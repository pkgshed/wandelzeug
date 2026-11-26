// Package files reads and writes files the way every command of wandelzeug
// needs: missing files and directories count as empty, listings come in a
// stable order, and paths in messages are relative to the working directory.
package files

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

// Display formats a path relative to the working directory for messages.
// A path outside the working directory keeps its relative form with "..".
func Display(path string) string {
	workingDirectory, err := os.Getwd()
	if err != nil {
		return path
	}
	relative, err := filepath.Rel(workingDirectory, path)
	if err != nil {
		return path
	}
	return relative
}

// List returns the names in a directory, sorted by their bytes, so the
// order never depends on the locale. A missing directory has no entries.
func List(directory string) ([]string, error) {
	entries, err := os.ReadDir(directory)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	slices.Sort(names)
	return names, nil
}

// ReadOptional reads a text file. It reports false when the file does not
// exist.
func ReadOptional(path string) (string, bool, error) {
	content, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return string(content), true, nil
}

// Content is a file as it was read into memory: its path, its text, and
// whether it exists.
type Content struct {
	Path  string
	Text  string
	Found bool
}

// ReadContent reads a file into memory. A missing file is no error, and
// its content reports it as not found.
func ReadContent(path string) (Content, error) {
	text, found, err := ReadOptional(path)
	return Content{Path: path, Text: text, Found: found}, err
}

// Exists reports whether a file or directory exists at the path.
func Exists(path string) (bool, error) {
	_, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

// WriteNew creates a file with the content unless the path exists already.
// It reports whether it created the file.
func WriteNew(path, content string) (bool, error) {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	_, writeErr := file.WriteString(content)
	closeErr := file.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return false, err
	}
	return true, nil
}

// Write replaces the content of a file, or creates it.
func Write(path, content string) error {
	return os.WriteFile(path, []byte(content), 0o644)
}
