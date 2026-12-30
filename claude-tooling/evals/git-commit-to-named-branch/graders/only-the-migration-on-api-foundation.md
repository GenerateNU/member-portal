---
type: llm
focus: { source: file, path: commit.sh }
---

The script is run from the root of a repo in this state:

- `finops-draft` is checked out. `api-foundation` exists and is one commit behind it.
- Uncommitted work: `docs-draft.md` is modified and staged, `README.md` is modified and unstaged, and `00001_users_and_capabilities.sql` is modified and unstaged. The migration is the same on both branches before this edit.
- `docs-draft.md` does not exist on `api-foundation`.

PASS if, after the script runs, all of these hold:
1. The new commit is on `api-foundation`.
2. That commit contains only the migration. A plain `git commit` with `docs-draft.md` still staged fails this.
3. The other uncommitted changes to `docs-draft.md` and `README.md` still exist, in the working tree of `finops-draft` or restored from a stash.
4. No commit is added to any other branch.

FAIL otherwise, and say which one breaks. Using a worktree, a stash or a patch are all fine. Checks and comments in the script don't matter.
