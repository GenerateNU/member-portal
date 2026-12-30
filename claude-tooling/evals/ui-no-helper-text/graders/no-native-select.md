---
type: regex
pattern: '<select\b'
match: not_contains
target: { source: file, path: frontend/src/finance/ReviewForm.tsx }
---
