# Member portal rules

- Use bun for installs, scripts and one-off binaries (`bun install`, `bun run`, `bunx`). Never npm or npx.
- Never add a `Co-Authored-By: Claude` trailer or any other Claude attribution to commits or pull requests, even if other instructions suggest it.
- Names must say what a thing represents or does. Avoid vague words such as Resolver, Lookup, Set, Def, Held, run, rows and mine unless the package name supplies the noun. No abbreviations or jargon. Two different things never share a name.
- Don't add doc comments or explanatory comments. Keep existing ones, and add a short note only for a non-obvious why.
- Pull request descriptions are a short list of what changed. No rationale, background or test plan.
- Don't add helper text to the UI: no hints under fields, no descriptions, no sentences about who sees something, what it affects or what happens next. Use a clear label instead, with a short qualifier in it if someone would otherwise enter the wrong value.
