# Vaio Agent • v1.5.1 — by Tayfun Tuna

A lightweight native **Windows (Win32), Linux (X11 + Web UI), and Android (10+)** AI agent built for low-spec hardware like the **Sony Vaio P** (Intel Atom, ~2 GB RAM, Windows 7 SP1 32-bit & Debian 12 / antiX `i386`) as well as phones and tablets down to `480×640`.

- **Zero Chrome / WebView / Electron overhead** — pure native Win32 GUI on Windows, pure-Go native X11 GUI on Linux (`CGO_ENABLED=0`, `GOARCH=386`, Go 1.20.14, `<1%` idle CPU), and pure native Android UI (`android` branch, ~325 KB APK)
- **Web UI & CLI in the same desktop binary** — run `--web` for the browser interface (also automatic fallback if X11 `DISPLAY` is unavailable) or `--cli` for terminal mode
- **Multi-provider & Local LLM support** — **OpenCode Go**, **OpenCode Free** (live-fetched free models), **Synthetic Go** (live collision-safe model fetching with subtle provider badges), and any **local / LAN OpenAI-compatible server** (`llama.cpp`, `Ollama`, `LM Studio`, `vLLM`) with full **reasoning** support
- **One-click Update Checker & Self-Updater** — checks GitHub Releases, downloads and replaces the running binary automatically on Linux/Windows, or downloads the latest APK on Android
- **Single portable executable** with embedded glowing **VAIO** hero banner and purple **V** icon

> **AI Agent / Contributor Note:** All future feature and UI changes MUST be applied to **Linux Native Application (X11)**, **Linux Web UI**, **Windows Native Application (Win32)**, and **Android Native Application (`android` branch)**. See [AGENTS.md](AGENTS.md).

## Features
- **Skills & Slash-Command System (`/`)**
  - Type `/` in the prompt box to open an autocomplete popup of built-in skills/commands (`/goal`, `/learn`, `/skills`, `/model`, `/clear`, `/save`, `/auto`, `/exit`) and your custom learned skills
  - **Natural-language skill learning (`save_skill`)** — tell Vaio naturally (e.g. *"learn this workflow as /deploy and run it whenever I type /deploy"*) or use `/learn <name> <instructions>`; saved persistently in `skills.json`
  - **Skills / Yetenekler manager UI** — accessible from the sidebar (and Settings in Web UI) across all 4 platforms to view, **rename**, **delete**, or insert any skill into the prompt
- **Photo & Document Attachments (`📎`)** — attach images (PNG/JPG/WEBP/GIF up to 6 MB, sent as OpenAI-compatible multimodal `image_url` data URLs) or text/code documents (up to 512 KB) directly from the prompt bar on all platforms
- **Numbered Live Activity Log (`#1`, `#2`, …)** — while working, displays the last 5 real actions in a compact monospace font (e.g. `#1 $ git status`, `#2 read: main.go`, `#3 write: app.go`) instead of opaque step counters
- **Clickable Chat Links** — URLs (`https://…`, `http://…`) and Markdown `[label](https://…)` links inside chat replies open in the default browser with a single click or tap across all 4 platforms
- **Local / Custom OpenAI-compatible LLM servers** — add any server by display name and `IP:Port` (e.g. `127.0.0.1:1235`), auto-detect models via `/v1/models`, no API key required for local servers, pinned to the top of the model list, and persisted across restarts
- **Reasoning support** — preserves `reasoning_content` across multi-turn tool calls and formats both `reasoning_content` and `<think>...</think>` blocks cleanly
- **Rich Markdown replies & full-history text selection** — bold, italic, inline code, fenced code blocks, headings, blockquotes, lists, per-reply **Copy** button, native mouse selection (`Ctrl+A`, `Ctrl+C`), interactive scrollbar, and `.md` / `.json` export
- **Focus Mode (`F11` / `Esc`)** — borderless fullscreen, distraction-free chat + word-wrapping multi-line input box
- **Responsive Settings (`Ctrl+,`)** — live UI scale reflow (`A−` / `100%` / `A+`, `75%–175%`), configurable max tool steps (`10–200`, default `100`), tool toggles, working folder switcher, memory note, and **10-language UI** (`en`, `zh`, `hi`, `es`, `fr`, `ar`, `bn`, `pt`, `ru`, `tr`)
- **Graceful step limit** — when max tool steps are reached, produces a concise summary of gathered results instead of discarding work
- **Encrypted / restricted API key storage** — Windows DPAPI (`%APPDATA%\VaioAgent\*.dpapi`), Linux `0600` config files (`~/.config/vaio-agent/`), Android private `SharedPreferences`; keys are never echoed back

## Android App (`android` branch)
- Supports **Android 10+ (API 29–34)** on phones, tablets, portrait & landscape, including tiny `480×640` displays
- **Background Foreground Service (`AgentService`)** — holds a `PARTIAL_WAKE_LOCK` and `WifiLock` with an ongoing notification while a task is active so locking the screen does not time out or interrupt long-running tasks
- **Shared storage access (`/sdcard`)** — requests `MANAGE_EXTERNAL_STORAGE` (Android 11+) / legacy storage permission (Android 10) with a **Grant file access** button in Settings and Files

## Quick Start (Local LLM Example)
1. Start your local OpenAI-compatible server (for example `llama-server` on `127.0.0.1:1235`).
2. Open **Model** in Vaio Agent.
3. Under **Local / Custom LLM Server**, enter a **Display name** (e.g. `Qwen4 Local`) and **Server IP:Port** (e.g. `127.0.0.1:1235`).
4. Click **Detect model** to auto-fill the model ID from `/v1/models` (API key can stay empty), then click **Add & select**.

## Shortcuts
- `Enter` — Send · `Shift+Enter` — New line · `/` — Skills & commands popup
- `Ctrl+N` — New session · `Ctrl+W` — Close tab · `Ctrl+K` — Search sessions
- `Ctrl+B` — Toggle sidebar · `Ctrl+,` — Settings
- `Ctrl++` / `Ctrl+-` / `Ctrl+0` — Scale UI (`75%–175%`)
- `F11` / `Esc` — Toggle / exit Focus Mode
- `Ctrl+A` — Select all in any input box or chat bubble
- `Up` / `Down` / `Page Up` / `Page Down` / `Ctrl+Home` / `Ctrl+End` — Scroll chat history
- Right-click session in sidebar: Rename / Clear / Delete

## Security & Permissions
**Full access is enabled by default.** The Windows binary requests Administrator privileges (`requireAdministrator`) and runs file and shell tools without per-action confirmation. Only use it on trusted folders and devices. Depending on the selected model, file contents, attachments, and command outputs are sent to OpenCode (`https://opencode.ai/zen/go/v1` / free endpoint), Synthetic Go (`https://api.synthetic.new/openai/v1`), or your configured local/custom server.

## Build & Test
Requires **Go 1.20.x** (PowerShell script checks `.tools\go\bin\go.exe` first):

```powershell
.\build.ps1
.\debian\build-debian.ps1
```

If you edit `ui/ui.html` or `ui/live.js`, rebuild `Vaio.html` first:
```powershell
cd ui
node live.cjs
cd ..
.\build.ps1
```

Android APK (`android` branch, requires JDK 17 + Android SDK build-tools 34):
```powershell
.\android\build-android.ps1
```

Manual desktop cross-build:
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
