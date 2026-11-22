package config

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/jsnum"
	"github.com/pkgshed/wandelzeug/internal/templates"
)

// FieldType is the type of the values of an extra field, named as in
// changie's custom choices.
type FieldType string

const (
	StringField FieldType = "string"
	BlockField  FieldType = "block"
	IntField    FieldType = "int"
	EnumField   FieldType = "enum"
	EnumsField  FieldType = "enums"
)

var fieldTypes = []string{
	string(StringField), string(BlockField), string(IntField), string(EnumField), string(EnumsField),
}

// ReservedKeys are the keys that templates fill from the change itself, so
// metadata may not use them.
var ReservedKeys = []string{"kind", "empty", "breaking", "kindBreaks", "title", "body", "marker", "text"}

// ExtraField is a front matter entry besides kind that "new" asks for and
// "check" validates, such as a pull request number. Its value sits at the
// top level of the front matter, next to kind.
type ExtraField struct {
	Key  string
	Type FieldType
	// Prompt is the question that "new" asks, the key itself by default.
	Prompt   string
	Required bool

	// MinLength and MaxLength limit the length of a string or block value.
	MinLength *int
	MaxLength *int
	// Pattern is a regular expression that a whole string value must
	// match, or empty for none.
	Pattern string
	// MinInt and MaxInt limit an int value.
	MinInt *int
	MaxInt *int
	// EnumOptions are the choices of an enum or enums field.
	EnumOptions []string

	// URL is the Mustache template for the web address of a string or int
	// value, such as "{{repositoryUrl}}/pull/{{pr}}", or empty for none.
	URL string
	// Label is the Mustache template for the label that references a value
	// in the notes, such as "#{{pr}}" for "[#42]", or empty for the value.
	Label string
}

// fieldEntries lists the settings of each field type besides the common
// ones: key, prompt, required and type.
var fieldEntries = map[FieldType][]string{
	StringField: {"minLength", "maxLength", "pattern", "url", "label"},
	BlockField:  {"minLength", "maxLength"},
	IntField:    {"minInt", "maxInt", "url", "label"},
	EnumField:   {"enumOptions"},
	EnumsField:  {"enumOptions"},
}

// fieldType reads the type of a field, which decides its other settings.
// Without a type, a field holds a string.
func (d *decoder) fieldType(value any, path settingPath) (FieldType, bool) {
	mapping, ok := d.openMapping(value, path, "must be one of: "+strings.Join(fieldTypes, ", "))
	if !ok {
		return "", false
	}
	stated, exists := mapping.mapping.Get("type")
	if !exists {
		return StringField, true
	}
	name, ok := d.choice(stated, path.key("type"), fieldTypes)
	return FieldType(name), ok
}

func (d *decoder) fieldKey(value any, path settingPath) string {
	key, ok := d.text(value, path, "must be letters, digits and underscores")
	if !ok {
		return ""
	}
	if !templates.IsFieldName(key) {
		d.report(path, "must be letters, digits and underscores, not starting with a digit")
		return ""
	}
	if slices.Contains(ReservedKeys, key) {
		d.report(path, fmt.Sprintf("%q is reserved", key))
		return ""
	}
	return key
}

func (d *decoder) fieldPrompt(value any, path settingPath) string {
	prompt, ok := d.nonEmptyText(value, path)
	if ok && strings.ContainsAny(prompt, "\r\n") {
		d.report(path, "must be a single line of text")
	}
	return prompt
}

func (d *decoder) lengthLimit(value any, path settingPath) *int {
	limit, ok := d.wholeNumber(value, path)
	if !ok {
		return nil
	}
	if limit < 0 {
		d.report(path, "must be at least 0")
		return nil
	}
	return &limit
}

func (d *decoder) intLimit(value any, path settingPath) *int {
	limit, ok := d.wholeNumber(value, path)
	if !ok {
		return nil
	}
	return &limit
}

// regexpProblem describes why a regular expression does not compile.
func regexpProblem(source string) (string, bool) {
	_, err := regexp.Compile(source)
	if err == nil {
		return "", false
	}
	return "invalid regular expression: " + strings.TrimPrefix(err.Error(), "error parsing regexp: "), true
}

// pattern reads a regular expression in the syntax of Go's regexp package.
func (d *decoder) pattern(value any, path settingPath) string {
	source, ok := d.text(value, path, "must be a regular expression")
	if !ok {
		return ""
	}
	if source == "" {
		d.report(path, "must be a non-empty regular expression")
		return ""
	}
	if problem, found := regexpProblem(source); found {
		d.report(path, problem)
		return ""
	}
	return source
}

// enumOption reads one option, which may be written as text, a number or
// a boolean, and holds the text without surrounding whitespace.
func (d *decoder) enumOption(value any, path settingPath) (string, bool) {
	var option string
	switch typed := value.(type) {
	case string:
		option = typed
	case float64:
		option = jsnum.Format(typed)
	case bool:
		option = strconv.FormatBool(typed)
	}
	option = strings.TrimSpace(option)
	if option == "" {
		d.report(path, "must hold non-empty text")
		return "", false
	}
	return option, true
}

