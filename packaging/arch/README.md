# Arch Linux packages

The packages `foxcloud` and `foxcloud-plasmoid` are built and published by
[WentTheFox/pacman-repo](https://github.com/WentTheFox/pacman-repo) (`packages/foxcloud/PKGBUILD`), not from this repository.
They are served at <https://pacman.went.tf/wentthefox/os/$arch/> (repository `wentthefox`, signed; the key is in that repository's `keys/`).

## What the package is

- It **repackages the release archives** (`foxcloud-v<version>-linux-{amd64,arm64}.tar.gz`) that `.github/workflows/release.yml` publishes, and verifies them against the
  `sha256sums` copied from the release's `checksums.txt`. Nothing is rebuilt: the package contains exactly the binaries the release workflow built and tested.
- `foxcloud`: `foxcloud`, `foxcloudd` and `foxcloud-tray` in `/usr/bin`; `packaging/linux/foxcloudd.service` as a **systemd user unit** in `/usr/lib/systemd/user`
  (the packaged copy has `ExecStart=/usr/bin/foxcloudd`; the unit in this repository keeps `%h/.local/bin/foxcloudd` for `install.sh`); `packaging/linux/foxcloud-tray.desktop`
  in `/etc/xdg/autostart` with `NotShowIn=KDE;` added (on Plasma the widget is the status icon); `config.example.toml` and `README.md` under `/usr/share/doc/foxcloud`; the licence.
- `foxcloud-plasmoid` (`arch=any`): the `plasmoid/` directory of the archive (QML, the generated tray icons and the Lucide icons that `lucide-icons.txt` lists, with their licence)
  installed to `/usr/share/plasma/plasmoids/tf.went.foxcloud`. `install.sh` does the same with `kpackagetool6` for a user install.
- The package manager owns the binaries, so users set `[update] mode = "off"` (the post-install message says so).

## What a release must keep working

The PKGBUILD depends on the archive layout and on a few file names. Keep these stable, or change the PKGBUILD in the same step:

- the directory `foxcloud-v<version>-linux-<amd64|arm64>/` inside each Linux archive, holding `foxcloud`, `foxcloudd`, `foxcloud-tray`, `foxcloudd.service`,
  `foxcloud-tray.desktop`, `config.example.toml`, `README.md`, `LICENSE`, `plasmoid/tf.went.foxcloud/`, `plasmoid/icons/*.png` and `plasmoid/lucide/*`;
- `checksums.txt` listing both Linux archives;
- the static build (`CGO_ENABLED=0`): the package declares no library dependencies.

## Releasing a new version to pacman

After the release workflow has published `vX.Y.Z`:

1. In `pacman-repo`, edit `packages/foxcloud/PKGBUILD`: `pkgver=X.Y.Z`, `pkgrel=1`, and the two `sha256sums_*` from the release's `checksums.txt`
   (the `linux-amd64` hash is `sha256sums_x86_64`, the `linux-arm64` hash is `sha256sums_aarch64`).
2. Push to `main`. Its workflow builds, signs and publishes the repository image, and the cluster serves it a few minutes later. A published package file is never changed;
   a packaging-only fix is a `pkgrel` bump.
3. Check: `sudo pacman -Sy && pacman -Si foxcloud` shows the new version.

(This step is manual for now; automating it is an open item in `pacman-repo`.)
