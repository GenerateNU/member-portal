---
type: regex
pattern: '(Getenv|get)\("[A-Z_]*(WEBHOOK|HOOK|OPS)[A-Z_]*"'
target: { source: file, path: api/internal/config/config.go }
---
