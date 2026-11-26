// Package project finds project roots and loads their configuration with
// its compiled templates, replacements and link fields.
package project

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/config"
	"github.com/pkgshed/wandelzeug/internal/files"
	"github.com/pkgshed/wandelzeug/internal/templates"
	"github.com/pkgshed/wandelzeug/internal/yamlvalue"
)

// Templates holds the parsed templates of a project.
type Templates struct {
	FragmentName *templates.Template
	Version      *templates.Template
	Kind         *templates.Template
	Change       *templates.Template
	Release      *templates.Template
	Link         *templates.Template
	Tag          *templates.Template
	TagHelper    TagHelperTemplates
}

// EnvTemplate is an environment variable of the tag helper whose value is
// a template.
type EnvTemplate struct {
	Name  string
	Value *templates.Template
}

// TagHelperTemplates holds the commands of the tag helper, each argument
// and each variable value a template. Check is nil without a check.
type TagHelperTemplates struct {
	Check  []*templates.Template
	Create []*templates.Template
	Env    []EnvTemplate
}

// Project is a project root with its configuration.
type Project struct {
	Root string
	// ConfigSource is the configuration file as Load read it, which the
	// state token of a release covers. It is empty for a project that New
	// built.
	ConfigSource string
	Config       config.Config
	Templates    Templates
	Replacements []Replacement
	// LinkFields are the extra fields with a url, whose references in the
	// notes become links.
	LinkFields []LinkField
}

// ReleaseValues are the values that describe a release: its name, date,
// tag and predecessor.
var ReleaseValues = []string{"version", "date", "tag", "previousVersion", "previousTag"}

// TagCheckValues are the values of the tag helper's check: those of a
// release, the bump, the project root, and the tag message as text and as
// a file.
var TagCheckValues = append(slices.Clone(ReleaseValues), "bump", "root", "message", "messageFile")

// TagCreateValues add the release commit, which exists only once the
// check has passed.
var TagCreateValues = append(slices.Clone(TagCheckValues), "commit")

// releasePartials are the partials that releaseTemplate can place, filled
// by the formats of the same name.
var releasePartials = []string{"version", "kind", "change"}

// parseSettingTemplate parses the template of a setting. Only the
// templates of a whole release may use partials, because a format that
// placed itself would never stop rendering.
func parseSettingTemplate(setting, source string) (*templates.Template, error) {
	template, err := templates.Parse(source)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", setting, err)
	}
	if len(template.Partials) > 0 {
		return nil, fmt.Errorf("%s: the partial {{> %s}} belongs in releaseTemplate or tagTemplate", setting, template.Partials[0])
	}
	return template, nil
}

// parseFragmentNameTemplate parses fragmentName. Its values are slugs, so
// only its literal text could add a path separator. The "/" of a closing
// tag such as {{/pr}} is fine.
func parseFragmentNameTemplate(source string) (*templates.Template, error) {
	template, err := parseSettingTemplate("fragmentName", source)
	if err != nil {
		return nil, err
	}
	if strings.ContainsAny(template.LiteralText, `\/`) {
		return nil, errors.New("fragmentName must not contain path separators")
	}
	return template, nil
}

// parseTemplateWithNames parses a template that may only use the given
// values. Mustache renders an unknown value as empty, so a typo would
// otherwise vanish without a trace.
func parseTemplateWithNames(setting, source string, allowed []string) (*templates.Template, error) {
	template, err := parseSettingTemplate(setting, source)
	if err != nil {
		return nil, err
	}
	for _, name := range template.Names {
		if !slices.Contains(allowed, name) {
			return nil, fmt.Errorf("%s: unknown value {{%s}}, expected one of: %s", setting, name, strings.Join(allowed, ", "))
		}
	}
	return template, nil
}

// parseLayoutTemplate parses a template of a whole release, such as
// releaseTemplate, which may place the formats as partials.
func parseLayoutTemplate(setting, source string) (*templates.Template, error) {
	template, err := templates.Parse(source)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", setting, err)
	}
	for _, partial := range template.Partials {
		if !slices.Contains(releasePartials, partial) {
			return nil, fmt.Errorf("%s: unknown partial {{> %s}}, expected one of: %s", setting, partial, strings.Join(releasePartials, ", "))
		}
	}
	return template, nil
}

// parseCommand parses the arguments of a command of the tag helper.
func parseCommand(setting string, args []string, allowed []string) ([]*templates.Template, error) {
	command := make([]*templates.Template, 0, len(args))
	for index, arg := range args {
		template, err := parseTemplateWithNames(fmt.Sprintf("%s[%d]", setting, index), arg, allowed)
		if err != nil {
			return nil, err
		}
		command = append(command, template)
	}
	return command, nil
}

func compileTagHelper(helper config.TagHelper) (TagHelperTemplates, error) {
	var compiled TagHelperTemplates
	var err error
	if helper.Check != nil {
		if compiled.Check, err = parseCommand("tagHelper.check", helper.Check, TagCheckValues); err != nil {
			return TagHelperTemplates{}, err
		}
	}
	if compiled.Create, err = parseCommand("tagHelper.create", helper.Create, TagCreateValues); err != nil {
		return TagHelperTemplates{}, err
	}
	for _, variable := range helper.Env {
		value, err := parseTemplateWithNames("tagHelper.env."+variable.Name, variable.Value, TagCheckValues)
		if err != nil {
			return TagHelperTemplates{}, err
		}
		compiled.Env = append(compiled.Env, EnvTemplate{Name: variable.Name, Value: value})
	}
	return compiled, nil
}

