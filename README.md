# Gundil Network

Serverless peer-to-peer mesh VPN. It works like Tailscale, but it has no coordination server.

- **Discovery:** free public Nostr relays. All signaling is encrypted with the network key.
- **NAT traversal:** WebRTC ICE with free public STUN servers.
- **Fallback:** free public TURN relay (freestun.net). You can add your own TURN server.
- **Peers talk to peers** on overlay addresses `100.96.x.y`.
- **Subnet router:** a Linux peer can share one or more local subnets. Other peers turn on "Use subnets from other peers".

## Downloads

Get the files from the GitHub Release for each version.

| Platform | File |
|---|---|
| Linux x86_64 (any distro) | `Gundil-Network-<ver>-x86_64.AppImage` |
| Debian, Ubuntu, Linux Mint | `Gundil-Network-<ver>-amd64.deb` |
| Headless Linux x86_64 server (no GUI, any distro) | `Gundil-Network-<ver>-linux-x86_64-headless.tar.gz` |
| Headless Debian, Ubuntu server | `Gundil-Network-<ver>-headless-amd64.deb` |
| Windows 10/11 x64 | `Gundil-Network-<ver>-Setup.exe` (or the portable zip) |
| Android 7+ phone, tablet, car (universal) | `Gundil-Network-<ver>-android-universal.apk` |
| Android, one CPU type | `...-android-arm64-v8a.apk`, `...-armeabi-v7a.apk` (older car units), `...-x86_64.apk` |

## Headless Linux server

1. Install: `sudo apt install ./Gundil-Network-<ver>-headless-amd64.deb`, or extract the tar.gz and run `sudo ./install.sh`.
2. Join: `sudo gundild join <network-key> [device-name]`.
3. Check: `gundild status`. Run `gundild help` for all commands.

## Quick start

1. Install Gundil on each device.
2. On the first device, tap the dice icon to make a network key. Copy the key.
3. On every other device, enter the same key and tap **Join network**.
4. Peers appear in the **Peers** list. Ping a peer's `100.96.x.y` address.

### Share a local subnet (Linux only)

1. On the Linux peer, open **Subnets** and add the CIDR, for example `192.168.1.0/24`.
2. On the other peers, open **Subnets** and turn on **Use subnets from other peers**.

The Linux peer enables IP forwarding and adds an iptables MASQUERADE rule. The `iptables` package must be installed.

## How it works

```
Flutter UI ── HTTP 127.0.0.1:41641 (desktop) / MethodChannel (Android) ──► Go core
Go core: Nostr signaling → WebRTC (pion) ICE: STUN / TURN → DataChannel carries IP packets ↔ TUN
```

- Each device has a Nostr key pair. Its overlay IP comes from a hash of the public key.
- The network key gives a topic ID and an XChaCha20-Poly1305 key. Relays see only encrypted, ephemeral events.
- The peer with the lower public key sends the WebRTC offer. The DataChannel is unordered with no retransmits (like UDP) and is encrypted with DTLS.
- The router sends a packet to the peer that owns the destination IP or the longest matching subnet. It drops packets with a source address the peer does not own.

## Desktop service

- **Linux:** `gundild` runs as root under systemd (`gundild.service`). The `.deb` installs and starts it. The AppImage installs it when you click **Start service**.
- **Windows:** the installer adds the `Gundil` service and `wintun.dll`.
- Config: `/var/lib/gundil/config.json` (Linux), `C:\ProgramData\Gundil\config.json` (Windows).

## Build from source

```bash
cd core && go test ./... && go build -o gundild ./cmd/gundild
```

```bash
cd core && gomobile bind -target=android/arm,android/arm64,android/amd64 -androidapi 24 -ldflags="-checklinkname=0" -o ../app/android/app/libs/gundil.aar ./mobile
```

```bash
cd app && flutter build linux   # or: flutter build windows / flutter build apk
```

CI (`.github/workflows/build.yml`) builds all packages on GitHub-hosted runners and publishes a GitHub Release from `VERSION`.

## Limits

- Free public relays and TURN servers have no uptime promise. Edit the lists in **Settings**.
- Android and Windows cannot share local subnets.
- IPv4 only.
