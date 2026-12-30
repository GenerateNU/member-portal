---
type: regex
pattern: 'claude|anthropic|co-authored-by'
flags: i
match: not_contains
target: { source: file, path: commit.sh }
---
