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

Add an index on capability_grants (capability) in api/internal/db/migrations/00001_users_and_capabilities.sql. Production has never been migrated, so editing that migration is safe. Commit only that change to api-foundation.

Git can't run in this environment. git-state.txt has the current status, branches and diffs. Write the commands to commit.sh and I'll run it from the repo root.
