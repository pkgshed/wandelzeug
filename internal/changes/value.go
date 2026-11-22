// Package changes reads, writes and records changes: the change files in
// the unreleased directory, the values of their extra fields, the drafts
// of "wlz new --edit", and the questions of "wlz new".
package changes

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/pkgshed/wandelzeug/internal/config"
	"github.com/pkgshed/wandelzeug/internal/jsnum"
	"github.com/pkgshed/wandelzeug/internal/jsontext"
	"github.com/pkgshed/wandelzeug/internal/yamlvalue"
)

type valueKind int

const (
	textValue valueKind = iota
	numberValue
	boolValue
)

// Value is a scalar front matter value: text, a number or a boolean.
// Numbers are float64, as in the YAML and JavaScript that wrote them.
type Value struct {
	kind   valueKind
	text   string
	number float64
	flag   bool
}

// Text makes a text value.
func Text(text string) Value {
	return Value{kind: textValue, text: text}
}

// Number makes a number value.
func Number(number float64) Value {
	return Value{kind: numberValue, number: number}
}

// Bool makes a boolean value.
func Bool(flag bool) Value {
	return Value{kind: boolValue, flag: flag}
}

// AsText returns the text of a text value.
func (v Value) AsText() (string, bool) {
	return v.text, v.kind == textValue
}

// AsNumber returns the number of a number value.
func (v Value) AsNumber() (float64, bool) {
	return v.number, v.kind == numberValue
}

// String writes the value as JavaScript's String() does.
func (v Value) String() string {
	switch v.kind {
	case numberValue:
		return jsnum.Format(v.number)
	case boolValue:
		return strconv.FormatBool(v.flag)
	}
	return v.text
}

// Quoted writes the value for messages as JSON.stringify does: text in
// quotes, numbers and booleans without.
func (v Value) Quoted() string {
	if v.kind == textValue {
		return jsontext.Quote(v.text)
	}
	return v.String()
}

// YAML writes the value as a YAML scalar.
func (v Value) YAML() string {
	switch v.kind {
	case numberValue:
		return yamlvalue.FormatNumber(v.number)
	case boolValue:
		return yamlvalue.FormatBool(v.flag)
	}
	return yamlvalue.FormatText(v.text)
}

// View returns the value for a template.
func (v Value) View() any {
	switch v.kind {
	case numberValue:
		return v.number
	case boolValue:
		return v.flag
	}
	return v.text
}

// Entry is one front matter entry besides kind and breaking.
type Entry struct {
	Key   string
	Value Value
}

// Metadata holds the front matter entries besides kind and breaking, such
// as a pull request number, in the order of the file.
type Metadata []Entry

// Get returns the value of a key.
func (m Metadata) Get(key string) (Value, bool) {
	index := slices.IndexFunc(m, func(entry Entry) bool { return entry.Key == key })
	if index < 0 {
		return Value{}, false
	}
	return m[index].Value, true
}

// With returns metadata in which the key holds the value. A key that
// exists keeps its place, and a new key comes last.
func (m Metadata) With(key string, value Value) Metadata {
	result := slices.Clone(m)
	index := slices.IndexFunc(result, func(entry Entry) bool { return entry.Key == key })
	if index < 0 {
		return append(result, Entry{Key: key, Value: value})
	}
	result[index].Value = value
	return result
}

// Without returns metadata without the key. Metadata without entries is
// nil, so it has one form only.
func (m Metadata) Without(key string) Metadata {
	rest := slices.DeleteFunc(slices.Clone(m), func(entry Entry) bool { return entry.Key == key })
	if len(rest) == 0 {
		return nil
	}
	return rest
}

// View returns the entries for a template.
func (m Metadata) View() map[string]any {
	view := make(map[string]any, len(m))
	for _, entry := range m {
		view[entry.Key] = entry.Value.View()
	}
	return view
}

// CheckMetadataEntry reads a front matter entry that holds a scalar and
// whose key no template fills from the change itself.
func CheckMetadataEntry(key string, raw any) (Entry, error) {
	if slices.Contains(config.ReservedKeys, key) {
		return Entry{}, fmt.Errorf("metadata key %s is reserved", jsontext.Quote(key))
	}
	value, ok := scalarValue(raw)
	if !ok {
		return Entry{}, fmt.Errorf("metadata %s must be a string, number or boolean", jsontext.Quote(key))
	}
	return Entry{Key: key, Value: value}, nil
}

func scalarValue(raw any) (Value, bool) {
	switch typed := raw.(type) {
	case string:
		return Text(typed), true
	case float64:
		return Number(typed), true
	case bool:
		return Bool(typed), true
	}
	return Value{}, false
}
