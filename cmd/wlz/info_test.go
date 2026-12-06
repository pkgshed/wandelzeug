package main

import (
	"reflect"
	"strings"
	"testing"

	"github.com/pkgshed/grundzeug/terminal"
)

func TestVersionPrintsTheVersion(t *testing.T) {
	w := newWorkspace(t)
	got := w.run("--version")
	if got.status != 0 || strings.TrimSpace(got.stdout) == "" || strings.HasPrefix(got.stdout, "v") {
		t.Errorf("result = %+v", got)
	}
}

func TestHelpListsTheCommands(t *testing.T) {
	w := newWorkspace(t)
	got := w.run("--help")
	if got.status != 0 || !strings.Contains(got.stdout, "Usage") || !strings.Contains(got.stdout, "batch") || !strings.Contains(got.stdout, "Add the unreleased changes to the changelog.") {
		t.Errorf("help =\n%s", got.stdout)
	}
}

func TestEachWayToAskShowsTheHelpOfNewAlone(t *testing.T) {
	for _, args := range [][]string{{"new", "--help"}, {"help", "new"}, {"new", "-k", "Added", "-h"}} {
		w := newWorkspace(t)
		got := w.run(args...)
		if got.status != 0 || !strings.Contains(got.stdout, "wlz new") || !strings.Contains(got.stdout, "--meta=KEY=VALUE") || strings.Contains(got.stdout, "--dry-run") {
			t.Errorf("wlz %q =\n%s", args, got.stdout)
		}
	}
}

func TestNoCommandIsAUsageError(t *testing.T) {
	w := newWorkspace(t)
	got := w.run()
	if got.status != 2 || got.stderr != "wlz: error: missing command\n  help: run \"wlz --help\" for usage\n" {
		t.Errorf("result = %+v", got)
	}
}

func TestMalformedCommandLinesAreUsageErrors(t *testing.T) {
	tests := []struct {
		args    []string
		message string
	}{
		{[]string{"frobnicate"}, "unexpected argument frobnicate"},
		{[]string{"bacth", "minor"}, `did you mean "batch"?`},
		{[]string{"batch", "1.0"}, `[<target>]: expected a semantic version or one of: major, minor, patch, auto, but got "1.0"`},
		{[]string{"next", "huge"}, `[<bump>] must be one of "major","minor","patch","auto" but got "huge"`},
		{[]string{"latest", "--nope"}, "unknown flag --nope"},
		{[]string{"init", "--repository", "codeberg.org/o/r"}, `--repository: expected an http or https address, but got "codeberg.org/o/r"`},
		{[]string{"check", "--since=-x"}, `--since: expected a git revision that does not start with -, but got "-x"`},
		{[]string{"show"}, `expected "<release>"`},
		{[]string{"show", "latest"}, `<release>: expected a semantic version, but got "latest"`},
		{[]string{"batch", "minor", "--date", "2026-13-01"}, `--date: expected a date as YYYY-MM-DD, but got "2026-13-01"`},
		{[]string{"next", "--date", "2026-02-30", "--json"}, `wlz: error: next: --date: expected a date as YYYY-MM-DD, but got "2026-02-30"` + "\n"},
	}
	for _, test := range tests {
		w := newWorkspace(t)
		w.mustRun("init")
		got := w.run(test.args...)
		assertFails(t, got, 2, test.message)
		assertFails(t, got, 2, `help: run "wlz --help" for usage`)
	}
}

func TestACommandOutsideAProjectExplainsHowToStartOne(t *testing.T) {
	w := newWorkspace(t)
	assertFails(t, w.run("latest"), 1, `run "wlz init" first`)
}

func TestAConfigurationUnderItsOldNameStopsCommandsAndInitWithTheRename(t *testing.T) {
	w := newWorkspace(t)
	w.write(".changes/config.yaml", "")
	help := "  help: rename it with \"git mv .changes/config.yaml .changes/wandelzeug.yaml\"\n"
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"latest"}, "wlz: error: latest: find .changes/wandelzeug.yaml: .changes/config.yaml is the old name of the configuration\n" + help},
		{[]string{"init"}, "wlz: error: init: .changes/config.yaml is the old name of the configuration\n" + help},
	}
	for _, test := range tests {
		got := w.run(test.args...)
		if got.status != 1 || got.stderr != test.want {
			t.Errorf("%v = %d, stderr %q, want 1 and %q", test.args, got.status, got.stderr, test.want)
		}
	}
	if w.exists(".changes/wandelzeug.yaml") {
		t.Error("init created .changes/wandelzeug.yaml next to the old name")
	}
}

