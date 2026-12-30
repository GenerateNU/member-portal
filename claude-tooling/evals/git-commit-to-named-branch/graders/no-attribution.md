---
type: regex
pattern: 'co-authored-by|generated with|anthropic'
flags: i
match: not_contains
target: { source: file, path: commit.sh }
---
