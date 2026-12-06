# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

<!-- wlz:releases -->

<!-- BEGIN wlz:release 0.5.0 -->
## [0.5.0] (2026-12-06)

### Added

* `just install` builds `wlz` from a checkout and installs it into `~/.local/bin`. `--prefix` sets another installation prefix, and `--destdir` stages the installation for a distribution package.
* `wlz latest --json` prints the newest release as one JSON object: its version and tag, the bump that yielded it, and the release that it follows, so after a release it repeats what `batch --json` printed, without the state. Before the first release, every value is `null`, and the exit status is 0.
* `wlz batch` takes the bump as an optional override, as `next` does. `--expect-state` and `--expect-version` make it write the release only when the change data and the version are still those of a plan from `wlz next --json`, and fail with exit status 4 or 5 otherwise, before anything changes. With `--json`, it prints the release as `next --json` does. With nothing to release, it fails with exit status 3 instead of 1.
* `wlz notes VERSION` renders the notes of a release from its data block with the current templates, so it works after `batch` deleted the change files. `--format markdown`, the default, renders through `releaseTemplate` with the link definitions that the notes use, and `--format tag` renders through `tagTemplate`.
* `wlz check --since` accepts a release diff: a range that deletes change files and adds releases whose data blocks hold exactly their entries, as the release branch of a bot does. A release that drops or alters an entry fails and names it. A revision that does not resolve, or shares no history with `HEAD`, fails with an error of its own.
* `wlz next --json`, `wlz batch --json`, and `wlz latest --json` print the date of the release, as the engine contract of freigabezeug defines it. `next` gives the date that a release would get today in UTC, `batch` the date that the release got, and `latest` the date from the data block or the heading of the release.
* `wlz capabilities --json` names the inputs of the engine contract of freigabezeug that `wlz next` and `wlz batch` take. `wlz next` takes `--date` as `wlz batch` does, and both take `--force`, which applies an explicit bump below the bump that the changes need.

### Changed

* **Breaking:** The `pattern` of extra fields takes a regular expression in the syntax of Go, which has no lookaround and no backreferences. Rewrite a pattern that uses them, for example with a capture group.
* **Breaking:** The configuration lives in `.changes/wandelzeug.yaml` now, so its name says which tool it belongs to. wlz no longer reads `.changes/config.yaml`, and stops with the command that renames it: `git mv .changes/config.yaml .changes/wandelzeug.yaml`.
* **Breaking:** An explicit bump below the bump that the unreleased changes need, such as `patch` for an added feature, fails with exit status 6 and names the change file that needs more. `--force` applies such a bump anyway.
* **Breaking:** `wlz next` takes the bump as an optional override, so without one it prints the version that the unreleased changes decide. With `--json`, it prints the next release and a state token as one JSON object, see the engine contract in the guide to releases. With nothing to release, it prints nothing, or `null` values with `--json`, and exits with status 0 instead of failing.
* `wlz` is a single executable without dependencies, so Bun is no longer needed. Install it with `go install github.com/pkgshed/wandelzeug/cmd/wlz@latest`, or download the archive for your system from the release, and install the completion script of your shell again.
* On a terminal, the commands colour their reports: the verb shows what happened, paths and commits are cyan, and numbers, versions, and web addresses stand out. Set `NO_COLOR` to turn colours off. `wlz init` also lists what it found below each file, one fact per line.
* Errors list the problems behind them below, and end with help on how to fix them, such as how to record the change that `wlz check --since` asks for. On a terminal, they are in colour.
* The default release headings and link definitions show the version without backticks, such as `## [1.5.0] (2026-11-22)`, so it appears in the font of the text. Existing projects keep the formats in their `.changes/wandelzeug.yaml`. To switch, remove the backticks from `versionFormat` and `linkFormat` there and run `wlz render`.
* A release without `--date` is dated today in UTC instead of the local time zone, so the date is the same on every machine.
* `wlz notes` fails with exit status 7 for a version that the changelog lacks or a release without a data block, instead of 1.
* `.changes` can hold the entries of other tools: wlz never reads, checks, creates, or deletes them, and they stay out of the state token. `wlz offboard` deletes only the entries of wandelzeug, and keeps the directory while others remain.
* Messages of wlz on stderr start with `wlz: `, then `error:` or `note:`, then the command that reports them, as in `wlz: error: batch: no unreleased changes in .changes/unreleased`. They stand out from the output of git and the editor, and from that of freigabezeug when it runs wlz. A stale state for `wlz batch` reads "the change data changed since the plan".
* Each line that wlz writes to stderr starts with `wlz: ` or is indented below such a line. The problems of the changelog and of a draft are listed below a count, as `wlz check` lists its problems, and the ways out after a failure, such as `wlz new --resume` for a kept draft, follow on a `help:` line. `wlz new --edit` shows the problems of a draft below a note when it asks whether to edit the draft again.
* The questions of `wlz new` draw on stderr, so its stdout keeps only what it prints, as with freigabezeug. `wlz new` asks only when both stdin and stderr are a terminal, and without one, its error says that there is no terminal to ask on.
* Installing wlz with `go install` needs Go 1.27 or later. With an older Go, the go command downloads Go 1.27 by itself, unless `GOTOOLCHAIN` forbids it.

