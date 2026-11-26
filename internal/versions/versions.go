// Package versions handles semantic versions, version bumps and their
// strategies, and calendar dates.
package versions

import (
	"cmp"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Bump names the part of a version that a release raises.
type Bump string

// The bumps, from most to least significant.
const (
	Major Bump = "major"
	Minor Bump = "minor"
	Patch Bump = "patch"
)

// Bumps lists the bumps from most to least significant.
var Bumps = []Bump{Major, Minor, Patch}

// ParseBump reads a bump by its name.
func ParseBump(text string) (Bump, bool) {
	for _, bump := range Bumps {
		if string(bump) == text {
			return bump, true
		}
	}
	return "", false
}

// Version is a semantic version as described at https://semver.org. An
// empty Prerelease or Build means the version has none, because Semantic
// Versioning forbids empty identifiers.
type Version struct {
	Major      int
	Minor      int
	Patch      int
	Prerelease string
	Build      string
}

// Zero is the version 0.0.0, which precedes the first release.
var Zero = Version{}

// BumpBetween is the most significant part of the core in which two
// versions differ, which is the bump that raises the first into the
// second. It reports false for versions with the same core.
func BumpBetween(from, to Version) (Bump, bool) {
	switch {
	case from.Major != to.Major:
		return Major, true
	case from.Minor != to.Minor:
		return Minor, true
	case from.Patch != to.Patch:
		return Patch, true
	}
	return "", false
}

// IsStable reports whether the version has no prerelease.
func (v Version) IsStable() bool {
	return v.Prerelease == ""
}

var versionPattern = regexp.MustCompile(
	`^v?(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)` +
		`(?:-([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?` +
		`(?:\+([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?$`,
)

// Parse reads a semantic version with an optional "v" prefix.
func Parse(text string) (Version, bool) {
	match := versionPattern.FindStringSubmatch(text)
	if match == nil {
		return Version{}, false
	}

	core, ok := parseCore(match[1], match[2], match[3])
	if !ok {
		return Version{}, false
	}
	core.Prerelease = match[4]
	core.Build = match[5]
	return core, true
}

// parseCore reads the three numbers of a version. A number too large for
// an int is not a version that wandelzeug can raise.
func parseCore(major, minor, patch string) (Version, bool) {
	numbers := make([]int, 0, 3)
	for _, digits := range []string{major, minor, patch} {
		number, err := strconv.Atoi(digits)
		if err != nil {
			return Version{}, false
		}
		numbers = append(numbers, number)
	}
	return Version{Major: numbers[0], Minor: numbers[1], Patch: numbers[2]}, true
}

// Format writes a version after a prefix, such as "v" for "v1.2.3".
func (v Version) Format(prefix string) string {
	var text strings.Builder
	text.WriteString(prefix)
	text.WriteString(strconv.Itoa(v.Major))
	text.WriteByte('.')
	text.WriteString(strconv.Itoa(v.Minor))
	text.WriteByte('.')
	text.WriteString(strconv.Itoa(v.Patch))
	if v.Prerelease != "" {
		text.WriteByte('-')
		text.WriteString(v.Prerelease)
	}
	if v.Build != "" {
		text.WriteByte('+')
		text.WriteString(v.Build)
	}
	return text.String()
}

// String writes the version without a prefix.
func (v Version) String() string {
	return v.Format("")
}

// Compare orders versions by semantic version precedence. Build metadata
// does not take part.
func Compare(a, b Version) int {
	byCore := cmp.Or(
		cmp.Compare(a.Major, b.Major),
		cmp.Compare(a.Minor, b.Minor),
		cmp.Compare(a.Patch, b.Patch),
	)
	if byCore != 0 {
		return byCore
	}
	return comparePrereleases(a.Prerelease, b.Prerelease)
}

// comparePrereleases orders prereleases. A version without one comes after
// every prerelease of the same core.
func comparePrereleases(a, b string) int {
	switch {
	case a == b:
		return 0
	case a == "":
		return 1
	case b == "":
		return -1
	}

	left := strings.Split(a, ".")
	right := strings.Split(b, ".")
	for index := range min(len(left), len(right)) {
		if order := compareIdentifiers(left[index], right[index]); order != 0 {
			return order
		}
	}
	return cmp.Compare(len(left), len(right))
}

// compareIdentifiers orders two prerelease identifiers: numbers by value,
// and before any identifier with letters, which compare in ASCII order.
func compareIdentifiers(a, b string) int {
	numberA, isNumberA := numericIdentifier(a)
	numberB, isNumberB := numericIdentifier(b)
	switch {
	case isNumberA && isNumberB:
		return cmp.Compare(numberA, numberB)
	case isNumberA:
		return -1
	case isNumberB:
		return 1
	}
	return strings.Compare(a, b)
}

func numericIdentifier(identifier string) (uint64, bool) {
	number, err := strconv.ParseUint(identifier, 10, 64)
	return number, err == nil
}

// BumpStrategy says how "auto" bumps while the version is 0.y.z, which
// Semantic Versioning reserves for initial development.
type BumpStrategy string

const (
	// MinorCapped turns a major bump into a minor bump, and keeps the others.
	MinorCapped BumpStrategy = "minor-capped"
	// Shifted moves every bump one level lower, and keeps patch as patch.
	Shifted BumpStrategy = "shifted"
	// Literal keeps every bump, so a major bump leaves 0.y.z.
	Literal BumpStrategy = "literal"
)

// BumpStrategies lists the strategies in the order the documentation names them.
var BumpStrategies = []BumpStrategy{MinorCapped, Shifted, Literal}

// ParseBumpStrategy reads a bump strategy by its name.
func ParseBumpStrategy(text string) (BumpStrategy, bool) {
	for _, strategy := range BumpStrategies {
		if string(strategy) == text {
			return strategy, true
		}
	}
	return "", false
}

// ApplyBumpStrategy adjusts a bump of the given version to a strategy. The
// strategies differ only while the version is 0.y.z. From 1.0.0 on, every
// bump stays as it is.
func ApplyBumpStrategy(bump Bump, version Version, strategy BumpStrategy) Bump {
	isInitialDevelopment := version.Major == 0
	if !isInitialDevelopment {
		return bump
	}

	switch strategy {
	case MinorCapped:
		if bump == Major {
			return Minor
		}
		return bump
	case Shifted:
		if bump == Major {
			return Minor
		}
		return Patch
	default:
		return bump
	}
}

// Raise raises one part of a version and resets the less significant parts.
// The result is a stable version without build metadata.
func (v Version) Raise(bump Bump) Version {
	switch bump {
	case Major:
		return Version{Major: v.Major + 1}
	case Minor:
		return Version{Major: v.Major, Minor: v.Minor + 1}
	default:
		return Version{Major: v.Major, Minor: v.Minor, Patch: v.Patch + 1}
	}
}

// IsoDate is a calendar date in ISO 8601 form, such as 2026-11-17.
type IsoDate string

const isoDateLayout = "2006-01-02"

var isoDatePattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// ParseIsoDate reads a YYYY-MM-DD date and rejects days that do not exist.
func ParseIsoDate(text string) (IsoDate, bool) {
	if !isoDatePattern.MatchString(text) {
		return "", false
	}
	if _, err := time.Parse(isoDateLayout, text); err != nil {
		return "", false
	}
	return IsoDate(text), true
}

// DateOf returns the calendar date of a moment in its own time zone.
func DateOf(moment time.Time) IsoDate {
	return IsoDate(moment.Format(isoDateLayout))
}
