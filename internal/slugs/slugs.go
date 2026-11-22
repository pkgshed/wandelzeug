// Package slugs turns the text of a change into the slugs and titles of
// fragment file names.
package slugs

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/gosimple/unidecode"
	"golang.org/x/text/unicode/norm"
)

// ListMarker matches the list marker at the start of a line, with the
// spaces after it.
var ListMarker = regexp.MustCompile(`^\s*(?:[*+-]|\d+[.)])\s+`)

// symbolWords spells out symbols that would otherwise vanish from a slug.
var symbolWords = strings.NewReplacer(
	"&", " and ",
	"🦄", " unicorn ",
	"♥", " love ",
)

// germanLetters keeps the umlauts readable, as in "groesse" for "Größe",
// where a plain transliteration would write "grosse".
var germanLetters = map[rune]string{
	'ä': "ae", 'ö': "oe", 'ü': "ue",
	'Ä': "Ae", 'Ö': "Oe", 'Ü': "Ue",
	'ß': "ss", 'ẞ': "SS",
}

// transliteratedScripts are the scripts whose letters have a Latin form in
// a slug. Letters of other scripts, such as Japanese or Hebrew, have none,
// so the slug falls back to the letters themselves.
var transliteratedScripts = []*unicode.RangeTable{
	unicode.Latin,
	unicode.Greek,
	unicode.Cyrillic,
	unicode.Arabic,
	unicode.Georgian,
	unicode.Armenian,
	unicode.Common,
	unicode.Inherited,
}

var nonSlugRun = regexp.MustCompile(`[^a-z0-9]+`)

var nonLetterOrDigitRun = regexp.MustCompile(`[^\p{L}\p{N}]+`)

// transliterate writes a rune in ASCII, or as a space when its script has
// no Latin form.
func transliterate(letter rune) string {
	if letter < utf8.RuneSelf {
		return string(letter)
	}
	if german, ok := germanLetters[letter]; ok {
		return german
	}
	if !unicode.In(letter, transliteratedScripts...) {
		return " "
	}
	return unidecode.Unidecode(string(letter))
}

// isSlugCharacter reports whether a byte survives into a slug.
func isSlugCharacter(character byte) bool {
	return ('a' <= character && character <= 'z') || ('0' <= character && character <= '9')
}

// dropContractionApostrophes removes the apostrophe of a word-final "'s"
// or "'t", so "Conway's Law" becomes "conways law" instead of "conway s law".
func dropContractionApostrophes(text string) string {
	var result strings.Builder
	for index := 0; index < len(text); index++ {
		if text[index] == '\'' && isContraction(text, index) {
			continue
		}
		result.WriteByte(text[index])
	}
	return result.String()
}

func isContraction(text string, apostrophe int) bool {
	hasWordBefore := apostrophe > 0 && isSlugCharacter(text[apostrophe-1])
	hasEnding := apostrophe+1 < len(text) && (text[apostrophe+1] == 's' || text[apostrophe+1] == 't')
	if !hasWordBefore || !hasEnding {
		return false
	}
	afterEnding := apostrophe + 2
	return afterEnding >= len(text) || !isSlugCharacter(text[afterEnding])
}

// joinWords replaces every run of other characters with one hyphen and
// trims hyphens at both ends.
func joinWords(text string, run *regexp.Regexp) string {
	return strings.Trim(run.ReplaceAllString(text, "-"), "-")
}

// asciiSlug transliterates text to ASCII and joins its words with hyphens.
// It keeps a word such as "TypeScript" whole.
func asciiSlug(text string) string {
	spelled := symbolWords.Replace(norm.NFKC.String(text))

	var ascii strings.Builder
	for _, letter := range spelled {
		ascii.WriteString(transliterate(letter))
	}

	lowered := strings.ToLower(ascii.String())
	return joinWords(dropContractionApostrophes(lowered), nonSlugRun)
}

// unicodeSlug keeps the letters and digits of any script, joined by hyphens.
func unicodeSlug(text string) string {
	return joinWords(strings.ToLower(norm.NFKC.String(text)), nonLetterOrDigitRun)
}

// Slugify turns text into a lower-case slug joined by hyphens. It
// transliterates to ASCII where it can, such as "groesse" for "Größe".
// Text without any Latin form, such as Japanese, keeps its own letters
// instead of vanishing from the file name.
func Slugify(text string) string {
	if ascii := asciiSlug(text); ascii != "" {
		return ascii
	}
	return unicodeSlug(text)
}

// Truncate shortens a slug to at most maxLength characters, cutting at a
// hyphen where possible.
func Truncate(slug string, maxLength int) string {
	if utf8.RuneCountInString(slug) <= maxLength {
		return slug
	}

	result := ""
	for word := range strings.SplitSeq(slug, "-") {
		candidate := word
		if result != "" {
			candidate = result + "-" + word
		}
		if utf8.RuneCountInString(candidate) > maxLength {
			break
		}
		result = candidate
	}

	firstWordFits := result != ""
	if firstWordFits {
		return result
	}
	return string([]rune(slug)[:maxLength])
}

// DeriveTitle returns the first non-blank line of a body without its list
// marker.
func DeriveTitle(body string) string {
	for line := range strings.SplitSeq(body, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		return strings.TrimSpace(ListMarker.ReplaceAllString(line, ""))
	}
	return ""
}