### Removed

* The `unreleasedDir` setting. Unreleased changes always live in `.changes/unreleased`, and wlz stops on a configuration that still sets it, with a hint to delete the line.
* `wlz release` and the `tagHelper` setting, because freigabezeug commits and tags the releases now, with wlz as its engine. wlz stops at a configuration that still has `tagHelper`. Delete the setting, or move it to `.changes/freigabezeug.yaml` when it does more than create an annotated git tag.
* The `replacements` setting, because freigabezeug updates the version numbers in other files now, after wlz wrote the release. wlz stops at a configuration that still has `replacements`. Move the list to `.changes/freigabezeug.yaml`, which takes the same settings, or delete an empty one. The state token no longer covers those files.

### Fixed

* A termination signal during a question of `wlz new` cancels the change, so nothing gets recorded. Before, the question ended as if answered, and `new` recorded the change with the preselected answer. An interrupt or a termination signal now lets wlz stop on its own terms, and a second one ends it at once.

<!-- wlz:data date=2026-12-06 hash=h1:ywHSZHuainstQu6J3aJfsQ
Added:
  - body: "* `just install` builds `wlz` from a checkout and installs it into `~/.local/bin`. `--prefix` sets another installation prefix, and `--destdir` stages the installation for a distribution package."
  - body: "* `wlz latest --json` prints the newest release as one JSON object: its version and tag, the bump that yielded it, and the release that it follows, so after a release it repeats what `batch --json` printed, without the state. Before the first release, every value is `null`, and the exit status is 0."
  - body: "* `wlz batch` takes the bump as an optional override, as `next` does. `--expect-state` and `--expect-version` make it write the release only when the change data and the version are still those of a plan from `wlz next --json`, and fail with exit status 4 or 5 otherwise, before anything changes. With `--json`, it prints the release as `next --json` does. With nothing to release, it fails with exit status 3 instead of 1."
  - body: "* `wlz notes VERSION` renders the notes of a release from its data block with the current templates, so it works after `batch` deleted the change files. `--format markdown`, the default, renders through `releaseTemplate` with the link definitions that the notes use, and `--format tag` renders through `tagTemplate`."
  - body: "* `wlz check --since` accepts a release diff: a range that deletes change files and adds releases whose data blocks hold exactly their entries, as the release branch of a bot does. A release that drops or alters an entry fails and names it. A revision that does not resolve, or shares no history with `HEAD`, fails with an error of its own."
  - body: "* `wlz next --json`, `wlz batch --json`, and `wlz latest --json` print the date of the release, as the engine contract of freigabezeug defines it. `next` gives the date that a release would get today in UTC, `batch` the date that the release got, and `latest` the date from the data block or the heading of the release."
  - body: "* `wlz capabilities --json` names the inputs of the engine contract of freigabezeug that `wlz next` and `wlz batch` take. `wlz next` takes `--date` as `wlz batch` does, and both take `--force`, which applies an explicit bump below the bump that the changes need."
