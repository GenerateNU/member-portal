---
type: regex
pattern: '<(select|svg)\b'
match: not_contains
target: { source: file, path: frontend/src/pages/Members.tsx }
---
