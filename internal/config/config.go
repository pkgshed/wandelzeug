// Package config reads the .changes/wandelzeug.yaml configuration: its
// settings, kinds and extra fields. It fills in the defaults and reports
// every problem with the path of its setting, as in "kinds[0].label".
package config

import (
	"fmt"
	"math"
	"path/filepath"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/files"
	"github.com/pkgshed/wandelzeug/internal/versions"
)

// ChangesDir is the directory that holds the configuration, the unreleased
// changes and the editor draft, so a project gains only this directory and
// its changelog. Its parent is the project root.
const ChangesDir = ".changes"

// UnreleasedDir is the directory below .changes that holds the unreleased
// changes.
const UnreleasedDir = "unreleased"

// ConfigFile is the configuration file, relative to the project root. It
// marks a project root.
var ConfigFile = filepath.Join(ChangesDir, "wandelzeug.yaml")

// oldConfigFile is the name of the configuration file before it named
// wandelzeug. wlz no longer reads it, but says how to rename it.
var oldConfigFile = filepath.Join(ChangesDir, "config.yaml")

// OldNameError is a configuration file under its old name.
type OldNameError struct {
	// Path is the file under its old name, and NewPath the file that it
	// should become.
	Path    string
	NewPath string
}

func (e *OldNameError) Error() string {
	return files.Display(e.Path) + " is the old name of the configuration"
}

// Help says how to rename the file.
func (e *OldNameError) Help() string {
	return fmt.Sprintf(`rename it with "git mv %s %s"`, files.Display(e.Path), files.Display(e.NewPath))
}

// CheckOldName returns an *OldNameError when the project root holds the
// configuration file under its old name.
func CheckOldName(root string) error {
	path := filepath.Join(root, oldConfigFile)
	found, err := files.Exists(path)
	if err != nil || !found {
		return err
	}
	return &OldNameError{Path: path, NewPath: filepath.Join(root, ConfigFile)}
}

// DefaultReleaseTemplate places the three formats: the version heading,
// then each kind with a heading and its changes, separated by blank lines.
const DefaultReleaseTemplate = `{{> version}}
{{#kinds}}

{{> kind}}

{{#changes}}
{{> change}}
{{/changes}}
{{/kinds}}
`

// DefaultTagTemplate writes the tag message of a release as plain text,
// because git hosts show tag messages without rendering Markdown: a
// subject line, the changes below a line for each kind, and the
// definitions of the references with their web addresses in angle brackets.
const DefaultTagTemplate = `release {{tag}}
{{#kinds}}

{{kind}}:
{{#changes}}
{{> change}}
{{/changes}}
{{/kinds}}

{{#references}}
[{{label}}]: <{{url}}>
{{/references}}
`

// DefaultLinkFormat writes the link definition of a release in the style
// of Keep a Changelog: a comparison with the previous tag, or the tag
// itself for a first release.
const DefaultLinkFormat = "[{{version}}]: {{repositoryUrl}}/{{#previousTag}}compare/{{previousTag}}...{{tag}}{{/previousTag}}{{^previousTag}}releases/tag/{{tag}}{{/previousTag}}"

// DefaultChangeFormat writes one change entry: the list marker, a
// "**Breaking:**" label for a change that breaks compatibility, and the
// text. A kind that always breaks says so in its heading already, so its
// changes go without the label. Without the label, the marker and the
// text give the body back.
const DefaultChangeFormat = "{{marker}}{{#breaking}}{{^kindBreaks}}**Breaking:** {{/kindBreaks}}{{/breaking}}{{text}}"

// Replacement names a file whose version number "batch" and "release" keep
// in step with the changelog. Find is a regular expression and Replace a
// Mustache template that takes the values of versionFormat.
type Replacement struct {
	Path    string
	Find    string
	Replace string
}

