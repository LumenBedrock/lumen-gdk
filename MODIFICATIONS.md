# Modifications (lumen-gdk)

This tree is a modified copy of LeviLauncher by LiteLDev
(https://github.com/LiteLDev/LeviLauncher), based on upstream commit
`507e68d` ("chore: prepare CHANGELOG for v1.2.0-beta.4"). It is distributed
under the same licence, GPL-3.0-only (see `COPYING`; third-party parts are
listed in `THIRD_PARTY_NOTICES`).

What is built from it: `lumen-gdk.exe` (entry point `cmd/lumen-gdk`), the
command line the Lumen Launcher for Windows runs as a hidden helper to list,
download, install and register Minecraft for Windows versions with the
signed-in owner's own licence. The LeviLauncher window app (`main.go`,
`frontend/`) is not part of that build and is unchanged.

Every change against `507e68d` is listed below (`git diff 507e68d` plus the
new files). Dates are the day of the last edit. In the code, changed places
carry a "Lumen change" comment.

## New files

- 2026-12-05 `cmd/lumen-gdk/main.go`: entry point. Runs `internal/cli`
  (`cli.Run`) without the window; with `LUMEN_GDK_LAUNCHER=1` it first calls
  `cli.LauncherMode()`. It refuses to start when `apppath.LumenGDK()` is
  false (a build without Go build information), so it can never fall back
  to LeviLauncher's folders.
- 2026-12-05 `internal/apppath/apppath_lumen_windows_test.go`: checks that in
  lumen-gdk every path getter lies in `%LOCALAPPDATA%\Lumen\gdk` and that
  `EnsureDirs` creates nothing else.
- 2026-12-04 `internal/cli/lumen.go`: `LauncherMode()`. Progress becomes one
  JSON line per update on stderr (`{"progress":{"phase","done","total"}}`),
  also with `--json`; when stdin is a pipe, its end stops the running command
  like Ctrl-C (the launcher's Cancel closes it, and so does the launcher
  going away).
- 2026-12-05 `MODIFICATIONS.md`: this file.

## Changed files

- 2026-12-12 Windows `account status --use-windows-account` tries WAM's silent default-account sign-in only when no account selection is saved. It reuses the normal Xbox identity and licence checks, and never replaces an account selected in another launcher process.
- 2026-12-04 `internal/cli/progress.go`: new progress mode `progressMachine`
  used in launcher mode; `Phase`, `Bytes`, `Count` and `Percent` write the
  JSON line (at most every 250 ms within a phase).
- 2026-12-05 `internal/cli/run.go`: in launcher mode the error's `detail` is
  printed too (it was only printed with `-v`), so the launcher can log why a
  step failed. The sign-in errors (`internal/xbox`, `internal/nativeinstall`)
  carry HTTP status codes, request URLs and WAM status codes, not tokens.
- 2026-12-04 `internal/nativeinstall/install.go`: the built-in "Development"
  content key (`developmentContentKey`, key id `33ec8436-...`) and the code
  path that used it are removed. Every package is decrypted only with the
  licence of the signed-in Microsoft account that owns the game. The package
  comment says so.
- 2026-12-04 `internal/leviloader/leviloader.go`: the lumen-gdk build embeds
  no LeviLauncher.dll mod loader (an empty placeholder file is embedded
  instead). With an empty loader nothing is deployed, and patching a game to
  import the loader is refused with an error instead of producing a game that
  cannot start.
- 2026-12-05 `internal/gdk/wdapp.go`: when Windows refuses
  `Remove-AppxPackage -PreserveApplicationData` for the copy the Microsoft
  Store installed (0x80073CFA), the Store copy is removed without that flag,
  but only when no worlds are left in the old package data folder
  (`%LOCALAPPDATA%\Packages\Microsoft.MinecraftUWP_8wekyb3d8bbwe\LocalState\games\com.mojang\minecraftWorlds`);
  otherwise the original error stays. New helper `legacyWorldsInPackageData`.
- 2026-12-05 `internal/vcruntime/vcruntime_windows.go`: started by the Lumen
  launcher (`LUMEN_GDK_LAUNCHER=1`), the Visual C++ runtime installer runs
  with `/install /quiet /norestart` (Windows still asks for administrator
  approval); the wait for the install is 180 s instead of 30 s.
- 2026-12-05 `internal/xbox/wam_windows.go`: the Microsoft account token
  request runs on a fresh locked OS thread with a multithreaded COM
  apartment; a thread that already has a single-threaded apartment
  (`RPC_E_CHANGED_MODE`, seen on Windows 11 when the launcher starts the
  helper) is given up and another one is tried (up to 8 times). The request
  itself moved unchanged into `requestWAMTokenHere`.

- 2026-12-05 `internal/apppath/apppath.go`: own data folder. `LumenGDK()`
  is true in the binary built from `cmd/lumen-gdk` (read from the binary's
  Go build information, `debug.ReadBuildInfo().Path`, so it holds before any
  package variable is set and does not depend on an environment variable).
  Then `LocalDir()` is `%LOCALAPPDATA%\Lumen\gdk` and `ConfigDir()` is the
  same folder, so config.json, Logs, Accounts (the saved Microsoft account),
  WebView2, the storage-migration files and the default data root
  (Instances, Backups, Cache\Installers, ...) are all there instead of
  `%APPDATA%\LeviLauncher` and `%LOCALAPPDATA%\LeviLauncher`. The shared game
  data (`%APPDATA%\Minecraft Bedrock`, `AppData()`) does not move. A normal
  LeviLauncher build is unchanged.
