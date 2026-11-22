// Package jsontext quotes text as JavaScript's JSON.stringify does. Data
// blocks that the TypeScript versions of wandelzeug wrote hold text in this
// form, and messages quote values in it.
package jsontext

import "strings"

var shortEscapes = map[rune]string{
	'"':  `\"`,
	'\\': `\\`,
	'\b': `\b`,
	'\f': `\f`,
	'\n': `\n`,
	'\r': `\r`,
	'\t': `\t`,
}

// Quote writes text as a JSON string. Unlike encoding/json, it leaves
// "<", ">", "&", U+2028 and U+2029 as they are, as JSON.stringify does.
func Quote(text string) string {
	const hexDigits = "0123456789abcdef"
	var quoted strings.Builder
	quoted.WriteByte('"')
	for _, character := range text {
		if escape, ok := shortEscapes[character]; ok {
			quoted.WriteString(escape)
			continue
		}
		if character < 0x20 {
			quoted.WriteString(`\u00`)
			quoted.WriteByte(hexDigits[character>>4])
			quoted.WriteByte(hexDigits[character&0x0f])
			continue
		}
		quoted.WriteRune(character)
	}
	quoted.WriteByte('"')
	return quoted.String()
}
