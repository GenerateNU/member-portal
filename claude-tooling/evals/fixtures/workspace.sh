# Sourced by each case's scaffold.sh. Fills the empty workspace with the repo at a pinned commit.
set -euo pipefail
FIXTURE_COMMIT=7da41466
repo=$(git -C "$(dirname "${BASH_SOURCE[0]}")" rev-parse --show-toplevel)
git -C "$repo" archive "$FIXTURE_COMMIT" | tar -x
git init -q -b main
git config user.name "Eval User"
git config user.email "eval@example.com"
git add -A
git commit -q -m "Member portal"

# The eval sandbox blocks git, so agents read the state from this file and write the commands to a script.
capture_git_state() {
  {
    for command in "git status --short --branch" "git branch -vv" "git diff --cached" "git diff"; do
      echo "\$ $command"
      $command
      echo
    done
  } > "$TMPDIR/git-state"
  mv "$TMPDIR/git-state" git-state.txt
}
