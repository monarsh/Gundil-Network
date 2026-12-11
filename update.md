# Release Notes (pre-releases)

Versioning follows [Semantic Versioning](https://semver.org): MAJOR.MINOR.PATCH.

From v0.2.13, every change is a pre-release (`X.Y.Z-rc.N`). Production notes are in `releases.md`.

## v0.2.13-rc.2 — 2026-12-11
- Fix (CI): The Windows build failed because the runner no longer has `unzip`. CI now uses the Windows `tar` to extract Wintun.
- Includes all changes of v0.2.13-rc.1. CI did not publish rc.1 because of this failure.

## v0.2.13-rc.1 — 2026-12-11
- Change: New release process. Every change is now a tagged pre-release (`vX.Y.Z-rc.N`) on GitHub.
- Change: Production releases sum up their pre-releases. Their notes are in `releases.md`.
- Change: Debian packages use `~` for pre-releases (for example `0.2.13~rc.1`), so updates install in the correct order.
- No change to the app or the core.

## v0.2.12 — 2026-12-07
- Fix: Closing an old peer connection could take up to 2 minutes, and it locked the engine during that time.
  - Offers and answers waited, so peers connected late or not at all. One answer arrived 75 s late.
  - Turning the VPN off took 62 s on Android. On Linux, systemd killed the service after 10 s.
  - Connections now close in the background.
- Fix: Offers and answers go out about 6 s faster. After the first public address is found, the app waits 1.5 s for more, not the full 8 s.

## v0.2.11 — 2026-12-07
- Fix (Linux): The systemd service now always restarts, after 2 s. Before, it restarted only after a crash, and systemd stopped trying after 5 quick failures.

## v0.2.10 — 2026-12-07
- Fix (Android): The VPN now runs as a foreground service with a "Gundil Network" notification. Android is less likely to stop it in the background.
- Change (Android): Log lines now show the date and time.
- Change: The log now says why the engine stopped or started: "stop requested", "start requested", "settings changed, restarting", "VPN permission revoked", or "VPN service destroyed".

## v0.2.9 — 2026-12-07
- Fix: Peers showed "connected" but ping failed, mostly in one direction (seen on Android and Debian).
  - Cause: every Nostr relay delivers the same offer. A copy that came while the first answer was still being made started a second connection. The device then sent its packets on the second connection, which the other peer had dropped.
  - Now each offer gets one answer only. A duplicate answer is ignored without an error.
- Install this version on all devices.

## v0.2.8 — 2026-12-07
- New: Headless Linux x86_64 release, for servers with no GUI.
  - `Gundil-Network-<ver>-linux-x86_64-headless.tar.gz`: any distro. Extract it, then run `sudo ./install.sh`. It installs to `/opt/gundil` and adds a systemd service.
  - `Gundil-Network-<ver>-headless-amd64.deb`: Debian and Ubuntu. Package name `gundil-headless`. It replaces the full `gundil` package.
- New: `gundild` command-line control: `status`, `join <key> [name]`, `up`, `down`, `newkey`, `set name|key|subnets|accept-routes`, `config`, `logs [-f]`, `version`, `help`.
- Change: The full deb now also links `/usr/bin/gundild`.

## v0.2.7 — 2026-12-07
- Change: The app name is now "Gundil Network" everywhere.
  - Android: the launcher label was "Gundil".
  - Windows: the file description and product name of the app were "gundil".
  - The "service is not running" message now says "Gundil Network service".
- The Windows service ID stays `Gundil`, so updates replace the old service.

## v0.2.6 — 2026-12-07
- Change: New logo and app icon. A bold white "G" made of linked peer nodes, with a glowing gold hub, on a violet-to-cyan tile.
  - Updated on all platforms: Android (adaptive and classic icons), Windows (app and installer), Linux (all sizes and SVG), and inside the app.
  - The app color now matches the logo (indigo).
- Source: `packaging/icons/gen.py` makes the SVGs, `packaging/icons/render.js` renders them to PNG.

## v0.2.5 — 2026-12-07
- Fix: Peers could fail to connect and retry forever. The offer timer now starts when the offer is sent and restarts when the answer comes. The timeout is now 45 s.
- Fix: ICE gathering now waits at most 8 s (was 15 s), so offers and answers go out faster.
- Fix: The Open Relay TURN server is dead. The default TURN server is now `freestun.net` (user `free`). Old configs change automatically.
- Fix: "Use subnets from other peers" is now on by default. Old configs change once, so Android can reach the subnets behind a Linux router.
- Fix: The network key field no longer auto-capitalizes or auto-corrects. Keys are case-sensitive.
- New: Network code (example `A1B2-C3D4`) in the header and in Settings. All devices must show the same code.
- New: Logs tab with copy and clear. Logs show offers, answers, candidate counts, state changes and the connection path.
- New: Core API `GET /api/logs` and `POST /api/logs/clear`. Status has a new `network` field.

## v0.2.4 — 2026-12-07
- New: Logo and app icon. The logo shows a mesh of peers around a gold core on a navy-to-teal tile.
  - Android: adaptive launcher icon (Android 8+) and a classic icon (Android 7 car units).
  - Windows: new app and installer icon. Linux: icons in all common sizes plus SVG, and a window icon.
  - The app shows the logo on the setup screen, the side bar and the service screen. The app color now matches the logo.
- Source art: `packaging/icons/gundil.svg`.

## v0.2.3 — 2026-12-07
- Change: All release files now start with `Gundil-Network-`. Examples: `Gundil-Network-0.2.3-x86_64.AppImage`, `Gundil-Network-0.2.3-amd64.deb`, `Gundil-Network-0.2.3-Setup.exe`, `Gundil-Network-0.2.3-android-universal.apk`.
- The Debian package name (`gundil`) and the install paths do not change.

## v0.2.2 — 2026-12-07
- Fix: Android build failed in CI. The release signing code in `build.gradle.kts` now loads `key.properties` outside the `android {}` block.

## v0.2.1 — 2026-12-07
- Fix: CI `go vet` failed on `core/mobile`. The Android-only TUN call now lives in `tun_android.go`, with a stub for other systems.

## v0.2.0 — 2026-12-07
- New: Go core (`core/`) for a serverless peer-to-peer mesh VPN.
  - Peer discovery and signaling on free public Nostr relays (encrypted, ephemeral events).
  - WebRTC (pion) connections with free public STUN and the Open Relay TURN fallback.
  - Overlay network `100.96.0.0/16` with a stable address for each device.
  - Peer-to-peer traffic, and routes to subnets that other peers share.
  - Subnet router on Linux (IP forwarding and iptables MASQUERADE). You can add many subnets.
  - Desktop daemon `gundild` with a local JSON API on `127.0.0.1:41641`. Windows service support.
  - Android binding (gomobile, Android 7.0 / API 24 and newer).
- New: Flutter app (`app/`) for Linux, Windows and Android. Screens: Setup, Peers, Subnets, Settings.
- New: Packages: AppImage, `.deb` (Debian, Ubuntu, Linux Mint), Windows installer and portable zip, Android universal and per-ABI APKs.
- New: CI on GitHub-hosted runners. It builds every package and creates the GitHub Release.

## v0.1.0 — 2026-12-07
- Initial repository setup.
- Added `update.md` (release notes) and `handover.md` (session handover).
