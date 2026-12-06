---
kind: Removed
breaking: true
---
* The `replacements` setting, because freigabezeug updates the version numbers in other files now, after wlz wrote the release. wlz stops at a configuration that still has `replacements`. Move the list to `.changes/freigabezeug.yaml`, which takes the same settings, or delete an empty one. The state token no longer covers those files.
