source "$(dirname "${BASH_SOURCE[0]}")/../fixtures/workspace.sh"
sed -i 's/Clear search/Clear member search/g; s/Search by name/Search members by name/' frontend/src/pages/Members.tsx
capture_git_state
