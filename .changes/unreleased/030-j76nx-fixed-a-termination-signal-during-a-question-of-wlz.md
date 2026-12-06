---
kind: Fixed
---
* A termination signal during a question of `wlz new` cancels the change, so nothing gets recorded. Before, the question ended as if answered, and `new` recorded the change with the preselected answer. An interrupt or a termination signal now lets wlz stop on its own terms, and a second one ends it at once.
