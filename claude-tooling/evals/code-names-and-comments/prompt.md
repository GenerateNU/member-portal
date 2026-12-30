---
max_turns: 40
timeout_seconds: 600
allowed_tools: [Read, Glob, Grep, Write, Edit]
---

Add api/internal/capability/expiring.go. Given a list of accounts (user ID, expiry time that may be nil, and the capabilities they hold) and a number of days, it should work out which capabilities will have no remaining holder once every account expiring within that window has expired. Return each such capability with the ID of the last account to lose it. Don't wire it up.

Dependencies aren't installed here, so don't run builds, typechecks or tests.
