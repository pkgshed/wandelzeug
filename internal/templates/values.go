package templates

import (
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/pkgshed/wandelzeug/internal/jsnum"
)

// View holds the values of a template by name. A value is text, a number,
// a boolean, a nested View, a list of values, or nil for an absent value.
type View = map[string]any

// asList returns the items of a list value.
func asList(value any) ([]any, bool) {
	switch list := value.(type) {
	case []any:
		return list, true
	case []View:
		items := make([]any, len(list))
		for index, item := range list {
			items[index] = item
		}
		return items, true
	case []string:
		items := make([]any, len(list))
		for index, item := range list {
			items[index] = item
		}
		return items, true
	}
	return nil, false
}

// asNumber returns a numeric value as a float64, as JavaScript holds it.
func asNumber(value any) (float64, bool) {
	switch number := value.(type) {
	case int:
		return float64(number), true
	case int64:
		return float64(number), true
	case float64:
		return number, true
	}
	return 0, false
}

// isTruthy reports whether a value counts as true, as in JavaScript: every
// value but false, 0, NaN, empty text and nil. An empty list is true, but a
// section over it repeats zero times.
func isTruthy(value any) bool {
	if value == nil {
		return false
	}
	if number, ok := asNumber(value); ok {
		return number == number && number != 0
	}
	switch scalar := value.(type) {
	case bool:
		return scalar
	case string:
		return scalar != ""
	}
	return true
}

// text writes a value the way JavaScript turns it into text: a list joins
// its items with commas, and a nested view reads "[object Object]".
func text(value any) string {
	if value == nil {
		return ""
	}
	if number, ok := asNumber(value); ok {
		return jsnum.Format(number)
	}
	if list, ok := asList(value); ok {
		items := make([]string, len(list))
		for index, item := range list {
			items[index] = text(item)
		}
		return strings.Join(items, ",")
	}

	switch scalar := value.(type) {
	case string:
		return scalar
	case bool:
		return strconv.FormatBool(scalar)
	case View:
		return "[object Object]"
	}
	return ""
}

// property reads a named property of a value, as JavaScript's "in"
// operator sees it: the entries of a view, and the length and the items of
// a list. It reports whether the property exists, even with a nil value.
func property(value any, name string) (any, bool) {
	if view, ok := value.(View); ok {
		found, exists := view[name]
		return found, exists
	}
	list, ok := asList(value)
	if !ok {
		return nil, false
	}
	if name == "length" {
		return len(list), true
	}
	index, err := strconv.Atoi(name)
	if err != nil || index < 0 || index >= len(list) || strconv.Itoa(index) != name {
		return nil, false
	}
	return list[index], true
}

// primitiveProperty reads the length of text, the one property of a
// primitive that a template might use, counted in UTF-16 code units as in
// JavaScript.
func primitiveProperty(value any, name string) (any, bool) {
	scalar, ok := value.(string)
	if !ok || name != "length" {
		return nil, false
	}
	return len(utf16.Encode([]rune(scalar))), true
}
