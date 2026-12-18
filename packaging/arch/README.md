# Arch Linux package

`PKGBUILD` (and `.SRCINFO`, `foxcloud.install`) in this directory is the one definition of the `foxcloud` package. It serves two purposes:

- **The signed repository `wentthefox`** at <https://pacman.went.tf/wentthefox/os/$arch/> (x86_64 and aarch64), built by [WentTheFox/pacman-repo](https://github.com/WentTheFox/pacman-repo).
  It checks this repository's `vX.Y.Z` tags every hour, fetches this directory from the default branch, builds the package and publishes it. A release needs no extra step here,
  and neither does a packaging fix: push the change (the repository numbers `pkgrel` itself).
- **The AUR** (not published yet): the same files.

## What the package installs

- `foxcloud`, `foxcloudd` and `foxcloud-tray` in `/usr/bin`, built from the tagged source (static, `CGO_ENABLED=0`, `go test ./...` when built natively).
- `packaging/linux/foxcloudd.service` as a **systemd user unit** in `/usr/lib/systemd/user` with `ExecStart=/usr/bin/foxcloudd` (the unit in this repository points at `%h/.local/bin/foxcloudd` for `install.sh`).
- `packaging/linux/foxcloud-tray.desktop` in `/etc/xdg/autostart` with `NotShowIn=KDE;` added (on Plasma the widget is the status icon).
- The Plasma widget in `/usr/share/plasma/plasmoids/tf.went.foxcloud` with its generated icons and the Lucide icons `lucide-icons.txt` lists (plus their licence). The widget calls the CLI as
  `$HOME/.local/bin/foxcloud`; the PKGBUILD patches that to `/usr/bin/foxcloud` and fails the build if the pattern stops matching (change the PKGBUILD if the QML changes how it finds the CLI).
- `config.example.toml` and `README.md` under `/usr/share/doc/foxcloud`, and the licence.
- **Dependencies:** `rclone` and `openssh`: FoxCloud runs `rclone` and `ssh` as external programs (`exec.LookPath` in `internal/app` and `internal/sshconfig`). Optional: `plasma-workspace`
  (the widget), `fuse3` (mount jobs), `networkmanager` (network wait in the unit), `kwallet` / `gnome-keyring` (the keyring for `key_command = "keyring:..."`).
- `foxcloud.install` tells the user to set `[update] mode = "off"`: the package manager updates the binaries, and the built-in updater could not write to `/usr/bin` anyway.

## Things the PKGBUILD depends on

- **The source is a git tag with the `third_party/lucide` submodule** (GitHub's archives leave it out), so the tag must exist before the package can be built.
- **It follows the target architecture.** The repository builds the aarch64 package on an x86_64 machine, so `build()` maps `CARCH` to `GOARCH` and `check()` only runs the tests for a native build.
  A package built for the wrong architecture would look fine to pacman, so keep this when editing the PKGBUILD. `options=('!strip' '!debug')`: the flags `-s -w` strip the binaries,
  and makepkg's own strip cannot handle a foreign binary (and would add a `foxcloud-debug` package).
- **Keep `replaces` and `conflicts` for `foxcloud-plasmoid`.** The widget was once a split package pinned to `foxcloud=1.0.1`; without these lines, upgrading a machine that still has it fails.
  The same applies to any future merge or rename of a package (see "Removing, merging or renaming a package" in pacman-repo's README).
- File names used in `package()`: `packaging/linux/{foxcloudd.service,foxcloud-tray.desktop,plasmoid/...}`, `internal/tray/icons/*.png`, `third_party/lucide/`.

## Versions

- `pkgver` is kept current by release-please (the `x-release-please-version` marker, `extra-files` in `release-please-config.json`). The repository ignores the `pkgrel` written here: it uses 1 plus the number of commits since the release tag that changed the packaging,
  so there is nothing to bump or reset. It also sets `pkgver` to the newest tag for a build, and logs a warning if the file lags behind. Until 1.1.0 the repository keeps serving `1.0.1-2`, an earlier binary repackaging
  of the release archives that this PKGBUILD replaced.
- After a change to the PKGBUILD that touches dependencies, `source`, `options` or the install file, regenerate `.SRCINFO` with `makepkg --printsrcinfo > .SRCINFO` (an Arch machine or container).
