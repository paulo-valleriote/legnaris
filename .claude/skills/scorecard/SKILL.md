---
name: scorecard
description: Record on the Jira card what a change cost and how it ended. Open it when opening a pull request, when the owner intervenes or reports a merge or a closure, and before starting a new card.
---

# Scorecard

Note on the card the model and any reported tokens or money when opening a pull request, and each owner intervention when it happens. When the owner reports a merge or a closure, and before starting a new card, add the missing entries, from #556 on: one comment starting with `Scorecard:` per merged or closed pull request that names an `LGN` card, and one per card dropped before its pull request. A value nobody recorded is `unknown`, never a guess.

- **Outcome:** `merged` or `discarded`, the pull request number or `no pull request`, and `reverted: yes` or `no` (edit the entry when a revert or another failure shows up later).
- **Owner interventions:** how many times the owner had to decide, correct or act by hand, and on what.
- **Cost:** model, tokens or money if a tool reports them, changed lines, review rounds and hours from In Progress to merge or closure.
- **Failure:** `none`, or what failed (red `main`, revert, defect found after merge, owner correction), and the step that should have caught it. Add the test, risk rule or agent rule to that step, on a card of its own, and name it here.
