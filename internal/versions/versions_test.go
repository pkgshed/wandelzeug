package versions

import (
	"testing"
	"time"
)

func mustParse(t *testing.T, text string) Version {
	t.Helper()
	version, ok := Parse(text)
	if !ok {
		t.Fatalf("Parse(%q) failed", text)
	}
	return version
}

func TestParseReadsPrefixPrereleaseAndBuild(t *testing.T) {
	got := mustParse(t, "v1.2.3-rc.1+build.5")
	want := Version{Major: 1, Minor: 2, Patch: 3, Prerelease: "rc.1", Build: "build.5"}
	if got != want {
		t.Errorf("Parse = %+v, want %+v", got, want)
	}
}

func TestParseRejectsMalformedVersions(t *testing.T) {
	for _, text := range []string{"1.2", "01.2.3", "1.2.3-", "version", "99999999999999999999.0.0"} {
		if _, ok := Parse(text); ok {
			t.Errorf("Parse(%q) succeeded, want failure", text)
		}
	}
}

func TestRaise(t *testing.T) {
	tests := []struct {
		start string
		bump  Bump
		want  string
	}{
		{"1.2.3", Major, "2.0.0"},
		{"1.2.3", Minor, "1.3.0"},
		{"1.2.3", Patch, "1.2.4"},
		{"1.2.3-rc.1", Patch, "1.2.4"},
	}
	for _, test := range tests {
		got := mustParse(t, test.start).Raise(test.bump).String()
		if got != test.want {
			t.Errorf("%s raised by %s = %s, want %s", test.start, test.bump, got, test.want)
		}
	}
}

func TestApplyBumpStrategy(t *testing.T) {
	tests := []struct {
		strategy BumpStrategy
		start    string
		bump     Bump
		want     Bump
	}{
		{MinorCapped, "0.3.0", Major, Minor},
		{MinorCapped, "0.3.0", Minor, Minor},
		{MinorCapped, "0.3.0", Patch, Patch},
		{Shifted, "0.3.0", Major, Minor},
		{Shifted, "0.3.0", Minor, Patch},
		{Shifted, "0.3.0", Patch, Patch},
		{Literal, "0.3.0", Major, Major},
		{Literal, "0.3.0", Minor, Minor},
		{MinorCapped, "0.0.0", Major, Minor},
		{MinorCapped, "1.2.0", Major, Major},
		{Shifted, "1.2.0", Major, Major},
		{Shifted, "1.2.0", Minor, Minor},
	}
	for _, test := range tests {
		got := ApplyBumpStrategy(test.bump, mustParse(t, test.start), test.strategy)
		if got != test.want {
			t.Errorf("%s turns %s by %s into %s, want %s", test.strategy, test.start, test.bump, got, test.want)
		}
	}
}

func TestCompareFollowsSemanticVersionPrecedence(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"1.10.0", "1.9.0", 1},
		{"1.0.0-rc.1", "1.0.0", -1},
		{"v1.0.0", "1.0.0", 0},
		{"1.0.0-alpha", "1.0.0-alpha.1", -1},
		{"1.0.0-alpha.1", "1.0.0-alpha.beta", -1},
		{"1.0.0-beta.2", "1.0.0-beta.11", -1},
		{"1.0.0-rc.1", "1.0.0-beta.11", 1},
		{"1.0.0+build.1", "1.0.0+build.2", 0},
	}
	for _, test := range tests {
		got := Compare(mustParse(t, test.a), mustParse(t, test.b))
		if got != test.want {
			t.Errorf("Compare(%s, %s) = %d, want %d", test.a, test.b, got, test.want)
		}
	}
}

func TestParseIsoDate(t *testing.T) {
	for _, text := range []string{"2026-11-17", "2024-02-29"} {
		if got, ok := ParseIsoDate(text); !ok || string(got) != text {
			t.Errorf("ParseIsoDate(%q) = %q, %v", text, got, ok)
		}
	}
	for _, text := range []string{"2026-02-30", "2026-1-1", "17.11.2026"} {
		if _, ok := ParseIsoDate(text); ok {
			t.Errorf("ParseIsoDate(%q) succeeded, want failure", text)
		}
	}
}

func TestDateOfUsesTheTimeZoneOfTheMoment(t *testing.T) {
	zone := time.FixedZone("UTC+2", 2*60*60)
	moment := time.Date(2026, 11, 17, 23, 30, 0, 0, time.UTC).In(zone)
	if got := DateOf(moment); got != "2026-11-18" {
		t.Errorf("DateOf = %s, want 2026-11-18", got)
	}
}

func TestBumpBetweenNamesTheMostSignificantChangedPart(t *testing.T) {
	tests := []struct {
		from, to string
		want     Bump
		ok       bool
	}{
		{"1.4.2", "2.0.0", Major, true},
		{"1.4.2", "1.5.0", Minor, true},
		{"1.4.2", "1.4.3", Patch, true},
		{"0.0.0", "0.1.0", Minor, true},
		{"1.4.2", "2.0.0-rc.1", Major, true},
		{"2.0.0-rc.1", "2.0.0", "", false},
	}
	for _, test := range tests {
		from, _ := Parse(test.from)
		to, _ := Parse(test.to)
		if got, ok := BumpBetween(from, to); got != test.want || ok != test.ok {
			t.Errorf("BumpBetween(%s, %s) = %s, %t, want %s, %t", test.from, test.to, got, ok, test.want, test.ok)
		}
	}
}
