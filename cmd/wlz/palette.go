package main

import (
	"strconv"

	"github.com/pkgshed/grundzeug/cliapp"

	"github.com/pkgshed/wandelzeug/internal/plural"
)

// palette paints the reports of the commands with the palette that the
// programs of pkgshed share, and adds what only wlz paints: paths in the
// form that messages show, and counts with their nouns.
type palette struct {
	cliapp.Palette
}

func (rt *runtime) palette() palette {
	return palette{Palette: rt.Palette()}
}

// path paints a path, in the form that messages show.
func (p palette) path(path string) string {
	return p.Literal(display(path))
}

// count words a count with its noun, such as "3 changes", and paints the
// number.
func (p palette) count(count int, noun string) string {
	return p.Number(strconv.Itoa(count)) + " " + plural.Noun(count, noun)
}
