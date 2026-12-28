BudsDeck is a native desktop companion for the HONOR CHOICE Earbuds X8i, built with Go and MyGo.

## Downloads

| Platform | Devices | Files |
|---|---|---|
| Windows | x64, Windows on ARM | `budsdeck-setup-*-amd64.exe`, `budsdeck-setup-*-arm64.exe` |
| macOS | Apple Silicon and Intel (universal) | `budsdeck-*.dmg` |
| Linux | x64, ARM64 | `.tar.gz` with `install.sh`, `.deb`, `.rpm` |

Verify downloads against `SHA256SUMS`.

## Before you install

- **Live earbud control is Windows-only.** The Windows build talks to paired X8i earbuds over Bluetooth RFCOMM SPP. The Linux and macOS builds include every screen and the built-in X8i demo, but cannot open a live Bluetooth session yet.
- **Windows:** close HONOR AI Space before connecting; only one app can hold the SPP channel at a time.
- **Unsigned builds:** no code-signing certificates are configured for the release workflow, so Windows SmartScreen and macOS Gatekeeper may show a warning. On macOS, Control-click the app and choose Open, or clear the quarantine flag after copying it to Applications.
- **License:** BudsDeck code and original artwork are under MITNC-1.1 (see `LICENSE`); bundled third-party components keep their own licenses (see `THIRD_PARTY_NOTICES.md`).
