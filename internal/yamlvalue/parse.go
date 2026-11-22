// Package yamlvalue reads and writes the YAML of wandelzeug's files: the
// configuration, the front matter of change files, and the data blocks of
// the changelog. It reads plain scalars by the YAML 1.2 core schema and
// writes scalars as Bun.YAML.stringify does, as the TypeScript versions of
// wandelzeug did, so existing files read and render the same.
package yamlvalue

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v4"

	"github.com/pkgshed/wandelzeug/internal/jsnum"
)

// Mapping is a YAML mapping that keeps its keys in the order of the text.
// A value is nil for null, a bool, a float64, a string, a *Mapping, or a
// []any of values. Numbers are float64, as in JavaScript.
type Mapping struct {
	keys   []string
	values map[string]any
}

// NewMapping returns an empty mapping.
func NewMapping() *Mapping {
	return &Mapping{values: map[string]any{}}
}

// Keys lists the keys in the order of the text.
func (m *Mapping) Keys() []string {
	return m.keys
}

// Get returns the value of a key, and whether the mapping has the key.
func (m *Mapping) Get(key string) (any, bool) {
	value, ok := m.values[key]
	return value, ok
}

// Len counts the keys.
func (m *Mapping) Len() int {
	return len(m.keys)
}

// Set adds a key, or replaces its value in its first place.
func (m *Mapping) Set(key string, value any) {
	if _, exists := m.values[key]; !exists {
		m.keys = append(m.keys, key)
	}
	m.values[key] = value
}

// Without returns a copy of the mapping without the given keys.
func (m *Mapping) Without(keys ...string) *Mapping {
	rest := NewMapping()
	for _, key := range m.keys {
		if !slices.Contains(keys, key) {
			rest.Set(key, m.values[key])
		}
	}
	return rest
}

// Parse reads a YAML document. An empty document is nil.
func Parse(text string) (any, error) {
	var document yaml.Node
	if err := yaml.Unmarshal([]byte(text), &document); err != nil {
		return nil, fmt.Errorf("parse YAML: %s", strings.TrimPrefix(err.Error(), "yaml: "))
	}
	if document.Kind == 0 || len(document.Content) == 0 {
		return nil, nil
	}
	return convert(document.Content[0])
}

func convert(node *yaml.Node) (any, error) {
	switch node.Kind {
	case yaml.AliasNode:
		return convert(node.Alias)
	case yaml.MappingNode:
		return convertMapping(node)
	case yaml.SequenceNode:
		return convertSequence(node)
	case yaml.ScalarNode:
		return resolveScalar(node), nil
	}
	return nil, fmt.Errorf("parse YAML: line %d: unexpected node", node.Line)
}

func convertMapping(node *yaml.Node) (*Mapping, error) {
	mapping := NewMapping()
	for index := 0; index+1 < len(node.Content); index += 2 {
		key, err := convert(node.Content[index])
		if err != nil {
			return nil, err
		}
		value, err := convert(node.Content[index+1])
		if err != nil {
			return nil, err
		}
		mapping.Set(keyText(key), value)
	}
	return mapping, nil
}

func convertSequence(node *yaml.Node) ([]any, error) {
	items := make([]any, 0, len(node.Content))
	for _, child := range node.Content {
		item, err := convert(child)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

// keyText turns a key into the text that a JavaScript object would use.
func keyText(key any) string {
	switch scalar := key.(type) {
	case nil:
		return "null"
	case string:
		return scalar
	case bool:
		return strconv.FormatBool(scalar)
	case float64:
		return jsnum.Format(scalar)
	}
	return fmt.Sprint(key)
}

// coreTags are the explicit tags that let a plain scalar resolve to a
// number, a boolean or null. Any other tag, such as !!str, keeps the text.
var coreTags = map[string]bool{"!!int": true, "!!float": true, "!!bool": true, "!!null": true}

// resolveScalar gives a scalar its type, as Bun's parser does. Quoted and
// block scalars are text, whatever their tag. A plain scalar follows the
// YAML 1.2 core schema, so "yes" stays text and "012" is the number 12.
func resolveScalar(node *yaml.Node) any {
	quotedOrBlock := yaml.DoubleQuotedStyle | yaml.SingleQuotedStyle | yaml.LiteralStyle | yaml.FoldedStyle
	if node.Style&quotedOrBlock != 0 {
		return node.Value
	}
	isTagged := node.Style&yaml.TaggedStyle != 0
	if isTagged && !coreTags[node.Tag] {
		return node.Value
	}
	return resolvePlain(node.Value)
}

var (
	decimalInteger = regexp.MustCompile(`^[-+]?[0-9]+$`)
	octalInteger   = regexp.MustCompile(`^0o[0-7]+$`)
	hexInteger     = regexp.MustCompile(`^0x[0-9a-fA-F]+$`)
	coreFloat      = regexp.MustCompile(`^[-+]?(\.[0-9]+|[0-9]+(\.[0-9]*)?)([eE][-+]?[0-9]+)?$`)
	infinity       = regexp.MustCompile(`^([-+]?)\.(inf|Inf|INF)$`)
	notANumber     = regexp.MustCompile(`^\.(nan|NaN|NAN)$`)
)

// resolvePlain resolves a plain scalar by the YAML 1.2 core schema.
func resolvePlain(value string) any {
	switch value {
	case "", "~", "null", "Null", "NULL":
		return nil
	case "true", "True", "TRUE":
		return true
	case "false", "False", "FALSE":
		return false
	}
	if number, ok := resolveNumber(value); ok {
		return number
	}
	return value
}

func resolveNumber(value string) (float64, bool) {
	switch {
	case octalInteger.MatchString(value):
		return parseRadix(value[2:], 8), true
	case hexInteger.MatchString(value):
		return parseRadix(value[2:], 16), true
	case decimalInteger.MatchString(value), coreFloat.MatchString(value):
		number, _ := strconv.ParseFloat(value, 64)
		return number, true
	case notANumber.MatchString(value):
		return math.NaN(), true
	}
	if match := infinity.FindStringSubmatch(value); match != nil {
		if match[1] == "-" {
			return math.Inf(-1), true
		}
		return math.Inf(1), true
	}
	return 0, false
}

// parseRadix reads digits of a base as a float64, which rounds numbers
// beyond 2^53 as JavaScript does.
func parseRadix(digits string, base int) float64 {
	number := 0.0
	for _, digit := range digits {
		value, _ := strconv.ParseUint(string(digit), base, 8)
		number = number*float64(base) + float64(value)
	}
	return number
}
