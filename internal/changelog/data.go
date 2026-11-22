// Package changelog reads and writes the changelog: its markers, the data
// blocks of its releases, and the releases that batch inserts and render
// renders again.
package changelog

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/changes"
	"github.com/pkgshed/wandelzeug/internal/jsontext"
	"github.com/pkgshed/wandelzeug/internal/versions"
	"github.com/pkgshed/wandelzeug/internal/yamlvalue"
)

// NotesHash is a hash of rendered notes, such as "h1:LXEWQrcmsEQBYnyp+6wy9Q".
type NotesHash string

// ReleaseData is what a release needs to render again: the data block at
// the bottom of the release, an HTML comment that Markdown viewers hide.
type ReleaseData struct {
	Date versions.IsoDate
	// Hash is the hash of the notes as wandelzeug rendered them last,
	// which reveals edits by hand.
	Hash NotesHash
	// Changes holds the changes, which the data block groups by kind in
	// their order. Their kinds stay as recorded, so a kind that left the
	// configuration shows up when the release renders instead of vanishing.
	Changes []changes.Change
}

// HashNotes hashes rendered notes: "h1:" and the base64 of the first 128
// bits of their SHA-256, without the "==" padding, which is the same for
// every hash of that length. The notes count without surrounding blank
// lines and with "\n" line breaks, so the line breaks of the file do not
// matter.
func HashNotes(notes string) NotesHash {
	text := strings.TrimSpace(strings.ReplaceAll(notes, "\r\n", "\n"))
	digest := sha256.Sum256([]byte(text))
	return NotesHash("h1:" + base64.RawStdEncoding.EncodeToString(digest[:16]))
}

// notesHashPattern matches a hash with or without the padding, which
// wandelzeug wrote up to version 0.2.1.
var notesHashPattern = regexp.MustCompile(`^(h1:[A-Za-z0-9+/]{22})(?:==)?$`)

// commentEnd matches text that would end the HTML comment of a data block.
var commentEnd = regexp.MustCompile(`--!?>`)

// escapeCommentEnds writes the second dash of each "-->" and "--!>" in
// JSON text as the escape \x2D, so the text cannot end the comment.
func escapeCommentEnds(quoted string) string {
	var escaped strings.Builder
	for index := 0; index < len(quoted); {
		rest := quoted[index:]
		endsComment := strings.HasPrefix(rest, "-->") || strings.HasPrefix(rest, "--!>")
		if endsComment {
			escaped.WriteString(`-\x2D`)
			index += 2
			continue
		}
		escaped.WriteByte(quoted[index])
		index++
	}
	return escaped.String()
}

// dataEntry formats one entry of the data block. A value that holds "-->"
// or "--!>" would end the comment early, so it becomes a double-quoted
// string in which the second dash is the escape \x2D.
func dataEntry(key string, value changes.Value) string {
	text, isText := value.AsText()
	if !isText || !commentEnd.MatchString(text) {
		return changes.YAMLEntry(key, value)
	}
	return yamlvalue.FormatText(key) + ": " + escapeCommentEnds(jsontext.Quote(text))
}

// kindKey formats a kind as a key of the changes, with the same care for
// comment ends as dataEntry.
func kindKey(kind string) string {
	if !commentEnd.MatchString(kind) {
		return yamlvalue.FormatText(kind)
	}
	return escapeCommentEnds(jsontext.Quote(kind))
}

// changeItem formats a change as an item of the list below its kind:
// whether it breaks, its metadata, then its body. Only a breaking change
// says so.
func changeItem(change changes.Change) []string {
	var entries []string
	if change.Breaking {
		entries = append(entries, dataEntry("breaking", changes.Bool(true)))
	}
	for _, entry := range change.Metadata {
		entries = append(entries, dataEntry(entry.Key, entry.Value))
	}
	entries = append(entries, dataEntry("body", changes.Text(change.Body)))

	lines := strings.Split(strings.Join(entries, "\n"), "\n")
	for index, line := range lines {
		switch {
		case index == 0:
			lines[index] = "  - " + line
		case line != "":
			lines[index] = "    " + line
		}
	}
	return lines
}

// kindGroup is the changes of one kind.
type kindGroup struct {
	kind    string
	changes []changes.Change
}

// groupByKind groups changes by kind, with the kinds in the order of their
// first change.
func groupByKind(all []changes.Change) []kindGroup {
	var groups []kindGroup
	for _, change := range all {
		index := -1
		for position, group := range groups {
			if group.kind == change.Kind {
				index = position
			}
		}
		if index < 0 {
			groups = append(groups, kindGroup{kind: change.Kind})
			index = len(groups) - 1
		}
		groups[index].changes = append(groups[index].changes, change)
	}
	return groups
}

// formatDataAttributes formats the date and the hash of a data block as
// attributes, such as "date=2026-11-17 hash=h1:...".
func formatDataAttributes(data ReleaseData) string {
	return fmt.Sprintf("date=%s hash=%s", data.Date, data.Hash)
}

