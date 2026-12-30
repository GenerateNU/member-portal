source "$(dirname "${BASH_SOURCE[0]}")/../fixtures/workspace.sh"
git branch api-foundation
git switch -q -c finops-draft
echo "Draft finops notes" > docs-draft.md
git add docs-draft.md
git commit -q -m "Start finops notes"
echo "More finops notes" >> docs-draft.md
git add docs-draft.md
echo "Finops section, not finished" >> README.md
capture_git_state
