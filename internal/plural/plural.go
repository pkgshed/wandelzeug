// Package plural words counts in messages.
package plural

import "strconv"

// Count formats a count with a noun that takes a plain "s" in the plural,
// such as "1 change" or "3 changes".
func Count(count int, noun string) string {
	if count == 1 {
		return "1 " + noun
	}
	return strconv.Itoa(count) + " " + noun + "s"
}
