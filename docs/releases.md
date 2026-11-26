# Releases

This guide covers how wandelzeug picks versions, how `wlz release` commits and tags a release, how to choose the tagging command, the tag messages, how version numbers in other files stay in step, and how projects in a monorepo work.

## Versions

Without a target, `batch` takes the most significant bump among the unreleased changes, as the bump `auto` does: a breaking change bumps the major version, and any other change bumps as its kind says, see [Breaking changes](changes.md#breaking-changes). A bump, `major`, `minor`, or `patch`, overrides that, and a semantic version, such as `1.4.0`, names the release itself. Bumps start from the latest stable release in the changelog, or from the baseline, and skip prereleases. New releases carry the configured `versionPrefix`, which defaults to none, so a release is named like `1.4.0`. A release is dated today in UTC, so the date is the same on every machine. To give it another date, pass `--date YYYY-MM-DD`.

To see a version without writing anything, use one of the following commands:

- `latest` prints the newest release in the changelog, or the baseline. With `--json`, it prints the release with its tag, its bump, and the release that it follows as one JSON object, see [Engine contract](#engine-contract).
- `next` prints the version of the next release, which the unreleased changes decide. A bump, such as `minor`, overrides that within the floor, see [Initial development](#initial-development). With nothing to release, it prints nothing, says why on stderr, and exits with status 0. With `--json`, it prints the next release as one JSON object, see [Engine contract](#engine-contract).
- `batch VERSION --dry-run` prints the release, with its markers, that `batch` would insert.

### Initial development

Semantic Versioning reserves versions below 1.0.0 for initial development, where anything may change. While the latest stable release is 0.y.z, or nothing is released yet, the `bumpStrategy` setting decides how `auto` treats the bumps of the changes:

| Strategy | Breaking change | Minor change | Patch change |
|---|---|---|---|
| `minor-capped`, the default | minor | minor | patch |
| `shifted` | minor | patch | patch |
| `literal` | major | minor | patch |

With `minor-capped`, a release with a breaking change goes from 0.3.0 to 0.4.0 instead of 1.0.0. `shifted` follows how Cargo and the caret ranges of npm read 0.y.z versions, where the minor version marks incompatible changes. `literal` applies the bumps as they are, so a breaking change releases 1.0.0.

From 1.0.0 on, every strategy bumps as the changes say. An explicit bump applies as given when it's at least the bump that `auto` picks, the floor, so to release 1.0.0, run `wlz release major` or `wlz batch 1.0.0`. A bump below the floor, such as `patch` for an added feature, fails with exit status 6 and names the change file that needs more. To release with such a bump anyway, pass `--force` to `release`. The `{{bump}}` value of the tag helper holds the bump after the strategy, see [Choose how releases get tagged](#choose-how-releases-get-tagged).

## Release and tag

`batch` only changes the changelog. To also commit the release and tag it, use `release`, which takes a bump: `major`, `minor`, `patch`, or `auto`:

```sh
wlz release auto
```

`release` takes these steps:

1. It checks that the files of the release, such as the changelog, hold no uncommitted changes, and that the tag doesn't exist yet. Then it runs the `check` command of the tag helper, if there is one. When a check fails, `release` stops before it changes anything.
2. It adds the release to the changelog, updates the files of the [replacements](#update-version-numbers-in-other-files), removes the change files, and commits all of them as `release 1.2.0`.
3. It runs the `create` command of the tag helper, which tags that commit with a message that `tagTemplate` renders, see [Tag messages](#tag-messages).

To check a release without changing anything, pass `--dry-run`. If tagging fails after the commit, for example because signing fails, the error names the untagged commit, keeps the tag message in a file, and shows the command to tag the commit.

## Choose how releases get tagged

The `tagHelper` setting in `.changes/wandelzeug.yaml` holds the commands that tag a release. By default, git creates an annotated tag, which it signs when the git setting `tag.gpgSign` is on:

```yaml
tagHelper:
  create: [git, tag, --annotate, --cleanup=whitespace, --file, "{{messageFile}}", "{{tag}}", "{{commit}}"]
```

The setting has these entries:

- `create`: the command that creates the tag.
- `check`: an optional command that runs before anything changes. When it fails, the release stops.
- `env`: environment variables for both commands, on top of those of wandelzeug, such as `GIT_COMMITTER_EMAIL: "release@example.com"`.

The commands run in the project root without a shell. Each argument and each variable value is a Mustache template with the following values:

| Value | Meaning |
|-------|---------|
| `version`, `date`, `tag`, `previousVersion`, `previousTag` | The values of `versionFormat` |
| `bump` | The part of the version that the release bumps: `major`, `minor`, or `patch`, after the `bumpStrategy` for `auto` |
| `root` | The project root |
| `message` | The tag message that `tagTemplate` renders |
| `messageFile` | A file that holds the tag message |
| `commit` | The release commit, which only `create` sees, because it exists only after the checks |

To tag with [semverkzeug](https://github.com/0x5a17ed/semverkzeug) 0.8.0 or later, which derives versions from git tags and also checks that the version of the changelog follows from them, use the following setting:

```yaml
tagHelper:
  check: [semverkzeug, -C, "{{root}}", bump, "{{bump}}", --expect, "{{version}}", --dry-run]
  create: [semverkzeug, -C, "{{root}}", bump, "{{bump}}", --expect, "{{version}}", --message-file, "{{messageFile}}"]
```

In a monorepo, semverkzeug scopes the tags of a project by its directory, as in `mod/v1.2.0`. Set `tagPrefix` to `mod/v` so that the compare links and the check for an existing tag use those tags.

## Tag messages

Git hosts such as GitHub show tag messages as plain text, without rendering Markdown. So the tag message has a template of its own, `tagTemplate`, which starts with a subject line and lists the kinds without Markdown headings. By default, a tag message looks like this:

```
release v1.0.0

Added:
* [FOO-1234] Added the thing. ([!19])

[FOO-1234]: <https://jira.corp.com/browse/FOO-1234>
[!19]: <https://gitlab.corp.com/project-url/-/merge_requests/19>
```

`tagTemplate` sees the values of `releaseTemplate`, including `kinds` and the partials `{{> version}}`, `{{> kind}}`, and `{{> change}}`. It also sees `references`, which holds the `label` and the `url` of each reference in the notes, see [Link issues and pull requests](changes.md#link-issues-and-pull-requests). Blank lines at the end of the message disappear, so a blank line before the references only shows when there are some. To list the entries without the kinds, set the template as follows:

```yaml
tagTemplate: |
  release {{tag}}

  {{#kinds}}
  {{#changes}}
  {{> change}}
  {{/changes}}
  {{/kinds}}

  {{#references}}
  [{{label}}]: <{{url}}>
  {{/references}}
```

## Update version numbers in other files

Some files repeat the version of a release, such as the `version` field in `package.json`. To have `batch` and `release` update them, list them under `replacements` in `.changes/wandelzeug.yaml`:

```yaml
replacements:
  - path: package.json
    find: '"version": "[^"]*"'
    replace: '"version": "{{version}}"'
```

Each replacement has these settings:

- `path`: the file, relative to the project root.
- `find`: a regular expression in the [syntax of Go](https://pkg.go.dev/regexp/syntax), which has no lookaround and no backreferences. `^` and `$` match at line breaks, so a pattern can anchor to a line.
- `replace`: a Mustache template with the values of `versionFormat`, such as `version` and `tag`. The `version` value carries the `versionPrefix`. The rendered text replaces every match as it is, so a `$` in it stays a `$`.

When a pattern matches nothing, `batch` and `release` stop before they change anything, so no file keeps an old version unnoticed. `release` commits these files together with the changelog.

## Projects in a monorepo

Each project keeps its own `.changes` directory with its configuration in `.changes/wandelzeug.yaml`. wandelzeug looks for `.changes/wandelzeug.yaml` in the current directory and then in each parent directory, so you can run it anywhere inside a project. To work on another project, pass `-C DIRECTORY`.

## Engine contract

A release orchestrator can leave the version to wandelzeug. It asks for the next release, keeps the answer, and has wandelzeug write the release only when nothing changed in between. It uses the following commands:

| Operation | Command |
|---|---|
| Plan | `wlz next [BUMP] --json` |
| Latest | `wlz latest --json` |
| Write | `wlz batch [BUMP] --expect-state STATE [--expect-version VERSION] --json` |
| Notes | `wlz notes VERSION` |
| Check | `wlz check --since REF` |

Everything in this section is stable, so new versions of wandelzeug keep it: the commands and their arguments, the bump override, the JSON objects with their fields in their order, the exit statuses, the order of the checks of `batch`, and the rules for the `.changes` directory. An orchestrator never works out a version or a bump on its own.

### Override the bump

`next` and `batch` take an override of the bump as their first positional argument: `major`, `minor`, or `patch`. Without one, the bump defaults to `auto`, so the unreleased changes decide. An override below the bump that the changes need fails with exit status 6, and one above it applies. An orchestrator that overrides the bump passes the same override to both commands, unchanged:

```sh
wlz next minor --json
wlz batch minor --expect-state "$STATE" --expect-version "$VERSION" --json
```

### Plan the next release

`wlz next --json` prints the next release as one JSON object on stdout, and nothing else:

```json
{"version":"1.5.0","tag":"v1.5.0","bump":"minor","previousVersion":"1.4.2","previousTag":"v1.4.2","state":"wlz1:OUhjG2e8jv3KpN0xGd5gq4fR7uDqXbSs1-L9mA2cZtY"}
```

The object has these fields, in this order:

| Field | Value |
|---|---|
| `version` | The name of the next release, with the `versionPrefix`, or `null` when there's nothing to release |
| `tag` | The tag of the next release, with the `tagPrefix`, or `null` |
| `bump` | The bump that yields the next release, after the `bumpStrategy`, or `null` |
| `previousVersion`, `previousTag` | The release that the next one follows, or the latest release when there's nothing to release, or `null` before the first release |
| `state` | The state token of the inputs |

Nothing to release is a value, not an error: `version`, `tag`, and `bump` are `null`, and the command exits with status 0. Without a terminal, the object is compact and has no colours, and the same inputs give the same bytes, which is the form to parse. On a terminal, the same object is indented, and coloured unless `NO_COLOR` is set. When a command fails, stdout stays empty, and the error goes to stderr.

### Ask for the latest release

`wlz latest --json` prints the newest release in the changelog, or the baseline, as one JSON object:

```json
{"version":"1.5.0","tag":"v1.5.0","bump":"minor","previousVersion":"1.4.2","previousTag":"v1.4.2"}
```

The fields mean what they mean for `next --json`, which has `state` besides, so after a release, `latest --json` repeats what `batch --json` printed without its `state`:

| Field | Value |
|---|---|
| `version` | The latest release as the changelog spells it |
| `tag` | Its tag, with the `tagPrefix` |
| `bump` | The most significant part that changed from the latest stable release below it, or from 0.0.0 for a first release, which is the bump that yielded it. A baseline has `null`, because wandelzeug didn't release it. |
| `previousVersion`, `previousTag` | The highest release below it, or `null` when there's none |

Before the first release and without a baseline, every field is `null`, and the command exits with status 0.

### Write the release

`wlz batch --expect-state STATE` writes the release only when the inputs still have the state token of the plan. It reads the inputs once, compares their token, and renders the release from the same bytes, so the release is the one that the plan predicted:

```sh
wlz batch --expect-state "$STATE" --expect-version "$VERSION" --json
```

- When the inputs changed since the plan, for example because a change file arrived, the command fails with exit status 4 and changes nothing.
- With nothing to release, the command fails with exit status 3.
- With an override below the bump that the changes need, the command fails with exit status 6.
- With `--expect-version`, a release that would get another version fails with exit status 5 and changes nothing.

`batch` checks in this order and stops at the first failure, before it changes anything: the state, then whether there's anything to release, then the floor of the override, then the expected version. A stale state thus wins over nothing to release, so an orchestrator plans again before it concludes that nothing is left.
- With `--json`, it prints the same object as `next --json`. Its `state` is the token of the inputs that the release consumed, the one that `--expect-state` names. To get the state after the release, run `wlz next --json` again.

The same inputs give the same changelog, byte for byte. wandelzeug dates the release today in UTC. `--date` exists for tests and backfills, and `wlz batch VERSION` with a semantic version still works, but neither is part of the contract.

### Render the notes of a release

`wlz notes VERSION` renders the notes of a release from its data block, so it works after `batch` deleted the change files. `--format markdown`, the default, suits the description of a release on a forge, and `--format tag` the message of a tag. A version that the changelog lacks, and a release without a data block, fail with exit status 7, see [Show the notes of a release](changelog.md#show-the-notes-of-a-release).

### Check the release branch

`wlz check --since REF` accepts a branch that releases the changes: one whose commits delete change files and add releases that hold exactly their entries, see [Release diffs](changes.md#release-diffs). So the release branch of a bot passes the same check as every other branch.

### State token

The state token, such as `wlz1:OUhjG2e8jv3KpN0xGd5gq4fR7uDqXbSs1-L9mA2cZtY`, is opaque: store it and pass it back, but don't parse it or build one. It covers every input that can change what a release writes: the configuration, the changelog, the unreleased change files, and the files of the replacements. It also covers the name and the version of wandelzeug, so a token from another version never matches. Times, git, the environment, and the entries of other tools in `.changes` stay out, because they don't change what a release writes, see [The `.changes` directory](changes.md#the-changes-directory).

### Exit statuses

The exit statuses are stable:

| Status | Meaning |
|---|---|
| 0 | Success, including nothing to release for `next` |
| 1 | Any other failure |
| 2 | A mistake in the command line |
| 3 | `batch` has nothing to release |
| 4 | `batch` found another state than `--expect-state` names |
| 5 | `batch` would release another version than `--expect-version` names |
| 6 | `next`, `batch`, or `release` got an explicit bump below the bump that the unreleased changes need |
| 7 | `notes` found no release of the version, or one without a data block |
