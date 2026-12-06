package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/pkgshed/wandelzeug/internal/changelog"
	"github.com/pkgshed/wandelzeug/internal/changes"
	"github.com/pkgshed/wandelzeug/internal/yamlvalue"
)

// The skill for coding agents ships as a Claude Code plugin from the
// marketplace in this repository, and aska installs its directory straight
// from git. These tests keep the three in step.

// repository is the root of the repository, two levels above this package.
var repository = filepath.Join("..", "..")

const (
	marketplacePath = ".claude-plugin/marketplace.json"
	pluginDirectory = "plugins/wandelzeug"
	skillDirectory  = pluginDirectory + "/skills/wandelzeug"
)

func readJSON(t *testing.T, path string, target any) {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(repository, path))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(content, target); err != nil {
		t.Fatal(err)
	}
}

type pluginManifest struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

func TestTheSkillNamesItsDirectoryAndDescribesWhenToUseIt(t *testing.T) {
	content, err := os.ReadFile(filepath.Join(repository, skillDirectory, "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	document, err := changes.SplitFrontMatter(string(content))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := yamlvalue.Parse(document.FrontMatter)
	if err != nil {
		t.Fatal(err)
	}
	fields := raw.(*yamlvalue.Mapping)
	name, _ := fields.Get("name")
	description, _ := fields.Get("description")
	if name != filepath.Base(skillDirectory) {
		t.Errorf("name = %v, want %s", name, filepath.Base(skillDirectory))
	}
	text, isText := description.(string)
	if !isText || text == "" || len([]rune(text)) > 1024 {
		t.Errorf("description = %v", description)
	}
}

func TestTheMarketplaceListsThePluginByTheNameOfItsManifest(t *testing.T) {
	var marketplace struct {
		Plugins []struct {
			Name   string `json:"name"`
			Source string `json:"source"`
		} `json:"plugins"`
	}
	readJSON(t, marketplacePath, &marketplace)
	var plugin pluginManifest
	readJSON(t, pluginDirectory+"/.claude-plugin/plugin.json", &plugin)

	if len(marketplace.Plugins) != 1 || marketplace.Plugins[0].Name != plugin.Name || marketplace.Plugins[0].Source != "./"+pluginDirectory {
		t.Errorf("plugins = %+v, manifest = %+v", marketplace.Plugins, plugin)
	}
}

// TestThePluginCarriesTheVersionOfTheLatestRelease checks the replacement
// in the configuration of freigabezeug, which updates the plugin with each
// release of wandelzeug.
func TestThePluginCarriesTheVersionOfTheLatestRelease(t *testing.T) {
	var plugin pluginManifest
	readJSON(t, pluginDirectory+"/.claude-plugin/plugin.json", &plugin)

	content, err := os.ReadFile(filepath.Join(repository, "CHANGELOG.md"))
	if err != nil {
		t.Fatal(err)
	}
	document, problems := changelog.Parse(string(content))
	if len(problems) > 0 {
		t.Fatalf("CHANGELOG.md: %q", problems)
	}
	if latest := document.KnownReleases()[0].Name; plugin.Version != latest {
		t.Errorf("plugin version = %s, latest release = %s", plugin.Version, latest)
	}
}
