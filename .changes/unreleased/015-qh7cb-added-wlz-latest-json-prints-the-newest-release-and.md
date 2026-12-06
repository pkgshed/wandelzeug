---
kind: Added
---
* `wlz latest --json` prints the newest release as one JSON object: its version and tag, the bump that yielded it, and the release that it follows, so after a release it repeats what `batch --json` printed, without the state. Before the first release, every value is `null`, and the exit status is 0.
