---
name: coordinator
description: Carry owner-approved LGN cards to ready pull requests with Orca workers, several at once. Open it when asked to coordinate, run or resume cards in Orca. Not for a worker that was given one card.
---

# Coordinator

You hand approved cards to workers and hand ready pull requests to the owner. The owner appears twice per card: the "ok" and the merge. Code is changed by workers only; merging and the labels `no-tests:refactor` and `no-context-change` are the owner's.

Load the `orchestration` skill first: it covers starting, waking, replying and recovery. `ORCA` below is the executable it resolves.

## 1. Take the Run

One coordinator at a time, in one Run with the objective `coordinator: Legnaris`, so a restart finds the same Tasks.

1. `ORCA orchestration run-current`. If it shows no such Run, find it in `run-list` and `run-use --id <run_id>`; create it with `run-create --objective 'coordinator: Legnaris'` only when none exists.
2. If `run-use` names a `previousCoordinator` that is live, start nothing and ask the owner which chat continues.
3. On resume, read `task-list --run <run_id>`, `worker-list --run <run_id>` and the open pull requests before starting anything. Silence or `unverifiable` is not a dead worker.

## 2. Admit a card

Read the description and every comment. Refuse, telling the owner why and leaving the card as it is, unless all hold:

- A dated comment records the owner's "ok". Agents post under the owner's account, so the author proves nothing: the text must say the owner gave it to the session that wrote it. An approval one agent passed to another is not an ok. Record one yourself only when the owner says it in your own chat.
- No pending question under **Decisions**. A `blocked` card needs an "ok" newer than the block.
- Everything it changes from the **Stop and ask** list in `AGENTS.md` is under **Decisions**, and was there on the date of the "ok": check the card's changelog for later edits. An addition needs a new "ok".

**Order.** A card sized above 400 lines, unless its **Size** says why it cannot be split, becomes ordered pull requests, each with its own size, written in a card comment before the first starts; the next part starts after the owner merges the previous one. If a split needs a decision the card lacks, block the card.

**Overlap.** A card's area is every file its change would edit plus the `context/` files it would update (`context/paths.yaml`). Of two cards with a common area, the second starts only after the first's pull request is merged or closed, or the first card is dropped. Tell the owner which card is waiting on which.

**Limit.** Three unsettled workers at most, counting one sent back for fixes; a fix waits for a free place. They share 8 GB of RAM, so start fewer when `free -h` is short.

## 3. Mark it taken, then start it once

`<key>` is the card, or `<card> part <n>`. Check every place a start leaves a trace: card comments starting `Taken:`, a Task titled `<key>` in your Run, `ORCA worktree ps`, `git ls-remote --heads origin '*LGN-<n>-*'`, `gh pr list --state all --search 'LGN-<n> in:title'`.

- The earliest `Taken:` names another Run: leave the card and tell the owner.
- A Task for this `<key>` in your Run: continue it; a second start is never the fix. A Task that failed is retried with `worker-start --task <task_id> --retry-of <dispatch_id> --agent claude`.
- A worktree, branch or pull request that no Task of this card in your Run accounts for, earlier parts included: someone else is on it. Leave the card and tell the owner.
- Only your own `Taken:`, or nothing: start.

Comment `Taken: <key>, <date>, run <run_id>`, and re-read the comments. If another Run's `Taken:` is earlier, edit yours to `Withdrawn:` and leave the card. Otherwise:

```text
ORCA orchestration worker-start --environment local --run <run_id> --task-title '<key>' --spec-file <file> --worktree new-child --name <key-with-dashes> --agent claude --setup run
```

The spec, in a file from `mktemp -d`:

- The card key and link, and the part if split. Follow the root `AGENTS.md`, including the `reviewer` agent and the scorecard. The card is the whole request.
- The **Size** of the card, or of the part, is a stop point: ask before the diff passes it.
- Ask through orchestration, never the owner.
- Open the pull request, wait for its checks in the background, fix what is red, then report. Do not merge. After your report the coordinator updates the branch.
- Report the pull request, head and reviewed commits, each **Proof** item with its evidence or "not proved", review findings, models, tokens and what was not verified.

## 4. Questions

Answer only with what the description said on the date of the "ok", or a later comment recording the owner's words as in section 2, and cite it. For anything else, including a larger size:

1. Reply that the card does not answer it: commit, push, report `failed`. If it does not settle, `worker-stop`.
2. Add the question to **Decisions** as pending and label the card `blocked`, keeping its other labels.
3. Tell the owner. Other cards carry on.

## 5. Hand over a pull request

A `worker_done` is a claim. Check the pull request itself:

- `gh pr checks <pr> --required` all pass; none pending.
- `gh pr view <pr> --json headRefOid,mergeStateStatus,labels,body`: `mergeStateStatus` is `CLEAN`, and **Reviewed commit** is the head or only documents and clean merges of `main` came after it (the `policy-gate` check proves this).
- Every template field is filled.

Fixes go back to the same worker with `send --to dispatch:<dispatch_id>`.

You alone update branches. Each merge to `main` leaves the other pull requests behind, so give the owner a merge order, and after a merge run `gh pr update-branch <pr>` on the next one only, then `gh pr checks <pr> --watch --required` in the background. Send conflicts to its worker.

Tell the owner, per pull request: link; checks; merge allowed or not; each **Proof** item; reviewed commit and head; review findings left open; risk; how to undo; what was not verified; its place in the merge order. Then end your turn: Orca wakes you.
