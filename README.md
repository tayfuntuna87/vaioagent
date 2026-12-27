# Vaio Agent • v1.1.0 — by Tayfun Tuna

A lightweight native **Win32 & Linux X11 desktop AI agent** powered by the **OpenCode Go** API — built specifically for low-spec hardware like the **Sony Vaio P** (Intel Atom, ~2 GB RAM, Windows 7 SP1 32-bit & Debian 12 / antiX `i386`).

- **No Chrome / WebView / Electron** — pure native Win32 GUI on Windows and pure-Go native X11 GUI on Linux (`CGO_ENABLED=0`, `GOARCH=386`, Go 1.20.14)
- **Web UI included in the same binary** — run `--web` anytime if you prefer the browser interface (or `--cli` for terminal mode)
- **Built-in Update Checker** — "Check for Updates" button in both the native app and Web UI checks GitHub Releases, downloads/installs updates when possible, or opens the download page directly
- **Single portable executable** with embedded glowing **VAIO** hero banner and purple **V** icon

> **AI Agent / Contributor Note:** All future feature and UI changes MUST be applied to **both** Linux versions (**Linux Native Application** and **Linux Web UI**) as well as the Windows Native Application. See [AGENTS.md](AGENTS.md).

## Features
- **Tabbed sessions** with automatic persistence (`%APPDATA%\VaioAgent\sessions.json`)
- **Full-history text selection** — right-aligned dark user bubbles & left-aligned Vaio replies, each with native mouse selection, `Ctrl+A`, `Ctrl+C`, and copy/export context menu
- **Focus Mode (`F11` / `Esc`)** — borderless fullscreen, distraction-free chat + wide input box
- **Responsive Settings (`Ctrl+,`)** — adapts to wide/compact screens (e.g. `1600×768`) with live UI scale reflow (`A−` / `100%` / `A+`, `75%–175%`), configurable max tool steps (`10–200`, default `100`), tool toggles, working folder picker, and local memory note
- **Graceful step limit** — when max tool steps are reached, produces a concise summary of gathered results instead of discarding work
- **Encrypted API key storage** — saved locally with Windows DPAPI (`%APPDATA%\VaioAgent\provider.dpapi`) and never echoed back
- **CLI & Web fallback modes** — `--web` (embedded browser UI) and `--cli` (terminal mode)

## Shortcuts
- `Enter` — Send · `Shift+Enter` — New line
- `Ctrl+N` — New session · `Ctrl+W` — Close tab · `Ctrl+K` — Search sessions
- `Ctrl+B` — Toggle sidebar · `Ctrl+,` — Settings
- `Ctrl++` / `Ctrl+-` / `Ctrl+0` — Scale UI (`75%–175%`)
- `F11` / `Esc` — Toggle / exit Focus Mode
- `Ctrl+A` — Select all in any input box or chat bubble
- Right-click session in sidebar: Rename / Clear / Delete

## Security & Permissions
**Full access is enabled by default.** The Windows binary requests Administrator privileges (`requireAdministrator`) and runs file and shell tools without per-action confirmation. Only use it on trusted folders and devices. File contents and command outputs are sent to `https://opencode.ai/zen/go/v1`.

## Build & Test
Requires **Go 1.20.x** (PowerShell script checks `.tools\go\bin\go.exe` first):

```powershell
.\build.ps1
```

Or manually:
```powershell
$env:CGO_ENABLED="0"
$env:GOARCH="386"
$env:GOOS="windows"
go test -count=1 ./...
go vet ./...
$v = (Get-Content VERSION -Raw).Trim()
go build -tags admin -trimpath "-ldflags=-s -w -X main.appVersion=$v" -o vaio_agent.exe .
$env:GOOS="linux"
go build -trimpath "-ldflags=-s -w -X main.appVersion=$v" -o vaio_agent_linux_x86 .
```
