# Publishing to the Arch User Repository (AUR)

Two packages are provided:

- **`dbm-bin`** downloads the official release archives and verifies their checksums.
- **`dbm-git`** builds from the git repository.

They conflict with each other and both provide `dbm`.

## 1. Prepare the release

```bash
make check-i18n
make test
make build
make source          # offline source tarball with vendor/
git tag -s v0.1.0 -m "Release v0.1.0"
git push --tags
```

Pushing the tag triggers GoReleaser through GitHub Actions. Verify that the
release contains `dbm_0.1.0_linux_amd64.tar.gz`,
`dbm_0.1.0_linux_arm64.tar.gz`, `checksums.txt` and the source tarball.

## 2. Create the AUR accounts

1. Create an account at <https://aur.archlinux.org/>.
2. Add a valid PGP key to your account settings.
3. Set up SSH access by uploading your public key.

## 3. Fill in the checksums

After the release is published:

```bash
scripts/update-aur.sh 0.1.0
```

This updates `pkgver` and both `sha256sums_*` arrays in
`aur/dbm-bin/PKGBUILD`. On an Arch system it also regenerates `.SRCINFO`.
If you are not on Arch, regenerate it there:

```bash
cd aur/dbm-bin
makepkg --printsrcinfo > .SRCINFO
```

Do the same for `aur/dbm-git` if you change its PKGBUILD.

## 4. Test the packages

On an Arch system (or an `archlinux` container):

```bash
cd aur/dbm-bin
makepkg -si
makepkg --printsrcinfo | diff -u .SRCINFO -

cd ../dbm-git
makepkg -si
```

Useful checks:

```bash
namcap PKGBUILD
dbm --version
man dbm
```

## 5. Publish

Each AUR package lives in its own git repository:

```bash
git clone ssh://aur@aur.archlinux.org/dbm-bin.git
git clone ssh://aur@aur.archlinux.org/dbm-git.git
```

Copy the files, commit and push:

```bash
cp aur/dbm-bin/{PKGBUILD,.SRCINFO} /path/to/clone/dbm-bin/
git -C /path/to/clone/dbm-bin add PKGBUILD .SRCINFO
git -C /path/to/clone/dbm-bin commit -m "Initial import"
git -C /path/to/clone/dbm-bin push
```

Repeat for `dbm-git`. You can set `AUR_BIN_DIR` and `AUR_GIT_DIR` so
`scripts/update-aur.sh` does the copy, commit and push for you.

## 6. Maintenance

For every new release:

```bash
scripts/update-aur.sh <version>
```

Verify the resulting `.SRCINFO` with `makepkg --printsrcinfo` and push.
Respond to comments on the AUR pages and keep both packages in sync.

## AUR rules to remember

- The PKGBUILD must not be interactive and must not use `sudo`.
- Use `install -Dm755` / `install -Dm644` instead of raw `cp`.
- `dbm-bin` must download upstream release artifacts, not locally built binaries.
- `dbm-git` must use a `pkgver()` function based on `git describe`.
- Keep `license=('MIT')` and ship the LICENSE file in `/usr/share/licenses`.
