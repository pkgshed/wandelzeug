# Development

This guide is for working on wandelzeug itself.

## Set up and check

wandelzeug is written in [Go](https://go.dev), and [just](https://just.systems) runs the same recipes locally and in CI. To run every check, run the following command:

```sh
just ci
```

`just ci` checks the formatting with `gofmt`, runs `go vet` and the tests, and builds `dist/wlz`, which git ignores. It then runs `dist/wlz check` on the change files of wandelzeug. To format the code, run `just format`.

To run `wlz` from a checkout, run `go run ./cmd/wlz` in it, or `go install ./cmd/wlz`, which puts the build of the checkout on your `PATH`.

## Record your changes

wandelzeug keeps its own changelog with wandelzeug. To record a change that users notice, run `go run ./cmd/wlz new` in the checkout, and commit the change file together with the change.

## Source layout

The entry point lives in `cmd/wlz`, and the packages below `internal/` hold the rest, each with its tests next to it:

- `cmd/wlz` holds the command line grammar with [kong](https://github.com/alecthomas/kong), and one file for each group of commands. Its tests run the commands in temporary projects, and the questions of `new` in a pseudo-terminal.
- `internal/config` reads the configuration and reports every problem with the path of its setting.
- `internal/project` finds the project root and compiles the templates, the replacements, and the link fields.
- `internal/changes` reads, writes, and records change files, checks extra fields, and holds the questions and drafts of `new`.
- `internal/changelog` holds the changelog markers, data blocks, releases, `render`, and `import`.
- `internal/snapshot` reads the inputs of a release into memory once, so a release plans from exactly those bytes, and computes the state token over them.
- `internal/checks`, `internal/offboard`, `internal/release`, and `internal/setup` hold `check`, `offboard`, `release`, and `init`.
- `internal/templates`, `internal/markdown`, `internal/yamlvalue`, `internal/slugs`, and `internal/versions` hold Mustache templates, Markdown with [goldmark](https://github.com/yuin/goldmark), YAML, slugs, and versions.

What wlz shares with [freigabezeug](https://github.com/pkgshed/freigabezeug) comes from the [grundzeug](https://github.com/pkgshed/grundzeug) module: the terminal and its painter, the questions on the terminal, the runtime of the program with its palette, the layout of errors and notes on stderr, JSON output, and usage errors, and the runner of the command line with the `help` and `completion` commands. `cmd/wlz` adds what only wlz needs, such as its exit statuses and the problems that it lists below an error.

The TypeScript versions up to 0.4.0 wrote the changelogs and change files that projects hold, so some packages keep their output byte for byte. `internal/templates` follows mustache.js, and `internal/yamlvalue` writes scalars as `Bun.YAML.stringify` did. Their tests compare with fixtures in `testdata` that those libraries produced.

`just build` builds `wlz` for this machine into `dist/wlz`. `scripts/build.sh` takes a version, which becomes the output of `wlz --version`, and the platform from `GOOS` and `GOARCH`.

`just install` builds `wlz` and installs it into `~/.local/bin`. `--prefix` sets another installation prefix, and the command goes into its `bin` directory. For a distribution package, `--destdir` stages the installation into a build root, as in `just install --prefix=/usr --destdir="$pkgdir"`.

## Demo video

`demo/` records terminal clips of the `wlz` of the checkout with tcut and frames them into a video with Remotion. `just demo` renders the video in a podman container into `demo/out/wandelzeug-demo.mp4`. For the details, see [`demo/README.md`](../demo/README.md).

## Release wandelzeug

[freigabezeug](https://github.com/pkgshed/freigabezeug) releases wandelzeug, with the `wlz` of the checkout as its engine. It tags the release with [semverkzeug](https://github.com/0x5a17ed/semverkzeug) 0.8.0 or later, as `tagHelper` in `.changes/freigabezeug.yaml` says. To release, put `frz` and `semverkzeug` on your `PATH`, then run the following commands on a clean checkout of `main`:

```sh
just release
git push --follow-tags
```

`just release` builds `wlz` into `dist/wlz` and runs `frz release` with that build first on `PATH`. To see the next release without changing anything, run `just build`, then `PATH="$PWD/dist:$PATH" frz plan`. `just install-frz` installs the frz that CI uses.

The release also sets the version of the Claude Code plugin in `plugins/wandelzeug/.claude-plugin/plugin.json`, through the replacements in `.changes/wandelzeug.yaml`. A test checks that the plugin carries the version of the latest release. aska resolves the versions of the skill from the release tags, so don't tag the skill on its own, as in `plugins/wandelzeug/skills/wandelzeug/v1.0.0`, which would hide the release tags from aska.

Pushing the tag starts the release workflow in `.github/workflows/release.yaml`. It runs every check, builds an archive of `wlz` for Linux, macOS, and Windows on amd64 and arm64, and creates the GitHub release with the notes of the release from the changelog. The release carries the archives, their checksums in `SHA256SUMS`, and attestations of their build provenance. A version such as `1.0.0-rc.1` becomes a prerelease.

The CI workflow rehearses this process on every push and pull request. In a copy of the checkout, it releases the pending changes with frz and semverkzeug, or a change of its own when none is pending. It then prepares the release assets and prints the command that would create the GitHub release. The job summary shows the release notes and the checksums. To rehearse locally, run `just rehearse-release`, which needs frz and semverkzeug. It rehearses the current commit in a clone of the repository, so it leaves the repository as it is, and changes that you haven't committed take no part.