// enumOptions reads the options of an enum or enums field. Options match
// without regard to case, so they must differ by more than case. An enums
// value joins its choices with commas, so its options may not hold one.
func (d *decoder) enumOptions(value any, path settingPath, fieldType FieldType) []string {
	items, ok := d.list(value, path, "must be a non-empty list")
	if !ok {
		return nil
	}

	clean := d.mark()
	options := make([]string, 0, len(items))
	for index, item := range items {
		if option, ok := d.enumOption(item, path.index(index)); ok {
			options = append(options, option)
		}
	}
	if !clean() {
		return nil
	}

	switch {
	case len(options) == 0:
		d.report(path, "must be a non-empty list")
	case hasDuplicateOption(options):
		duplicate, _ := findDuplicate(lowerCased(options))
		d.report(path, fmt.Sprintf("duplicate option %q", duplicate))
	case fieldType == EnumsField && slices.ContainsFunc(options, hasComma):
		d.report(path, "options of an enums field may not contain commas")
	default:
		return options
	}
	return nil
}

func hasDuplicateOption(options []string) bool {
	_, found := findDuplicate(lowerCased(options))
	return found
}

func hasComma(option string) bool {
	return strings.Contains(option, ",")
}

// readFieldSetting reads one setting of a field into the field.
func (d *decoder) readFieldSetting(field *ExtraField, reader *mappingReader, name string) {
	path := reader.path.key(name)
	if name == "enumOptions" {
		if value, present := reader.required(name); present {
			field.EnumOptions = d.enumOptions(value, path, field.Type)
		}
		return
	}

	value, present := reader.optional(name)
	if !present {
		return
	}
	switch name {
	case "minLength":
		field.MinLength = d.lengthLimit(value, path)
	case "maxLength":
		field.MaxLength = d.lengthLimit(value, path)
	case "minInt":
		field.MinInt = d.intLimit(value, path)
	case "maxInt":
		field.MaxInt = d.intLimit(value, path)
	case "pattern":
		field.Pattern = d.pattern(value, path)
	case "url":
		field.URL, _ = d.nonEmptyText(value, path)
	case "label":
		field.Label, _ = d.nonEmptyText(value, path)
	}
}

// extraField reads one extra field.
func (d *decoder) extraField(value any, path settingPath) (ExtraField, bool) {
	fieldType, ok := d.fieldType(value, path)
	if !ok {
		return ExtraField{}, false
	}
	reader, _ := d.openMapping(value, path, "")
	reader.context = " for type " + string(fieldType)

	clean := d.mark()
	field := ExtraField{Type: fieldType}
	if key, present := reader.required("key"); present {
		field.Key = d.fieldKey(key, path.key("key"))
	}
	if prompt, present := reader.optional("prompt"); present {
		field.Prompt = d.fieldPrompt(prompt, path.key("prompt"))
	}
	if required, present := reader.optional("required"); present {
		field.Required, _ = d.boolean(required, path.key("required"))
	}
	reader.allow("type")
	for _, name := range fieldEntries[fieldType] {
		d.readFieldSetting(&field, reader, name)
	}
	reader.finish()
	if !clean() {
		return ExtraField{}, false
	}

	if problem, found := field.problem(); found {
		d.report(path, problem)
		return ExtraField{}, false
	}
	if field.Prompt == "" {
		field.Prompt = field.Key
	}
	return field, true
}

// problem describes settings of a field that cannot work together: a
// lower limit above the upper limit, a label without a url, or a url of a
// string field without the pattern that finds its references in the notes.
func (f ExtraField) problem() (string, bool) {
	if inverted, found := invertedLimit("minLength", f.MinLength, "maxLength", f.MaxLength); found {
		return inverted, true
	}
	if inverted, found := invertedLimit("minInt", f.MinInt, "maxInt", f.MaxInt); found {
		return inverted, true
	}
	if f.Label != "" && f.URL == "" {
		return "label needs url", true
	}
	if f.Type == StringField && f.URL != "" && f.Pattern == "" {
		return "url needs a pattern, which finds the references in the notes", true
	}
	return "", false
}

func invertedLimit(minName string, lower *int, maxName string, upper *int) (string, bool) {
	isInverted := lower != nil && upper != nil && *lower > *upper
	if !isInverted {
		return "", false
	}
	return fmt.Sprintf("%s %d exceeds %s %d", minName, *lower, maxName, *upper), true
}

// extraFields reads the list of extra fields, whose keys must differ.
func (d *decoder) extraFields(value any, path settingPath) []ExtraField {
	items, ok := d.list(value, path, "must be a list")
	if !ok {
		return nil
	}

	clean := d.mark()
	fields := make([]ExtraField, 0, len(items))
	for index, item := range items {
		if field, ok := d.extraField(item, path.index(index)); ok {
			fields = append(fields, field)
		}
	}
	if !clean() {
		return nil
	}

	keys := stringsOf(fields, func(field ExtraField) string { return field.Key })
	if duplicate, found := findDuplicate(keys); found {
		d.report(path, fmt.Sprintf("duplicate key %q", duplicate))
		return nil
	}
	return fields
}
