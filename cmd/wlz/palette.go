package main

import (
	"strconv"

	"github.com/pkgshed/wandelzeug/internal/plural"
	"github.com/pkgshed/wandelzeug/internal/terminal"
)

// palette paints the reports of the commands on standard output. Its
// colours follow the help, which kong-help paints: what one types, such as
// a path or a commit, is cyan. A verb tells at a glance what happened:
// green for something new or done, yellow for a change or a warning, red
// for a removal, and faint where nothing changed. Numbers, versions among
// them, are red, and web addresses are blue and underlined, as links look.
// Without a terminal, the palette leaves the text plain.
type palette struct {
	painter terminal.Painter
}

func (rt *runtime) palette() palette {
	return palette{painter: rt.painter}
}

// success paints a verb for something new or done, such as created.
func (p palette) success(verb string) string {
	return p.painter.Paint(verb, terminal.Bold, terminal.Green)
}

// change paints a verb for a change to something that exists, such as updated.
func (p palette) change(verb string) string {
	return p.painter.Paint(verb, terminal.Bold, terminal.Yellow)
}

// warning paints a verb that wants attention, such as stopped.
func (p palette) warning(verb string) string {
	return p.painter.Paint(verb, terminal.Bold, terminal.Yellow)
}

// removal paints a verb for something removed.
func (p palette) removal(verb string) string {
	return p.painter.Paint(verb, terminal.Bold, terminal.Red)
}

// muted paints what recedes, such as a verb where nothing changed.
func (p palette) muted(text string) string {
	return p.painter.Paint(text, terminal.Faint)
}

// literal paints what one could type, such as a commit or an option.
func (p palette) literal(text string) string {
	return p.painter.Paint(text, terminal.Cyan)
}

// path paints a path, in the form that messages show.
func (p palette) path(path string) string {
	return p.literal(display(path))
}

// number paints a number or a version.
func (p palette) number(text string) string {
	return p.painter.Paint(text, terminal.Red)
}

// link paints a web address.
func (p palette) link(url string) string {
	return p.painter.Paint(url, terminal.Blue, terminal.Underline)
}

// count words a count with its noun, such as "3 changes", and paints the
// number.
func (p palette) count(count int, noun string) string {
	return p.number(strconv.Itoa(count)) + " " + plural.Noun(count, noun)
}
