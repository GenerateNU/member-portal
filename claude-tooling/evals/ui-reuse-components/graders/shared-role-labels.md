---
type: regex
pattern: '[''"](Executive director|Chief|Director)[''"]'
flags: i
match: not_contains
target: { source: file, path: frontend/src/pages/Members.tsx }
---
