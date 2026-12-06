<div align="center">

# wandelzeug

**Changelog entries without merge conflicts.**

[![CI](https://img.shields.io/github/actions/workflow/status/pkgshed/wandelzeug/ci.yaml?branch=main&label=CI)](https://github.com/pkgshed/wandelzeug/actions/workflows/ci.yaml) [![Version](https://img.shields.io/github/v/tag/pkgshed/wandelzeug?sort=semver&label=version)](CHANGELOG.md) [![Licence: 0BSD](https://img.shields.io/badge/licence-0BSD-blue)](LICENSE) [![Go](https://img.shields.io/github/go-mod/go-version/pkgshed/wandelzeug?logo=go)](go.mod)

[Features](#features) · [Install](#install) · [Get started](#get-started) · [Documentation](#documentation)

</div>

wandelzeug records each change as its own small Markdown file and turns the collected files into a release in your `CHANGELOG.md` when you ship. It is a single executable without dependencies, and installs as the `wlz` command.

## Features

- **No conflicts in `CHANGELOG.md`:** every branch adds its own change file, and the changelog only changes when you release.
- **Record changes your way:** pass everything as options in a script, answer a few questions in the terminal, or write the change in your editor.
- **Keep a Changelog and Semantic Versioning out of the box:** releases come newest first, grouped by kind, with headings that link to the comparison with the previous release.
- **Changelog entries enforced in CI:** `wlz check --since origin/main` fails a pull request without a change file and validates every entry. A pull request without anything notable says so with `wlz new --empty`.
- **Extra fields:** a pull request number, an area, or any other field that `wlz new` asks for and `wlz check` validates.
- **Links to issues and pull requests:** references such as `[FOO-1234]` or `[#42]` become links, whether they come from the front matter or the text of a change.
- **Versions from the changes:** `wlz batch auto` picks the next version from the kinds of the changes and whether they break compatibility, and writes the release into the changelog.
- **Release with freigabezeug:** [freigabezeug](https://github.com/pkgshed/freigabezeug) runs wlz as its engine, commits the release, and tags the commit with git, or with a tool of your choice such as [semverkzeug](https://github.com/0x5a17ed/semverkzeug).
- **Version numbers in step:** with freigabezeug, the version in files such as `package.json` follows each release.
- **Your layout:** Mustache templates shape the file names, the headings, the entries, and the whole release, and `wlz render` applies a changed template to past releases too.
- **Your history:** `wlz init` adopts an existing changelog and leaves everything that is already there in place. With `--import`, its releases get data blocks, so they render with your templates too. `wlz offboard` removes wandelzeug again and can leave a plain changelog behind.
- **Monorepos:** each project keeps its own `.changes` directory.
- **Shell completion:** Tab completes commands, options, and bumps in bash, zsh, fish, PowerShell, and Nushell.

## Install

To install the `wlz` command with [Go](https://go.dev) 1.27 or later, run the following command:

```sh
go install github.com/pkgshed/wandelzeug/cmd/wlz@latest
```

Go puts `wlz` into the `bin` directory of `go env GOPATH`, which must be on your `PATH`.

- To see the installed version, run `wlz --version`.
- To update to the newest release, run the command again.
- To install a specific release, put its tag in place of `latest`. The releases up to 0.4.0 ran on Bun and don't install this way.
- To uninstall, delete `wlz` from that `bin` directory.
- To install from a checkout with [just](https://just.systems), run `just install`, which builds `wlz` and puts it into `~/.local/bin`. To install it under another prefix, such as `/usr/local`, pass `--prefix`.
- To complete commands and options with Tab, install the completion script for your shell, see [Shell completion](docs/completion.md).

Without Go, download the archive for your system from a [release](https://github.com/pkgshed/wandelzeug/releases), such as `wlz-VERSION-linux-amd64.tar.gz`, and put the `wlz` from it on your `PATH`. To check that the release workflow built the archive from the tagged commit, run `gh attestation verify ARCHIVE --repo pkgshed/wandelzeug`, where `ARCHIVE` is the file that you downloaded.

## Get started

1. In your project root, set up wandelzeug:

   ```sh
   wlz init
   ```

   The command creates the `.changes` directory with a commented configuration, and a `CHANGELOG.md`, or it adopts the changelog you have. Apart from these two, wandelzeug adds nothing to your project.

2. On your branch, record a change:

   ```sh
   wlz new --kind Added --body "* Support for TOML config"
   ```

   The change lands in a file such as `.changes/unreleased/001-k7m2q-added-support-for-toml-config.md`. Without options, `wlz new` asks for the kind and the body.

3. When you ship, add the collected changes to the changelog as the next release:

   ```sh
   wlz batch auto
   ```

   To also commit the release and tag it, use [freigabezeug](https://github.com/pkgshed/freigabezeug): run `frz setup` once, then `frz release` instead.

## Documentation

- `wlz --help` lists the commands, and `wlz COMMAND --help` explains one of them. Set `NO_COLOR` to turn off colours.
- The `.changes/wandelzeug.yaml` that `wlz init` writes explains every setting.
- [Change files](docs/changes.md) covers the file format, recording changes, extra fields, and checks in CI.
- [The changelog](docs/changelog.md) covers the markers, links, templates, adopting an existing changelog, and removing wandelzeug again.
- [Releases](docs/releases.md) covers versions, releasing and tagging, version numbers in other files, and monorepos.
- [Shell completion](docs/completion.md) covers installing the completion script for each shell.
- [Coding agents](docs/agents.md) covers the skill that teaches agents such as Claude Code to record changes with `wlz`.

## Prior art

wandelzeug builds on ideas from other changelog tools:

- [changie](https://changie.dev) inspired wandelzeug in the first place, with a file per change in an unreleased directory, kinds, and custom choices, which a release turns into a section of the changelog.
- [git-cliff](https://git-cliff.org) generates a changelog from the commit history, through conventional commits and templates. wandelzeug takes the other road and records changes in files that people write, for the reasons in [Change files instead of commit messages](docs/changes.md#change-files-instead-of-commit-messages).
- [towncrier](https://towncrier.readthedocs.io) collects news fragments in a directory and assembles them into the changelog at release time.
- [Changesets](https://github.com/changesets/changesets) keeps a Markdown file with front matter for each change and turns these files into version bumps and changelogs, with a focus on monorepos.

## Contributing

To run every check, install [Go](https://go.dev) and [just](https://just.systems), and run the following command:

```sh
just ci
```

wandelzeug keeps its own changelog with wandelzeug, so record each change that users notice with `go run ./cmd/wlz new`. For the layout of the source, see [Development](docs/development.md).

## Licence

wandelzeug is available under the [0BSD licence](LICENSE).
