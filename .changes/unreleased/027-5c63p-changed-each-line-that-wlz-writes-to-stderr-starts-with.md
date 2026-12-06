---
kind: Changed
---
* Each line that wlz writes to stderr starts with `wlz: ` or is indented below such a line. The problems of the changelog and of a draft are listed below a count, as `wlz check` lists its problems, and the ways out after a failure, such as `wlz new --resume` for a kept draft or the command that tags an untagged release commit, follow on a `help:` line. `wlz new --edit` shows the problems of a draft below a note when it asks whether to edit the draft again.
