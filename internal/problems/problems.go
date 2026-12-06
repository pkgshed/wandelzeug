// Package problems reports the problems of a file, such as the marker
// problems of the changelog or the problems of a draft, so that a message
// can list them one per line below a count.
package problems

import "github.com/pkgshed/wandelzeug/internal/plural"

// Error is a file with problems. Hint says how to get past them, if
// anything does.
type Error struct {
	// Path is the file as messages show it, such as "CHANGELOG.md".
	Path     string
	Problems []string
	Hint     string
}

// Error counts the problems, such as "2 problems". Lines lists them.
func (e *Error) Error() string {
	return plural.Count(len(e.Problems), "problem")
}

// Lines lists the problems, each after the path, such as
// "CHANGELOG.md: line 3: unknown wlz marker".
func (e *Error) Lines() []string {
	lines := make([]string, len(e.Problems))
	for index, problem := range e.Problems {
		lines[index] = e.Path + ": " + problem
	}
	return lines
}

// Help returns the hint.
func (e *Error) Help() string { return e.Hint }