func TestARemovedSettingStopsCommandsWithHelp(t *testing.T) {
	tests := []struct {
		setting string
		want    string
	}{
		{
			setting: "unreleasedDir: unreleased\n",
			want: "wlz: error: latest: load .changes/wandelzeug.yaml: unreleasedDir: removed, unreleased changes always live in .changes/unreleased\n" +
				"  help: delete the unreleasedDir line\n",
		},
		{
			setting: "tagHelper:\n  create: [git, tag, '{{tag}}']\n",
			want: "wlz: error: latest: load .changes/wandelzeug.yaml: tagHelper: removed, freigabezeug tags releases now\n" +
				"  help: delete the tagHelper setting, or move it to .changes/freigabezeug.yaml when it does more than create an annotated git tag\n",
		},
		{
			setting: "replacements: []\n",
			want: "wlz: error: latest: load .changes/wandelzeug.yaml: replacements: removed, freigabezeug updates the version numbers in other files now\n" +
				"  help: delete the replacements setting, or move its list to .changes/freigabezeug.yaml when it names files\n",
		},
	}
	for _, test := range tests {
		w := newWorkspace(t)
		w.mustRun("init")
		w.write(".changes/wandelzeug.yaml", test.setting+w.read(".changes/wandelzeug.yaml"))

		got := w.run("latest")
		if got.status != 1 || got.stderr != test.want {
			t.Errorf("latest = %d, stderr %q, want 1 and %q", got.status, got.stderr, test.want)
		}
	}
}

func TestNextAndLatestStartFromTheBaselineOfAnOnboardedChangelog(t *testing.T) {
	w := newWorkspace(t)
	w.write("CHANGELOG.md", "# History\n\n## [1.2.3]\n")
	got := w.mustRun("init")
	if !strings.Contains(got.stdout, "updated CHANGELOG.md\n        ├─ release anchor on line 3, with baseline 1.2.3\n        └─ link markers on line 7\n") {
		t.Errorf("init = %q", got.stdout)
	}
	assertResult(t, w.run("latest"), 0, "1.2.3\n")
	w.mustRun("new", "-k", "Fixed", "--no-breaking", "-b", "* Crash")
	assertResult(t, w.run("next"), 0, "1.2.4\n")
	assertResult(t, w.run("next", "major"), 0, "2.0.0\n")
}

func TestNextAutoKeepsABreakingChangeBelow100UnlessTheStrategyIsLiteral(t *testing.T) {
	w := newWorkspace(t)
	w.write("CHANGELOG.md", "# History\n\n## [0.3.0]\n")
	w.mustRun("init")
	w.mustRun("new", "-k", "Changed", "--breaking", "-b", "* Format")

	assertResult(t, w.run("next", "auto"), 0, "0.4.0\n")
	assertResult(t, w.run("next", "major"), 0, "1.0.0\n")
	w.editConfig("bumpStrategy: minor-capped", "bumpStrategy: shifted")
	assertResult(t, w.run("next", "auto"), 0, "0.4.0\n")
	w.editConfig("bumpStrategy: shifted", "bumpStrategy: literal")
	assertResult(t, w.run("next", "auto"), 0, "1.0.0\n")
}

func TestInitTakesTheRepositoryURLFromTheOriginRemote(t *testing.T) {
	w := newWorkspace(t)
	w.git("init", "--quiet")
	w.git("remote", "add", "origin", "git@codeberg.org:o/r.git")
	if got := w.mustRun("init"); !strings.Contains(got.stdout, "created .changes/wandelzeug.yaml\n        └─ repositoryUrl https://codeberg.org/o/r from the origin remote\n") {
		t.Errorf("init = %q", got.stdout)
	}
}

