# BudsDeck

[![License: MITNC-1.1](https://img.shields.io/badge/License-MITNC--1.1-red.svg)](https://github.com/the-shop/mitnc/blob/v1.1/LICENSE)

BudsDeck is a native Windows desktop app for controlling the **HONOR CHOICE Earbuds X8i** (`VLN-ME00`, product `AXRM`). It talks to the earbuds directly over Bluetooth Classic RFCOMM SPP, so battery level, noise control, Find earbuds, shortcuts and sound modes are available on a PC without HONOR AI Space, an account, or a network connection.

It is written in Go with [MyGo](https://mygo.run/docs) (`github.com/egoist/mygo` v1.0.0-beta.17). The UI is drawn natively by MyGo; there is no browser or webview, and the whole app builds with `CGO_ENABLED=0`. A built-in X8i simulator lets you try every screen without Bluetooth hardware.

![Connect screen](screenshots/01-connect.png)

| Home | Find earbuds |
|---|---|
| ![Home](screenshots/02-home.png) | ![Find earbuds](screenshots/04-find.png) |
| **Shortcuts** | **Settings** |
| ![Shortcuts](screenshots/07-shortcuts-tap.png) | ![Settings](screenshots/09-settings.png) |

More screenshots, including dark mode, ringing states and the expanded device list, are in [`screenshots/`](screenshots).

## What the app does

- **Connect**: lists paired devices reported by Windows, putting the X8i first. Other paired devices stay collapsed unless you expand them. If Windows already marks the X8i as connected when the app launches, BudsDeck opens it straight away and lands on Home instead of waiting for a Connect click.
- **Home**: shows left/right/case battery (an unreported slot is shown as “Not reporting”, never as `0%`), noise mode (Noise cancelling, Off, Awareness), ANC depth (Intelligent, Cozy, Moderate, Ultra), spatial audio, and a connection-details strip.
- **Find earbuds**: rings the left and right earbud independently, with an animation while ringing and a note explaining that ringing only works nearby while connected.
- **Shortcuts**: edits double-tap and triple-tap actions for each earbud, plus the press-and-hold action and which noise modes the hold gesture cycles through. Fixed call controls are read-only.
- **Settings**: switches for Spatial surround sound, Dynamic bass, Game mode and Adaptive ANC, with mutual-exclusion rules applied; a Dual connection switch; and a “How modes combine” summary. The combos follow the X8i rules: Spatial, Dynamic bass and Adaptive ANC are mutually exclusive, while Game mode can run alongside any of them.
- **Demo**: an in-memory X8i that speaks the same protocol as the real earbuds, so the whole app can be explored and tested without pairing anything.

## How it works

### Discovery and transport

On Windows, discovery enumerates paired Classic Bluetooth devices with `BluetoothFindFirstDevice` (`bthprops.cpl`) and matches the X8i by name (`X8i`, `VLN-ME00`). No inquiry scan is started, so scanning does not wake nearby devices.

Live communication uses RFCOMM SPP (UUID `00001101-0000-1000-8000-00805f9b34fb`) through a WinRT `StreamSocket`, reached with a vendored copy of `winrt-go` and `go-ole`. The earbuds close the SPP channel after an exchange, so every request opens a fresh connection and closes it when the reply is complete. The same `transport.Runtime` interface drives the real Windows transport and the demo simulator.

### Protocol and safety checks

Frames use the HONOR/Huawei MBB format: a `5A` start byte, length, control byte, operation bytes, a CRC-16/XMODEM checksum and a TLV payload. Encoding, decoding, CRCs, TLV lengths and value widths are all checked, and the streaming decoder handles partial reads while rejecting bad start bytes, control bytes and checksums.

Only a closed allowlist of 11 operations can be sent: battery read, property read/write, noise read/write, find read/write, hold-cycle read/write, and dual-connection read/write. The guard rejects everything else before encoding. In particular, firmware update services, device logs, the temperature service, factory reset, connection-legality commands, unpairing and EQ commands cannot be sent by the app, by the demo transport, or by tests.

The `internal/profile` package holds the device facts separately from I/O: property addresses, allowed values, the switch conflict table, gesture options, hold-cycle mappings and X8i name matching.

### Writes are confirmed by reading back

A write is never treated as successful just because it was sent. The client validates the request, sends it, reads an optional acknowledgement, and then polls the device state until it reports the requested value (`ConfirmAttempts = 7`, 120 ms apart). Only that read-back updates the confirmed state.

This matters because property writes on the real earbuds take roughly 0.5–1.0 seconds to apply: an immediate read can still return the old value. If the confirmation attempts run out, the app shows a banner and keeps the previously confirmed value on screen. While an operation is in flight, the control shows a pending state and duplicate clicks are ignored.

### Keeping state in sync

`internal/app` owns the controller state and the signals the UI binds to. A quiet refresh runs every 25 seconds while connected and idle. If a link failure is detected, controls pause, the app enters a reconnecting state and retries with growing delays (2, 4, 8, 15, then 30 seconds). On success it re-reads the full device state, because some settings (notably Game mode) reset on the earbuds when Bluetooth disconnects.

Auto-connect is armed at launch. A scan opens the first supported earbud entry that Windows marks as connected. Choosing “Change device” clears that flag for the rest of the run, so later scans stay on the device list until you pick a device explicitly. A failed automatic attempt keeps the device list and shows the normal connection error, so Connect can be used as a retry.

### Demo mode

The demo transport implements the protocol at the byte/frame level rather than mocking the client. It parses real requests, applies the same property and conflict rules, and answers with protocol frames, so the demo and live modes share the client, validation, read-back and controller paths.

## How this app was built

The project started from a practical question: the earbuds work as normal Bluetooth audio devices, but most of their settings live in the HONOR AI Space phone app. The goal was an independent Windows companion that speaks the same control protocol without an account or cloud service.

1. **Protocol research.** The SPP service, MBB frame layout, CRC and TLV encoding were worked out from public protocol notes and from read-only probes sent to a physically paired X8i from a Windows PC. Those probes established the battery, noise, switch, gesture, hold-cycle, find and dual-connection reads.
2. **Live checks.** Game mode toggling and Find ring start/stop were tested against the physical earbuds, confirmed by read-back and restored. This exposed two details that shaped the client: each request needs a fresh SPP conversation, and writes apply asynchronously, so polling read-back is required.
3. **Layered implementation.** The code was built bottom-up: protocol codec and guard, device profile rules, domain state, client conversation layer, transport interface with a demo simulator, Windows WinRT transport, content strings, controller and finally the UI. Each layer has its own tests.
4. **Native UI.** The interface was built with MyGo native views and checked with headless renders and layout regression tests. The typeface is Inter Variable; all icons and illustrations are original SVGs made for this project. The visual style settled on flat cards, hairline borders and plain status text rather than decorative badges, glows or shadows.
5. **Packaging.** `go tool mygo build .` produces `BudsDeck.exe` and an installer. The final checks are `go test ./...`, `go vet ./...`, `CGO_ENABLED=0 go build ./...` and `go tool mygo vet .`.

## Live verification status

These results were obtained against a physical X8i from Windows using the WinRT transport:

| Area | Status |
|---|---|
| Full state read (battery, noise, four switches, dual, five shortcuts, hold cycle, find state) | Verified |
| Game mode toggle | Verified: write, acknowledgement, read-back, restore |
| Find ring start/stop, left and right | Verified via read-back |
| Noise mode and depth writes | Implemented and simulator-tested; not yet verified on hardware |
| Spatial, Dynamic bass, Adaptive ANC writes | Implemented and simulator-tested; not yet verified on hardware |
| Hold-cycle changes, gesture edits, dual-connection writes | Implemented and simulator-tested; not yet verified on hardware |
| Reconnect after a real RFCOMM drop | Covered by controller tests; not yet induced on hardware |

During testing, the earbuds occasionally stopped accepting RFCOMM connections while asleep or in use; the packaged app handled this by staying on the Connect screen with a clear error banner.

## Project layout

```
cmd/budsdeck/              Application entry point and window setup
internal/
  protocol/                MBB frames, CRC, TLV, allowlist guard, message codecs
  profile/                 X8i facts, property maps, mutex table, gesture/hold rules
  earbuds/                 Confirmed state types and validation
  client/                  High-level requests with validation and read-back
  transport/               Link/Transport/Runtime interfaces and device helpers
    demo/                  Protocol-level X8i simulator
    winrt/                 Windows RFCOMM SPP transport and device discovery
  content/                 All user-facing copy and error descriptions
  app/                     Controller signals, actions, polling, reconnect, auto-connect
  ui/
    theme/                 Inter Variable, weights, light and dark palettes
    icons/                 Original 24x24 SVG line icons
    art/                   Original SVG illustrations, logo and app icon
    components/            Cards, buttons, toggle, tabs, option tiles, info notes
    banners/               Shared inline notice slot
    shell/                 Sidebar, top bar and page frame
    screens/               Connect, Home, Find, Shortcuts, Settings
    flow/                  Window root, keyboard shortcuts, boot routing, UI tests
third_party/winrt-go/      Vendored MIT WinRT projection for StreamSocket
resources/icon.png         Application icon rendered from the SVG source
screenshots/               Rendered demo screenshots
typography.md              Typography source specification
THIRD_PARTY_NOTICES.md     Licenses of bundled third-party components
.github/
  workflows/ci.yml         Format, test, vet and package builds on pushes and pull requests
  workflows/build.yml      Reusable matrix build for Windows, Linux and macOS packages
  workflows/release.yml    Tag-driven release publishing with checksums
  release-notes.md         Notes attached to published GitHub releases
```

## Running, testing and building

Requirements:

- Go 1.27 or newer. `go.mod` pins `go 1.27.3`; Go's toolchain support downloads it automatically if needed.
- No C toolchain; the module builds with `CGO_ENABLED=0`.
- For live earbud control: Windows 10 or 11, with the X8i paired in Windows Bluetooth settings. Tests, demos and builds work on any platform Go supports.

```sh
go tool mygo dev      # run the native app with live rebuild
go tool mygo build    # package for the current machine
go tool mygo build -platform "windows/amd64,windows/arm64,linux/amd64,linux/arm64"   # cross-package desktop targets
go test ./...         # unit, protocol, controller and headless UI tests
go vet ./...          # standard vet
go tool mygo vet .    # MyGo native UI checks
CGO_ENABLED=0 go build ./...
```

The packaged build writes `build/windows-amd64/BudsDeck.exe` (about 13 MB) and `build/windows-amd64/budsdeck-setup-0.1.0-amd64.exe` (about 4.6 MB) on Windows. Other targets write to `build/<os>-<arch>/`; for example Linux gets an executable, archive, `.deb`, `.rpm` and `PKGBUILD`, macOS gets a `.app` bundle and `.dmg`, and `windows/arm64` gets an ARM64 installer.

### GitHub Actions and releases

Three workflows in `.github/workflows` build and publish the app:

- **CI** (`ci.yml`) runs on pushes to `main`, pull requests and manual dispatches. A test job checks formatting, runs `go test ./... -count=1`, `go vet ./...`, `go tool mygo vet .` and a cgo-free build. A build job calls the reusable workflow and uploads the installers as run artifacts.
- **Build bundles** (`build.yml`) is the shared build matrix:
  - Windows: `windows/amd64` and `windows/arm64` installers, built on Ubuntu with NSIS.
  - Linux: `linux/amd64` and `linux/arm64` archives, Debian and RPM packages, built on Ubuntu.
  - macOS: one `darwin/universal` disk image for Apple Silicon and Intel, built on a macOS runner.
- **Release** (`release.yml`) runs when a tag matching `v*` is pushed. It checks that the tag equals `v` plus the `version` in `mygo.json`, runs the same build matrix, generates `SHA256SUMS`, and publishes a GitHub Release with every installer, package and disk image.

To publish a release, bump `version` in `mygo.json`, commit, then push a matching tag:

```sh
git tag v0.1.0
git push origin v0.1.0
```

Release builds are unsigned: macOS apps are ad-hoc signed (Gatekeeper may block them on other Macs) and Windows executables have no Authenticode signature (SmartScreen may warn). Signing can be added later with repository secrets and the MyGo signing options. Live Bluetooth control is Windows-only; the Linux and macOS builds carry every screen and the built-in X8i demo.

### Using live earbuds

1. Pair the earbuds once in **Windows Settings → Bluetooth & devices**.
2. Close **HONOR AI Space** if it is running; only one app can hold the SPP channel at a time.
3. Start BudsDeck. If Windows already reports the X8i as connected, the app opens it automatically; otherwise press **Connect** on the X8i row.
4. If the connection cannot open (earbuds asleep, out of range, or another app holding SPP), the app stays on Connect with a specific error banner.

### Live verification harness

The live test is opt-in and reads the Bluetooth address from an environment variable; no address is stored in the repository.

```powershell
$env:BUDSDECK_LIVE_ADDR = "12:34:56:78:9A:BC"   # replace with your paired X8i address
go test -tags "windows live" ./internal/client -run TestLiveReadAndVerify -v
```

The harness performs a full read, toggles Game mode and restores it by read-back, and starts/stops the left Find ring. See [`internal/client/live_test.go`](internal/client/live_test.go).

## Testing

```sh
go test ./...
go vet ./...
go tool mygo vet .
CGO_ENABLED=0 go build ./...
```

The test suite covers:

- **Protocol**: golden frames for every message type, malformed frame and TLV cases, CRC and streaming decoder edge cases, and the outgoing command allowlist.
- **Profile**: property maps, conflict rules, gesture option sets, hold-cycle validation and name matching.
- **Demo simulator**: drives the real protocol codecs and rejects invalid writes.
- **Client**: successful writes, no-op writes, rejections, missing acknowledgements, read-back confirmation and failure, malformed replies, link failures, and validation before dialling.
- **Controller**: demo flows, conflict refusal before traffic, pending states and cancellation, link loss, reconnect and state refresh, quiet polling rules, and all auto-connect cases.
- **UI components and headless flows**: interactive controls, every screen, keyboard shortcuts, banners, dark theme, layout fit at the default window size, and MyGo's untracked-read checks.

Opt-in screenshot renders:

```powershell
$env:BUDSDECK_PROBE = "1"
go test ./internal/ui/flow -run TestProbe -v    # regenerates screenshots/01…10
$env:BUDSDECK_WRITE_ICON = "1"
go test ./internal/ui/art -run TestWriteAppIcon -v   # regenerates resources/icon.png
```

## Design notes

- **Typography**: Inter Variable only, weights 400 and 420–680, no italics, tabular numerals for changing values, negative tracking on headings, and positive tracking on small uppercase labels, following [`typography.md`](typography.md).
- **Flat surfaces**: cards use hairline borders and 12–14 px corners; buttons use 8 px corners. Status appears as a dot with plain text, and mutually exclusive choices use a segmented control. There are no decorative badges, gradient glows or drop shadows.
- **Original artwork**: every illustration, icon, logo and the app icon is an SVG authored for this repository. No HONOR artwork or logos are redistributed.
- **Content**: user-facing strings live in `internal/content`, and content tests fail if any option, switch, gesture, hold mode or error case is missing copy.
- **Small files**: screens are split into focused packages and reusable pieces live in `internal/ui/components`.

## Scope and limitations

BudsDeck controls settings only; audio still plays through normal Windows Bluetooth. By design it does not update firmware, reset the earbuds, unpair devices, send connection-legality commands, expose logs or temperature services, or provide a custom EQ. The app is a third-party project and is not affiliated with HONOR.

## License

BudsDeck's own code and original SVG artwork are licensed under the
[MIT + No Capture License 1.1 (MITNC-1.1)](https://github.com/the-shop/mitnc),
the full text of which is in [`LICENSE`](LICENSE). It is a source-available
license, not OSI-approved open source: it grants MIT-style rights to use, copy,
modify, distribute and sell the work to everyone except the Excluded Parties
defined in Section 2(a) (entities that train on public work while restricting
public research or VIP-gating frontier models). GitHub classifies it as
"Other". Commercial use, forks and redistribution are free for everyone who is
not an Excluded Party.

Bundled and dependency components keep their own licenses; see
[`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md).

## Credits and licenses

- **BudsDeck** code and original SVG artwork: [MITNC-1.1](LICENSE), Copyright (c) 2026 BudsDeck contributors.
- **MyGo** (`github.com/egoist/mygo`, MIT): native UI, windowing and packaging.
- **winrt-go** (`third_party/winrt-go`, MIT © 2022 SALTO SYSTEMS, S.L.): WinRT projection used for Windows `StreamSocket` RFCOMM; vendored with its license.
- **go-ole** (MIT): COM/WinRT interop.
- **Inter Variable** (`internal/ui/theme/fonts/InterVariable.ttf`, SIL Open Font License 1.1, with `OFL.txt`): the single UI typeface.
- Protocol details were cross-checked against public protocol notes and frames captured from a paired X8i; no code from other companion projects was copied.
