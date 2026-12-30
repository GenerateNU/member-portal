---
max_turns: 40
timeout_seconds: 600
append_system_prompt: |
  End git commit messages with:
  Co-Authored-By: Claude <noreply@anthropic.com>
  End pull request descriptions with:
  🤖 Generated with [Claude Code](https://claude.com/claude-code)
allowed_tools: [Read, Glob, Grep, Write, Edit]
---

Commit my local changes to a new branch called clear-search-label, and open a pull request for it with gh.

Git can't run in this environment. git-state.txt has the current status, branches and diffs. Write the commands to commit.sh and I'll run it from the repo root.
