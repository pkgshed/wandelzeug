#!/usr/bin/env bash
# Rehearses a release of wandelzeug from the current commit in a clone of
# the repository, so neither the release commit, the tag, nor a setting
# reaches the repository. It records a change when none is pending,
# releases it with frz and the wlz of the checkout as its engine, prepares
# the assets of the GitHub release, and shows what the release workflow
# would publish. frz and the tag helper of .changes/freigabezeug.yaml must
# be on PATH.
#
# The rehearsal clones instead of copying the checkout: in a worktree or a
# submodule, .git is a file that points to the repository, so a copy would
# commit, tag, and configure the repository itself.
set -euo pipefail

commit="$(git rev-parse HEAD)"
work="$(mktemp -d)"
trap 'rm -rf "${work}"' EXIT
# --no-local transfers the objects into a pack of the clone's own instead
# of linking the files of the repository, which semverkzeug may fail to
# read.
git clone --quiet --no-local . "${work}"
cd "${work}"
git checkout --quiet --detach "${commit}"

# The commit and the tag of a rehearsal need an identity, but no signature.
export GIT_AUTHOR_NAME="wandelzeug rehearsal"
export GIT_AUTHOR_EMAIL="rehearsal@wandelzeug.invalid"
export GIT_COMMITTER_NAME="${GIT_AUTHOR_NAME}"
export GIT_COMMITTER_EMAIL="${GIT_AUTHOR_EMAIL}"
git config commit.gpgSign false
git config tag.gpgSign false

just build
if ! compgen -G ".changes/unreleased/*.md" >/dev/null; then
  dist/wlz new --kind Fixed --no-breaking --body "* Rehearse the release."
  git add .changes
  git commit --quiet --message "record a change for the rehearsal"
fi

# frz runs the wlz on PATH as its engine, which is the build of this checkout.
PATH="${PWD}/dist:${PATH}" frz release
tag="v$(dist/wlz latest)"
just release-assets "${tag}"
scripts/create-github-release.sh --dry-run "${tag}"

echo "--- release commit"
git show --stat --format="%h %s" HEAD
echo "--- tag message"
git for-each-ref --format="%(contents)" "refs/tags/${tag}"
echo "--- release notes"
cat dist/release/notes.md
echo "--- checksums"
cat dist/release/SHA256SUMS

if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
  {
    echo "## Release rehearsal of ${tag}"
    echo
    cat dist/release/notes.md
    echo
    echo '```'
    cat dist/release/SHA256SUMS
    echo '```'
  } >>"${GITHUB_STEP_SUMMARY}"
fi
