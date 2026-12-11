# Handover

## Current State
- Version: **v0.2.13-rc.2** (pre-release, file `VERSION`). Last full release before the pre-release rules: v0.2.12.
- Branch: `main`
- Product: Gundil Network, a serverless P2P mesh VPN (Tailscale-like, no server of our own).

## Working Rules (from owner, updated 2026-12-11)
1. Reply in English. Use Simplified Technical English: answer first, then reason, then steps. Max 15 lines. Max 20 words per sentence. Active voice. One word for one meaning. No preamble. Do not repeat the question.
2. Follow semantic versioning.
3. Publish every fix or change as a **pre-release**: set `VERSION` to `X.Y.Z-rc.N`. Every pre-release must have a tag.
   - CI creates the tag `vX.Y.Z-rc.N` and a GitHub pre-release. Notes come from that version's section in `update.md`.
   - Tag pushes are refused (HTTP 403) from the Claude environment, so CI creates the tag.
4. Release a **production** version only when the owner asks. It concludes the earlier pre-releases.
   - Set `VERSION` to `X.Y.Z` and add a `## vX.Y.Z` section to `releases.md` that sums up all its pre-releases. CI publishes it as the latest release.
5. After each fix or change, update this file, then commit and push to `main`. Put the version in the commit message.
6. CI runners: GitHub-hosted, because the repository is public. Use self-hosted runners only if it becomes private.

## Versioning in CI
- `VERSION` must match `X.Y.Z` or `X.Y.Z-rc.N`, or the `version` job fails.
- Build number (Android versionCode) = `(MA*10000+MI*100+PA)*100 + N`. N is the rc number, or 99 for production. So rc builds sort before their production build.
- The Debian package version uses `~` (`0.2.13~rc.1`), so dpkg sorts rc before production.

## Owner Decisions
- Discovery: public Nostr relays. Join: one shared network key.
- Subnet router: Linux only. Android and Windows only use subnets.
- UI: one Flutter app for Linux, Windows and Android.

## Layout
- `core/` Go module `github.com/monarsh/gundil-network/core`
  - `crypto/` key derivation (HKDF), XChaCha20 seal, overlay IP from pubkey.
  - `config/` config JSON, default relays and STUN/TURN list.
  - `signal/` Nostr client, ephemeral kind 21477, tag `t` = network ID.
  - `peer/` pion WebRTC. Non-trickle ICE (full SDP after gathering, 15 s max).
  - `router/` routing table and IPv4 header helpers.
  - `engine/` main logic. Lower pubkey offers. Peers expire after 95 s. Announce every 30 s.
  - `osnet/` Linux (`ip`, `iptables`) and Windows (Wintun, `netsh`) platform.
  - `api/` JSON API, shared by HTTP (desktop) and `mobile.Call` (Android).
  - `cmd/gundild/` desktop daemon, also a Windows service.
  - `mobile/` gomobile binding. Kotlin implements `Platform.establish()`.
- `app/` Flutter app. `lib/backend/` has the desktop (HTTP) and Android (MethodChannel) backends.
  - Android Kotlin: `MainActivity.kt` (VPN consent, channel), `GundilVpnService.kt` (VpnService).
- `packaging/` deb, AppImage, Inno Setup, icons.

## Tests Done (v0.2.0)
- `go test ./...` passes. `flutter test` and `flutter analyze` pass (only info notes).
- Integration over real public Nostr relays: `go test -tags integration -run TestTwoPeers ./engine` passes.
- Real `gundild` with a real TUN, plus the in-process echo peer (`TestEchoPeer`):
  ping peer IP OK, ping remote subnet OK, subnet-router path OK (57/57 replies).
- Linux Flutter build runs and shows peers (checked under Xvfb).
- Not tested here: Android APK build (Maven Central returned 429 here) and Windows build. CI builds both.
- Not tested: TURN fallback (UDP is blocked in the Claude container). Real devices.

## Known Issues / Notes
- gomobile needs `-ldflags=-checklinkname=0` because of `github.com/wlynxg/anet`.
- Android APKs use the debug key unless the repo has these secrets:
  `ANDROID_KEYSTORE_BASE64`, `ANDROID_KEYSTORE_PASSWORD`, `ANDROID_KEY_ALIAS`, `ANDROID_KEY_PASSWORD`.
  With the debug key, a new APK version may need an uninstall first.
