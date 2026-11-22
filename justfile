# List the recipes.
_default:
    @just --list

# Run everything the CI pipelines run.
ci: quality checks

# Check the formatting and the types.
quality:
    bun run prettier --check .
    bun run tsc --project tsconfig.json
    test -z "$(gofmt -l cmd internal)"
    go vet ./...

# Run the tests, then build the bundle and check the changes of wandelzeug with it.
checks: test build
    bun dist/wlz.js check

# Run the test suite.
test:
    bun test
    go test ./...

# Bundle the modules into the single executable file dist/wlz.js.
build:
    bun build src/cli.ts --target=bun --outfile=dist/wlz.js
    chmod +x dist/wlz.js

# Format every file that Prettier covers.
format:
    bun run prettier --write .

# Prepare the assets of the GitHub release of a tag in dist/release.
release-assets tag: build
    scripts/release-assets.sh "{{tag}}"

# Rehearse a release in a copy of this checkout, which leaves the repository as it is.
rehearse-release:
    scripts/rehearse-release.sh
