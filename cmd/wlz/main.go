// Command wlz records changelog entries as Markdown files and adds them to
// a changelog as releases, in the spirit of changie (https://changie.dev).
//
// Every change lives in its own Markdown file with YAML front matter:
//
//	---
//	kind: Added
//	pr: 42
//	---
//	* Support for TOML config
//
// Each project keeps its configuration in .changes/wandelzeug.yaml.
// Unreleased changes live in .changes/unreleased/nnn-<id>-<name>.md. The
// number nnn orders the changes, the random <id> keeps the files of
// parallel branches apart, and <name> comes from the fragmentName template.
//
// The changelog itself is the record of released versions. "wlz batch"
// inserts each release below a <!-- wlz:releases --> anchor and wraps it in
// <!-- BEGIN wlz:release VERSION --> and END markers. Everything outside
// the markers belongs to the project and stays untouched.
//
// Run "wlz --help" for the command reference.
package main

import (
	"os"

	"github.com/pkgshed/wandelzeug/internal/prompts"
)

func main() {
	rt := defaultRuntime()
	rt.asker = prompts.Terminal{}
	os.Exit(run(os.Args[1:], rt))
}
