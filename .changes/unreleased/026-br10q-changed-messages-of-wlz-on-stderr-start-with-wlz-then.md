---
kind: Changed
---
* Messages of wlz on stderr start with `wlz: `, then `error:` or `note:`, then the command that reports them, as in `wlz: error: batch: no unreleased changes in .changes/unreleased`. They stand out from the output of git and the editor, and from that of freigabezeug when it runs wlz. A stale state for `wlz batch` reads "the change data changed since the plan".
