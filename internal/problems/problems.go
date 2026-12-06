// Package problems reports the problems of a file, such as the marker
// problems of the changelog or the problems of a draft, so that a message
// can list them one per line below a count.
package problems

import "strings"

// Error is a file with problems. Hint says how to get past them, if
// anything does.
type Error struct {
	// Path is the file as messages show it, such as "CHANGELOG.md".
	Path     string
	Problems []string
	Hint     string
}

// Error lists the problems, each on a line of its own after the path.
func (e *Error) Error() string {
	lines := make([]string, len(e.Problems))
	for index, problem := range e.Problems {
		lines[index] = e.Path + ": " + problem
	}
	return strings.Join(lines, "\n")
}

// Help returns the hint.
func (e *Error) Help() string { return e.Hint }
