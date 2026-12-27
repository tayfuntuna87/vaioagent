# Vaio Agent — AI Agent Development Rules

## Mandatory Multi-Target Feature Parity (CRITICAL)

This repository ships **three GUI/UI targets** plus CLI from the **same codebase**:

1. **Linux Native Application (X11)** — `x11_linux.go`, `gui_draw_linux.go`, `gui_linux.go`, `gui_dialogs_linux.go`
   - Default mode on Linux (`./vaio_agent` or `./vaio_agent --gui`).
   - Pure-Go (`CGO_ENABLED=0`), static `i386` (`GOARCH=386`, `GO386=sse2`), NO browser / WebView / Electron.
2. **Linux Web UI** — `ui.go`, `ui/ui.html`, `ui/live.js`, compiled into `Vaio.html` via `node ui/live.cjs`
   - Available inside the **same build** via `./vaio_agent --web` (and automatic fallback if X11 `DISPLAY` is unavailable).
3. **Windows Native Application (Win32)** — `gui_windows.go`, `gui_dialogs_windows.go`, `gui_chatview_windows.go`, `gui_richedit_windows.go`, `gui_win32_api.go`
   - Default mode on Windows (`vaio_agent.exe`).
4. **Android Native Application (`android` branch)** — `android/` (`MainActivity.java`, `UiKit.java`, `VaioState.java`, `AgentEngine.java`, `MarkdownFormatter.java`, `I18n.java`, `UpdateChecker.java`)
   - Pure native Android (API 29–34 / Android 10+), responsive for tablet, phone, portrait/landscape, and 480×640 tiny screens. Built via `.\android\build-android.ps1`.

### Rule for ALL Future Requests
- **Every new feature, UI element, dialog, shortcut, setting, translation, or bug fix MUST be applied to BOTH Linux versions (Linux Native Application AND Linux Web UI), as well as the Windows Native Application**, unless the user explicitly restricts it to a single target.
- Whenever `ui/ui.html` or `ui/live.js` is edited, always rebuild `Vaio.html` by running `node live.cjs` inside `ui/`.
- Shared business logic (sessions, preferences, i18n, Markdown parsing, tools, update checker) must live in platform-neutral Go files (`gui_state.go`, `i18n.go`, `markdown.go`, `tools.go`, `updater.go`, `main.go`) so all targets stay consistent.
- Always verify both `GOOS=windows GOARCH=386` and `GOOS=linux GOARCH=386` (`CGO_ENABLED=0`) with `go test -count=1 ./...`, `go vet ./...`, `.\build.ps1`, and `.\debian\build-debian.ps1`.
