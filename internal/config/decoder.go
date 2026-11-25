package config

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/yamlvalue"
)

// settingPath spells the place of a setting the way the configuration
// writes it, as in "kinds[0].label".
type settingPath string

func (p settingPath) key(name string) settingPath {
	if p == "" {
		return settingPath(name)
	}
	return settingPath(string(p) + "." + name)
}

func (p settingPath) index(position int) settingPath {
	return settingPath(fmt.Sprintf("%s[%d]", p, position))
}

// decoder collects every problem of a configuration instead of stopping
// at the first, so one run of wlz reports them all.
type decoder struct {
	problems []string
	// help says how to fix some of the problems.
	help []string
}

func (d *decoder) report(path settingPath, message string) {
	if path == "" {
		d.problems = append(d.problems, message)
		return
	}
	d.problems = append(d.problems, string(path)+": "+message)
}

// mark returns a function that reports whether no problem came up since
// the mark. Checks across several settings run only on clean values.
func (d *decoder) mark() func() bool {
	before := len(d.problems)
	return func() bool { return len(d.problems) == before }
}

// mappingReader reads the entries of a mapping and reports the keys that
// it never asked for as unknown, so a typo fails instead of vanishing.
type mappingReader struct {
	decoder *decoder
	path    settingPath
	mapping *yamlvalue.Mapping
	known   []string
	// context names the settings in messages, as in " for type string".
	context string
}

// openMapping starts reading a mapping, or reports notMapping.
func (d *decoder) openMapping(value any, path settingPath, notMapping string) (*mappingReader, bool) {
	mapping, ok := value.(*yamlvalue.Mapping)
	if !ok {
		d.report(path, notMapping)
		return nil, false
	}
	return &mappingReader{decoder: d, path: path, mapping: mapping}, true
}

// optional returns the value of a key that may be absent. An empty YAML
// value, as in "key:", counts as absent.
func (r *mappingReader) optional(key string) (any, bool) {
	r.known = append(r.known, key)
	value, exists := r.mapping.Get(key)
	return value, exists && value != nil
}

// stated returns the value of a key that may be absent. An empty YAML
// value passes on as nil, for the reader of the value to reject.
func (r *mappingReader) stated(key string) (any, bool) {
	r.known = append(r.known, key)
	return r.mapping.Get(key)
}

// allow accepts a key that another step has read already.
func (r *mappingReader) allow(key string) {
	r.known = append(r.known, key)
}

// required returns the value of a key that must be there. An empty YAML
// value passes on as nil, for the reader of the value to reject.
func (r *mappingReader) required(key string) (any, bool) {
	r.known = append(r.known, key)
	value, exists := r.mapping.Get(key)
	if !exists {
		r.decoder.report(r.path.key(key), "is required")
	}
	return value, exists
}

// finish reports the keys that the reader never asked for.
func (r *mappingReader) finish() {
	for _, key := range r.mapping.Keys() {
		if !slices.Contains(r.known, key) {
			r.decoder.report(r.path, fmt.Sprintf("unknown setting %q%s", key, r.context))
		}
	}
}

func (d *decoder) text(value any, path settingPath, message string) (string, bool) {
	text, ok := value.(string)
	if !ok {
		d.report(path, message)
	}
	return text, ok
}

// nonEmptyText reads text without surrounding whitespace that holds more
// than whitespace.
func (d *decoder) nonEmptyText(value any, path settingPath) (string, bool) {
	const message = "must be a non-empty string"
	text, ok := value.(string)
	trimmed := strings.TrimSpace(text)
	if !ok || trimmed == "" {
		d.report(path, message)
		return "", false
	}
	return trimmed, true
}

func (d *decoder) boolean(value any, path settingPath) (bool, bool) {
	flag, ok := value.(bool)
	if !ok {
		d.report(path, "must be true or false")
	}
	return flag, ok
}

// maxSafeInteger is the largest integer that a JavaScript number holds
// exactly, which bounds the whole numbers of the configuration.
const maxSafeInteger = 1<<53 - 1

// wholeNumber reads an integer that a JavaScript number holds exactly.
func (d *decoder) wholeNumber(value any, path settingPath) (int, bool) {
	number, ok := value.(float64)
	isWhole := ok && number == math.Trunc(number) && math.Abs(number) <= maxSafeInteger
	if !isWhole {
		d.report(path, "must be a whole number")
		return 0, false
	}
	return int(number), true
}

// choice reads one of the given words.
func (d *decoder) choice(value any, path settingPath, options []string) (string, bool) {
	text, ok := value.(string)
	if !ok || !slices.Contains(options, text) {
		d.report(path, "must be one of: "+strings.Join(options, ", "))
		return "", false
	}
	return text, true
}

// list reads a YAML sequence.
func (d *decoder) list(value any, path settingPath, message string) ([]any, bool) {
	items, ok := value.([]any)
	if !ok {
		d.report(path, message)
	}
	return items, ok
}

// findDuplicate returns the first value that occurs more than once.
func findDuplicate(values []string) (string, bool) {
	for index, value := range values {
		if slices.Contains(values[:index], value) {
			return value, true
		}
	}
	return "", false
}

func lowerCased(values []string) []string {
	lowered := make([]string, len(values))
	for index, value := range values {
		lowered[index] = strings.ToLower(value)
	}
	return lowered
}

// stringsOf maps each item to text with the given function.
func stringsOf[T any](items []T, text func(T) string) []string {
	result := make([]string, len(items))
	for index, item := range items {
		result[index] = text(item)
	}
	return result
}
