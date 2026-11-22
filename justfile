# List the recipes.
_default:
    @just --list

# Run everything the CI pipelines run.
ci: quality checks

# Check the formatting and the code.
quality:
    test -z "$(gofmt -l cmd internal)"
    go vet ./...

# Run the tests, then build wlz and check the changes of wandelzeug with it.
checks: test build
    dist/wlz check

# Run the test suite.
test:
    go test ./...

# Build wlz into dist/wlz for this machine.
build:
    scripts/build.sh dist/wlz

# Format the code.
format:
    gofmt -w cmd internal

# Prepare the assets of the GitHub release of a tag in dist/release.
release-assets tag:
    scripts/release-assets.sh "{{tag}}"

# Rehearse a release in a copy of this checkout, which leaves the repository as it is.
rehearse-release:
    scripts/rehearse-release.sh

# Record and render the demo video in a podman container, into demo/out.
demo:
    demo/render.sh