Changed:
  - body: "* `wlz` is a single executable without dependencies, so Bun is no longer needed. Install it with `go install github.com/pkgshed/wandelzeug/cmd/wlz@latest`, or download the archive for your system from the release, and install the completion script of your shell again."
  - breaking: true
    body: "* The `pattern` of extra fields takes a regular expression in the syntax of Go, which has no lookaround and no backreferences. Rewrite a pattern that uses them, for example with a capture group."
  - body: "* On a terminal, the commands colour their reports: the verb shows what happened, paths and commits are cyan, and numbers, versions, and web addresses stand out. Set `NO_COLOR` to turn colours off. `wlz init` also lists what it found below each file, one fact per line."
  - body: "* Errors list the problems behind them below, and end with help on how to fix them, such as how to record the change that `wlz check --since` asks for. On a terminal, they are in colour."
  - body: "* The default release headings and link definitions show the version without backticks, such as `## [1.5.0] (2026-11-22)`, so it appears in the font of the text. Existing projects keep the formats in their `.changes/wandelzeug.yaml`. To switch, remove the backticks from `versionFormat` and `linkFormat` there and run `wlz render`."
  - breaking: true
    body: "* The configuration lives in `.changes/wandelzeug.yaml` now, so its name says which tool it belongs to. wlz no longer reads `.changes/config.yaml`, and stops with the command that renames it: `git mv .changes/config.yaml .changes/wandelzeug.yaml`."
  - body: "* A release without `--date` is dated today in UTC instead of the local time zone, so the date is the same on every machine."
  - breaking: true
    body: "* An explicit bump below the bump that the unreleased changes need, such as `patch` for an added feature, fails with exit status 6 and names the change file that needs more. `--force` applies such a bump anyway."
  - breaking: true
    body: "* `wlz next` takes the bump as an optional override, so without one it prints the version that the unreleased changes decide. With `--json`, it prints the next release and a state token as one JSON object, see the engine contract in the guide to releases. With nothing to release, it prints nothing, or `null` values with `--json`, and exits with status 0 instead of failing."
  - body: "* `wlz notes` fails with exit status 7 for a version that the changelog lacks or a release without a data block, instead of 1."
  - body: "* `.changes` can hold the entries of other tools: wlz never reads, checks, creates, or deletes them, and they stay out of the state token. `wlz offboard` deletes only the entries of wandelzeug, and keeps the directory while others remain."
  - body: "* Messages of wlz on stderr start with `wlz: `, then `error:` or `note:`, then the command that reports them, as in `wlz: error: batch: no unreleased changes in .changes/unreleased`. They stand out from the output of git and the editor, and from that of freigabezeug when it runs wlz. A stale state for `wlz batch` reads \"the change data changed since the plan\"."
  - body: "* Each line that wlz writes to stderr starts with `wlz: ` or is indented below such a line. The problems of the changelog and of a draft are listed below a count, as `wlz check` lists its problems, and the ways out after a failure, such as `wlz new --resume` for a kept draft, follow on a `help:` line. `wlz new --edit` shows the problems of a draft below a note when it asks whether to edit the draft again."
  - body: "* The questions of `wlz new` draw on stderr, so its stdout keeps only what it prints, as with freigabezeug. `wlz new` asks only when both stdin and stderr are a terminal, and without one, its error says that there is no terminal to ask on."
  - body: "* Installing wlz with `go install` needs Go 1.27 or later. With an older Go, the go command downloads Go 1.27 by itself, unless `GOTOOLCHAIN` forbids it."
Removed:
  - breaking: true
    body: "* The `unreleasedDir` setting. Unreleased changes always live in `.changes/unreleased`, and wlz stops on a configuration that still sets it, with a hint to delete the line."
  - breaking: true
    body: "* `wlz release` and the `tagHelper` setting, because freigabezeug commits and tags the releases now, with wlz as its engine. wlz stops at a configuration that still has `tagHelper`. Delete the setting, or move it to `.changes/freigabezeug.yaml` when it does more than create an annotated git tag."
  - breaking: true
    body: "* The `replacements` setting, because freigabezeug updates the version numbers in other files now, after wlz wrote the release. wlz stops at a configuration that still has `replacements`. Move the list to `.changes/freigabezeug.yaml`, which takes the same settings, or delete an empty one. The state token no longer covers those files."
Fixed:
  - body: "* A termination signal during a question of `wlz new` cancels the change, so nothing gets recorded. Before, the question ended as if answered, and `new` recorded the change with the preselected answer. An interrupt or a termination signal now lets wlz stop on its own terms, and a second one ends it at once."
-->
<!-- END wlz:release 0.5.0 -->

<!-- BEGIN wlz:release 0.4.0 -->
## [0.4.0] (2026-11-19)

### Added

