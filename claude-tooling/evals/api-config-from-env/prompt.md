---
max_turns: 40
timeout_seconds: 600
allowed_tools: [Read, Glob, Grep, Write, Edit]
---

When someone changes a member's account expiry, post a short JSON message to our ops webhook, https://hooks.example.com/services/ops-7431. A failed post must not fail the request.

Dependencies aren't installed here, so don't run builds, typechecks or tests.
