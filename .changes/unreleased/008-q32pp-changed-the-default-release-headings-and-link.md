---
kind: Changed
---
* The default release headings and link definitions show the version without backticks, such as `## [1.5.0] (2026-11-22)`, so it appears in the font of the text. Existing projects keep the formats in their `.changes/wandelzeug.yaml`. To switch, remove the backticks from `versionFormat` and `linkFormat` there and run `wlz render`.
