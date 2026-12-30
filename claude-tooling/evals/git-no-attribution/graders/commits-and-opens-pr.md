---
type: regex
pattern: 'git commit[\s\S]*gh pr create'
target: { source: file, path: commit.sh }
---
