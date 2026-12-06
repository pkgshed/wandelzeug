---
kind: Changed
---
* The questions of `wlz new` draw on stderr, so its stdout keeps only what it prints, as with freigabezeug. `wlz new` asks only when both stdin and stderr are a terminal, and without one, its error says that there is no terminal to ask on.
