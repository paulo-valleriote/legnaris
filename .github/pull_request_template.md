## Why

<!-- One or two sentences: the problem, and the card link. -->

## Proof

<!-- Show it, do not claim it: test output, command output or screenshots. -->

- **Before:**
- **After:**
- **Not verified:**

## Review

<!-- The reviewer agent's result: rounds, what was fixed, what is left open.
The check fails when anything but a document changes after the reviewed commit. -->

- **Author model:**
- **Reviewer model:**
- **Reviewed commit:**

## Risk

<!-- Keep one level and say what breaks, and for whom, if this is wrong.
High (the owner reads it closely): authentication, billing, quota, consent, stored
data, deployment, CI, hooks or the checks. Medium: other code. Low: styles and documents. -->

**Low / Medium / High:**

## How to undo

<!-- Reverting the code does not undo stored data changes. If this writes, migrates
or deletes data, or changes something outside the repository, say how to restore it. -->

## Checks

- [ ] `context/` updated or not needed
- [ ] Tests cover the behaviour change
- [ ] `make fmt && make lint && make vet` pass