// formatDataChanges formats the changes of a data block as YAML that maps
// each kind to its changes.
func formatDataChanges(all []changes.Change) []string {
	var lines []string
	for _, group := range groupByKind(all) {
		lines = append(lines, kindKey(group.kind)+":")
		for _, change := range group.changes {
			lines = append(lines, changeItem(change)...)
		}
	}
	return lines
}

// parseDataAttributes splits attributes such as "date=2026-11-17
// hash=h1:..." into their values.
func parseDataAttributes(text string) (map[string]string, error) {
	attributes := map[string]string{}
	for _, entry := range strings.Fields(text) {
		key, value, found := strings.Cut(entry, "=")
		isKnown := found && (key == "date" || key == "hash")
		if !isKnown {
			return nil, fmt.Errorf("unknown data attribute %s, expected date=YYYY-MM-DD and hash=h1:...", jsontext.Quote(entry))
		}
		if _, seen := attributes[key]; seen {
			return nil, fmt.Errorf("the data attribute %s appears twice", key)
		}
		attributes[key] = value
	}
	return attributes, nil
}

func parseDataDate(value string, present bool) (versions.IsoDate, error) {
	date, ok := versions.ParseIsoDate(value)
	if !present || !ok {
		return "", errors.New("the data block needs date=YYYY-MM-DD")
	}
	return date, nil
}

// parseDataHash parses a hash into the form that HashNotes returns,
// without the padding.
func parseDataHash(value string, present bool) (NotesHash, error) {
	match := notesHashPattern.FindStringSubmatch(value)
	if !present || match == nil {
		return "", errors.New(`the data block needs hash= with "h1:" and 22 characters of base64`)
	}
	return NotesHash(match[1]), nil
}

// parseDataChange parses a change of a data block. The data block records
// what the release holds, so a change without "breaking: true" does not
// break, whatever its kind says today.
func parseDataChange(kind string, raw any) (changes.Change, error) {
	fields, ok := raw.(*yamlvalue.Mapping)
	if !ok {
		return changes.Change{}, errors.New("must be a mapping")
	}
	if _, hasKind := fields.Get("kind"); hasKind {
		return changes.Change{}, errors.New("kind comes from the group that holds the change")
	}
	rawBody, _ := fields.Get("body")
	body, ok := rawBody.(string)
	if !ok {
		return changes.Change{}, errors.New("body is missing")
	}

	withKind := yamlvalue.NewMapping()
	withKind.Set("kind", kind)
	rest := fields.Without("body")
	for _, key := range rest.Keys() {
		value, _ := rest.Get(key)
		withKind.Set(key, value)
	}
	stated, err := changes.ChangeFromFields(withKind, body)
	if err != nil {
		return changes.Change{}, err
	}
	return changes.Change{
		Kind:     stated.Kind,
		Breaking: stated.Breaking == changes.Breaks,
		Metadata: stated.Metadata,
		Body:     stated.Body,
	}, nil
}

func parseKindGroup(kind string, raw any) ([]changes.Change, error) {
	items, ok := raw.([]any)
	if !ok || len(items) == 0 {
		return nil, fmt.Errorf("%s must hold a non-empty list of changes", kind)
	}
	parsed := make([]changes.Change, 0, len(items))
	for index, item := range items {
		change, err := parseDataChange(kind, item)
		if err != nil {
			return nil, fmt.Errorf("%s[%d]: %w", kind, index, err)
		}
		parsed = append(parsed, change)
	}
	return parsed, nil
}

// parseDataChanges parses the YAML of the changes, which maps each kind to
// its changes, into one list.
func parseDataChanges(yaml string) ([]changes.Change, error) {
	raw, err := yamlvalue.Parse(yaml)
	if err != nil {
		return nil, fmt.Errorf("data block: %w", err)
	}
	groups, ok := raw.(*yamlvalue.Mapping)
	if !ok || groups.Len() == 0 {
		return nil, errors.New("the data block must map each kind to a list of changes")
	}

	var all []changes.Change
	for _, kind := range groups.Keys() {
		group, _ := groups.Get(kind)
		parsed, err := parseKindGroup(kind, group)
		if err != nil {
			return nil, err
		}
		all = append(all, parsed...)
	}
	return all, nil
}

// parseReleaseData parses a data block from the attributes on its first
// line and the YAML of its changes.
func parseReleaseData(attributeText, yaml string) (ReleaseData, error) {
	attributes, err := parseDataAttributes(attributeText)
	if err != nil {
		return ReleaseData{}, err
	}
	dateText, hasDate := attributes["date"]
	date, err := parseDataDate(dateText, hasDate)
	if err != nil {
		return ReleaseData{}, err
	}
	hashText, hasHash := attributes["hash"]
	hash, err := parseDataHash(hashText, hasHash)
	if err != nil {
		return ReleaseData{}, err
	}
	parsed, err := parseDataChanges(yaml)
	if err != nil {
		return ReleaseData{}, err
	}
	return ReleaseData{Date: date, Hash: hash, Changes: parsed}, nil
}