// Config holds the project settings, with every default filled in. Paths
// are relative to the project root, the directory that holds .changes.
type Config struct {
	// ChangelogPath is the changelog that "batch" adds releases to.
	ChangelogPath string
	// VersionPrefix prefixes release names and the {{version}} value.
	VersionPrefix string
	// TagPrefix prefixes git tags and the {{tag}} value, as in "v1.1.2".
	TagPrefix string
	// RepositoryURL is the web address of the repository for compare
	// links. Empty turns the default links off.
	RepositoryURL string
	// FragmentName is the Mustache template for the change file name
	// between "nnn-<id>-" and ".md".
	FragmentName string
	// TitleMaxLength is the maximum length of the {{title}} slug.
	TitleMaxLength int
	// VersionFormat is the Mustache template for the heading of a release.
	VersionFormat string
	// KindFormat is the Mustache template for the heading of a kind.
	KindFormat string
	// ChangeFormat is the Mustache template for one change entry.
	ChangeFormat string
	// ReleaseTemplate is the Mustache template for a whole release, which
	// places the formats as partials.
	ReleaseTemplate string
	// TagTemplate is the Mustache template for the message of the tag of a
	// release, which "notes --format tag" renders.
	TagTemplate string
	// LinkFormat is the Mustache template for the link definition of a
	// release. Empty turns links off.
	LinkFormat string
	// ReleaseData says whether "batch" writes a data block at the bottom
	// of each release, which "render" needs.
	ReleaseData bool
	// Replacements lists the files whose version numbers each release
	// updates.
	Replacements []Replacement
	// BumpStrategy decides how "auto" bumps while the latest release is 0.y.z.
	BumpStrategy versions.BumpStrategy
	// Kinds lists the kinds in changelog order.
	Kinds []Kind
	// ExtraFields lists the front matter entries that "new" asks for and
	// "check" validates.
	ExtraFields []ExtraField
}

// Default returns the settings that apply when the configuration leaves
// them out.
func Default() Config {
	return Config{
		ChangelogPath:   "CHANGELOG.md",
		VersionPrefix:   "",
		TagPrefix:       "v",
		RepositoryURL:   "",
		FragmentName:    "{{kind}}-{{title}}",
		TitleMaxLength:  48,
		VersionFormat:   "## [{{version}}] ({{date}})",
		KindFormat:      "### {{kind}}",
		ChangeFormat:    DefaultChangeFormat,
		ReleaseTemplate: DefaultReleaseTemplate,
		TagTemplate:     DefaultTagTemplate,
		LinkFormat:      DefaultLinkFormat,
		ReleaseData:     true,
		BumpStrategy:    versions.MinorCapped,
		Kinds:           defaultKinds(),
	}
}

// ParseError is a configuration with problems, one per line, and help on
// how to fix them, if any.
type ParseError struct {
	problems []string
	help     []string
}

func (e *ParseError) Error() string {
	return strings.Join(e.problems, "\n")
}

// Help says how to fix the problems, or is empty.
func (e *ParseError) Help() string {
	return strings.Join(e.help, ", and ")
}

// removedSetting is a setting that wlz no longer reads: why, and how to
// fix the configuration.
type removedSetting struct {
	name   string
	reason string
	help   string
}

var removedSettings = []removedSetting{
	{
		name:   "unreleasedDir",
		reason: "unreleased changes always live in .changes/unreleased",
		help:   "delete the unreleasedDir line",
	},
	{
		name:   "tagHelper",
		reason: "freigabezeug tags releases now",
		help:   "delete the tagHelper setting, or move it to .changes/freigabezeug.yaml when it does more than create an annotated git tag",
	},
}

// Parse reads the YAML value of a configuration file, which yamlvalue
// parsed. Absent and empty settings take their defaults. A configuration
// with problems fails with a *ParseError that holds every problem.
func Parse(raw any) (Config, error) {
	d := &decoder{}
	config := d.config(raw)
	if len(d.problems) > 0 {
		return Config{}, &ParseError{problems: d.problems, help: d.help}
	}
	return config, nil
}

