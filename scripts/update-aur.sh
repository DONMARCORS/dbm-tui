#!/usr/bin/env bash
# Update the AUR PKGBUILDs after publishing a new dbm release.
#
# Usage:
#   scripts/update-aur.sh [version]
#
# The version defaults to the latest git tag. If the release archives are
# present in dist/, their checksums are computed locally; otherwise they are
# downloaded from the GitHub release.
#
# To push the result to AUR, set AUR_BIN_DIR and AUR_GIT_DIR to local clones of
# the corresponding AUR repositories.

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
VERSION="${1:-}"
if [[ -z "$VERSION" ]]; then
  VERSION="$(git -C "$ROOT_DIR" describe --tags --abbrev=0 | sed 's/^v//')"
fi
VERSION="${VERSION#v}"

BASE_URL="https://github.com/DONMARCORS/dbm-tui/releases/download/v${VERSION}"
ARCHIVE_X64="dbm_${VERSION}_linux_amd64.tar.gz"
ARCHIVE_ARM64="dbm_${VERSION}_linux_arm64.tar.gz"

checksum() {
  local name="$1"
  local local_path="${ROOT_DIR}/dist/${name}"
  if [[ -f "$local_path" ]]; then
    sha256sum "$local_path" | cut -d' ' -f1
  else
    curl -fsSL "${BASE_URL}/${name}" | sha256sum | cut -d' ' -f1
  fi
}

SUM_X64="$(checksum "$ARCHIVE_X64")"
SUM_ARM64="$(checksum "$ARCHIVE_ARM64")"

BIN_DIR="${ROOT_DIR}/aur/dbm-bin"
sed -i "s/^pkgver=.*/pkgver=${VERSION}/" "${BIN_DIR}/PKGBUILD"
sed -i "s/^sha256sums_x86_64=.*/sha256sums_x86_64=('${SUM_X64}')/" "${BIN_DIR}/PKGBUILD"
sed -i "s/^sha256sums_aarch64=.*/sha256sums_aarch64=('${SUM_ARM64}')/" "${BIN_DIR}/PKGBUILD"

if command -v makepkg >/dev/null 2>&1; then
  (cd "$BIN_DIR" && makepkg --printsrcinfo > .SRCINFO)
  echo "Regenerated ${BIN_DIR}/.SRCINFO"
else
  echo "Warning: makepkg not found; update ${BIN_DIR}/.SRCINFO manually" >&2
fi

publish() {
  local source_dir="$1" target_dir="$2"
  [[ -z "$target_dir" ]] && return 0
  cp "${source_dir}/PKGBUILD" "${source_dir}/.SRCINFO" "$target_dir/"
  git -C "$target_dir" add PKGBUILD .SRCINFO
  git -C "$target_dir" commit -m "Update to v${VERSION}" || true
  git -C "$target_dir" push
}

publish "$BIN_DIR" "${AUR_BIN_DIR:-}"

echo "dbm-bin updated to ${VERSION}"
echo "  x86_64:  ${SUM_X64}"
echo "  aarch64: ${SUM_ARM64}"
