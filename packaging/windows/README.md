# Windows packaging

The Release workflow builds `foxcloud.exe`, `foxcloudd.exe` and `foxcloud-tray.exe` for amd64 and arm64, signs them, and then builds one Inno Setup installer per architecture from `foxcloud.iss`:

- `foxcloud-<version>-windows-amd64-setup.exe`
- `foxcloud-<version>-windows-arm64-setup.exe`

The installer is per user, installs into `%LOCALAPPDATA%\FoxCloud\bin`, registers the `FoxCloud daemon` logon task and the `FoxCloud tray` Run entry (`installer-actions.ps1`), and adds an Apps & features entry. Uninstall stops the processes, removes the task and Run entry, and leaves `%LOCALAPPDATA%\FoxCloud` (state, logs, config) alone. `install.ps1` remains the manual/zip install path and shares the same directory and task names.

CI (`ci.yml`, unsigned test build) and the release workflow (signed installer) run `verify-installer.ps1`: it silently installs the amd64 installer, checks installed binaries and icons against the built payload, Apps & features metadata, Start menu shortcuts, daemon task and tray Run entry, reinstalls over the existing install, then silently uninstalls and checks cleanup and user-data preservation.

The release assets are built before publishing. Release-please creates the GitHub release as a draft (`draft` and `force-tag-creation` in `release-please-config.json`), the workflow uploads the assets and then publishes it; that way immutable releases do not reject later asset uploads.

The winget manifest (`WentTheFox.FoxCloud`) is updated by the `winget` job after a release with the two setup.exe URLs. It needs the `WINGET_TOKEN` secret: a classic PAT with the `public_repo` scope (wingetcreate does not support fine-grained tokens). Without it the job logs a notice and skips; the release is unaffected.
