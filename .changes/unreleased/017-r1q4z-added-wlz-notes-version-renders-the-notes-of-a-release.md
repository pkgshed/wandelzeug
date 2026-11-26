---
kind: Added
---
* `wlz notes VERSION` renders the notes of a release from its data block with the current templates, so it works after `batch` deleted the change files. `--format markdown`, the default, renders through `releaseTemplate` with the link definitions that the notes use, and `--format tag` renders through `tagTemplate`.
