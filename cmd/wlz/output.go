package main

import (
	"bytes"
	"encoding/json"
	"io"
	"regexp"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/changelog"
	"github.com/pkgshed/wandelzeug/internal/versions"
)

// engine names the program and its version for the state token, so a
// token from another version never matches.
func engine() string {
	return "wandelzeug " + programVersion()
}

// releaseJSON is the release that "next --json" and "batch --json" print.
// Its fields and their order follow the engine contract of freigabezeug.
// A field without a value is null.
type releaseJSON struct {
	Version         *string `json:"version"`
	Tag             *string `json:"tag"`
	Date            *string `json:"date"`
	Bump            *string `json:"bump"`
	PreviousVersion *string `json:"previousVersion"`
	PreviousTag     *string `json:"previousTag"`
	State           string  `json:"state"`
}

// optional is a JSON value that is null when the text is empty.
func optional(text string) *string {
	if text == "" {
		return nil
	}
	return &text
}

// newReleaseJSON describes a release, or with empty values the lack of one.
func newReleaseJSON(values changelog.ReleaseValues, bump versions.Bump, state string) releaseJSON {
	return releaseJSON{
		Version:         optional(values.Version),
		Tag:             optional(values.Tag),
		Date:            optional(string(values.Date)),
		Bump:            optional(string(bump)),
		PreviousVersion: optional(values.PreviousVersion),
		PreviousTag:     optional(values.PreviousTag),
		State:           state,
	}
}

// jsonToken matches the parts of JSON that a terminal shows in colour: a
// string, with the colon of a key, and null.
var jsonToken = regexp.MustCompile(`"(?:[^"\\]|\\.)*"(\s*:)?|\bnull\b`)

// paintJSON paints the keys of indented JSON like literals, and nulls
// faint, as they recede.
func paintJSON(paint palette, text string) string {
	return jsonToken.ReplaceAllStringFunc(text, func(token string) string {
		switch {
		case token == "null":
			return paint.muted(token)
		case strings.HasSuffix(token, ":"):
			key := strings.TrimRight(strings.TrimSuffix(token, ":"), " \t")
			return paint.literal(key) + ":"
		}
		return token
	})
}

// printJSON prints one JSON value on stdout and nothing else. Without a
// terminal, the value is compact and plain, which is the form of the engine
// contract. On a terminal, it is indented, and coloured unless NO_COLOR is
// set.
func (rt *runtime) printJSON(value any) error {
	var encoded bytes.Buffer
	encoder := json.NewEncoder(&encoded)
	encoder.SetEscapeHTML(false)
	if rt.stdoutIsTerminal {
		encoder.SetIndent("", "  ")
	}
	if err := encoder.Encode(value); err != nil {
		return err
	}
	text := encoded.String()
	if rt.stdoutIsTerminal {
		text = paintJSON(rt.palette(), text)
	}
	_, err := io.WriteString(rt.stdout, text)
	return err
}
