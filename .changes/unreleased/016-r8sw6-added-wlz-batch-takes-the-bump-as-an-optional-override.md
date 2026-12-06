---
kind: Added
---
* `wlz batch` takes the bump as an optional override, as `next` does. `--expect-state` and `--expect-version` make it write the release only when the change data and the version are still those of a plan from `wlz next --json`, and fail with exit status 4 or 5 otherwise, before anything changes. With `--json`, it prints the release as `next --json` does. With nothing to release, it fails with exit status 3 instead of 1.
