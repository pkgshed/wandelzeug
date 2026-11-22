package changes

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/pkgshed/wandelzeug/internal/config"
	"github.com/pkgshed/wandelzeug/internal/jsontext"
)

// fieldProblem formats what is wrong with the value of a field.
func fieldProblem(field config.ExtraField, format string, args ...any) error {
	return fmt.Errorf("field %s %s", jsontext.Quote(field.Key), fmt.Sprintf(format, args...))
}

// matchesPattern reports whether the whole text matches a pattern. Without
// a pattern, any text does.
func matchesPattern(pattern, text string) bool {
	if pattern == "" {
		return true
	}
	compiled, err := regexp.Compile(`^(?:` + pattern + `)$`)
	return err == nil && compiled.MatchString(text)
}

func readTextValue(field config.ExtraField, value Value) (Value, error) {
	text := strings.TrimSpace(value.String())
	if field.Type == config.StringField && strings.ContainsAny(text, "\r\n") {
		return Value{}, fieldProblem(field, "must be a single line, type block allows more")
	}

	length := utf8.RuneCountInString(text)
	if field.MinLength != nil && length < *field.MinLength {
		return Value{}, fieldProblem(field, "needs at least %d characters, got %d", *field.MinLength, length)
	}
	if field.MaxLength != nil && length > *field.MaxLength {
		return Value{}, fieldProblem(field, "allows at most %d characters, got %d", *field.MaxLength, length)
	}
	if field.Type == config.StringField && !matchesPattern(field.Pattern, text) {
		return Value{}, fieldProblem(field, "must match %s, got %s", field.Pattern, jsontext.Quote(text))
	}
	return Text(text), nil
}

var integerText = regexp.MustCompile(`^([#!-]?)(0|[1-9]\d{0,14})$`)

// parseIntegerValue reads a whole number. "#42" and "!42" count as 42, the
// way GitHub and GitLab write pull and merge request numbers.
func parseIntegerValue(value Value) (int, bool) {
	if number, isNumber := value.AsNumber(); isNumber {
		isSafeInteger := number == math.Trunc(number) && math.Abs(number) <= 1<<53-1
		return int(number), isSafeInteger
	}

	match := integerText.FindStringSubmatch(strings.TrimSpace(value.String()))
	if match == nil {
		return 0, false
	}
	magnitude, _ := strconv.Atoi(match[2])
	if match[1] == "-" {
		return -magnitude, true
	}
	return magnitude, true
}

func readIntValue(field config.ExtraField, value Value) (Value, error) {
	number, ok := parseIntegerValue(value)
	if !ok {
		return Value{}, fieldProblem(field, "expects an integer, got %s", value.Quoted())
	}
	if field.MinInt != nil && number < *field.MinInt {
		return Value{}, fieldProblem(field, "must be at least %d, got %d", *field.MinInt, number)
	}
	if field.MaxInt != nil && number > *field.MaxInt {
		return Value{}, fieldProblem(field, "must be at most %d, got %d", *field.MaxInt, number)
	}
	return Number(float64(number)), nil
}

// findOption finds the option that text names, ignoring case.
func findOption(field config.ExtraField, text string) (string, bool) {
	wanted := strings.ToLower(strings.TrimSpace(text))
	index := slices.IndexFunc(field.EnumOptions, func(option string) bool {
		return strings.ToLower(option) == wanted
	})
	if index < 0 {
		return "", false
	}
	return field.EnumOptions[index], true
}

func readEnumValue(field config.ExtraField, value Value) (Value, error) {
	option, ok := findOption(field, value.String())
	if !ok {
		options := strings.Join(field.EnumOptions, ", ")
		return Value{}, fieldProblem(field, "must be one of %s, got %s", options, value.Quoted())
	}
	return Text(option), nil
}

// readEnumsValue reads comma-separated choices. Like changie, it stores
// them as one string joined with ", ", here in the order of the options.
// It reports false when no choice remains.
func readEnumsValue(field config.ExtraField, value Value) (Value, bool, error) {
	var chosen []string
	for choice := range strings.SplitSeq(value.String(), ",") {
		choice = strings.TrimSpace(choice)
		if choice == "" {
			continue
		}
		option, ok := findOption(field, choice)
		if !ok {
			options := strings.Join(field.EnumOptions, ", ")
			return Value{}, false, fieldProblem(field, "accepts only %s, got %s", options, jsontext.Quote(choice))
		}
		chosen = append(chosen, option)
	}

	var selected []string
	for _, option := range field.EnumOptions {
		if slices.Contains(chosen, option) {
			selected = append(selected, option)
		}
	}
	if len(selected) == 0 {
		return Value{}, false, nil
	}
	return Text(strings.Join(selected, ", ")), true, nil
}

// readFieldValue reads a value in the type of its field. It reports false
// when the value amounts to none.
func readFieldValue(field config.ExtraField, value Value) (Value, bool, error) {
	var typed Value
	var err error
	switch field.Type {
	case config.IntField:
		typed, err = readIntValue(field, value)
	case config.EnumField:
		typed, err = readEnumValue(field, value)
	case config.EnumsField:
		return readEnumsValue(field, value)
	default:
		typed, err = readTextValue(field, value)
	}
	return typed, err == nil, err
}

// isAbsent reports whether a value leaves a field without a value: an
// absent key, or blank text.
func isAbsent(value Value, present bool) bool {
	if !present {
		return true
	}
	text, isText := value.AsText()
	return isText && strings.TrimSpace(text) == ""
}

// CheckField reads the value of a field in the type of the field and
// enforces that a required field has one. It reports false for a field
// without a value.
func CheckField(field config.ExtraField, value Value, present bool) (Value, bool, error) {
	typed, hasValue := Value{}, false
	if !isAbsent(value, present) {
		var err error
		typed, hasValue, err = readFieldValue(field, value)
		if err != nil {
			return Value{}, false, err
		}
	}
	if !hasValue && field.Required {
		return Value{}, false, fmt.Errorf("missing required field %s", jsontext.Quote(field.Key))
	}
	return typed, hasValue, nil
}

// ApplyExtraFields checks metadata against the extra fields and converts
// each value to the type of its field. A field without a value leaves the
// metadata, and keys without a configured field pass unchanged.
func ApplyExtraFields(fields []config.ExtraField, metadata Metadata) (Metadata, []string) {
	typed := metadata
	var problems []string
	for _, field := range fields {
		value, present := metadata.Get(field.Key)
		checked, hasValue, err := CheckField(field, value, present)
		switch {
		case err != nil:
			problems = append(problems, err.Error())
		case !hasValue:
			typed = typed.Without(field.Key)
		default:
			typed = typed.With(field.Key, checked)
		}
	}
	return typed, problems
}
