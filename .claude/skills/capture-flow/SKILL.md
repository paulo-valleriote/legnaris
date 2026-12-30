---
name: capture-flow
description: Record a flow of the real Legnaris web client as screenshots and videos and show them to the owner. Use when the owner asks to see a screen or a flow ("show me", "me mostra", "como ficou", "grava"), at any point of the work; on your own initiative, when seeing the real screen would settle a question, a doubt or a bug better than text; and always after changing a screen under web/src or when the capture reminder hook blocks a stop.
---

# Capture a flow

The recording is the running client, never a mockup. To explore design options, show mockups as the owner's rules ask; to show what the product does, use this.

## When

- **The owner asks**, before, during or after a change, or with no change at all.
- **You see that showing helps:** a visible part is ready and the next steps depend on it, a bug is easier to see than to read, you are about to ask about behaviour on a screen, or the result differs from what was agreed. Do not record invisible changes or the same state twice.
- **A change to a screen is finished:** always, before and after, even if you showed that state during the work. A new flow file for a screen that already existed also needs its "before".

## How

1. **Write or update the flow** in `web/e2e/capture/<flow>.capture.ts`, with `demo.capture.ts` as the model.
   - One `test` per file. Call `step('<what the person did>')` after each visible result; the first call starts the video.
   - Go through the state in question, not only the screen's opening. Include the error or empty state when it matters.
   - Simulate the API with `page.route` and the fixtures the specs already use (`auth_seed.ts`, `fifth_play.ts`). Data must be plausible and never personal.
   - The same file runs on `origin/main`, so select by role and name that exist on both sides.
2. **Record:**
   - `scripts/capture-flow.sh <flow>` compares `origin/main` with this working copy;
   - `scripts/capture-flow.sh <flow> --current` records this working copy alone: a new flow, or how a screen is now.

   If "before" stops early because the change renamed or added something, keep the steps it reached and say so. The command lists the changed screens of the branch. The reminder cannot tell which flow shows which screen, so when finishing record a flow for each one.
3. **Look** at the screenshots yourself with Read, on both sizes. When finishing a change, fix what is wrong and record again; when showing a bug or work in progress, say what is wrong or unfinished.
4. **Show it** in the reply:
   - the page, on its own line: `::orca-visual{file="<name>.html" title="<flow>"}` (only when `ORCA_CHAT_SCRATCH_DIR` is set; otherwise give its path);
   - one Markdown link per `.mp4`, with its absolute path;
   - what is simulated, and any step missing on one side.

The API is simulated, so a recording proves the screens, not the backend. When the screen depends on the real API (sign-in, billing, Campaigns), say that this part was not recorded.

Do not commit recordings. Commit the flow file when it will serve again; delete one written only to answer a question.
