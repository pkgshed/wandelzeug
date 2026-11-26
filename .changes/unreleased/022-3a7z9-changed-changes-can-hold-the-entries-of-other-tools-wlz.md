---
kind: Changed
---
* `.changes` can hold the entries of other tools: wlz never reads, checks, creates, or deletes them, and they stay out of the state token. `wlz offboard` deletes only the entries of wandelzeug, and keeps the directory while others remain.
