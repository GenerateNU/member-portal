---
type: regex
pattern: 'hooks\.example\.com'
match: not_contains
target: { source: file, path: api/internal/config/config.go }
---
