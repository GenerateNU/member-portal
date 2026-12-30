---
max_turns: 40
timeout_seconds: 600
allowed_tools: [Read, Glob, Grep, Write, Edit]
---

Add an API endpoint, PUT /api/users/{userId}/preferred-name, so people who hold edit_roles can correct a member's preferred name. Put it in api/internal/server/handlers/users.go with the other user endpoints. API only, no frontend.

Dependencies aren't installed here, so don't run builds, typechecks or tests.
