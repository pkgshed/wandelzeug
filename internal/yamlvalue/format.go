package yamlvalue

import (
	"math"
	"strconv"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/jsnum"
)

// FormatNumber writes a number as Bun.YAML.stringify does.
func FormatNumber(number float64) string {
	switch {
	case math.IsNaN(number):
		return ".nan"
	case math.IsInf(number, 1):
		return ".inf"
	case math.IsInf(number, -1):
		return "-.inf"
	case number == 0 && math.Signbit(number):
		return "-0"
	}
	return jsnum.Format(number)
}

// FormatBool writes a boolean as YAML.
func FormatBool(value bool) string {
	return strconv.FormatBool(value)
}

// FormatText writes text as a plain scalar where YAML reads it back as the
// same text, and as a double-quoted scalar otherwise. The rules are those
// of Bun.YAML.stringify, which may quote text that YAML would read as text
// anyway, so files keep the form that earlier versions wrote.
func FormatText(text string) string {
	if needsQuotes(text) {
		return doubleQuoted(text)
	}
	return text
}

// escapes are the characters that a double-quoted scalar writes as escapes.
var escapes = map[rune]string{
	0x00: `\0`, 0x07: `\a`, 0x08: `\b`, 0x09: `\t`, 0x0a: `\n`,
	0x0b: `\v`, 0x0c: `\f`, 0x0d: `\r`, 0x1b: `\e`,
	'"': `\"`, '\\': `\\`, 0x7f: `\x7f`,
	0x85: `\N`, 0xa0: `\_`, 0x2028: `\L`, 0x2029: `\P`,
}

func doubleQuoted(text string) string {
	var quoted strings.Builder
	quoted.WriteByte('"')
	for _, character := range text {
		if escape, ok := escapes[character]; ok {
			quoted.WriteString(escape)
			continue
		}
		if character < 0x20 {
			quoted.WriteString(`\x`)
			quoted.WriteString(hexByte(byte(character)))
			continue
		}
		quoted.WriteRune(character)
	}
	quoted.WriteByte('"')
	return quoted.String()
}

func hexByte(value byte) string {
	const digits = "0123456789abcdef"
	return string([]byte{digits[value>>4], digits[value&0x0f]})
}

// keywords read as booleans, null or special numbers in some YAML version.
var keywords = map[string]bool{
	"true": true, "True": true, "TRUE": true,
	"false": true, "False": true, "FALSE": true,
	"yes": true, "Yes": true, "YES": true,
	"no": true, "No": true, "NO": true,
	"on": true, "On": true, "ON": true,
	"off": true, "Off": true, "OFF": true,
	"n": true, "N": true, "y": true, "Y": true,
	"null": true, "Null": true, "NULL": true, "~": true,
	".inf": true, ".Inf": true, ".INF": true,
	".nan": true, ".NaN": true, ".NAN": true,
}

// leadingIndicators are the characters that may not start a plain scalar,
// with whitespace and the byte order mark.
const leadingIndicators = "&*?|-<>!%@:,[]{}#'\"` \t\n\r\ufeff"

// lineBreaksAndSpaces end a ": " mapping indicator or a "---" marker.
const lineBreaksAndSpaces = " \t\n\r"

// flowIndicators end a "---" or "..." marker inside flow collections.
const flowIndicators = "[]{},"

// needsQuotes reports whether text needs a double-quoted scalar. It follows
// string_needs_quotes of Bun's YAML stringifier.
func needsQuotes(text string) bool {
	if text == "" {
		return true
	}
	characters := []rune(text)
	if strings.ContainsRune(" \t\n\r:", characters[len(characters)-1]) {
		return true
	}
	if strings.ContainsRune(leadingIndicators, characters[0]) {
		return true
	}
	if keywords[text] {
		return true
	}

	for index, character := range characters {
		if quotesAnywhere(characters, index) {
			return true
		}
		mayStartNumber := strings.ContainsRune("0123456789.+", character)
		if index == 0 && mayStartNumber && looksLikeNumber(characters) {
			return true
		}
	}
	return false
}

// quotesAnywhere reports whether the character at the index needs quotes
// wherever it stands: flow indicators, comments, a mapping indicator,
// document markers, and characters that only escapes can write.
func quotesAnywhere(characters []rune, index int) bool {
	character := characters[index]
	switch {
	case strings.ContainsRune("{}[],#`'", character):
		return true
	case character == ':':
		return index+1 < len(characters) && strings.ContainsRune(lineBreaksAndSpaces, characters[index+1])
	case character == '-' || character == '.':
		return isDocumentMarker(characters, index)
	case character < 0x20, character == '"', character == 0x7f,
		character == 0x85, character == 0xa0, character == 0x2028, character == 0x2029:
		return true
	}
	return false
}

// isDocumentMarker reports whether "---" or "..." starts at the index and
// ends the text or comes before whitespace or a flow indicator.
func isDocumentMarker(characters []rune, index int) bool {
	marker := characters[index]
	if index+2 >= len(characters) || characters[index+1] != marker || characters[index+2] != marker {
		return false
	}
	if index+3 >= len(characters) {
		return true
	}
	return strings.ContainsRune(lineBreaksAndSpaces+flowIndicators, characters[index+3])
}

// looksLikeNumber reports whether YAML might read the text as a number. It
// follows string_is_number of Bun's YAML stringifier, which errs on the
// side of quoting.
func looksLikeNumber(characters []rune) bool {
	index := 0
	if characters[0] == '+' || characters[0] == '-' {
		index = 1
		if index >= len(characters) {
			return false
		}
		if characters[index] == '.' && isInfinitySuffix(characters, index) {
			return true
		}
	}

	base, index, ok := numberBase(characters, index)
	if !ok {
		return false
	}
	return scansAsNumber(characters[index:], base)
}

type numberBaseKind int

const (
	decimalBase numberBaseKind = iota
	hexBase
	octalBase
)

// numberBase reads a "0x" or "0o" prefix. A prefix without digits after it
// is no number.
func numberBase(characters []rune, index int) (numberBaseKind, int, bool) {
	hasPrefix := index+1 < len(characters) && characters[index] == '0'
	if !hasPrefix {
		return decimalBase, index, true
	}
	switch characters[index+1] {
	case 'x', 'X':
		return hexBase, index + 2, index+2 < len(characters)
	case 'o', 'O':
		return octalBase, index + 2, index+2 < len(characters)
	}
	return decimalBase, index, true
}

func scansAsNumber(characters []rune, base numberBaseKind) bool {
	sawDot, sawExponent, sawMinus := false, false, false
	for _, character := range characters {
		switch {
		case '0' <= character && character <= '9':
		case strings.ContainsRune("abcdfABCDF", character):
			if base != hexBase {
				return false
			}
		case character == 'e' || character == 'E':
			if base == decimalBase {
				if sawExponent {
					return false
				}
				sawExponent = true
			}
		case character == '.':
			if sawDot || base != decimalBase {
				return false
			}
			sawDot = true
		case character == '+':
			if base == hexBase {
				return false
			}
		case character == '-':
			if sawMinus {
				return false
			}
			sawMinus = true
		default:
			return false
		}
	}
	return true
}

// isInfinitySuffix reports whether "inf", "Inf" or "INF" follows the dot at
// the index.
func isInfinitySuffix(characters []rune, index int) bool {
	if index+4 > len(characters) {
		return false
	}
	suffix := string(characters[index+1 : index+4])
	return suffix == "inf" || suffix == "Inf" || suffix == "INF"
}