* Breaking changes: each kind sets `breaking` to `yes`, `no` or `ask`. A breaking change bumps the major version, gets `breaking: true` in its file and in the data block, and the default `changeFormat` labels it as **Breaking:**, unless its kind always breaks. For a kind that asks, `wlz new` asks "Breaking change?". `--breaking` and `--no-breaking` answer without a question, and without a terminal, such a kind needs one of them.
* `wlz offboard` removes wandelzeug from a project: it deletes the `.changes` directory and keeps the changelog. With `--strip-markers`, it also removes the markers and data blocks from the changelog, and keeps the notes and link definitions. Unreleased changes and a kept draft stop it unless you pass `--force`, and `--dry-run` lists what it would do.
* Empty changes: `wlz new --empty`, with an optional `--reason`, records that a branch has nothing notable for the changelog, so `wlz check --since` passes. In a terminal, the list of kinds ends with "No notable change". The reason never shows in the changelog, and the next release deletes empty changes along with the changes that it releases.
* A skill for coding agents such as Claude Code, Codex, OpenCode, and pi, which records change files with `wlz` and words their entries. The repository is a Claude Code plugin marketplace, and aska installs the skill from `github.com/pkgshed/wandelzeug/plugins/wandelzeug/skills/wandelzeug`.

### Changed

* **Breaking:** The default kinds: `Changed` bumps the minor version and asks whether a change breaks, and so does `Fixed` with a patch bump. `Removed` always breaks. A kind with `bump: major` keeps working and always breaks. `breaking` and `kindBreaks` are now reserved front matter keys, so extra fields with these names need new names.
* Change files get five random characters after their number, as in `001-k7m2q-added-support-for-toml-config.md`, so branches that pick the same number at the same time merge without a conflict. The characters come from Crockford's base32 alphabet in lower case. wlz reads file names with and without them.
* `auto` no longer leaves 0.y.z on its own. The new `bumpStrategy` setting decides how it bumps while the latest release is 0.y.z: `minor-capped`, the default, turns a major change into a minor bump, `shifted` moves every bump one level lower, and `literal` keeps the bumps of the kinds as they are. An explicit bump, as in `wlz release major`, always applies as given.

### Fixed

* A bare `wlz new`, and `wlz new -C DIR` without other options, failed with "No matching option found" since wandelzeug 0.2.0. Both ask for the change again.

<!-- wlz:data date=2026-11-19 hash=h1:uIVzRqZsBq/b2n8M1gnhlA
Added:
  - body: "* Breaking changes: each kind sets `breaking` to `yes`, `no` or `ask`. A breaking change bumps the major version, gets `breaking: true` in its file and in the data block, and the default `changeFormat` labels it as **Breaking:**, unless its kind always breaks. For a kind that asks, `wlz new` asks \"Breaking change?\". `--breaking` and `--no-breaking` answer without a question, and without a terminal, such a kind needs one of them."
  - body: "* `wlz offboard` removes wandelzeug from a project: it deletes the `.changes` directory and keeps the changelog. With `--strip-markers`, it also removes the markers and data blocks from the changelog, and keeps the notes and link definitions. Unreleased changes and a kept draft stop it unless you pass `--force`, and `--dry-run` lists what it would do."
  - body: "* Empty changes: `wlz new --empty`, with an optional `--reason`, records that a branch has nothing notable for the changelog, so `wlz check --since` passes. In a terminal, the list of kinds ends with \"No notable change\". The reason never shows in the changelog, and the next release deletes empty changes along with the changes that it releases."
  - body: "* A skill for coding agents such as Claude Code, Codex, OpenCode, and pi, which records change files with `wlz` and words their entries. The repository is a Claude Code plugin marketplace, and aska installs the skill from `github.com/pkgshed/wandelzeug/plugins/wandelzeug/skills/wandelzeug`."
Changed:
  - body: "* Change files get five random characters after their number, as in `001-k7m2q-added-support-for-toml-config.md`, so branches that pick the same number at the same time merge without a conflict. The characters come from Crockford's base32 alphabet in lower case. wlz reads file names with and without them."
  - body: "* `auto` no longer leaves 0.y.z on its own. The new `bumpStrategy` setting decides how it bumps while the latest release is 0.y.z: `minor-capped`, the default, turns a major change into a minor bump, `shifted` moves every bump one level lower, and `literal` keeps the bumps of the kinds as they are. An explicit bump, as in `wlz release major`, always applies as given."
  - breaking: true
    body: "* The default kinds: `Changed` bumps the minor version and asks whether a change breaks, and so does `Fixed` with a patch bump. `Removed` always breaks. A kind with `bump: major` keeps working and always breaks. `breaking` and `kindBreaks` are now reserved front matter keys, so extra fields with these names need new names."
Fixed:
  - body: "* A bare `wlz new`, and `wlz new -C DIR` without other options, failed with \"No matching option found\" since wandelzeug 0.2.0. Both ask for the change again."
-->
<!-- END wlz:release 0.4.0 -->

