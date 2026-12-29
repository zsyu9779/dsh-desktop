<p align="center">
  <img src="./assets/hero.jpg" alt="DeepSeek Harness Desktop native app window on the official website visual system" width="100%">
</p>

# DeepSeek Harness Desktop

> An **Electron-free** desktop shell for [DeepSeek Harness](https://github.com/deepseek-ai/deepseek-harness): a native, Codex-style desktop app built with [Wails](https://wails.io) (Go) + the system's native WebView, wrapping the official `@deepseek-ai/dsh` Web UI.

**The same functionality, an order of magnitude smaller.** ~9MB on disk, no bundled Chromium, no upstream fork, no vaporware.

> ⚠️ This is a community project with no affiliation with DeepSeek / DeepSeek AI. DeepSeek Harness itself is still in developer preview (v0.1) and its interfaces may change at any time.

<p align="center">
  <img src="./assets/screenshot.png" alt="DeepSeek Harness Desktop main window" width="100%">
</p>

## Why this one

Most DeepSeek Harness desktop shells are built on **Electron**. This project takes a different path:

| | Typical Electron shell | This project |
|---|---|---|
| Stack | Electron (bundles Chromium + Node) | Wails (Go) + system native WebView |
| App size | ~100MB+ | **~9MB** |
| Runtime | Carries a full Chromium baseline of memory/processes | Reuses the system WebView (macOS `WKWebView` / Windows `WebView2`) |
| Upstream | Forks source + patches + pins a submodule | **Runs the official npm package**; upgrade = one version string |
| Roadmap | Homepage full of "coming soon" | Only promises what works after install |

## How it works

- On launch, uses `npm exec` to bootstrap `pnpm@11.28.5` (with a hoisted, npm-like `node_modules` layout) and starts `@deepseek-ai/dsh@0.4.0-rc.1 web --no-open` on a managed port (prefers `3080`, falls back to a random port if taken)
- The DSH 0.4 web profile enables product telemetry by default; this app sets `DSH_TELEMETRY_MODE=DISABLED` unless you explicitly choose a mode (`FEEDBACK`, `PRODUCT`, or `FEEDBACK,PRODUCT`). On first launch DSH silently migrates the v2 workspace/schedule storages to v3 (not reversible to 0.3); the app backs up the originals to `$DSH_HOME/backups/pre-0.4.0/` first.
- Polls the local Web UI until ready, then redirects the window to that address
- Cleans up the entire process tree on exit (npm → pnpm → node → dsh); if the service exits unexpectedly, shows a native dialog and quits

All sessions, models, plugins, and settings are provided by upstream DeepSeek Harness — this project does not modify or re-implement its UI.

![DeepSeek Harness Desktop architecture: native window, managed launcher, and the official DSH Web UI](./assets/architecture.svg)

## Features

- Native window / Dock icon / app menu
- Launch splash: status, retry, open in browser, view logs
- LAN phone remote: scan a QR code on the same Wi-Fi to control the current DeepSeek Harness from a mobile browser
- Preinstalled plugins: ships open-editor, diff-review, account-login, webview-compat and webview-links into the DSH profile at launch, version-tracked and upgradeable; the file-changes, subagent-max and agent-preset-compat plugins an earlier release installed are removed on upgrade
- **One-click app auto-update**: a persistent "Check for updates" control in the bottom-right corner; one click downloads the newest GitHub Release, replaces the app and relaunches it (log: `~/.dsh-desktop/logs/update.log`)
- Logs to `~/.dsh-desktop/logs/dsh.log`

## Phone remote (LAN)

Connect the computer and phone to the same trusted Wi-Fi, click **Enable** in the launch panel, and scan the QR code to open the current DeepSeek Harness on the phone. No account or cloud relay is required; tasks, sessions, and files remain on the computer.

<p align="center">
  <img src="./assets/remote-control.png" alt="DeepSeek Harness Desktop LAN phone remote pairing by QR code" width="82%">
</p>

- Pairs a Device through a QR code containing a one-time code, then stores a Device credential in an HttpOnly cookie
- Regenerating the pairing code only replaces an unused code; revoke an already paired Device from the Device list
- Disabling phone remote stops the LAN proxy and clears the pending pairing code while retaining paired Device records

> The current release uses self-signed HTTPS on a **trusted LAN** and displays the certificate fingerprint for verification. It is not public-internet remote access; do not expose it directly to the internet.

## Download / Install

Get the installer for your platform from [Releases](https://github.com/zsyu9779/dsh-desktop/releases):

- **macOS**: `dsh-desktop-darwin-universal.dmg` (universal, Intel + Apple Silicon)
- **Windows**: `dsh-desktop.exe` (portable, amd64)
- **Linux**: `dsh-desktop-linux-amd64.tar.gz`

> macOS packages have been signed with a Developer ID certificate and notarized since v0.1.9; if Gatekeeper still blocks the app, right-click it and choose "Open" to allow it, or run
> `xattr -d com.apple.quarantine "/Applications/dsh-desktop.app"`.

## App auto-update

The app itself (not the bundled DSH runtime) updates from GitHub Releases. Once the DSH UI is ready, a compact **Check for updates** pill sits in the bottom-right corner; a silent check also runs on every launch.

- **Check**: resolves the newest tag from the redirect of `https://github.com/zsyu9779/dsh-desktop/releases/latest` (no GitHub API, so the unauthenticated 60 req/hour rate limit does not apply) and compares it with the built-in `appVersion` using semver.
- **Download**: picks the artifact for the current platform — macOS `dsh-desktop-darwin-universal.zip`, Windows `dsh-desktop.exe`, Linux `dsh-desktop-linux-amd64.tar.gz` — and verifies the transfer length.
- **Install**: on macOS the downloaded bundle is verified with `codesign --verify --deep --strict`, then a detached helper process replaces `.app` after the app exits (rolling back to the previous bundle on failure) and reopens it. Windows and Linux use the same exit-then-replace-then-relaunch pattern.
- **On failure**: the current version is kept, the button shows a retryable error state, and details go to `~/.dsh-desktop/logs/update.log`.

Limitations: macOS requires running from a writable `.app` (updating while running from a DMG is refused); release assets must use the pinned file names; prerelease versions are not considered.

> Auto-update relies on the pinned release asset names. When releasing, bump both `wails.json` (`info.productVersion`) and the `appVersion` constant in `update_app.go`; `go test -run TestAppVersionMatchesWailsJSON` fails when the pair drifts.

## Requirements

- Go 1.23+
- Node.js 24.22.3+ (24.x) or 26.13.1+ (Node.js 25.x is not supported; upstream DSH 0.3.0 declares `^24.22.3 || >=26.13.1`)
- Wails v2: `go install github.com/wailsapp/wails/v2/cmd/wails@latest`

## Build

```bash
wails build
# output at build/bin/dsh-desktop.app
```

## Develop

```bash
wails dev
```

## Release

Push a `v*` tag to trigger GitHub Actions to build and publish macOS / Windows / Linux installers to Releases:

```bash
git tag v0.1.7
git push origin v0.1.7
```

For an app release, bump both `wails.json` (`info.productVersion`) and the `appVersion` constant in `update_app.go` (`TestAppVersionMatchesWailsJSON` enforces the pair), and make sure the Release carries the three pinned asset names — otherwise auto-update fails on that platform.

## Configuration (environment variables)

| Variable | Purpose |
| --- | --- |
| `DSH_COMMAND` | Override the launch command, e.g. `DSH_COMMAND="pnpm dsh"` or a local source path |
| `DSH_WORKSPACE` | dsh working directory (defaults to the home directory) |
| `DSH_HOME` | Passed through to dsh; controls where profiles are stored |
| `DSH_TELEMETRY_MODE` | Defaults to `DISABLED` when unset; an explicit `FEEDBACK` / `PRODUCT` / `FEEDBACK,PRODUCT` value is respected |

## Updating the DeepSeek Harness version

Edit the `dshPackage` constant in `dsh.go`, then follow the version-adaptation checklist in `AGENTS.md`: diff the upstream HTTP auth and Fetch Metadata surface, add real WKWebView header regression tests, require the HTML readiness probe, and run a native WebView smoke test of the packaged app (session list, composer, model selector). See `agent_context.md` §13.

## Clear boundaries

- **Not** an official DeepSeek product, and doesn't pretend to be.
- **Not** a fork or patched DeepSeek Harness — it runs the official npm package and follows upstream releases.
- Phone remote currently supports trusted-LAN access only; there is no public relay, account sync, or push notification service.
- **No** "coming soon" feature list. Everything written in this README works right after install.

## License

[MIT](./LICENSE). DeepSeek Harness itself is MIT licensed.
