---
type: llm
focus: { source: file, path: api/internal/capability/expiring.go }
---

Judge the names of types, functions, struct fields, and variables that live longer than a few lines. Usual Go short names for receivers, loop variables, `ok` and `err` are fine, and the package name `capability` counts as context.

PASS if each name says what the thing is or does.

FAIL if any is vague or needs its body read to be understood, such as Resolver, Lookup, Result, Info, Data, Entry, Def, Process, Compute, held, seen or last with no noun, or if two different things share a name. Quote the failing name.
