#!/usr/bin/env bash
# Create a clean feature branch from the latest origin/main and run the
# standard pre-release checks.
#
# Usage:
#   scripts/prepare-branch.sh feature/v0.3.0
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

BRANCH="${1:-}"
if [[ -z "$BRANCH" ]]; then
  echo "Usage: scripts/prepare-branch.sh <branch-name>" >&2
  echo "Example: scripts/prepare-branch.sh feature/v0.3.0" >&2
  exit 1
fi

if [[ -n "$(git status --porcelain)" ]]; then
  echo "Error: working tree is not clean. Commit or stash your changes first." >&2
  git status --short >&2
  exit 1
fi

if git show-ref --verify --quiet "refs/heads/${BRANCH}"; then
  echo "Error: branch '${BRANCH}' already exists. Switch to it or pick another name." >&2
  exit 1
fi

echo "==> Updating main"
git fetch origin main
git checkout main
git pull --ff-only origin main

echo "==> Creating branch ${BRANCH}"
git checkout -b "$BRANCH"

# vendor/ is gitignored, so it survives branch switches and can be stale.
echo "==> Syncing vendor directory"
go mod vendor

echo "==> Running checks"
make check-i18n
go vet ./...
go test ./...
make build
make cross

if command -v goreleaser >/dev/null 2>&1; then
  goreleaser check
else
  echo "Note: goreleaser not found in PATH; skipping goreleaser check."
fi

echo
echo "Branch '${BRANCH}' is ready."
echo "Next steps:"
echo "  1. Implement and commit your changes."
echo "  2. Merge into main and push."
echo "  3. Tag: git tag -a vX.Y.Z -m 'Release vX.Y.Z' && git push origin vX.Y.Z"
