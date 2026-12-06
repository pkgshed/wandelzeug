---
kind: Changed
breaking: true
---
* The `pattern` of extra fields takes a regular expression in the syntax of Go, which has no lookaround and no backreferences. Rewrite a pattern that uses them, for example with a capture group.