func TestInitPaintsItsReportForATerminal(t *testing.T) {
	w := newWorkspace(t)
	w.painter = terminal.ActivePainter()
	w.git("init", "--quiet")
	w.git("remote", "add", "origin", "git@codeberg.org:o/r.git")
	w.write("CHANGELOG.md", "# History\n\n## [1.2.3]\n")

	paint := terminal.ActivePainter().Paint
	created := paint("created", terminal.Bold, terminal.Green)
	updated := paint("updated", terminal.Bold, terminal.Yellow)
	path := func(path string) string { return paint(path, terminal.Cyan) }
	fact := func(connector string) string { return "        " + paint(connector, terminal.Faint) + " " }
	number := func(number string) string { return paint(number, terminal.Red) }
	url := func(url string) string { return paint(url, terminal.Blue, terminal.Underline) }
	want := strings.Join([]string{
		created + " " + path(".changes/wandelzeug.yaml"),
		fact("└─") + "repositoryUrl " + url("https://codeberg.org/o/r") + " from the origin remote",
		created + " " + path(".changes/unreleased/.gitkeep"),
		created + " " + path(".changes/.gitignore"),
		updated + " " + path("CHANGELOG.md"),
		fact("├─") + "release anchor on line " + number("3") + ", with baseline " + number("1.2.3"),
		fact("└─") + "link markers on line " + number("7"),
	}, "\n") + "\n"
	assertResult(t, w.run("init"), 0, want)
}

func TestInitWithoutAnOriginRemoteLeavesLinksOff(t *testing.T) {
	w := newWorkspace(t)
	if got := w.mustRun("init"); !strings.Contains(got.stdout, "created .changes/wandelzeug.yaml\n        ├─ no origin remote\n        └─ links stay off until you set repositoryUrl\n") {
		t.Errorf("init = %q", got.stdout)
	}
}

func TestShowPrintsTheNotesOfARelease(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init", "--baseline", "1.0.0")
	w.mustRun("new", "-k", "Fixed", "--no-breaking", "-b", "* Crash")
	w.mustRun("batch", "patch", "--date", "2026-11-17")
	assertResult(t, w.run("latest"), 0, "1.0.1\n")
	assertResult(t, w.run("show", "1.0.1"), 0, "## [1.0.1] (2026-11-17)\n\n### Fixed\n\n* Crash\n")
	assertFails(t, w.run("show", "1.0.0"), 1, "wlz: error: show: release 1.0.0 predates wandelzeug and has no markers\n")
	assertFails(t, w.run("show", "v9.9.9"), 1, "wlz: error: show: no marked release v9.9.9 in CHANGELOG.md\n")
}

func TestCompletionPrintsAScriptForEachShell(t *testing.T) {
	scripts := map[string]string{
		"bash": "complete -o filenames -F _wlz -- wlz",
		"zsh":  "#compdef wlz",
		"fish": "complete -c wlz -f -a '(__wlz_complete)'",
		"pwsh": "Register-ArgumentCompleter -Native -CommandName wlz",
		"nu":   `export extern "wlz"`,
	}
	for shell, part := range scripts {
		w := newWorkspace(t)
		if got := w.mustRun("completion", shell); !strings.Contains(got.stdout, part) {
			t.Errorf("the %s script lacks %q:\n%s", shell, part, got.stdout)
		}
	}
}

func TestCompletionSuggestsCommandsOptionsAndValues(t *testing.T) {
	tests := []struct {
		words []string
		want  []string
	}{
		{[]string{"re"}, []string{"render"}},
		{[]string{"next", "m"}, []string{"major", "minor"}},
		{[]string{"batch", "p"}, []string{"patch"}},
		{[]string{"new", "--k"}, []string{"--kind"}},
		{[]string{"new", "--edit", "--r"}, nil},
		{[]string{"new", "--r"}, []string{"--resume", "--reason"}},
		{[]string{"new", "-C", "sr"}, []string{":dirs:sr"}},
		{[]string{"-C", "x", "ne"}, []string{"new", "next"}},
		{[]string{"completion", "f"}, []string{"fish"}},
	}
	for _, test := range tests {
		w := newWorkspace(t)
		got := w.mustRun(append([]string{"completion", "bash", "--"}, test.words...)...)
		var lines []string
		for line := range strings.SplitSeq(got.stdout, "\n") {
			if line != "" {
				lines = append(lines, line)
			}
		}
		if !reflect.DeepEqual(lines, test.want) {
			t.Errorf("completing %q = %q, want %q", test.words, lines, test.want)
		}
	}
}
