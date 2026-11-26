---
kind: Changed
breaking: true
---
* `wlz next` takes the bump as an optional override, so without one it prints the version that the unreleased changes decide. With `--json`, it prints the next release and a state token as one JSON object, see the engine contract in the guide to releases. With nothing to release, it prints nothing, or `null` values with `--json`, and exits with status 0 instead of failing.
