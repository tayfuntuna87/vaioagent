# Vaio Agent • v1.4.0 — by Tayfun Tuna

A lightweight native **Win32 & Linux X11 desktop AI agent** built for low-spec hardware like the **Sony Vaio P** (Intel Atom, ~2 GB RAM, Windows 7 SP1 32-bit & Debian 12 / antiX `i386`).

- **No Chrome / WebView / Electron** — pure native Win32 GUI on Windows and pure-Go native X11 GUI on Linux (`CGO_ENABLED=0`, `GOARCH=386`, Go 1.20.14)
- **Web UI & CLI in the same binary** — run `--web` for the browser interface (also automatic fallback if X11 `DISPLAY` is unavailable) or `--cli` for terminal mode
- **Multi-provider & Local LLM support** — **OpenCode Go**, **OpenCode Free** models, **Synthetic Go**, and any **local / LAN OpenAI-compatible server** (`llama.cpp`, `Ollama`, `LM Studio`, `vLLM`) with full **reasoning** support
- **Built-in Update Checker** — checks GitHub Releases, downloads/installs updates when possible, or opens the release page directly
- **Single portable executable** with embedded glowing **VAIO** hero banner and purple **V** icon

> **AI Agent / Contributor Note:** All future feature and UI changes MUST be applied to **both** Linux versions (**Linux Native Application** and **Linux Web UI**) as well as the Windows Native Application. See [AGENTS.md](AGENTS.md).

## Features
- **Local / Custom OpenAI-compatible LLM servers** — add any server by display name and `IP:Port` (e.g. `127.0.0.1:1235`), auto-detect models via `/v1/models`, no API key required for local servers, pinned to the top of the model list, and persisted across restarts and new sessions
- **Reasoning support** — preserves `reasoning_content` across multi-turn tool calls and formats both `reasoning_content` and `<think>...</think>` blocks cleanly across all three UI targets
- **Rich Markdown replies** — bold, italic, inline code, fenced code blocks, headings, blockquotes, bullet and numbered lists, with a per-reply **Copy reply** button
- **Tabbed persistent sessions** — saved locally (`%APPDATA%\VaioAgent\sessions.json` on Windows, `~/.config/VaioAgent/sessions.json` on Linux)
- **Full-history text selection** — right-aligned dark user bubbles & left-aligned Vaio replies with native mouse selection, `Ctrl+A`, `Ctrl+C`, and copy/export context menu (`.md` / `.json`)
- **Focus Mode (`F11` / `Esc`)** — borderless fullscreen, distraction-free chat + wide input box
- **Responsive Settings (`Ctrl+,`)** — adapts to wide/compact screens (e.g. `1600×768`) with live UI scale reflow (`A−` / `100%` / `A+`, `75%–175%`), configurable max tool steps (`10–200`, default `100`), tool toggles, working folder switcher, memory note, and **10-language UI** (`en`, `zh`, `hi`, `es`, `fr`, `ar`, `bn`, `pt`, `ru`, `tr`)
- **Graceful step limit** — when max tool steps are reached, produces a concise summary of gathered results instead of discarding work
- **Encrypted / restricted API key storage** — Windows DPAPI (`%APPDATA%\VaioAgent\provider.dpapi`) or Linux `0600` config files (`~/.config/vaio-agent/`); keys are never echoed back

## Quick Start (Local LLM Example)
1. Start your local OpenAI-compatible server (for example `llama-server` on `127.0.0.1:1235`).
2. Open **Model** in Vaio Agent.
3. Under **Local / Custom LLM Server**, enter a **Display name** (e.g. `Qwen4 Local`) and **Server IP:Port** (e.g. `127.0.0.1:1235`).
4. Click **Detect model** to auto-fill the model ID from `/v1/models` (API key can stay empty), then click **Add & select**.

## Shortcuts
- `Enter` — Send · `Shift+Enter` — New line
- `Ctrl+N` — New session · `Ctrl+W` — Close tab · `Ctrl+K` — Search sessions
- `Ctrl+B` — Toggle sidebar · `Ctrl+,` — Settings
- `Ctrl++` / `Ctrl+-` / `Ctrl+0` — Scale UI (`75%–175%`)
- `F11` / `Esc` — Toggle / exit Focus Mode
- `Ctrl+A` — Select all in any input box or chat bubble
- `Up` / `Down` / `Page Up` / `Page Down` / `Home` / `End` — Scroll chat history
- Right-click session in sidebar: Rename / Clear / Delete

## Security & Permissions
**Full access is enabled by default.** The Windows binary requests Administrator privileges (`requireAdministrator`) and runs file and shell tools without per-action confirmation. Only use it on trusted folders and devices. Depending on the selected model, file contents and command outputs are sent to OpenCode (`https://opencode.ai/zen/go/v1` / free endpoint), Synthetic Go (`https://api.synthetic.new/openai/v1`), or your configured local/custom server.

## Build & Test
Requires **Go 1.20.x** (PowerShell script checks `.tools\go\bin\go.exe` first):

```powershell
.\build.ps1
```

If you edit `ui/ui.html` or `ui/live.js`, rebuild `Vaio.html` first:
```powershell
cd ui
node live.cjs
cd ..
.\build.ps1
```

Manual cross-build:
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
