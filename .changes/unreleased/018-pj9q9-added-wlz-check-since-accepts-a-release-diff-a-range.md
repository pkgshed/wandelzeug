---
kind: Added
---
* `wlz check --since` accepts a release diff: a range that deletes change files and adds releases whose data blocks hold exactly their entries, as the release branch of a bot does. A release that drops or alters an entry fails and names it. A revision that does not resolve, or shares no history with `HEAD`, fails with an error of its own.
