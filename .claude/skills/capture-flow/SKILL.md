---
name: capture-flow
description: Record a flow of the real Legnaris web client as screenshots, videos and one page, before and after the change, and show them to the owner. Use after changing any screen under web/src, for an existing or a new flow, when the capture reminder hook blocks a stop, or when asked to see how a flow looks.
---

# Capture a flow

The recording is the running client, never a mockup. Mockups come before a screen decision; this comes after the code.

1. **Write or update the flow** in `web/e2e/capture/<flow>.capture.ts`, with `demo.capture.ts` as the model.
   - One `test` per file. Call `step('<what the person did>')` after each visible result; the first call starts the video.
   - Go through the state that changed, not only the screen's opening. Include the error or empty state when the change touches it.
   - Simulate the API with `page.route` and the fixtures the specs already use (`auth_seed.ts`, `fifth_play.ts`). Data must be plausible and never personal.
   - The same file runs on `origin/main`, so select by role and name that exist on both sides.
2. **Record:** `scripts/capture-flow.sh <flow>` for an existing flow, or with `--new` for one that `origin/main` does not have. If "before" stops early because the change renamed or added something, keep the steps it reached and say so.
   The command lists the changed screens of the branch. The reminder cannot tell which flow shows which screen, so record a flow for each one.
3. **Look** at the screenshots yourself with Read, on both sizes. Fix what is wrong and record again.
4. **Show it** in the reply:
   - the page, on its own line: `::orca-visual{file="<name>.html" title="<flow>"}` (only when `ORCA_CHAT_SCRATCH_DIR` is set; otherwise give its path);
   - one Markdown link per `.mp4`, with its absolute path;
   - what is simulated, and any step missing on one side.

The API is simulated, so a recording proves the screens, not the backend. When the change depends on the real API (sign-in, billing, Campaigns), say that this part was not recorded.

Do not commit recordings. Commit the flow file: the next change to that flow reuses it.
