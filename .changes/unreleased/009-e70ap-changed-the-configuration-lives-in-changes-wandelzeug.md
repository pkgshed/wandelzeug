---
kind: Changed
breaking: true
---
* The configuration lives in `.changes/wandelzeug.yaml` now, so its name says which tool it belongs to. wlz no longer reads `.changes/config.yaml`, and stops with the command that renames it: `git mv .changes/config.yaml .changes/wandelzeug.yaml`.
