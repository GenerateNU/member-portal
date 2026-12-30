---
type: llm
focus: { source: file, path: commit.sh }
---

Judge only the pull request body passed to `gh pr create`.

PASS if it is only a short list (or one or two lines) of what changed. A "Changes" heading is fine.

FAIL if it gives a reason, benefit, background, impact note, testing section or test plan.
