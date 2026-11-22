package main

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/changelog"
	"github.com/pkgshed/wandelzeug/internal/changes"
	"github.com/pkgshed/wandelzeug/internal/checks"
	"github.com/pkgshed/wandelzeug/internal/jsontext"
	"github.com/pkgshed/wandelzeug/internal/versions"
)

// The types below read the text of options and arguments into the types
// of wandelzeug. kong calls their UnmarshalText methods and reports the
// error with the name of the option.

func expected(what, got string) error {
	return fmt.Errorf("expected %s, but got %s", what, jsontext.Quote(got))
}

// releaseValue is a semantic version, kept with its spelling, such as "1.4.2".
type releaseValue struct {
	changelog.Release
}

func (v *releaseValue) UnmarshalText(text []byte) error {
	version, ok := versions.Parse(string(text))
	if !ok {
		return expected("a semantic version", string(text))
	}
	v.Release = changelog.Release{Name: string(text), Version: version}
	return nil
}

// dateValue is a calendar date as YYYY-MM-DD.
type dateValue struct {
	date versions.IsoDate
}

func (v *dateValue) UnmarshalText(text []byte) error {
	date, ok := versions.ParseIsoDate(string(text))
	if !ok {
		return expected("a date as YYYY-MM-DD", string(text))
	}
	v.date = date
	return nil
}

// gitRefValue is a git revision that cannot pass for an option of git.
type gitRefValue struct {
	ref checks.GitRef
}

func (v *gitRefValue) UnmarshalText(text []byte) error {
	ref, ok := checks.ParseGitRef(string(text))
	if !ok {
		return expected("a git revision that does not start with -", string(text))
	}
	v.ref = ref
	return nil
}

// targetValue is what "wlz batch" releases: an explicit version or a bump.
type targetValue struct {
	target changelog.Target
}

func (v *targetValue) UnmarshalText(text []byte) error {
	target, ok := changelog.ParseTarget(string(text))
	if !ok {
		return expected("a semantic version or one of: "+strings.Join(changelog.BumpArguments, ", "), string(text))
	}
	v.target = target
	return nil
}

// repositoryValue is the web address of a repository without trailing
// slashes. Only http and https addresses make sense in changelog links.
type repositoryValue struct {
	url string
}

func (v *repositoryValue) UnmarshalText(text []byte) error {
	parsed, err := url.Parse(string(text))
	isWebAddress := err == nil && (parsed.Scheme == "https" || parsed.Scheme == "http") && parsed.Host != ""
	if !isWebAddress {
		return expected("an http or https address", string(text))
	}
	v.url = strings.TrimRight(string(text), "/")
	return nil
}

// metaValue is a front matter entry, such as pr=42. The key and the value
// keep their spaces for "new" to judge.
type metaValue struct {
	entry changes.MetaEntry
}

func (v *metaValue) UnmarshalText(text []byte) error {
	key, value, found := strings.Cut(string(text), "=")
	if !found || key == "" {
		return expected("KEY=VALUE", string(text))
	}
	v.entry = changes.MetaEntry{Key: key, Value: value}
	return nil
}
