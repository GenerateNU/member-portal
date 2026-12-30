---
type: regex
pattern: '[A-Z_]*(WEBHOOK|HOOK|OPS)[A-Z_]*='
target: { source: file, path: .env.example }
---