- 2026-12-05 `internal/storage/migrate.go`: in lumen-gdk `legacyCandidates`
  finds nothing, so lumen-gdk never migrates, moves or runs on LeviLauncher's
  folders (`%APPDATA%\<name>.exe`, `%LOCALAPPDATA%\LeviLauncher`) and never
  reads or copies LeviLauncher's saved account.
- 2026-12-05 `internal/cli/console_windows.go`: in lumen-gdk `GUIRunning`
  is false: LeviLauncher's window (mutex `Global\LeviLauncher_SingleInstance`)
  does not use lumen-gdk's folder.
- 2026-12-05 `internal/cli/platform_windows.go`: `ProgramName` (help, hints
  such as "run '... account login'") and `overviewShellNote` are variables;
  in lumen-gdk they name `lumen-gdk.exe` instead of `LeviLauncher.exe`.
- 2026-12-05 `internal/cli/account_windows.go`: in lumen-gdk the sign-in
  window is titled "Lumen sign-in" instead of "LeviLauncher sign-in".
- 2026-12-05 `internal/mcservice/shortcut_path.go`: in lumen-gdk an instance's
  desktop shortcut is "Minecraft (Lumen) - <name>.lnk", so removing or
  renaming a lumen-gdk instance never deletes LeviLauncher's shortcut of a
  same-named instance.
- 2026-12-07 `internal/apppath/apppath.go`, `internal/mcservice/upgrade.go`,
  `internal/storage/migrate.go`: the per-instance state folder is named `.lumenlauncher`
  instead of `.levilauncher`; an existing `.levilauncher` folder is renamed on first
  use and carried over by in-place upgrades. The check for LeviLauncher's own legacy
  layout still looks for `.levilauncher`.
- 2026-12-15 `internal/xbox/wam_windows.go`: the Microsoft account provider's
  0x80070525 ("The specified account does not exist", seen when Windows is
  signed in with a local or work account) makes a window-scoped sign-in retry
  with the forced prompt, which lets the user sign in or add an account,
  instead of failing at once; a silent request (`account status
  --use-windows-account`) treats it as "sign-in needed", so the status says
  signed out instead of failing. Tests in `wam_windows_test.go`.
- 2026-12-15 `internal/cli/account_windows.go`: in lumen-gdk
  `LUMEN_GDK_SIGNIN=browser` uses the browser device-code sign-in of the other
  platforms (the page opens in the default browser, the code is a notice
  line); the launcher sets it only as a fallback after the account picker
  failed. The normal sign-in is unchanged.
- 2026-12-16 `internal/nativeinstall/license.go`: a content licence refused for
  the "US" market is asked once more with the "neutral" market (as Xodus does
  since its commit 31f9446; a Store purchase from another country could be
  refused); fail-closed, only Microsoft's answer counts. The refusal's
  description is logged with its code. Test in `license_windows_test.go`.
- 2026-12-20 `internal/nativeinstall/license.go`, `entitlements.go`,
  `internal/cli`, `internal/diagnose`: Microsoft's "Device group is full"
  refusal (the account has its maximum of Store devices) is its own licence
  state `device_limit` / error `ERR_LICENSE_DEVICE_LIMIT` instead of
  `not_entitled`, so the launcher can tell the player to remove an old device.
  Test in `entitlements_windows_test.go`.
- 2026-12-20 `internal/nativeinstall/account_selection.go`,
  `internal/cli/cmd_account.go`: several saved accounts, as on Linux. Every
  account that signed in keeps a protected copy of its selection (account id,
  browser refresh token, gamertag; no content keys) in `saved-accounts/`.
  `account status`/`login` list them under `accounts`; new command
  `account switch <gamertag>` selects one again without a picker; sign-out
  forgets only the current account's copy. Tests in
  `account_selection_windows_test.go` and `cmd_account_test.go`.

## Windows skin packs and instance isolation

For a native GDK release, [`GetContentRoots`](internal/mcservice/versions.go)
resolves the user data base to `%APPDATA%\Minecraft Bedrock` by default or
`<Instances>\<instance>\Minecraft Bedrock` with data isolation enabled.
Preview uses `Minecraft Bedrock Preview`. Resolve the active base before
checking for duplicate packs.

- Shared user packs live under `<base>\Users\Shared\games\com.mojang\skin_packs`.
  [`SkinPackDirectories`](internal/contentmgr/service.go) also lists a valid
  player's `games\com.mojang\skin_packs` and any existing legacy `skin_packs`
  under that player's directory. [The listing test](internal/contentmgr/pack_list_test.go)
  covers these paths. A successful listing alone cannot verify game startup.
- The executable's `data\skin_packs` contains game assets. Keep pack imports,
  copies and backups out of this directory. Changing the user data base leaves
  these files in place.

On Windows 1.26.71.1, a personal pack replacing `data\skin_packs\custom`
left all five Dressing Room slots spinning after restart. With the game
closed, back up the full pack outside scanned paths, restore the original
template and keep one intact copy of the personal pack under its own user
folder. Verify the template's manifest header UUID
`aaaaaaaa-7b21-4637-9b63-8ad63622ef01` and empty `skins.json` array
(`"skins": []`). Check the saved character and all five slots on two full
launches of the same instance. The cause of the original overwrite is unknown.

## Build input that is not source

- `internal/leviloader/LeviLauncher.dll` is an empty file (git-ignored, as
  upstream ignores the real one). It stands in for the mod loader DLL that
  upstream embeds; see the `leviloader.go` change above.

## Licence headers

Upstream files carry no per-file header except some, such as
`internal/nativeinstall/install.go` (`SPDX-License-Identifier: GPL-3.0-only`);
that header is kept. The new files carry the same SPDX header.
