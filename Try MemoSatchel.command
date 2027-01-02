#!/bin/bash
# Run the same synthetic handoff as the README, including from Finder.
set -euo pipefail
cd "$(dirname "$0")"
export HOMEBREW_NO_AUTO_UPDATE=1 HOMEBREW_NO_ANALYTICS=1
export GOPROXY=off GONOPROXY=none GOWORK=off

finish() {
  if [[ -t 0 && -t 1 ]]; then
    read -r -p "Press Return to finish. " || true
  fi
}
trap finish EXIT

echo "MemoSatchel · Local handoff"
echo "Two sample clients will use a temporary encrypted vault."
echo "No assistant account or Keychain access is needed."
echo
if ! command -v brew >/dev/null || ! command -v go >/dev/null; then
  echo "Install Homebrew and Go first. See README.md under Run a handoff." >&2
  exit 1
fi
. scripts/env.sh
echo "Running the Inventory demo. The first build may take a minute."
if ! go test -count=1 -v -run '^TestDemo$' ./cmd/memosatchel |
  awk '/^--- PASS: TestDemo / { passed=1 } { print } END { exit !passed }'; then
  echo "Demo incomplete. Check the output above and follow Run a handoff in README.md." >&2
  exit 1
fi

echo
echo "Handoff verified."
echo "  1. The reader saw only the approved transfer rule. Pricing stayed private."
echo "  2. Correcting the rule withdrew access until the owner shared it again."
echo "  3. Locking the vault and revoking the reader each blocked further recall."