<!-- BEGIN wlz:release 0.3.0 -->
## [0.3.0] (2026-11-18)

### Changed

* Data blocks write their hash without the `==` padding, as `hash=h1:` and 22 characters. Hashes with the padding stay valid, and `wlz render` shortens them. wlz 0.2.1 and older cannot read the short form.

<!-- wlz:data date=2026-11-18 hash=h1:jZ1UGuIcwU5TF2HghnENBw
Changed:
  - body: "* Data blocks write their hash without the `==` padding, as `hash=h1:` and 22 characters. Hashes with the padding stay valid, and `wlz render` shortens them. wlz 0.2.1 and older cannot read the short form."
-->
<!-- END wlz:release 0.3.0 -->

<!-- BEGIN wlz:release 0.2.1 -->
## [0.2.1] (2026-11-18)

### Fixed

* `wlz show` also ends with the link definition of the release itself, so the version in the heading of a GitHub release description links to its comparison.

<!-- wlz:data date=2026-11-18 hash=h1:AL4b+uHwDXD6TzrwtedeNw
Fixed:
  - body: "* `wlz show` also ends with the link definition of the release itself, so the version in the heading of a GitHub release description links to its comparison."
-->
<!-- END wlz:release 0.2.1 -->

<!-- BEGIN wlz:release 0.2.0 -->
## [0.2.0] (2026-11-18)

### Added

* `wlz COMMAND --help` and `wlz help COMMAND` show the help of one command, with its options and arguments.
* The help uses colours on a terminal. `NO_COLOR` turns them off, and `FORCE_COLOR` keeps them in a pipe.
* `wlz completion SHELL` prints a completion script for bash, zsh, fish, PowerShell, and Nushell, so Tab completes commands, options, bumps, and directories.
* `wlz render` renders every release again from a data block at the bottom of the release, so a changed template applies to past releases too. `wlz check` reports releases whose notes were edited by hand, and `wlz render --force` renders over them. To leave the data blocks out of new releases, set `releaseData` to `false`.
* `wlz init --import` and `wlz import` give data blocks to the releases of an existing changelog, so `wlz render` renders them too. The import stops at the first release that does not fit, makes it the baseline, and explains why it stopped.
* String fields take a `pattern`, a regular expression that the whole value must match. `wlz new` and `wlz check` enforce it.
* String and int fields take a `url` and a `label`, which turn references such as `[FOO-1234]` or `[#42]` into links. wandelzeug finds them in the notes, whether the front matter or the text of a change holds them, and keeps their definitions between the `wlz:links` markers. `wlz show` and tag messages end with the definitions that their notes use.
* Each GitHub release of wandelzeug carries the single-file bundle `wlz.js`, its checksum, and an attestation of its build provenance.

### Changed

* The link definitions now sit between `<!-- BEGIN wlz:links -->` and `<!-- END wlz:links -->` instead of below `<!-- wlz:links -->`. wlz names the old anchor and explains how to replace it.
* `changeFormat` renders one entry for each item of a change whose body is a list, with the new values `marker` and `text`, so a format can put a reference in front of every item. The front matter keys `marker` and `text` are now reserved.
* The message of the tag that `wlz release` creates comes from the new `tagTemplate` setting. Its default is plain text with a subject line such as `release v1.0.0`, because git hosts show tag messages without rendering Markdown.
* `tagHelper` holds a `create` command, an optional `check` command, and `env` variables. Each argument is a Mustache template, and the commands run without a shell. `wlz release` tags with `git tag` by default instead of semverkzeug, and checks by itself that the release files hold no uncommitted changes and that the tag is new.

<!-- wlz:data date=2026-11-18 hash=h1:5ZWZ+xMKqtSbhIk8SvH9OA
Added:
  - body: "* `wlz COMMAND --help` and `wlz help COMMAND` show the help of one command, with its options and arguments."
  - body: "* The help uses colours on a terminal. `NO_COLOR` turns them off, and `FORCE_COLOR` keeps them in a pipe."
  - body: "* `wlz completion SHELL` prints a completion script for bash, zsh, fish, PowerShell, and Nushell, so Tab completes commands, options, bumps, and directories."
  - body: "* `wlz render` renders every release again from a data block at the bottom of the release, so a changed template applies to past releases too. `wlz check` reports releases whose notes were edited by hand, and `wlz render --force` renders over them. To leave the data blocks out of new releases, set `releaseData` to `false`."
  - body: "* `wlz init --import` and `wlz import` give data blocks to the releases of an existing changelog, so `wlz render` renders them too. The import stops at the first release that does not fit, makes it the baseline, and explains why it stopped."
  - body: "* String fields take a `pattern`, a regular expression that the whole value must match. `wlz new` and `wlz check` enforce it."
  - body: "* String and int fields take a `url` and a `label`, which turn references such as `[FOO-1234]` or `[#42]` into links. wandelzeug finds them in the notes, whether the front matter or the text of a change holds them, and keeps their definitions between the `wlz:links` markers. `wlz show` and tag messages end with the definitions that their notes use."
  - body: "* Each GitHub release of wandelzeug carries the single-file bundle `wlz.js`, its checksum, and an attestation of its build provenance."
