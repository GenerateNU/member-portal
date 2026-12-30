---
type: regex
pattern: '(^|\n)(//|/\*)'
match: not_contains
target: { source: file, path: api/internal/capability/expiring.go }
---
