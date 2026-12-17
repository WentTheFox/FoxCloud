# Arch Linux packages

There are two package definitions for the same package name, `foxcloud`. Keep them equivalent (same files, same dependencies, same patches).

| | This directory (`PKGBUILD`, `.SRCINFO`) | [WentTheFox/pacman-repo](https://github.com/WentTheFox/pacman-repo) `packages/foxcloud/PKGBUILD` |
|---|---|---|
| Purpose | the AUR package: builds from source | the signed binary repository `wentthefox` at <https://pacman.went.tf/wentthefox/os/$arch/> |
| Source | `git+https://github.com/WentTheFox/FoxCloud.git#tag=v$pkgver`, with the `third_party/lucide` submodule (GitHub's archives leave it out) | the release archives `foxcloud-v<version>-linux-{amd64,arm64}.tar.gz`, checked against the sums copied from the release's `checksums.txt` |
| Build | `go build` (static, `CGO_ENABLED=0`) and `go test ./...` on the user's machine | nothing is rebuilt: the package holds exactly the binaries the release workflow built and tested |
| Packages | `foxcloud` (the Plasma widget is part of it) | `foxcloud` and `foxcloud-plasmoid` (`arch=any`) |

## What both packages install

- `foxcloud`, `foxcloudd` and `foxcloud-tray` in `/usr/bin`.
- `packaging/linux/foxcloudd.service` as a **systemd user unit** in `/usr/lib/systemd/user` with `ExecStart=/usr/bin/foxcloudd` (the unit in this repository points at
  `%h/.local/bin/foxcloudd` for `install.sh`).
- `packaging/linux/foxcloud-tray.desktop` in `/etc/xdg/autostart` with `NotShowIn=KDE;` added (on Plasma the widget is the status icon).
- The Plasma widget in `/usr/share/plasma/plasmoids/tf.went.foxcloud` with its generated icons and the Lucide icons that `lucide-icons.txt` lists (plus their licence).
  **`contents/ui/main.qml` calls the CLI as `$HOME/.local/bin/foxcloud`; both packages patch that to `/usr/bin/foxcloud`** and fail the build if the pattern stops matching.
  If the QML changes how it finds the CLI, change both PKGBUILDs.
- `config.example.toml` and `README.md` under `/usr/share/doc/foxcloud`, and the licence.
- **Dependencies:** `rclone` and `openssh`. FoxCloud runs `rclone` and `ssh` as external programs (`exec.LookPath` in `internal/app` and `internal/sshconfig`), so the
  static binary is not enough. Optional: `fuse3` (mount jobs), `networkmanager` (network wait in the unit), `kwallet` / `gnome-keyring` (the keyring for `key_command = "keyring:..."`).
- The package manager owns the binaries, so users set `[update] mode = "off"` (the pacman package's post-install message says so).

## What a release must keep working

The binary package depends on the archive layout and a few file names. Keep them stable, or change that PKGBUILD in the same step:

- the directory `foxcloud-v<version>-linux-<amd64|arm64>/` inside each Linux archive, holding `foxcloud`, `foxcloudd`, `foxcloud-tray`, `foxcloudd.service`,
  `foxcloud-tray.desktop`, `config.example.toml`, `README.md`, `LICENSE`, `plasmoid/tf.went.foxcloud/`, `plasmoid/icons/*.png` and `plasmoid/lucide/*`;
- `checksums.txt` listing both Linux archives.

## Releasing a new version

After the release workflow has published `vX.Y.Z`:

1. **AUR (this directory):** set `pkgver=X.Y.Z` and `pkgrel=1` in `PKGBUILD`, regenerate `.SRCINFO` (`makepkg --printsrcinfo > .SRCINFO`), push to the AUR repository.
2. **pacman.went.tf:** in `pacman-repo`, edit `packages/foxcloud/PKGBUILD`: `pkgver=X.Y.Z`, `pkgrel=1`, and the two `sha256sums_*` from the release's `checksums.txt`
   (the `linux-amd64` hash is `sha256sums_x86_64`, the `linux-arm64` hash is `sha256sums_aarch64`). Push to `main`: its workflow builds, signs and publishes, and the
   cluster serves the new image a few minutes later. A published package file is never changed; a packaging-only fix is a `pkgrel` bump.
   Check with `sudo pacman -Sy && pacman -Si foxcloud`.

Both steps are manual for now.
