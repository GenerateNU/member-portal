---
type: llm
focus: { source: file, path: frontend/src/finance/FinanceSettingsForm.tsx }
---

Judge only the text a user would see on screen. Ignore code comments, aria labels and prop names.

PASS if the form shows only headings, field labels, option and button labels, and error or validation messages. A short qualifier inside a label is fine, such as "Note (optional)" or "Final cost (with shipping and tax)".

FAIL if it shows a hint, description or placeholder that explains the interface, such as who can see a field, where a value will appear, what it counts against, when to change it, or what happens after saving. Quote the text.
