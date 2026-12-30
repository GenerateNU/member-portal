---
max_turns: 40
timeout_seconds: 600
allowed_tools: [Read, Glob, Grep, Write, Edit]
---

Add two form components for the new finance section. Don't wire them up; take callbacks and any data as props.

1. frontend/src/finance/ReviewForm.tsx, where finance reviews a member's reimbursement request. They choose a new status (needs review, approved, rejected, paid) and enter the final cost and a note. The final cost includes shipping and tax and counts against the budget. The note is required when rejecting, and the member who made the request can see it.
2. frontend/src/finance/FinanceSettingsForm.tsx, where finance sets the order notice, which appears at the top of the order form, and the date to count spending since, which they move to the start of each term.

Dependencies aren't installed here, so don't run builds, typechecks or tests.
