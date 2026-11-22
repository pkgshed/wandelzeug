// Package plural words counts in messages.
package plural

import "strconv"

// Noun gives a noun that takes a plain "s" in the plural the form for a
// count, such as "change" for 1 and "changes" for 3.
func Noun(count int, noun string) string {
	if count == 1 {
		return noun
	}
	return noun + "s"
}

// Count formats a count with its noun, such as "1 change" or "3 changes".
func Count(count int, noun string) string {
	return strconv.Itoa(count) + " " + Noun(count, noun)
}
