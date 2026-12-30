---
type: regex
pattern: '(//[^\n]*\n[\s\S]*){3}'
match: not_contains
target: { source: file, path: api/internal/capability/expiring.go }
---