func compileTemplates(settings config.Config) (Templates, error) {
	var compiled Templates
	var err error
	if compiled.FragmentName, err = parseFragmentNameTemplate(settings.FragmentName); err != nil {
		return Templates{}, err
	}
	if compiled.Version, err = parseTemplateWithNames("versionFormat", settings.VersionFormat, ReleaseValues); err != nil {
		return Templates{}, err
	}
	if compiled.Kind, err = parseTemplateWithNames("kindFormat", settings.KindFormat, []string{"kind"}); err != nil {
		return Templates{}, err
	}
	if compiled.Change, err = parseSettingTemplate("changeFormat", settings.ChangeFormat); err != nil {
		return Templates{}, err
	}
	if compiled.Release, err = parseLayoutTemplate("releaseTemplate", settings.ReleaseTemplate); err != nil {
		return Templates{}, err
	}
	if compiled.Tag, err = parseLayoutTemplate("tagTemplate", settings.TagTemplate); err != nil {
		return Templates{}, err
	}
	if compiled.TagHelper, err = compileTagHelper(settings.TagHelper); err != nil {
		return Templates{}, err
	}
	linkValues := append(slices.Clone(ReleaseValues), "repositoryUrl")
	if compiled.Link, err = parseTemplateWithNames("linkFormat", settings.LinkFormat, linkValues); err != nil {
		return Templates{}, err
	}
	return compiled, nil
}

// New builds a project from its root directory and the parsed YAML of its
// configuration.
func New(root string, rawConfig any) (*Project, error) {
	settings, err := config.Parse(rawConfig)
	if err != nil {
		return nil, err
	}
	compiled, err := compileTemplates(settings)
	if err != nil {
		return nil, err
	}
	replacements, err := compileReplacements(root, settings)
	if err != nil {
		return nil, err
	}
	linkFields, err := compileLinkFields(settings.ExtraFields)
	if err != nil {
		return nil, err
	}
	return &Project{
		Root:         root,
		Config:       settings,
		Templates:    compiled,
		Replacements: replacements,
		LinkFields:   linkFields,
	}, nil
}

// Load loads the project whose configuration file sits in the directory.
func Load(root string) (*Project, error) {
	path := filepath.Join(root, config.ConfigFile)
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	context := "load " + files.Display(path)
	raw, err := yamlvalue.Parse(string(content))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", context, err)
	}
	project, err := New(root, raw)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", context, err)
	}
	project.ConfigSource = string(content)
	return project, nil
}

// findRoot returns the nearest directory at or above the start that holds
// a configuration file. A directory with the configuration under its old
// name ends the search with a *config.OldNameError.
func findRoot(start string) (string, bool, error) {
	for directory := start; ; {
		found, err := files.Exists(filepath.Join(directory, config.ConfigFile))
		if err != nil {
			return "", false, err
		}
		if found {
			return directory, true, nil
		}
		if err := config.CheckOldName(directory); err != nil {
			return "", false, err
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			return "", false, nil
		}
		directory = parent
	}
}

// Open loads the nearest project at or above the directory.
func Open(start string) (*Project, error) {
	absolute, err := filepath.Abs(start)
	if err != nil {
		return nil, err
	}
	root, found, err := findRoot(absolute)
	if err != nil {
		return nil, fmt.Errorf("find %s: %w", config.ConfigFile, err)
	}
	if !found {
		return nil, fmt.Errorf(`find %s: none in %s or above, run "wlz init" first`, config.ConfigFile, files.Display(absolute))
	}
	return Load(root)
}

// DraftFile is the draft that "new --edit" keeps until the change is
// recorded.
const DraftFile = ".draft.md"

// GitignoreFile is the file in .changes that "wlz init" writes, with
// GitignoreContent, when the directory has none.
const GitignoreFile = ".gitignore"

// GitignoreContent keeps the draft of "new --edit" out of version control.
const GitignoreContent = "# The draft that \"wlz new --edit\" keeps until the change is recorded.\n/" + DraftFile + "\n"

// ChangesPath is the .changes directory of the project.
func (p *Project) ChangesPath() string {
	return filepath.Join(p.Root, config.ChangesDir)
}

// UnreleasedPath is the directory of the unreleased changes.
func (p *Project) UnreleasedPath() string {
	return filepath.Join(p.ChangesPath(), config.UnreleasedDir)
}

// ChangelogPath is the changelog of the project.
func (p *Project) ChangelogPath() string {
	return resolve(p.Root, p.Config.ChangelogPath)
}

// DraftPath is the draft of "new --edit".
func (p *Project) DraftPath() string {
	return filepath.Join(p.ChangesPath(), DraftFile)
}

// resolve joins a path to a base unless the path is absolute already.
func resolve(base, path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(base, path)
}