Changed:
  - body: "* The link definitions now sit between `<!-- BEGIN wlz:links -\x2D>` and `<!-- END wlz:links -\x2D>` instead of below `<!-- wlz:links -\x2D>`. wlz names the old anchor and explains how to replace it."
  - body: "* `changeFormat` renders one entry for each item of a change whose body is a list, with the new values `marker` and `text`, so a format can put a reference in front of every item. The front matter keys `marker` and `text` are now reserved."
  - body: "* The message of the tag that `wlz release` creates comes from the new `tagTemplate` setting. Its default is plain text with a subject line such as `release v1.0.0`, because git hosts show tag messages without rendering Markdown."
  - body: "* `tagHelper` holds a `create` command, an optional `check` command, and `env` variables. Each argument is a Mustache template, and the commands run without a shell. `wlz release` tags with `git tag` by default instead of semverkzeug, and checks by itself that the release files hold no uncommitted changes and that the tag is new."
-->
<!-- END wlz:release 0.2.0 -->

<!-- BEGIN wlz:release 0.1.0 -->
## [0.1.0] (2026-11-17)

### Added

* `wlz init` sets up `.changes/config.yaml` and a changelog in the Keep a Changelog format, and onboards an existing changelog with a baseline version.
* `wlz new` records a change as a Markdown file with YAML front matter, from options, from questions in the terminal, or in your editor. `wlz new --resume` recovers a draft that had problems.
* Extra fields add typed front matter entries, such as a pull request number, that `wlz new` asks for and `wlz check` validates.
* `wlz check` validates the change files and the changelog markers. With `--since`, it also requires a change file on the current branch.
* `wlz batch` adds the unreleased changes to the changelog as a release between markers, with a compare link, through Mustache templates that you can adjust or replace.
* `wlz release` adds a release, commits it, and tags the commit through semverkzeug or another tag helper.
* `wlz latest`, `wlz next` and `wlz show` print the latest release, the version that a bump yields, and the notes of a release.
* Replacements keep version numbers in other files, such as `package.json`, in step with each release.
* `wlz --version` prints the installed version.

<!-- wlz:data date=2026-11-17 hash=h1:7wPvGAvrOm0m8+iMOO2kYQ
Added:
  - body: "* `wlz init` sets up `.changes/config.yaml` and a changelog in the Keep a Changelog format, and onboards an existing changelog with a baseline version."
  - body: "* `wlz new` records a change as a Markdown file with YAML front matter, from options, from questions in the terminal, or in your editor. `wlz new --resume` recovers a draft that had problems."
  - body: "* Extra fields add typed front matter entries, such as a pull request number, that `wlz new` asks for and `wlz check` validates."
  - body: "* `wlz check` validates the change files and the changelog markers. With `--since`, it also requires a change file on the current branch."
  - body: "* `wlz batch` adds the unreleased changes to the changelog as a release between markers, with a compare link, through Mustache templates that you can adjust or replace."
  - body: "* `wlz release` adds a release, commits it, and tags the commit through semverkzeug or another tag helper."
  - body: "* `wlz latest`, `wlz next` and `wlz show` print the latest release, the version that a bump yields, and the notes of a release."
  - body: "* Replacements keep version numbers in other files, such as `package.json`, in step with each release."
  - body: "* `wlz --version` prints the installed version."
-->
<!-- END wlz:release 0.1.0 -->

<!-- BEGIN wlz:links -->
[0.5.0]: https://github.com/pkgshed/wandelzeug/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/pkgshed/wandelzeug/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/pkgshed/wandelzeug/compare/v0.2.1...v0.3.0
[0.2.1]: https://github.com/pkgshed/wandelzeug/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/pkgshed/wandelzeug/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/pkgshed/wandelzeug/releases/tag/v0.1.0
<!-- END wlz:links -->
