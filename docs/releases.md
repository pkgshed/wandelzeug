# Releases

This guide covers how wandelzeug picks versions, how `wlz release` commits and tags a release, how to choose the tagging command, the tag messages, how version numbers in other files stay in step, and how projects in a monorepo work.

## Versions

Without a target, `batch` takes the most significant bump among the unreleased changes, as the bump `auto` does: a breaking change bumps the major version, and any other change bumps as its kind says, see [Breaking changes](changes.md#breaking-changes). A bump, `major`, `minor`, or `patch`, overrides that, and a semantic version, such as `1.4.0`, names the release itself. Bumps start from the latest stable release in the changelog, or from the baseline, and skip prereleases. New releases carry the configured `versionPrefix`, which defaults to none, so a release is named like `1.4.0`. A release is dated today in UTC, so the date is the same on every machine. To give it another date, pass `--date YYYY-MM-DD` to `release`, `batch`, or `next`.

To see a version without writing anything, use one of the following commands:

- `latest` prints the newest release in the changelog, or the baseline. With `--json`, it prints the release with its tag, its date, its bump, and the release that it follows as one JSON object, see [Engine contract](#engine-contract).
- `next` prints the version of the next release, which the unreleased changes decide. A bump, such as `minor`, overrides that within the floor, see [Initial development](#initial-development). With nothing to release, it prints nothing, says why on stderr, and exits with status 0. It takes `--date` and `--force` as `batch` does, so the same options predict the same release. With `--json`, it prints the next release as one JSON object, see [Engine contract](#engine-contract).
- `batch VERSION --dry-run` prints the release, with its markers, that `batch` would insert.

### Initial development

Semantic Versioning reserves versions below 1.0.0 for initial development, where anything may change. While the latest stable release is 0.y.z, or nothing is released yet, the `bumpStrategy` setting decides how `auto` treats the bumps of the changes:

| Strategy | Breaking change | Minor change | Patch change |
|---|---|---|---|
| `minor-capped`, the default | minor | minor | patch |
| `shifted` | minor | patch | patch |
| `literal` | major | minor | patch |

With `minor-capped`, a release with a breaking change goes from 0.3.0 to 0.4.0 instead of 1.0.0. `shifted` follows how Cargo and the caret ranges of npm read 0.y.z versions, where the minor version marks incompatible changes. `literal` applies the bumps as they are, so a breaking change releases 1.0.0.

From 1.0.0 on, every strategy bumps as the changes say. An explicit bump applies as given when it's at least the bump that `auto` picks, the floor, so to release 1.0.0, run `wlz release major` or `wlz batch 1.0.0`. A bump below the floor, such as `patch` for an added feature, fails with exit status 6 and names the change file that needs more. To apply such a bump anyway, pass `--force` to `release`, `batch`, or `next`. The `{{bump}}` value of the tag helper holds the bump after the strategy, see [Choose how releases get tagged](#choose-how-releases-get-tagged).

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

wlz implements the [engine contract of freigabezeug](https://github.com/pkgshed/freigabezeug/blob/main/docs/engine-contract.md), so freigabezeug can release a project that keeps its changelog with wandelzeug. The contract defines the commands that freigabezeug runs, their JSON objects, and their exit statuses.

### Inputs

The inputs of the contract are the options that freigabezeug passes to `next` and `batch` for one release. `wlz capabilities --json` names the inputs that wlz takes, which are both inputs of the contract:

```json
{"inputs":["date","force"]}
```

- `date` is `--date YYYY-MM-DD`, which gives the release this date instead of today in UTC, for example for a backfill.
- `force` is `--force`, which applies an override of the bump below the floor instead of failing with exit status 6, see [Initial development](#initial-development). Without an override, or with `auto`, it has no effect.

The same inputs give the same release from `next` and from `batch`, in any order on the command line. They stay out of the state token, so the token is the same with and without them. `release` takes `--date` and `--force` too. Without `--json`, `capabilities` prints the inputs as a line of text.

### Notes for wlz

The following notes concern only wlz:

- `version` and `previousVersion` carry the `versionPrefix`, `tag` and `previousTag` carry the `tagPrefix`, and `bump` is the bump after the `bumpStrategy`.
- `latest --json` takes the date of a release from its data block, or else from the heading that starts its notes. A baseline has no date.
- `wlz batch VERSION` with a semantic version still works, but it isn't part of the contract. `--force` has no effect on it, because a version names the release itself. Without `--expect-state` or `--expect-version`, `batch` skips that check.
- The state token covers the change data: the configuration, the changelog, the unreleased change files, and the files of the replacements. It leaves out the entries of other tools, see [The `.changes` directory](changes.md#the-changes-directory).
- `notes` renders the notes from the data block of a release, with `--format markdown` as the default, see [Show the notes of a release](changelog.md#show-the-notes-of-a-release).
- `check --since REF` accepts a branch whose commits delete change files and add releases that hold exactly their entries, see [Release diffs](changes.md#release-diffs).
- On a terminal, the JSON is indented, and coloured unless `NO_COLOR` is set.
