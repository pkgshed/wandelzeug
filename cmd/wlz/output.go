package main

import (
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
