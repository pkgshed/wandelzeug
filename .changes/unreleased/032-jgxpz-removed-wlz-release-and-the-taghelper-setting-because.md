---
kind: Removed
breaking: true
---
* `wlz release` and the `tagHelper` setting, because freigabezeug commits and tags the releases now, with wlz as its engine. wlz stops at a configuration that still has `tagHelper`. Delete the setting, or move it to `.changes/freigabezeug.yaml` when it does more than create an annotated git tag.
