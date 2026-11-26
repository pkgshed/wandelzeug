---
kind: Changed
breaking: true
---
* An explicit bump below the bump that the unreleased changes need, such as `patch` for an added feature, fails with exit status 6 and names the change file that needs more. `wlz release --force` releases with such a bump anyway.