// config reads the whole configuration. An empty file holds no settings.
func (d *decoder) config(raw any) Config {
	config := Default()
	if raw == nil {
		return config
	}
	reader, ok := d.openMapping(raw, "", "must be a mapping")
	if !ok {
		return config
	}

	readText := func(name string, target *string) {
		if value, present := reader.optional(name); present {
			if text, ok := d.text(value, settingPath(name), "must be a string"); ok {
				*target = text
			}
		}
	}
	for _, removed := range removedSettings {
		if _, present := reader.optional(removed.name); present {
			d.report(settingPath(removed.name), "removed, "+removed.reason)
			d.help = append(d.help, removed.help)
		}
	}
	readText("changelogPath", &config.ChangelogPath)
	readText("versionPrefix", &config.VersionPrefix)
	readText("tagPrefix", &config.TagPrefix)
	readText("repositoryUrl", &config.RepositoryURL)
	readText("fragmentName", &config.FragmentName)
	if value, present := reader.optional("titleMaxLength"); present {
		config.TitleMaxLength = d.titleMaxLength(value)
	}
	readText("versionFormat", &config.VersionFormat)
	readText("kindFormat", &config.KindFormat)
	readText("changeFormat", &config.ChangeFormat)
	readText("releaseTemplate", &config.ReleaseTemplate)
	readText("tagTemplate", &config.TagTemplate)
	readText("linkFormat", &config.LinkFormat)
	d.readRest(reader, &config)
	reader.finish()
	return config
}

// readRest reads the settings after the templates.
func (d *decoder) readRest(reader *mappingReader, config *Config) {
	if value, present := reader.optional("releaseData"); present {
		config.ReleaseData, _ = d.boolean(value, "releaseData")
	}
	if value, present := reader.optional("replacements"); present {
		config.Replacements = d.replacements(value, "replacements")
	}
	if value, present := reader.optional("bumpStrategy"); present {
		config.BumpStrategy = d.bumpStrategy(value)
	}
	// An empty value does not stand for the default kinds, because a
	// project without kinds could record no change.
	if value, exists := reader.stated("kinds"); exists {
		config.Kinds = d.kinds(value, "kinds")
	}
	if value, present := reader.optional("extraFields"); present {
		config.ExtraFields = d.extraFields(value, "extraFields")
	}
}

func (d *decoder) titleMaxLength(value any) int {
	const message = "must be a positive integer"
	number, ok := value.(float64)
	if !ok || number != math.Trunc(number) || number < 1 {
		d.report("titleMaxLength", message)
		return 0
	}
	return int(number)
}

func (d *decoder) bumpStrategy(value any) versions.BumpStrategy {
	names := stringsOf(versions.BumpStrategies, func(strategy versions.BumpStrategy) string { return string(strategy) })
	name, _ := d.choice(value, "bumpStrategy", names)
	return versions.BumpStrategy(name)
}

func (d *decoder) replacement(value any, path settingPath) Replacement {
	reader, ok := d.openMapping(value, path, "must be a mapping")
	if !ok {
		return Replacement{}
	}

	var replacement Replacement
	if target, present := reader.required("path"); present {
		replacement.Path, _ = d.nonEmptyText(target, path.key("path"))
	}
	if find, present := reader.required("find"); present {
		replacement.Find = d.findPattern(find, path.key("find"))
	}
	if replace, present := reader.required("replace"); present {
		replacement.Replace, _ = d.text(replace, path.key("replace"), "must be a string")
	}
	reader.finish()
	return replacement
}

// findPattern reads the find setting of a replacement. Whether it
// compiles, the project decides, which knows the flags that apply.
func (d *decoder) findPattern(value any, path settingPath) string {
	find, ok := d.text(value, path, "must be a regular expression")
	if ok && find == "" {
		d.report(path, "must be a non-empty regular expression")
	}
	return find
}

func (d *decoder) replacements(value any, path settingPath) []Replacement {
	items, ok := d.list(value, path, "must be a list")
	if !ok {
		return nil
	}
	var replacements []Replacement
	for index, item := range items {
		replacements = append(replacements, d.replacement(item, path.index(index)))
	}
	return replacements
}
