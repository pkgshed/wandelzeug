// Package jsnum formats numbers the way JavaScript turns them into text.
// Changelogs and change files that the TypeScript versions of wandelzeug
// wrote hold numbers in this form, and the Go version must write the same
// text so that rendering a release again leaves it unchanged.
package jsnum

import (
	"math"
	"strconv"
	"strings"
)

// Format writes a number as JavaScript's Number.prototype.toString does:
// the shortest digits that read back as the same number, in decimal
// notation from 1e-6 up to 1e21 and in exponential notation outside.
func Format(number float64) string {
	switch {
	case math.IsNaN(number):
		return "NaN"
	case math.IsInf(number, 1):
		return "Infinity"
	case math.IsInf(number, -1):
		return "-Infinity"
	case number == 0:
		return "0"
	case number < 0:
		return "-" + Format(-number)
	}

	digits, exponent := shortestDigits(number)
	return place(digits, exponent)
}

// shortestDigits splits a positive number into its shortest significant
// digits and the exponent n for which the number is 0.digits × 10^n.
func shortestDigits(number float64) (string, int) {
	scientific := strconv.FormatFloat(number, 'e', -1, 64)
	mantissa, exponentText, _ := strings.Cut(scientific, "e")
	exponent, _ := strconv.Atoi(exponentText)
	return strings.Replace(mantissa, ".", "", 1), exponent + 1
}

// place writes digits with the decimal point after the first n of them,
// following the steps of the ECMAScript specification for Number::toString.
func place(digits string, n int) string {
	k := len(digits)
	switch {
	case k <= n && n <= 21:
		return digits + strings.Repeat("0", n-k)
	case 0 < n && n <= 21:
		return digits[:n] + "." + digits[n:]
	case -6 < n && n <= 0:
		return "0." + strings.Repeat("0", -n) + digits
	}

	exponent := n - 1
	sign := "+"
	if exponent < 0 {
		sign = "-"
		exponent = -exponent
	}
	mantissa := digits[:1]
	if k > 1 {
		mantissa += "." + digits[1:]
	}
	return mantissa + "e" + sign + strconv.Itoa(exponent)
}
