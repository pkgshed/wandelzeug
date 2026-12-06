---
kind: Changed
---
* Messages of wlz on stderr start with `wlz: `, then `error:` or `note:`, then the part of wlz that reports them, which is the command in most cases, as in `wlz: error: batch: no unreleased changes in .changes/unreleased`. They stand out from the output of git, the tag helper, and the editor, and from that of freigabezeug when it runs wlz. The errors of the tag helper name it as `tag helper: check:` or `tag helper: create:`, `wlz release` no longer calls itself `batch` when there is nothing to release, and a stale state for `wlz batch` reads "the change data changed since the plan".