- Open Relay TURN is dead (v0.2.5 removed it). Default TURN is `freestun.net` (free/free); it is not tested from here (UDP blocked). Users can edit the list.
- Config has `schema` (now 2). `config.migrate()` updates old files on load. Add a step there for each format change.
- The local API on 127.0.0.1 has no token. It requires the `X-Gundil` header and rejects browser `Origin`.
- Flutter is pinned to 3.50.2 in CI.

## Next Steps
- v0.2.1 fixed the core vet error (`core/mobile/tun_android.go` + `tun_other.go`).
- v0.2.2 fixed the Android Gradle script error (`java.util` inside `android {}`).
- v0.2.2 CI was fully green, and the release had 8 files.
- v0.2.3 renamed all release files to `Gundil-Network-<ver>-...` (scripts in `packaging/` and `build.yml`).
- v0.2.4 added the logo. Master art: `packaging/icons/gundil.svg`. Sizes are PNGs in `packaging/icons/`, Android mipmaps (+ `mipmap-anydpi-v26` adaptive icon), `app/windows/runner/resources/app_icon.ico` (= `packaging/windows/gundil.ico`), `app/assets/logo.png`.
  To change the logo: edit the SVG, render it to 1024 px PNG (Chromium/Playwright), then resize with Pillow.
- v0.2.6 replaced the logo (owner said the old one was ugly): white mesh "G" with gold hub on a violet→cyan tile.
  Regenerate: in a temp dir run `python3 packaging/icons/gen.py` (writes gundil.svg, fg.svg, bg.svg), then `node render.js gundil fg bg`.
  fg/bg are the Android adaptive layers (fg is scaled to 0.86 to stay in the safe zone). App seed color is 0xFF4F46E5.
- v0.2.13-rc.2: Windows CI extracts Wintun with `C:\Windows\System32\tar.exe` (the runner lost `unzip`). rc.1 failed in CI and has no tag.
- v0.2.13-rc.1: new release process (pre-releases with tags, `releases.md` for production). No app code change.
- v0.2.12: `peer.Conn.Close` is async (pion `pc.Close` blocked up to 2 min, likely on the dead TURN allocation, while the engine held `e.mu`). `gather` returns 1.5 s after the first srflx candidate. The journal showed systemd stops were package upgrades, not crashes.
- v0.2.11: `gundild.service` uses Restart=always, RestartSec=2, StartLimitIntervalSec=0. User reported frequent systemd stops on Debian; cause unknown, journal requested.
- v0.2.10: Android VpnService is a foreground service (type specialUse, notification channel `vpn`). `mobile.Log(msg)` lets Kotlin write to the core log. `mobile.Init` restores log timestamps (gomobile strips them). The service logs start/stop reasons. Open item: Android engine stopped often in user logs; the cause is not known yet; the new log lines must show it.
- v0.2.9: fixed duplicate-offer race in `engine.handleOffer` (dedupe by session, also while gathering) and `peer.SetAnswer` ignores answers when not in have-local-offer. Symptom was connected peers with one-way traffic. Open item: logs show `relay=0`, so the freestun TURN server gives no relay candidates; symmetric NAT pairs cannot connect.
- v0.2.8: headless Linux release. `packaging/linux/build-headless.sh <ver> <gundild> <out>` makes the tar.gz and the `gundil-headless` deb (Conflicts/Replaces `gundil`). `core/cmd/gundild/cli.go` adds CLI commands; it calls the local API (`GUNDIL_API` overrides the address). CI release now has 10 assets.
- v0.2.7: the shown app name is "Gundil Network" on all platforms (AndroidManifest label, Windows Runner.rc). Keep internal IDs (`gundil` package, `gundil.exe`, service `Gundil`).
- v0.2.5: owner reported Android and Debian cannot ping, and Android cannot reach the Debian subnet. Changes:
  offer timer starts after send and resets on answer (`engine.go`, offerTimeout 45 s); gather max 8 s (`peer.go`);
  TURN openrelay -> freestun.net; AcceptRoutes default true + migration; key field without autocorrect;
  network code (`crypto.Fingerprint`) in header and Settings; Logs tab (`core/logbuf`, `GET /api/logs`, `logs_screen.dart`).
  Root cause is not confirmed. Next: ask the owner for the Logs tab text from both devices, the network codes, and the peer state/path.
- Flutter is not installed in a fresh container. CI runs `flutter analyze` and `flutter test`.
- Owner tests on real devices: Linux, Windows, Android phone, tablet, Android 7 car unit.
- Ideas: trickle ICE for faster connects, Android foreground notification, IPv6, DNS names for peers.
