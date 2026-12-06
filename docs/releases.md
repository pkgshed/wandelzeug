# Releases

This guide covers how wandelzeug picks versions, how freigabezeug commits and tags the releases, the tag messages, how version numbers in other files stay in step, and how projects in a monorepo work.

## Versions

Without a target, `batch` takes the most significant bump among the unreleased changes, as the bump `auto` does: a breaking change bumps the major version, and any other change bumps as its kind says, see [Breaking changes](changes.md#breaking-changes). A bump, `major`, `minor`, or `patch`, overrides that, and a semantic version, such as `1.4.0`, names the release itself. Bumps start from the latest stable release in the changelog, or from the baseline, and skip prereleases. New releases carry the configured `versionPrefix`, which defaults to none, so a release is named like `1.4.0`. A release is dated today in UTC, so the date is the same on every machine. To give it another date, pass `--date YYYY-MM-DD` to `batch` or `next`.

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

From 1.0.0 on, every strategy bumps as the changes say. An explicit bump applies as given when it's at least the bump that `auto` picks, the floor, so to release 1.0.0, run `wlz batch major` or `wlz batch 1.0.0`. A bump below the floor, such as `patch` for an added feature, fails with exit status 6 and names the change file that needs more. To apply such a bump anyway, pass `--force` to `batch` or `next`. The bump that `next --json` reports, which freigabezeug passes on to its tag helper, is the bump after the strategy.

## Release with freigabezeug

wlz writes the releases into the changelog. To commit a release and tag it, use [freigabezeug](https://github.com/pkgshed/freigabezeug), which runs wlz as its engine. It asks `wlz next` for the release, has `wlz batch` write it, commits it, and tags the commit through its tag helper, which by default creates an annotated git tag. To set it up once, and then to release, run the following commands:

```sh
frz setup
frz release
```

`frz setup` writes `.changes/freigabezeug.yaml` next to the configuration of wandelzeug. For its tag helpers, such as [semverkzeug](https://github.com/0x5a17ed/semverkzeug), and its other settings, see the documentation of freigabezeug. In a monorepo, semverkzeug scopes the tags of a project by its directory, as in `mod/v1.2.0`. Set `tagPrefix` to `mod/v` so that the compare links of wandelzeug and the tags that freigabezeug checks for match those tags.

wlz used to commit and tag the releases itself, with `wlz release` and the `tagHelper` setting. It now stops at a configuration that still has `tagHelper`. Delete the setting, or, when it does more than create an annotated git tag, move it to `.changes/freigabezeug.yaml`. The commands and their values stay the same, but the templates of freigabezeug take values only, without the sections of Mustache.

## Tag messages

Git hosts such as GitHub show tag messages as plain text, without rendering Markdown. So the tag message has a template of its own, `tagTemplate`, which starts with a subject line and lists the kinds without Markdown headings. `wlz notes VERSION --format tag` renders it, and freigabezeug creates its tags with that message. By default, a tag message looks like this:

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

Some files repeat the version of a release, such as the `version` field in `package.json`. To have `batch` update them, list them under `replacements` in `.changes/wandelzeug.yaml`:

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

When a pattern matches nothing, `batch` stops before it changes anything, so no file keeps an old version unnoticed.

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

The same inputs give the same release from `next` and from `batch`, in any order on the command line. They stay out of the state token, so the token is the same with and without them. Without `--json`, `capabilities` prints the inputs as a line of text.

### Notes for wlz

The following notes concern only wlz:

- `version` and `previousVersion` carry the `versionPrefix`, `tag` and `previousTag` carry the `tagPrefix`, and `bump` is the bump after the `bumpStrategy`.
- `latest --json` takes the date of a release from its data block, or else from the heading that starts its notes. A baseline has no date.
- `wlz batch VERSION` with a semantic version still works, but it isn't part of the contract. `--force` has no effect on it, because a version names the release itself. Without `--expect-state` or `--expect-version`, `batch` skips that check.
- The state token covers the change data: the configuration, the changelog, the unreleased change files, and the files of the replacements. It leaves out the entries of other tools, see [The `.changes` directory](changes.md#the-changes-directory).
- `notes` renders the notes from the data block of a release, with `--format markdown` as the default, see [Show the notes of a release](changelog.md#show-the-notes-of-a-release).
- `check --since REF` accepts a branch whose commits delete change files and add releases that hold exactly their entries, see [Release diffs](changes.md#release-diffs).
- On a terminal, the JSON is indented, and coloured unless `NO_COLOR` is set.
