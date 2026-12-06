# Change files

This guide covers the format of change files, how `wlz new` records them, breaking changes, extra fields, links to issues and pull requests, how `wlz check` validates them in CI, empty changes for branches without anything notable, and why wandelzeug records changes in files instead of commit messages.

## The file format

Each change is a Markdown file with YAML front matter. The `kind` key is required and must match a configured kind, ignoring case. The `breaking` key says whether the change breaks compatibility, see [Breaking changes](#breaking-changes). Any other key, such as `pr` or `mr`, is metadata that templates can use. The body is the Markdown that appears in the changelog:

```md
---
kind: Added
pr: 42
---
* Support for TOML config
```

Change files live in `.changes/unreleased/nnn-ID-NAME.md`, such as `001-k7m2q-added-support-for-toml-config.md`. The number `nnn` orders the changes in the changelog: `new` takes the highest existing number plus one, padded to three digits, so the numbering starts again at `001` after a release. `ID` is five random characters, so two branches that pick the same number still create different files and merge without a conflict. The characters come from [Crockford's base32](https://www.crockford.com/base32.html) alphabet in lower case, which works on file systems that ignore case and leaves out `i`, `l`, `o` and `u`, so an ID rarely spells a word. `NAME` comes from the `fragmentName` template, see [Templates](changelog.md#templates). File names without an ID, as wandelzeug 0.3.0 and older wrote them, stay valid.

## The `.changes` directory

Other tools, such as a release orchestrator, can keep their own files in `.changes` too. Each tool names its entries after itself, as wandelzeug does with `wandelzeug.yaml`. These entries belong to wandelzeug:

- `wandelzeug.yaml`, the configuration.
- `unreleased/`, the change files.
- `.draft.md`, the draft of `wlz new --edit`.
- `.gitignore`, which `wlz init` writes to keep the draft out of version control, unless the directory has one already.

wandelzeug never reads, checks, creates, or deletes any other entry of `.changes`, and those entries stay out of the state token, see [Engine contract](releases.md#engine-contract). `config.yaml` stays reserved, because it's the old name of the configuration: without `wandelzeug.yaml`, wlz tells you to rename it. `wlz offboard` deletes only the entries of wandelzeug, and the directory only when nothing else is left in it.

## Record a change

`new` takes the kind, the body, and metadata from its options. When stdin and stderr are a terminal, it asks for whatever the options leave out: the kind, a one-line body, whether the change breaks when its kind leaves that open, and each extra field. You pick the kind and the options of `enum` and `enums` fields from a list, and `new` checks each answer before it moves on. The list of kinds ends with "No notable change", which records an [empty change](#record-an-empty-change) instead. A body line without a list marker becomes a `* ` item. To cancel, press Ctrl+C, and nothing gets recorded. The questions draw on stderr, so stdout keeps only what `new` prints.

To write a longer change, pass `--edit`. The command writes a draft to `.changes/.draft.md`, filled in from the options, with comments that list the kinds and the open extra fields, and opens it in `$VISUAL` or `$EDITOR`. After the editor closes, `new` checks the draft. When it has problems, the command asks whether to edit it again. An empty body cancels the change.

The draft stays until the change is recorded, so nothing you write in the editor gets lost. After a problem, a declined edit, or a failed editor, run `wlz new --resume` to reopen the draft. `new --edit` refuses to replace a kept draft. `init` adds a `.changes/.gitignore` that keeps the draft out of version control.

## Breaking changes

A breaking change makes users change something to upgrade, and it bumps the major version, see [Versions](releases.md#versions). The `breaking` setting of each kind decides whether its changes break:

| Value | Changes of the kind break | `new` asks |
|---|---|---|
| `no`, the default | never | no |
| `yes` | always | no |
| `ask` | when their front matter says `breaking: true` | yes |

The default kinds ask for `Changed` and `Fixed`, and `Removed` always breaks. A kind with `bump: major` always breaks too. A team that settles the question by the kind alone sets every kind to `yes` or `no`, and `new` never asks:

```yaml
kinds:
  - label: Added
    bump: minor
  - label: Changed
    bump: minor
    breaking: ask
  - label: Removed
    breaking: yes
  - label: Fixed
    bump: patch
    breaking: ask
```

For a kind that asks, the question defaults to no. `--breaking` and `--no-breaking` answer it without a question, and without a terminal, such a kind needs one of them, just as `new` needs `--kind`. A change file written by hand without a `breaking` entry does not break. In a draft, the kinds that ask get a `breaking:` line to fill in. `new` writes `breaking: true` into the file of every breaking change, including those of kinds that always break.

A `breaking` entry must agree with the kind, so `check` reports `breaking: true` for a kind that never breaks, and `breaking: false` for a kind that always breaks.

The data block of a release records `breaking: true` for each breaking change, so a later change to the kinds leaves past releases as they are. The default `changeFormat` labels a breaking change as `* **Breaking:** ...`, see [Templates](changelog.md#templates). A change of a kind that always breaks goes without the label, because the heading of its kind says so already. To label every breaking change, set `changeFormat` to `{{marker}}{{#breaking}}**Breaking:** {{/breaking}}{{text}}`. Releases that `wlz import` converts mark no change as breaking, because their notes stay as they are.

## Extra fields

The `extraFields` setting lists front matter entries besides `kind` that `new` asks for and `check` validates. Their values sit at the top level of the front matter, next to `kind`, and templates use them by key, such as `{{pr}}`. Each entry has a `key`, a `prompt` that defaults to the key, a `type` that defaults to `string`, and a `required` flag that defaults to `false`.

The types and their settings follow changie's custom choices:

| Type | Value | Settings |
|------|-------|----------|
| `string` | One line of text | `minLength`, `maxLength`, `pattern`, `url`, `label` |
| `block` | Several lines of text, written as a literal block | `minLength`, `maxLength` |
| `int` | A whole number. `#42` and `!42` count as `42`, the way GitHub and GitLab write pull and merge request numbers. | `minInt`, `maxInt`, `url`, `label` |
| `enum` | One of the options, matched without regard to case | `enumOptions` |
| `enums` | Any of the options, stored as one comma-separated string in the order of the options | `enumOptions` |

The following configuration makes every change carry a pull request number and lets it name an area:

```yaml
extraFields:
  - key: pr
    prompt: Pull request number
    type: int
    minInt: 1
    required: true
  - key: area
    type: enum
    enumOptions: [cli, docs, tests]
```

A `pattern` is a regular expression in the [syntax of Go](https://pkg.go.dev/regexp/syntax) that the whole value must match, such as `'FOO-\d{1,9}'` for a ticket of a Jira project. The syntax has no lookaround and no backreferences. Write it in single quotes, because YAML reads a backslash in double quotes as an escape.

`new` checks the values after the questions or after the editor closes, and `check` checks them again. Without a terminal, `new` fails when a required field is missing. To leave an optional field empty without a question, pass the key with an empty value, such as `--meta area=`.

## Link issues and pull requests

An extra field with a `url` turns references to its values into links. A reference is a label in square brackets, such as `[FOO-1234]` or `[#42]`, and wandelzeug finds it in the rendered notes. The reference can come from the front matter, placed by `changeFormat`, or from the text of a change, as in "Fixes [FOO-1] and [FOO-2]". The following configuration links Jira tickets and GitHub pull requests:

```yaml
extraFields:
  - key: issue
    pattern: 'FOO-\d{1,9}'
    url: "https://jira.corp.com/browse/{{issue}}"
  - key: pr
    type: int
    label: "#{{pr}}"
    url: "{{repositoryUrl}}/pull/{{pr}}"
changeFormat: "{{marker}}{{#issue}}[{{issue}}] {{/issue}}{{text}}{{#pr}} ([#{{pr}}]){{/pr}}"
```

With this configuration, the following change renders as `* [FOO-1234] Added the thing. ([#42])`:

```md
---
kind: Added
issue: FOO-1234
pr: 42
---
* Added the thing.
```

The settings work together:

- `url` is a Mustache template for the web address of a value. It can use the value and `repositoryUrl`, so a GitLab merge request can link to `{{repositoryUrl}}/-/merge_requests/{{mr}}`.
- `label` is a Mustache template for the text in brackets, which places the value once between fixed text, such as `#{{pr}}` or `!{{mr}}`. It defaults to the value itself. A label with fixed text keeps ordinary brackets, such as `[1]`, from passing for references.
- A `string` field with a `url` needs a `pattern`, which tells wandelzeug which labels belong to the field. An `int` field matches digits.

`batch` adds a definition for each new reference between the `wlz:links` markers, and `render` rebuilds them. `wlz show` ends with every link definition that its notes use, so the links work outside the changelog too. The tag message that `wlz notes --format tag` renders gets them through `tagTemplate`, see [Tag messages](releases.md#tag-messages). Brackets in code, escaped brackets, and links that have a target already don't count as references.

## Check changes in CI

`check` validates every unreleased change against the configured kinds and extra fields, and the markers and data blocks in the changelog. It reports each problem with its file, and for the changelog with its line. With `--since REF`, it also fails when the commits since the current branch forked from `REF` add or modify no change file. Uncommitted files don't count.

`check --since` compares with the merge base, the commit where the current branch forked from `REF`, and only reads git: it never fetches, changes a ref, or touches the index or the working tree. When `REF` doesn't resolve, or shares no history with `HEAD`, the check fails with an error of its own instead of comparing with anything else.

To require a changelog entry in every pull request, run the following command in CI:

```sh
wlz check --since origin/main
```

The check needs the history of `REF`. With `actions/checkout`, set `fetch-depth: 0`.

### Release diffs

A branch that releases the changes passes too, such as the release branch that a bot prepares with `wlz batch`. When the commits delete change files and add releases to the changelog whose data blocks hold exactly the entries of those files, the range is a release diff. `check` compares the entries one by one with the deleted files as they were at the merge base: their kind, whether they break, their front matter, and their body. A release that drops an entry fails and names the change file. A release that alters an entry fails and names both the change file and the line of the release in the changelog. Branch names, authors, labels, and commit messages play no part.

## Record an empty change

A branch without anything notable for the changelog, such as a refactoring or a change to CI, records an empty change, so `check --since` passes:

```sh
wlz new --empty --reason "Refactoring only"
```

The command writes `.changes/unreleased/nnn-ID-empty.md`, which holds `empty: true` in its front matter and the reason, if any, as its body:

```md
---
empty: true
---
Refactoring only
```

Reviewers see the empty change in the pull request, so the decision gets a review like any other change. The reason never shows in the changelog. An empty change takes no kind, body, or extra fields, and `check` reports a file that holds `empty: true` together with anything else.

`batch` deletes the empty changes along with the changes that it releases. Empty changes alone are nothing to release, so they wait for the next release with a notable change. `offboard` deletes them without asking for `--force`, because they hold no recorded work.

## Change files instead of commit messages

Tools such as [git-cliff](https://git-cliff.org), semantic-release, and release-please build the changelog from commit messages that follow [Conventional Commits](https://www.conventionalcommits.org). They work well for small projects with a linear history, whose maintainers already write their commits for users. wandelzeug records changes in files instead, for the following reasons:

- **Commits and changelogs have different readers.** A commit message tells maintainers how and why the code changed. A changelog entry tells users what they notice. A message written for both either loses its technical detail or fills the changelog with internals.
- **Commits and changes rarely line up.** A commit yields one entry at most, while one change that users notice often spans several commits. Follow-up commits such as `fix: crash in the new --json option` turn into entries for bugs that no release ever shipped.
- **The merge decides what remains.** Squashing a pull request drops the messages of its commits, and whether a merge squashes depends on the settings of the git host and on whoever merges.
- **Commit messages can't be corrected.** A typo or a misleading message stays unless you rewrite published history. A change file stays editable until the release, and its data block afterwards.
- **Nobody reviews commit messages as text for users.** Reviews look at the code, and messages are often written before the work is done. A change file is part of the diff, so it gets reviewed like the code.
- **Every commit must follow the format.** That includes the commits of outside contributors, merge commits, reverts, and the commits of bots that update dependencies. The format needs hooks such as commitlint, and gaps and noise still get through. With change files, commits stay free-form, and `wlz check --since` asks for one change file in each pull request.
- **Commit types don't match the kinds of a changelog.** `feat` and `fix` cover internal work as well, and Conventional Commits defines no type for deprecations, removals, or security fixes. Only a breaking change has a marker, `!`.
- **The commit type decides the version, not what users notice.** An internal `feat` bumps the minor version, and a commit with the wrong type releases the wrong version, which nobody can fix after the push.
- **A subject line is too small for some entries.** It holds one short line of plain text, while an entry may need Markdown, several items, migration steps, or links. Putting those into the commit body makes the body serve two readers again.
- **A changelog trailer brings the duplication back.** Some setups keep the entry apart from the commit message, in a trailer such as `Changelog: …`. Then each commit carries two texts for two readers, which is the duplication that building the changelog from commits set out to avoid. The entry in the trailer still can't be corrected after the push, and it gets no review as a file in the diff.
- **Cherry-picks and reverts repeat entries.** A backport lists the same change in 1.4.3 and in 1.5.0. A `revert:` commit needs logic that pairs it with the commit it reverts, or both show up.
- **A commit in a monorepo can touch several projects.** Assigning its entry takes scopes or guesses from the changed paths. Change files live in the `.changes` directory of each project.
- **The history isn't always there.** Commit-based tools need the full history and reliable tags to find where releases begin, which fails in shallow clones and source archives. See [Data blocks instead of the git history](changelog.md#data-blocks-instead-of-the-git-history).
