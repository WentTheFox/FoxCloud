# FoxCloud

Self-hosted, cross-platform file sync on top of [rclone](https://rclone.org).
Files are encrypted on your machine (rclone crypt) and stored on any SFTP host,
such as a Hetzner Storage Box, so the server only sees ciphertext.

Status: released (v1.0). Runs on Windows and Linux (daemon, tray icon, Plasma
widget); installs for Arch come from a pacman repository (below). See
[PLAN.md](PLAN.md) for the design, decisions and backlog and
[config.example.toml](config.example.toml) for every config option.

Roles per machine: `push` (authoritative desktop), `pull`, `bisync`, and
`mount` (files on demand for laptops), and `mirror` (a second copy of the
encrypted tree on another machine, with no key; see
[packaging/docker/compose.mirror.yml](packaging/docker/compose.mirror.yml)).

The Plasma widget uses icons from [Lucide](https://lucide.dev) (ISC licence, see
`third_party/lucide/LICENSE`); clone with `--recurse-submodules` or run
`git submodule update --init`.

## Install on Windows

Windows installers for amd64 and arm64 are attached to each [release](https://github.com/WentTheFox/FoxCloud/releases), and the package is in winget:

```powershell
winget install WentTheFox.FoxCloud
```

The installer is per user (no admin prompt): it puts the binaries in `%LOCALAPPDATA%\FoxCloud\bin`, registers the daemon task at logon and the tray icon, and can be removed from Apps & features or with `winget uninstall WentTheFox.FoxCloud`. State, config and logs are kept on uninstall. `rclone` and `ssh` must be on `PATH` (for example `winget install Rclone.Rclone` and the Windows OpenSSH Client optional feature).

## Install on Arch Linux

Pre-built, signed packages for x86_64 and aarch64 come from the pacman repository `wentthefox`
(<https://pacman.went.tf>, source and key in [WentTheFox/pacman-repo](https://github.com/WentTheFox/pacman-repo)):

```ini
# /etc/pacman.conf
[wentthefox]
SigLevel = Required DatabaseOptional
Server = https://pacman.went.tf/$repo/os/$arch
```

```sh
curl -fsSL https://pacman.went.tf/wentthefox.gpg | sudo pacman-key --add -
sudo pacman-key --lsign-key 1C498D6FBF17D4211AD71139AB760BC6CDE28BB2   # compare with the fingerprint in the pacman-repo README
sudo pacman -Syu foxcloud               # CLI, daemon, tray and the systemd user unit (pulls in rclone and openssh)
sudo pacman -S foxcloud-plasmoid        # optional: the Plasma 6 system tray widget
```

Then set it up, as your own user (not root), before starting the daemon:

```sh
mkdir -p ~/.config/foxcloud
cp /usr/share/doc/foxcloud/config.example.toml ~/.config/foxcloud/config.toml   # edit the remote, path and jobs
ssh foxbox true                         # connect once so the server's host key is recorded (use your ssh_host name)
foxcloud secret generate                # the crypt master key, in the OS keyring (back it up: foxcloud secret show)
systemctl --user enable --now foxcloudd
foxcloud status                         # or click the tray icon / widget
```

- **Where the config is found:** `$FOXCLOUD_CONFIG`, else the `FOXCLOUD_CONFIG=` line in `~/.config/foxcloud/env`
  (the file the systemd unit loads), else `~/.config/foxcloud/config.toml`.
- **Plasma:** after installing `foxcloud-plasmoid`, add "FoxCloud" under System Tray settings > Entries (restart `plasmashell` if it is not listed).
  The widget replaces the separate tray icon, which therefore starts at login everywhere except Plasma.
- **Updates:** pacman updates the binaries; restart the daemon afterwards with `systemctl --user restart foxcloudd`.
  Set `mode = "off"` under `[update]` in your config, because the built-in updater could not write to `/usr/bin` anyway.
- **Logs:** `journalctl --user -u foxcloudd -f`.
- **Removing it:** `systemctl --user disable --now foxcloudd`, then `sudo pacman -Rns foxcloud foxcloud-plasmoid`.
  Your config, state and the keyring entry are left in place.

A source-built `PKGBUILD` for the AUR is in `packaging/arch` (not published there yet: AUR registration is closed). Packaging notes for maintainers: [packaging/arch/README.md](packaging/arch/README.md).
