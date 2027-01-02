//go:build linux

package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

//go:embed vaio_hero.png
var heroPNGLinux []byte

//go:embed vaio-icon.png
var iconPNGLinux []byte

type linHit struct {
	rc     linRect
	action string
	idx    int
}

type linMenuItem struct {
	label  string
	action string
	idx    int
	sep    bool
}

type linPopupMenu struct {
	x, y  int
	w, h  int
	items []linMenuItem
}

type linModal struct {
	title     string
	w, h      int
	kind      string
	hits      []linHit
	edits     []*linTextEdit
	focusEdit int
	scrollY   int
	paintFn   func(m *linModal, img *image.RGBA, rc linRect, s func(int) int)
	clickFn   func(m *linModal, action string, idx int)
	rclickFn  func(m *linModal, action string, idx int, x, y int)
	submitFn  func(m *linModal)
}

type linGUIApp struct {
	x11          *x11Conn
	cfg          config
	st           *uiState
	prefsPath    string
	sessionsPath string

	w, h    int
	fb      *image.RGBA
	fonts   linFonts
	heroImg image.Image
	iconImg image.Image

	focusMode       bool
	hits            []linHit
	hoverIdx        int
	stageRect       linRect
	scrollY         int
	contentH        int
	scrollTrackRC   linRect
	scrollThumbRC   linRect
	scrollUpRC      linRect
	scrollDownRC    linRect
	scrollDragging  bool
	scrollDragOffY  int
	scrollHover     bool
	sideRect        linRect
	sideScroll      int
	langBtnRC       linRect

	inputEdit *linTextEdit
	caretOn   bool

	toast      string
	toastUntil time.Time

	modal *linModal
	popup *linPopupMenu

	// Async worker channels
	progCh     chan string
	doneCh     chan *linTaskResult
	updCheckCh chan linUpdateCheckRes
	updDlCh    chan updateDownloadResult
	modCh      chan linModelsRes
	activeSID  string

	// Update dialog state
	updChecking    bool
	updDownloading bool
	updInfo        *updateInfo
	updErr         string
	updStatusMsg   string

	// Chat text selection & Markdown layout cache
	chatLines     []chatTextLine
	chatURLs      []string
	chatSel       chatSelRange
	chatSelecting bool
	mdCache       map[mdCacheKey]mdCacheVal

	// Skills popup & pending attachments
	slashItems    []Skill
	pendingImages []string
	pendingDocs   []string
	pendingNames  []string

	dirty      bool
	dirtyEdit  bool
	dirtyCaret bool
}

type mdCacheKey struct {
	text string
	maxW int
	zoom int
}

type mdCacheVal struct {
	lines []mdVisualLine
	h     int
}

type linTaskResult struct {
	sid     string
	msgIdx  int
	history []message
	reply   string
	calls   []string
	err     error
}

type linUpdateCheckRes struct {
	info updateInfo
	err  error
}

type linModelsRes struct {
	models []modelItem
	err    error
	silent bool
}

func runGUI(c config) bool {
	x11, err := connectX11()
	if err != nil {
		fmt.Println("Native Linux GUI unavailable (" + err.Error() + "), falling back to Web UI…")
		return false
	}
	defer x11.close()

	cwd, _ := os.Getwd()
	pp, _ := uiPrefsPath()
	sp, _ := uiSessionsPath()
	prefs := loadUIPrefs(pp)
	if validLang(prefs.Lang) {
		setLang(prefs.Lang)
	}
	st := newUIState(cwd, c.Model, prefs)
	loadSessions(sp, st)
	st.Ready = c.Key != ""
	st.SyntheticReady = c.SyntheticKey != ""
	if st.SyntheticReady {
		st.mergeModels(defaultSyntheticModels)
	}
	if cur := st.current(); cur != nil && cur.Model < len(st.ModelIDs) {
		c.Model = st.ModelIDs[cur.Model]
	}

	winW, winH := 1060, 660
	if int(x11.screenW) > 0 && winW > int(x11.screenW)-40 {
		winW = maxInt(640, int(x11.screenW)-40)
	}
	if int(x11.screenH) > 0 && winH > int(x11.screenH)-60 {
		winH = maxInt(440, int(x11.screenH)-60)
	}

	var heroImg, iconImg image.Image
	if im, e := png.Decode(bytes.NewReader(heroPNGLinux)); e == nil {
		heroImg = im
	}
	if im, e := png.Decode(bytes.NewReader(iconPNGLinux)); e == nil {
		iconImg = im
	}

	if err := x11.createWindow(winW, winH, "Vaio Agent v"+appVersion, iconImg); err != nil {
		fmt.Println("Failed to create X11 window:", err)
		return false
	}

	app := &linGUIApp{
		x11:          x11,
		cfg:          c,
		st:           st,
		prefsPath:    pp,
		sessionsPath: sp,
		w:            winW,
		h:            winH,
		fb:           image.NewRGBA(image.Rect(0, 0, winW, winH)),
		fonts:        buildLinFonts(st.scale),
		heroImg:      heroImg,
		iconImg:      iconImg,
		hoverIdx:     -1,
		inputEdit:    newLinTextEdit(st.current().Draft, true, false, T("Write a task or type / for commands")),
		caretOn:      true,
		progCh:       make(chan string, 16),
		doneCh:       make(chan *linTaskResult, 4),
		updCheckCh:   make(chan linUpdateCheckRes, 2),
		updDlCh:      make(chan updateDownloadResult, 2),
		modCh:        make(chan linModelsRes, 2),
		mdCache:      map[mdCacheKey]mdCacheVal{},
		dirty:        true,
	}
	defer app.fonts.close()

	if st.SyntheticReady {
		app.fetchSyntheticModelsAsync(true)
	}
	app.fetchFreeModelsAsync(true)
	if !st.anyProviderReady() {
		app.showToast(T("Enter your OpenCode Go API key to get started."))
		app.openSettingsModal()
	}

	app.render()

	caretTicker := time.NewTicker(550 * time.Millisecond)
	defer caretTicker.Stop()

	for {
		select {
		case ev, ok := <-x11.events:
			if !ok {
				app.savePrefs()
				app.saveSessions()
				return true
			}
			if app.handleEvent(ev) {
				app.savePrefs()
				app.saveSessions()
				return true
			}
		case prog := <-app.progCh:
			cur := app.st.current()
			if app.st.Working && cur.SID == app.activeSID && len(cur.Log) > 0 {
				cur.Log[len(cur.Log)-1].Reply = prog
				app.dirty = true
			}
		case res := <-app.doneCh:
			app.handleTaskDone(res)
		case ur := <-app.updCheckCh:
			app.updChecking = false
			if ur.err != nil {
				app.updErr = ur.err.Error()
			} else {
				info := ur.info
				app.updInfo = &info
				app.updErr = ""
			}
			app.dirty = true
		case dr := <-app.updDlCh:
			app.updDownloading = false
			app.updStatusMsg = dr.Message
			app.showToast(dr.Message)
			app.dirty = true
			if dr.Restarting {
				app.render()
				app.savePrefs()
				app.saveSessions()
				time.Sleep(350 * time.Millisecond)
				return true
			}
		case gm := <-app.modCh:
			if gm.err != nil {
				if !gm.silent {
					app.showToast(gm.err.Error())
				}
			} else if len(gm.models) > 0 {
				app.st.mergeModels(gm.models)
				if !gm.silent {
					app.showToast(fmt.Sprintf("Models loaded: %d", len(gm.models)))
				}
				app.dirty = true
			}
		case <-caretTicker.C:
			if app.toast != "" && time.Now().After(app.toastUntil) {
				app.toast = ""
				app.dirty = true
			}
			if app.activeEdit() != nil && app.popup == nil {
				app.caretOn = !app.caretOn
				app.dirtyCaret = true
			}
		}

		// Drain queued rapid events (e.g. mouse motion) before rendering
	drainLoop:
		for {
			select {
			case ev, ok := <-x11.events:
				if !ok {
					app.savePrefs()
					app.saveSessions()
					return true
				}
				if app.handleEvent(ev) {
					app.savePrefs()
					app.saveSessions()
					return true
				}
			default:
				break drainLoop
			}
		}

		if app.dirty {
			app.render()
			app.dirty = false
			app.dirtyEdit = false
			app.dirtyCaret = false
		} else if app.dirtyEdit {
			app.renderActiveEditOnly(false)
			app.dirtyEdit = false
			app.dirtyCaret = false
		} else if app.dirtyCaret {
			app.renderActiveEditOnly(true)
			app.dirtyCaret = false
		}
	}
}

func (a *linGUIApp) savePrefs() {
	if a.prefsPath != "" {
		_ = saveUIPrefs(a.prefsPath, a.st.prefs())
	}
}

func (a *linGUIApp) saveSessions() {
	if a.sessionsPath != "" {
		_ = saveSessions(a.sessionsPath, a.st)
	}
}

func (a *linGUIApp) showToast(msg string) {
	a.toast = msg
	a.toastUntil = time.Now().Add(2800 * time.Millisecond)
	a.dirty = true
}

func (a *linGUIApp) rebuildFonts() {
	a.fonts.close()
	a.fonts = buildLinFonts(a.st.scale)
}

func (a *linGUIApp) adjustZoom(delta int, reset bool) {
	next := a.st.Zoom + delta
	if reset {
		next = 100
	}
	z := a.st.setZoom(next)
	a.rebuildFonts()
	a.savePrefs()
	a.showToast(fmt.Sprintf(T("UI Scale: %d%%"), z))
	a.dirty = true
}

func (a *linGUIApp) toggleFocusMode() {
	a.focusMode = !a.focusMode
	a.x11.setFullscreen(a.focusMode)
	if a.focusMode {
		a.showToast(T("Focus Mode • Press F11 or Esc to exit"))
	} else {
		a.showToast(T("Focus Mode off"))
	}
	a.dirty = true
}

func (a *linGUIApp) activeEdit() *linTextEdit {
	if a.modal != nil && a.modal.focusEdit >= 0 && a.modal.focusEdit < len(a.modal.edits) {
		return a.modal.edits[a.modal.focusEdit]
	}
	if a.modal != nil {
		return nil
	}
	return a.inputEdit
}

func (a *linGUIApp) handleEvent(ev xEvent) (quit bool) {
	switch ev.Kind {
	case xEvClose:
		return true
	case xEvExpose:
		a.dirty = true
	case xEvConfigure:
		if ev.W > 0 && ev.H > 0 && (ev.W != a.w || ev.H != a.h) {
			a.w, a.h = ev.W, ev.H
			a.fb = image.NewRGBA(image.Rect(0, 0, a.w, a.h))
			a.dirty = true
		}
	case xEvLeave:
		if a.hoverIdx != -1 || a.scrollHover {
			a.hoverIdx = -1
			a.scrollHover = false
			a.dirty = true
		}
	case xEvButtonRelease:
		if ev.Button == 1 {
			if a.scrollDragging {
				a.scrollDragging = false
				a.dirty = true
			}
			if a.chatSelecting {
				a.chatSelecting = false
				a.dirty = true
			}
		}
	case xEvMotion:
		if a.scrollDragging {
			a.dragScrollbarTo(ev.Y)
			a.dirty = true
			return false
		}
		if a.chatSelecting {
			if pos, ok := a.chatPosAt(ev.X, ev.Y); ok {
				if pos != a.chatSel.b {
					a.chatSel.b = pos
					a.dirty = true
				}
			}
			return false
		}
		sh := a.modal == nil && a.popup == nil && a.maxChatScroll() > 0 && a.scrollTrackRC.contains(ev.X, ev.Y)
		if sh != a.scrollHover {
			a.scrollHover = sh
			a.dirty = true
		}
		hits := a.currentHits()
		found := -1
		for i := len(hits) - 1; i >= 0; i-- {
			if hits[i].rc.contains(ev.X, ev.Y) {
				found = i
				break
			}
		}
		if found != a.hoverIdx {
			a.hoverIdx = found
			a.dirty = true
		}
	case xEvClipboardPaste:
		if ed := a.activeEdit(); ed != nil && ev.Clipboard != "" {
			ed.insertString(ev.Clipboard)
			if ed == a.inputEdit {
				a.st.current().Draft = ed.String()
			}
			a.dirty = true
		}
	case xEvButtonPress:
		a.handleButtonPress(ev)
	case xEvKeyPress:
		a.handleKeyPress(ev)
	}
	return false
}

func (a *linGUIApp) currentHits() []linHit {
	if a.popup != nil {
		return nil
	}
	if a.modal != nil {
		return a.modal.hits
	}
	return a.hits
}

func (a *linGUIApp) handleButtonPress(ev xEvent) {
	// Scroll wheel (X11 Button 4 = up, Button 5 = down)
	if ev.Button == 4 || ev.Button == 5 {
		delta := -72
		if ev.Button == 5 {
			delta = 72
		}
		if a.modal != nil {
			a.modal.scrollY += delta
			if a.modal.scrollY < 0 {
				a.modal.scrollY = 0
			}
			a.dirty = true
			return
		}
		if a.st.Sidebar && a.sideRect.contains(ev.X, ev.Y) {
			if ev.Button == 4 && a.sideScroll > 0 {
				a.sideScroll--
				a.dirty = true
			} else if ev.Button == 5 {
				a.sideScroll++
				a.dirty = true
			}
			return
		}
		if a.maxChatScroll() > 0 {
			a.scrollChatBy(delta)
			a.dirty = true
		}
		return
	}

	// Popup menu click
	if a.popup != nil {
		p := a.popup
		a.popup = nil
		a.dirty = true
		if ev.Button == 1 && ev.X >= p.x && ev.X < p.x+p.w && ev.Y >= p.y && ev.Y < p.y+p.h {
			iy := p.y + 6
			itemH := a.st.scale(30)
			for _, it := range p.items {
				if it.sep {
					iy += 9
					continue
				}
				if ev.Y >= iy && ev.Y < iy+itemH {
					a.handlePopupAction(it.action, it.idx)
					return
				}
				iy += itemH
			}
		}
		return
	}

	// Modal clicks
	if a.modal != nil {
		m := a.modal
		// Check modal edit boxes first
		if ev.Button == 1 {
			for i, ed := range m.edits {
				if ed.rc.contains(ev.X, ev.Y) {
					m.focusEdit = i
					ed.clickAt(a.fonts.body, ev.X, ev.Y)
					a.caretOn = true
					a.dirty = true
					return
				}
			}
		}
		for i := len(m.hits) - 1; i >= 0; i-- {
			if m.hits[i].rc.contains(ev.X, ev.Y) {
				if ev.Button == 1 && m.clickFn != nil {
					m.clickFn(m, m.hits[i].action, m.hits[i].idx)
				} else if ev.Button == 3 && m.rclickFn != nil {
					m.rclickFn(m, m.hits[i].action, m.hits[i].idx, ev.X, ev.Y)
				}
				a.dirty = true
				return
			}
		}
		// Clicking outside modal card closes it
		mx := (a.w - m.w) / 2
		my := (a.h - m.h) / 2
		cardRC := linRect{mx, my, mx + m.w, my + m.h}
		if !cardRC.contains(ev.X, ev.Y) {
			a.modal = nil
			a.dirty = true
		}
		return
	}

	// Main window clicks
	if ev.Button == 1 {
		// Interactive chat scrollbar (arrows, thumb drag, track page jump)
		if a.maxChatScroll() > 0 {
			if a.scrollUpRC.contains(ev.X, ev.Y) {
				a.scrollChatBy(-a.st.scale(96))
				a.dirty = true
				return
			}
			if a.scrollDownRC.contains(ev.X, ev.Y) {
				a.scrollChatBy(a.st.scale(96))
				a.dirty = true
				return
			}
			if a.scrollThumbRC.contains(ev.X, ev.Y) {
				a.scrollDragging = true
				a.scrollDragOffY = ev.Y - a.scrollThumbRC.T
				a.dirty = true
				return
			}
			if a.scrollTrackRC.contains(ev.X, ev.Y) {
				page := maxInt(a.stageRect.H()*85/100, a.st.scale(120))
				if ev.Y < a.scrollThumbRC.T {
					a.scrollChatBy(-page)
				} else {
					a.scrollChatBy(page)
				}
				a.dirty = true
				return
			}
		}
		if a.inputEdit.rc.contains(ev.X, ev.Y) {
			if a.chatSel.active {
				a.chatSel.active = false
				a.dirty = true
			} else {
				a.dirtyEdit = true
			}
			a.inputEdit.clickAt(a.fonts.body, ev.X, ev.Y)
			a.caretOn = true
			return
		}
		for i := len(a.hits) - 1; i >= 0; i-- {
			if a.hits[i].rc.contains(ev.X, ev.Y) {
				a.chatSel.active = false
				a.handleAction(a.hits[i].action, a.hits[i].idx)
				a.dirty = true
				return
			}
		}
		// Start chat text selection if clicking inside chat history
		if a.stageRect.contains(ev.X, ev.Y) && len(a.chatLines) > 0 {
			if pos, ok := a.chatPosAt(ev.X, ev.Y); ok {
				a.chatSel = chatSelRange{active: true, a: pos, b: pos}
				a.chatSelecting = true
				a.dirty = true
				return
			}
		}
		if a.chatSel.active {
			a.chatSel.active = false
			a.dirty = true
		}
	} else if ev.Button == 3 {
		for i := len(a.hits) - 1; i >= 0; i-- {
			if a.hits[i].rc.contains(ev.X, ev.Y) && a.hits[i].action == "session_item" {
				a.showSessionContextMenu(a.hits[i].idx, ev.X, ev.Y)
				a.dirty = true
				return
			}
		}
		if a.stageRect.contains(ev.X, ev.Y) && len(a.st.current().Log) > 0 {
			a.showChatContextMenu(ev.X, ev.Y)
			a.dirty = true
		}
	}
}

func (a *linGUIApp) handleKeyPress(ev xEvent) {
	ctrl := (ev.State & xModControl) != 0

	if ev.Keysym == xkEscape {
		if a.popup != nil {
			a.popup = nil
			a.dirty = true
			return
		}
		if a.modal != nil {
			a.modal = nil
			a.dirty = true
			return
		}
		if a.focusMode {
			a.toggleFocusMode()
		}
		return
	}

	if ev.Keysym == xkF11 && a.modal == nil {
		a.toggleFocusMode()
		return
	}

	// Chat history keyboard scrolling (works even while input box is focused!)
	if a.modal == nil && a.popup == nil {
		switch ev.Keysym {
		case xkPageUp:
			page := maxInt(a.stageRect.H()*85/100, a.st.scale(120))
			a.scrollChatBy(-page)
			a.dirty = true
			return
		case xkPageDown:
			page := maxInt(a.stageRect.H()*85/100, a.st.scale(120))
			a.scrollChatBy(page)
			a.dirty = true
			return
		case xkHome:
			if ctrl {
				a.scrollY = 0
				a.dirty = true
				return
			}
		case xkEnd:
			if ctrl {
				a.scrollY = a.maxChatScroll()
				a.dirty = true
				return
			}
		}
	}

	// Copy selected chat text with Ctrl+C
	if a.modal == nil && ctrl && (ev.Keysym == 'c' || ev.Keysym == 'C') && a.chatSel.hasSelection() {
		if sel := a.selectedChatText(); sel != "" {
			a.x11.setClipboard(sel)
			a.showToast(T("Copied"))
			return
		}
	}

	// Global shortcuts when no modal is open
	if a.modal == nil && ctrl {
		switch ev.Keysym {
		case 'n', 'N':
			a.handleAction("fresh", 0)
			return
		case 'w', 'W':
			a.handleAction("close_tab", a.st.Active)
			return
		case 'k', 'K':
			a.openSearchModal()
			return
		case 'b', 'B':
			a.handleAction("toggle_sidebar", 0)
			return
		case ',':
			a.openSettingsModal()
			return
		case '+', '=':
			a.adjustZoom(10, false)
			return
		case '-', '_':
			a.adjustZoom(-10, false)
			return
		case '0':
			a.adjustZoom(0, true)
			return
		}
	}

	// Tab switches edit fields inside modal
	if a.modal != nil && (ev.Keysym == xkTab || ev.Keysym == xkISOBackTab) && len(a.modal.edits) > 1 {
		if ev.Keysym == xkISOBackTab {
			a.modal.focusEdit = (a.modal.focusEdit - 1 + len(a.modal.edits)) % len(a.modal.edits)
		} else {
			a.modal.focusEdit = (a.modal.focusEdit + 1) % len(a.modal.edits)
		}
		a.caretOn = true
		a.dirty = true
		return
	}

	if ed := a.activeEdit(); ed != nil {
		if a.chatSel.active && !ctrl {
			a.chatSel.active = false
			a.dirty = true
		}
		changed, submitted := ed.handleKey(ev, a.x11.setClipboard, a.x11.requestClipboard)
		a.caretOn = true
		if changed && ed == a.inputEdit {
			a.st.current().Draft = ed.String()
			a.checkSlashPopup()
		}
		if submitted {
			if a.modal != nil {
				if a.modal.submitFn != nil {
					a.modal.submitFn(a.modal)
				}
			} else {
				a.submitInput()
			}
			a.dirty = true
		} else if a.modal != nil && a.modal.kind == "search" {
			a.dirty = true
		} else {
			a.dirtyEdit = true
		}
	}
}

func (a *linGUIApp) addHit(rc linRect, action string, idx int) {
	a.hits = append(a.hits, linHit{rc: rc, action: action, idx: idx})
}

func (a *linGUIApp) isHover(idx int) bool {
	return a.modal == nil && a.popup == nil && a.hoverIdx == idx
}

func (a *linGUIApp) render() {
	if a.fb == nil || a.w <= 0 || a.h <= 0 {
		return
	}
	img := a.fb
	cr := linRect{0, 0, a.w, a.h}
	s := a.st.scale
	a.hits = a.hits[:0]

	lFillRect(img, cr, lColBg)

	if a.focusMode {
		a.paintFocusLayout(img, cr, s)
	} else {
		a.paintNormalLayout(img, cr, s)
	}

	// Toast notification
	if a.toast != "" {
		tw := lMeasureWidth(a.fonts.small, a.toast) + s(28)
		if tw > a.w-s(40) {
			tw = a.w - s(40)
		}
		th := s(34)
		tx := (a.w - tw) / 2
		ty := a.h - s(168)
		if ty < s(60) {
			ty = s(60)
		}
		tr := linRect{tx, ty, tx + tw, ty + th}
		lDrawRoundBox(img, tr, s(10), lColToastBg, lColLineInput)
		lDrawStr(img, a.fonts.small, lColText, a.toast, tr, alignCenter, true)
	}

	// Modal overlay
	if a.modal != nil {
		a.paintModalOverlay(img, cr, s)
	}

	// Popup menu overlay
	if a.popup != nil {
		a.paintPopupMenu(img, s)
	}

	a.x11.putRGBA(img)
}

// renderActiveEditOnly redraws ONLY the active text edit box; when caretOnly is true,
// it blits ONLY the tiny caret rectangle (~4x24 px) over X11, reducing idle CPU from ~84% to <1%.
func (a *linGUIApp) renderActiveEditOnly(caretOnly bool) {
	if a.fb == nil || a.popup != nil {
		return
	}
	ed := a.activeEdit()
	if ed == nil || ed.rc.W() <= 0 || ed.rc.H() <= 0 {
		return
	}
	prevCaret := ed.lastCaretRC
	drawBox := a.modal != nil
	if !drawBox {
		ed.placeholder = T("Write a task or type / for commands")
	}
	ed.draw(a.fb, a.fonts.body, true, a.caretOn, drawBox)
	if caretOnly && ed.lastCaretRC.W() > 0 && ed.lastCaretRC.H() > 0 && ed.lastCaretRC == prevCaret {
		a.x11.putRGBARect(a.fb, ed.lastCaretRC)
		return
	}
	a.x11.putRGBARect(a.fb, ed.rc)
}

func (a *linGUIApp) paintFocusLayout(img *image.RGBA, cr linRect, s func(int) int) {
	boxMargin := s(28)
	boxW := cr.W() - boxMargin*2
	if boxW < 220 {
		boxW = cr.W() - 16
	}
	editH := s(64)
	barH := s(34)
	boxH := editH + barH + s(16)
	boxX := (cr.W() - boxW) / 2
	boxY := cr.H() - boxH - s(16)
	boxRC := linRect{boxX, boxY, boxX + boxW, boxY + boxH}
	lDrawRoundBox(img, boxRC, s(14), lColInput, lColLineInput)
	lDrawHLine(img, boxX+s(10), boxX+boxW-s(10), boxY+editH+s(12), lColLine)

	a.inputEdit.rc = linRect{boxX + s(10), boxY + s(6), boxX + boxW - s(10), boxY + editH + s(8)}
	a.inputEdit.placeholder = T("Write a task or type / for commands")
	a.inputEdit.draw(img, a.fonts.body, a.modal == nil, a.caretOn, false)

	barRC := linRect{boxX + s(12), boxY + editH + s(14), boxX + boxW - s(12), boxY + boxH - s(4)}
	hintRC := linRect{barRC.L, barRC.T + s(2), barRC.L + s(210), barRC.B - s(2)}
	lDrawStr(img, a.fonts.small, lColDim, T("F11 / Esc · Exit Focus"), hintRC, alignLeft, true)
	a.addHit(hintRC, "focus_mode", 0)

	sendW := s(84)
	sendRC := linRect{barRC.R - sendW, barRC.T + s(2), barRC.R, barRC.B - s(2)}
	sendBg := lColPurple
	sendLabel := T("Send")
	sendFg := lColPurpleInk
	if a.st.Working {
		sendBg = lColCard
		sendLabel = "…"
		sendFg = lColDim
	} else if a.isHover(len(a.hits)) {
		sendBg = lColPurpleHi
	}
	lDrawRoundBox(img, sendRC, s(8), sendBg, lColNone)
	lDrawStr(img, a.fonts.bold, sendFg, sendLabel, sendRC, alignCenter, false)
	a.addHit(sendRC, "send", 0)

	a.stageRect = linRect{0, s(8), cr.W(), boxY - s(10)}
	cur := a.st.current()
	if len(cur.Log) == 0 {
		a.paintHero(img, a.stageRect, s)
	} else {
		a.paintChat(img, a.stageRect, cur, s)
	}
}

func (a *linGUIApp) paintNormalLayout(img *image.RGBA, cr linRect, s func(int) int) {
	sideW := 0
	if a.st.Sidebar {
		sideW = s(230)
		if sideW > cr.W()*40/100 {
			sideW = cr.W() * 40 / 100
		}
		sideRC := linRect{0, 0, sideW, cr.H()}
		a.sideRect = sideRC
		lFillRect(img, sideRC, lColSide)
		lDrawVLine(img, sideW-1, 0, cr.H(), lColLine)
		a.paintSidebar(img, sideRC, s)
	} else {
		a.sideRect = linRect{}
	}

	mainX := sideW
	mainW := cr.W() - mainX
	navH := s(44)
	footerH := s(36)

	navRC := linRect{mainX, 0, cr.W(), navH}
	lFillRect(img, navRC, lColBg)
	lDrawHLine(img, mainX, cr.W(), navH-1, lColLine)
	a.paintTabs(img, navRC, s)

	boxMargin := s(18)
	boxW := mainW - boxMargin*2
	if boxW < 180 {
		boxW = mainW - 16
	}
	editH := s(54)
	barH := s(40)
	boxH := editH + barH + s(18)
	boxX := mainX + (mainW-boxW)/2
	boxY := cr.H() - footerH - boxH - s(12)
	boxRC := linRect{boxX, boxY, boxX + boxW, boxY + boxH}
	lDrawRoundBox(img, boxRC, s(14), lColInput, lColLineInput)
	lDrawHLine(img, boxX+s(10), boxX+boxW-s(10), boxY+editH+s(14), lColLine)

	a.inputEdit.rc = linRect{boxX + s(10), boxY + s(6), boxX + boxW - s(10), boxY + editH + s(10)}
	a.inputEdit.placeholder = T("Write a task or type / for commands")
	a.inputEdit.draw(img, a.fonts.body, a.modal == nil, a.caretOn, false)

	a.paintInputBar(img, linRect{boxX + s(10), boxY + editH + s(16), boxX + boxW - s(10), boxY + boxH - s(4)}, s)

	a.stageRect = linRect{mainX, navH, cr.W(), boxY - s(6)}
	cur := a.st.current()
	if len(cur.Log) == 0 {
		a.paintHero(img, a.stageRect, s)
	} else {
		a.paintChat(img, a.stageRect, cur, s)
	}

	footRC := linRect{mainX, cr.H() - footerH, cr.W(), cr.H()}
	lFillRect(img, footRC, lColBg)
	lDrawHLine(img, mainX, cr.W(), footRC.T, lColLine)
	a.paintFooter(img, footRC, s)
}

func (a *linGUIApp) paintSidebar(img *image.RGBA, rc linRect, s func(int) int) {
	pad := s(12)
	y := s(12)

	// Header: V logo + Vaio Agent + collapse
	lDrawVLogo(img, pad+s(2), y+s(4), s(26), s(20), lColPurple)
	lDrawStr(img, a.fonts.logo, lColText, "Vaio Agent", linRect{pad + s(34), y, rc.R - s(40), y + s(22)}, alignLeft, true)
	lDrawStr(img, a.fonts.small, lColDim, "by Tayfun Tuna", linRect{pad + s(34), y + s(21), rc.R - s(40), y + s(36)}, alignLeft, true)
	colBtn := linRect{rc.R - s(36), y, rc.R - s(8), y + s(30)}
	if a.isHover(len(a.hits)) {
		lDrawRoundBox(img, colBtn, s(6), lColHover, lColNone)
	}
	lDrawStr(img, a.fonts.body, lColDim, "«", colBtn, alignCenter, false)
	a.addHit(colBtn, "toggle_sidebar", 0)
	y += s(44)

	// + New session
	newBtn := linRect{pad, y, rc.R - pad, y + s(36)}
	bg := lColPurple
	if a.isHover(len(a.hits)) {
		bg = lColPurpleHi
	}
	lDrawRoundBox(img, newBtn, s(8), bg, lColNone)
	lDrawStr(img, a.fonts.bold, lColPurpleInk, T("+  New session"), newBtn, alignCenter, true)
	a.addHit(newBtn, "fresh", 0)
	y += s(46)

	navItems := []struct {
		label  string
		action string
	}{
		{T("Search  (Ctrl+K)"), "search"},
		{T("Agents"), "agents"},
		{T("Tools"), "tools"},
		{T("Skills"), "skills"},
		{T("Scheduler"), "scheduler"},
		{T("Files"), "files"},
	}
	for _, it := range navItems {
		r := linRect{pad, y, rc.R - pad, y + s(31)}
		if a.isHover(len(a.hits)) {
			lDrawRoundBox(img, r, s(7), lColHover, lColNone)
		}
		lDrawStr(img, a.fonts.body, lColText, it.label, linRect{r.L + s(10), r.T, r.R - s(8), r.B}, alignLeft, true)
		a.addHit(r, it.action, 0)
		y += s(33)
	}

	y += s(6)
	lDrawHLine(img, pad, rc.R-pad, y, lColLine)
	y += s(10)

	lDrawStr(img, a.fonts.small, lColDim, T("Recent sessions"), linRect{pad + s(6), y, rc.R - pad, y + s(20)}, alignLeft, true)
	y += s(24)

	// Reserve space for Update + Settings buttons at bottom
	bottomReserve := s(90)
	maxListY := rc.B - bottomReserve
	indices := a.st.filterSessions("")
	if len(indices) == 0 {
		a.sideScroll = 0
		lDrawStr(img, a.fonts.small, lColDim, T("No sessions yet"), linRect{pad + s(6), y, rc.R - pad, y + s(24)}, alignLeft, true)
	} else {
		visSlots := maxInt(1, (maxListY-y)/s(31))
		maxSideScroll := maxInt(0, len(indices)-visSlots)
		if a.sideScroll > maxSideScroll {
			a.sideScroll = maxSideScroll
		}
		if a.sideScroll < 0 {
			a.sideScroll = 0
		}
		for _, idx := range indices[a.sideScroll:] {
			if y+s(29) > maxListY {
				break
			}
			r := linRect{pad, y, rc.R - pad, y + s(29)}
			if idx == a.st.Active {
				lDrawRoundBox(img, r, s(7), lColCard, lColLine)
			} else if a.isHover(len(a.hits)) {
				lDrawRoundBox(img, r, s(7), lColHover, lColNone)
			}
			name := displayName(a.st.Items[idx].Name)
			lDrawStr(img, a.fonts.small, lColText, name, linRect{r.L + s(10), r.T, r.R - s(8), r.B}, alignLeft, true)
			a.addHit(r, "session_item", idx)
			y += s(31)
		}
	}

	// Bottom: Check for Updates + Settings
	setLineY := rc.B - bottomReserve + s(4)
	lDrawHLine(img, pad, rc.R-pad, setLineY, lColLine)

	updBtn := linRect{pad, setLineY + s(8), rc.R - pad, setLineY + s(40)}
	if a.isHover(len(a.hits)) {
		lDrawRoundBox(img, updBtn, s(7), lColHover, lColNone)
	}
	lDrawStr(img, a.fonts.small, lColPurple, "↻  "+T("Check for Updates"), linRect{updBtn.L + s(10), updBtn.T, updBtn.R - s(8), updBtn.B}, alignLeft, true)
	a.addHit(updBtn, "check_updates", 0)

	setBtn := linRect{pad, updBtn.B + s(4), rc.R - pad, rc.B - s(8)}
	if a.isHover(len(a.hits)) {
		lDrawRoundBox(img, setBtn, s(7), lColHover, lColNone)
	}
	lDrawStr(img, a.fonts.bold, lColText, T("⚙  Settings  (Ctrl+,)"), linRect{setBtn.L + s(10), setBtn.T, setBtn.R - s(8), setBtn.B}, alignLeft, true)
	a.addHit(setBtn, "settings", 0)
}

func (a *linGUIApp) paintTabs(img *image.RGBA, rc linRect, s func(int) int) {
	x := rc.L + s(8)
	if !a.st.Sidebar {
		openRC := linRect{x, rc.T + s(6), x + s(34), rc.B - s(6)}
		if a.isHover(len(a.hits)) {
			lDrawRoundBox(img, openRC, s(6), lColHover, lColNone)
		}
		lDrawStr(img, a.fonts.body, lColText, "≡", openRC, alignCenter, false)
		a.addHit(openRC, "toggle_sidebar", 0)
		x += s(40)
	}

	// Right controls: Session + Lang + Status
	sessW := s(72)
	sessRC := linRect{rc.R - sessW - s(8), rc.T + s(6), rc.R - s(8), rc.B - s(6)}
	if a.isHover(len(a.hits)) {
		lDrawRoundBox(img, sessRC, s(6), lColHover, lColNone)
	}
	lDrawStr(img, a.fonts.small, lColDim, T("Session"), sessRC, alignCenter, true)
	a.addHit(sessRC, "session_info", 0)

	langW := s(54)
	langRC := linRect{sessRC.L - langW - s(4), rc.T + s(6), sessRC.L - s(4), rc.B - s(6)}
	a.langBtnRC = langRC
	if a.isHover(len(a.hits)) {
		lDrawRoundBox(img, langRC, s(6), lColHover, lColNone)
	}
	lDrawStr(img, a.fonts.small, lColDim, strings.ToUpper(curLang)+" ▾", langRC, alignCenter, false)
	a.addHit(langRC, "lang_menu", 0)

	statusText := T("Key required")
	dotCol := lColAmber
	if a.st.activeProviderReady() {
		statusText = T("Ready")
		dotCol = lColGreen
	}
	provLbl := a.st.activeProviderName() + " · " + statusText
	statusW := lMeasureWidth(a.fonts.small, provLbl) + s(28)
	statusRC := linRect{langRC.L - statusW - s(8), rc.T + s(6), langRC.L - s(8), rc.B - s(6)}
	if statusRC.L > x+s(90) {
		if a.isHover(len(a.hits)) {
			lDrawRoundBox(img, statusRC, s(6), lColHover, lColNone)
		}
		lDrawDot(img, statusRC.L+s(10), (statusRC.T+statusRC.B)/2, s(4), dotCol)
		lDrawStr(img, a.fonts.small, lColDim, provLbl, linRect{statusRC.L + s(20), statusRC.T, statusRC.R - s(4), statusRC.B}, alignLeft, true)
		a.addHit(statusRC, "settings", 0)
	}

	maxTabX := statusRC.L - s(38)
	if statusRC.L <= x+s(90) {
		maxTabX = langRC.L - s(38)
	}

	tabW := s(165)
	if n := len(a.st.Tabs); n > 0 {
		avail := maxTabX - x
		if avail > 0 && n*tabW > avail {
			tabW = avail / n
			if tabW < s(82) {
				tabW = s(82)
			}
		}
	}

	for _, idx := range a.st.Tabs {
		if x+s(60) > maxTabX {
			break
		}
		w := tabW
		if x+w > maxTabX {
			w = maxTabX - x
		}
		tabRC := linRect{x, rc.T, x + w, rc.B - 1}
		if idx == a.st.Active {
			lFillRect(img, tabRC, lColTabOn)
			lFillRect(img, linRect{tabRC.L, tabRC.B - s(3), tabRC.R, tabRC.B}, lColPurple)
		} else if a.isHover(len(a.hits)) {
			lFillRect(img, tabRC, lColHover)
		}
		textCol := lColDim
		if idx == a.st.Active {
			textCol = lColText
		}
		titleRC := linRect{tabRC.L + s(10), tabRC.T, tabRC.R - s(26), tabRC.B}
		lDrawStr(img, a.fonts.small, textCol, displayName(a.st.Items[idx].Name), titleRC, alignLeft, true)
		a.addHit(titleRC, "select_tab", idx)

		closeRC := linRect{tabRC.R - s(24), tabRC.T + s(9), tabRC.R - s(4), tabRC.B - s(9)}
		if a.isHover(len(a.hits)) {
			lDrawRoundBox(img, closeRC, s(4), lColCard, lColNone)
		}
		lDrawStr(img, a.fonts.small, lColDim, "×", closeRC, alignCenter, false)
		a.addHit(closeRC, "close_tab", idx)
		x += w + s(2)
	}

	plusRC := linRect{x + s(4), rc.T + s(7), x + s(32), rc.B - s(7)}
	if plusRC.R < sessRC.L {
		if a.isHover(len(a.hits)) {
			lDrawRoundBox(img, plusRC, s(6), lColHover, lColNone)
		}
		lDrawStr(img, a.fonts.body, lColText, "+", plusRC, alignCenter, false)
		a.addHit(plusRC, "fresh", 0)
	}
}

func (a *linGUIApp) paintHero(img *image.RGBA, rc linRect, s func(int) int) {
	cx := (rc.L + rc.R) / 2
	if a.heroImg != nil {
		hb := a.heroImg.Bounds()
		hw, hh := hb.Dx(), hb.Dy()
		drawW := rc.W() - s(36)
		if drawW > s(760) {
			drawW = s(760)
		}
		if drawW < s(220) {
			drawW = rc.W() - s(12)
		}
		drawH := drawW * hh / hw
		maxH := rc.H() * 42 / 100
		if drawH > maxH && maxH > s(48) {
			drawH = maxH
			drawW = drawH * hw / hh
		}
		totalH := drawH + s(10) + s(44) + s(20) + s(40)
		topY := rc.T + (rc.H()-totalH)/2
		if topY < rc.T+s(8) {
			topY = rc.T + s(8)
		}
		dx := cx - drawW/2
		lDrawImageScaled(img, a.heroImg, linRect{dx, topY, dx + drawW, topY + drawH})

		titleY := topY + drawH + s(6)
		lDrawStr(img, a.fonts.title, lColText, T("What should we do today?"), linRect{rc.L + s(20), titleY, rc.R - s(20), titleY + s(44)}, alignCenter, true)
		a.paintPresetButtons(img, rc, cx, titleY+s(44)+s(18), s)
		return
	}

	cy := (rc.T+rc.B)/2 - s(16)
	lDrawVLogo(img, cx-s(36), cy-s(96), s(72), s(56), lColPurple)
	lDrawStr(img, a.fonts.title, lColText, T("What should we do today?"), linRect{rc.L + s(20), cy - s(26), rc.R - s(20), cy + s(22)}, alignCenter, true)
	a.paintPresetButtons(img, rc, cx, cy+s(40), s)
}

func (a *linGUIApp) paintPresetButtons(img *image.RGBA, rc linRect, cx, by int, s func(int) int) {
	btnW := s(156)
	gap := s(14)
	totalW := btnW*3 + gap*2
	if totalW > rc.W()-s(32) {
		btnW = (rc.W() - s(32) - gap*2) / 3
		totalW = btnW*3 + gap*2
	}
	bx := cx - totalW/2
	for i, title := range defaultPresetTitles {
		br := linRect{bx, by, bx + btnW, by + s(40)}
		border := lColLineInput
		bg := lColSide
		if a.isHover(len(a.hits)) {
			bg = lColHover
			border = lColPurple
		}
		lDrawRoundBox(img, br, s(9), bg, border)
		lDrawStr(img, a.fonts.body, lColText, T(title), br, alignCenter, true)
		a.addHit(br, "preset", i)
		bx += btnW + gap
	}
}

func (a *linGUIApp) paintChat(img *image.RGBA, rc linRect, cur *uiSession, s func(int) int) {
	maxW := rc.W() - s(48)
	capW := s(860)
	if a.focusMode {
		capW = rc.W() - s(64)
		if capW > s(1240) {
			capW = s(1240)
		}
	}
	if maxW > capW {
		maxW = capW
	}
	if maxW < s(200) {
		maxW = rc.W() - s(16)
	}
	baseX := rc.L + (rc.W()-maxW)/2

	// Precompute layouts (with Markdown cache) for accurate scrolling
	type msgLayout struct {
		uW, uH   int
		mdLines  []mdVisualLine
		mdH      int
		hasCalls bool
	}
	layouts := make([]msgLayout, len(cur.Log))
	total := s(16)
	lhBody := faceLineHeight(a.fonts.body) + 3
	if len(a.mdCache) > 256 {
		a.mdCache = map[mdCacheKey]mdCacheVal{}
	}
	for i, m := range cur.Log {
		uMaxW := maxW * 82 / 100
		uTextW := lMeasureWidth(a.fonts.body, m.User)
		uW := minInt(maxInt(uTextW+s(30), s(64)), uMaxW)
		uLines := lWrapPlain(a.fonts.body, m.User, uW-s(28))
		uH := len(uLines)*lhBody + s(18)

		key := mdCacheKey{text: m.Reply, maxW: maxW - s(32), zoom: a.st.Zoom}
		cv, ok := a.mdCache[key]
		if !ok {
			lines, h := layoutMarkdown(&a.fonts, m.Reply, maxW-s(32))
			cv = mdCacheVal{lines: lines, h: h}
			a.mdCache[key] = cv
		}
		layouts[i] = msgLayout{uW: uW, uH: uH, mdLines: cv.lines, mdH: cv.h, hasCalls: len(m.Calls) > 0}
		total += uH + s(12) + s(22)
		if len(m.Calls) > 0 {
			total += s(22)
		}
		total += cv.h + s(26) + s(30) + s(14)
	}
	total += s(16)
	a.contentH = total
	maxScroll := a.contentH - rc.H()
	if maxScroll < 0 {
		maxScroll = 0
	}
	if a.scrollY > maxScroll {
		a.scrollY = maxScroll
	}
	if a.scrollY < 0 {
		a.scrollY = 0
	}

	a.chatLines = a.chatLines[:0]
	y := rc.T + s(16) - a.scrollY
	for i, m := range cur.Log {
		lay := layouts[i]

		// User bubble (right aligned, selectable)
		uRC := linRect{baseX + maxW - lay.uW, y, baseX + maxW, y + lay.uH}
		if uRC.B >= rc.T && uRC.T <= rc.B {
			lDrawRoundBox(img, uRC.intersect(rc), s(12), lColUserBg, lColUserLine)
		}
		lDrawWrappedSel(img, a.fonts.body, lColText, m.User, linRect{uRC.L + s(14), uRC.T + s(9), uRC.R - s(14), uRC.B - s(9)}, rc, i, a.chatSel, &a.chatLines)
		y += lay.uH + s(12)

		// Assistant header
		hdrRC := linRect{baseX, y, baseX + maxW, y + s(20)}
		if hdrRC.B >= rc.T && hdrRC.T <= rc.B {
			lDrawStr(img, a.fonts.bold, lColPurple, "Vaio", hdrRC.intersect(rc), alignLeft, false)
			vw := lMeasureWidth(a.fonts.bold, "Vaio")
			prov := m.Provider
			if prov == "" {
				prov = a.st.activeProviderName()
			}
			sub := fmt.Sprintf("  ·  %s  ·  %s", T(m.Agent), prov)
			lDrawStr(img, a.fonts.small, lColDim, sub, linRect{baseX + vw, y, baseX + maxW, y + s(20)}.intersect(rc), alignLeft, true)
		}
		y += s(22)

		if lay.hasCalls {
			callStr := strings.Join(m.Calls, " → ")
			cRC := linRect{baseX, y, baseX + maxW, y + s(20)}
			if cRC.B >= rc.T && cRC.T <= rc.B {
				lDrawStr(img, a.fonts.mono, lColPurpleHi, callStr, cRC.intersect(rc), alignLeft, true)
			}
			y += s(22)
		}

		// Reply card (selectable Markdown)
		cardH := lay.mdH + s(22)
		cardRC := linRect{baseX, y, baseX + maxW, y + cardH}
		if cardRC.B >= rc.T && cardRC.T <= rc.B {
			lDrawRoundBox(img, cardRC.intersect(rc), s(12), lColBotBg, lColBotLine)
		}
		drawMarkdownLinesSel(img, &a.fonts, lay.mdLines, baseX+s(16), y+s(11), maxW-s(32), rc, m.Err, i, a.chatSel, &a.chatLines)
		y += cardH + s(6)

		// Action row (Copy / Edit)
		if y+s(24) >= rc.T && y <= rc.B {
			cpRC := linRect{baseX, y, baseX + s(74), y + s(24)}
			if cpRC.T >= rc.T && cpRC.B <= rc.B {
				if a.isHover(len(a.hits)) {
					lDrawRoundBox(img, cpRC, s(5), lColHover, lColNone)
				}
				lDrawStr(img, a.fonts.small, lColDim, T("Copy"), cpRC, alignCenter, true)
				a.addHit(cpRC, "copy_msg", i)
			}

			edRC := linRect{baseX + s(80), y, baseX + s(154), y + s(24)}
			if edRC.T >= rc.T && edRC.B <= rc.B {
				if a.isHover(len(a.hits)) {
					lDrawRoundBox(img, edRC, s(5), lColHover, lColNone)
				}
				lDrawStr(img, a.fonts.small, lColDim, T("Edit"), edRC, alignCenter, true)
				a.addHit(edRC, "edit_msg", i)
			}
		}
		y += s(30) + s(14)
	}

	// Highlight and make URLs in chat lines clickable with a single click
	a.chatURLs = a.chatURLs[:0]
	for _, cl := range a.chatLines {
		clRC := linRect{cl.x, cl.y, cl.x + cl.w, cl.y + cl.h}
		if clRC.B < rc.T || clRC.T > rc.B {
			continue
		}
		txt := string(cl.runes)
		off := 0
		for off < len(txt) {
			idx := strings.Index(txt[off:], "http://")
			idx2 := strings.Index(txt[off:], "https://")
			if idx2 >= 0 && (idx < 0 || idx2 < idx) {
				idx = idx2
			}
			if idx < 0 {
				break
			}
			start := off + idx
			end := start
			for end < len(txt) && !strings.ContainsRune(" \t\r\n<>\"')]}", rune(txt[end])) {
				end++
			}
			rawURL := strings.TrimRight(txt[start:end], ".,;:!?")
			if len(rawURL) > 10 {
				x1 := cl.x + lMeasureWidth(cl.face, txt[:start])
				x2 := cl.x + lMeasureWidth(cl.face, txt[:start+len(rawURL)])
				if x2 > clRC.R {
					x2 = clRC.R
				}
				uRC := linRect{x1, clRC.T, x2, clRC.B}.intersect(rc)
				if uRC.W() > 4 && uRC.H() > 4 {
					lDrawHLine(img, uRC.L, uRC.R, uRC.B-2, lColPurpleHi)
					urlIdx := len(a.chatURLs)
					a.chatURLs = append(a.chatURLs, rawURL)
					a.addHit(uRC, "open_url", urlIdx)
				}
			}
			off = end
		}
	}

	// Interactive scrollbar (arrows + track + draggable thumb)
	if maxScroll > 0 {
		barW := maxInt(s(14), 12)
		arrowH := maxInt(s(18), 16)
		bx := rc.R - barW - s(3)
		a.scrollUpRC = linRect{bx, rc.T + s(4), bx + barW, rc.T + s(4) + arrowH}
		a.scrollDownRC = linRect{bx, rc.B - s(4) - arrowH, bx + barW, rc.B - s(4)}
		a.scrollTrackRC = linRect{bx, a.scrollUpRC.B + 2, bx + barW, a.scrollDownRC.T - 2}

		trackBg := lRGB(18, 17, 26)
		lDrawRoundBox(img, linRect{bx, a.scrollUpRC.T, bx + barW, a.scrollDownRC.B}, s(5), trackBg, lColLine)
		lDrawStr(img, a.fonts.small, lColDim, "▲", a.scrollUpRC, alignCenter, false)
		lDrawStr(img, a.fonts.small, lColDim, "▼", a.scrollDownRC, alignCenter, false)

		trackH := a.scrollTrackRC.H()
		if trackH > 12 {
			thumbH := trackH * rc.H() / a.contentH
			if thumbH < s(30) {
				thumbH = s(30)
			}
			if thumbH > trackH {
				thumbH = trackH
			}
			thumbY := a.scrollTrackRC.T
			if trackH > thumbH {
				thumbY += (trackH - thumbH) * a.scrollY / maxScroll
			}
			a.scrollThumbRC = linRect{bx + 2, thumbY, bx + barW - 2, thumbY + thumbH}
			thumbCol := lColLineInput
			if a.scrollDragging {
				thumbCol = lColPurpleHi
			} else if a.scrollHover {
				thumbCol = lColPurple
			}
			lDrawRoundBox(img, a.scrollThumbRC, (barW-4)/2, thumbCol, lColNone)
		}
	} else {
		a.scrollUpRC = linRect{}
		a.scrollDownRC = linRect{}
		a.scrollTrackRC = linRect{}
		a.scrollThumbRC = linRect{}
	}
}

func (a *linGUIApp) maxChatScroll() int {
	if a.stageRect.H() <= 0 || a.contentH <= a.stageRect.H() {
		return 0
	}
	return a.contentH - a.stageRect.H()
}

func (a *linGUIApp) scrollChatBy(delta int) {
	maxS := a.maxChatScroll()
	a.scrollY += delta
	if a.scrollY < 0 {
		a.scrollY = 0
	}
	if a.scrollY > maxS {
		a.scrollY = maxS
	}
}

func (a *linGUIApp) dragScrollbarTo(mouseY int) {
	maxS := a.maxChatScroll()
	if maxS <= 0 {
		return
	}
	trackH := a.scrollTrackRC.H()
	thumbH := a.scrollThumbRC.H()
	span := trackH - thumbH
	if span <= 0 {
		return
	}
	pos := mouseY - a.scrollDragOffY - a.scrollTrackRC.T
	if pos < 0 {
		pos = 0
	}
	if pos > span {
		pos = span
	}
	a.scrollY = pos * maxS / span
}

func (a *linGUIApp) paintInputBar(img *image.RGBA, rc linRect, s func(int) int) {
	cwdLabel := filepath.Base(a.st.CWD)
	if cwdLabel == "" || cwdLabel == "." {
		cwdLabel = a.st.CWD
	}
	fW := lMeasureWidth(a.fonts.small, cwdLabel) + s(26)
	if fW > rc.W()/3 {
		fW = rc.W() / 3
	}
	fRC := linRect{rc.L, rc.T + s(3), rc.L + fW, rc.B - s(3)}
	lDrawRoundBox(img, fRC, s(7), lColSide, lColLine)
	lDrawStr(img, a.fonts.small, lColText, cwdLabel, linRect{fRC.L + s(8), fRC.T, fRC.R - s(8), fRC.B}, alignLeft, true)
	a.addHit(fRC, "workspace", 0)

	attLabel := "Attach"
	if len(a.pendingNames) > 0 {
		attLabel = fmt.Sprintf("Attach (%d)", len(a.pendingNames))
	}
	attW := lMeasureWidth(a.fonts.small, attLabel) + s(18)
	attRC := linRect{fRC.R + s(6), rc.T + s(3), fRC.R + s(6) + attW, rc.B - s(3)}
	lDrawRoundBox(img, attRC, s(7), lColSide, lColLine)
	lDrawStr(img, a.fonts.small, lColText, attLabel, attRC, alignCenter, true)
	a.addHit(attRC, "attach", 0)

	sendW := s(76)
	sendRC := linRect{rc.R - sendW, rc.T + s(2), rc.R, rc.B - s(2)}
	sendBg := lColPurple
	sendLabel := T("Send")
	sendFg := lColPurpleInk
	if a.st.Working {
		sendBg = lColCard
		sendLabel = "…"
		sendFg = lColDim
	} else if a.isHover(len(a.hits)) {
		sendBg = lColPurpleHi
	}
	lDrawRoundBox(img, sendRC, s(8), sendBg, lColNone)
	lDrawStr(img, a.fonts.bold, sendFg, sendLabel, sendRC, alignCenter, false)
	a.addHit(sendRC, "send", 0)

	cur := a.st.current()
	mName := T("Model")
	mProv := ""
	if cur.Model >= 0 && cur.Model < len(a.st.Models) {
		mName = a.st.Models[cur.Model]
		mProv = modelProviderLabel(a.st.ModelIDs[cur.Model])
	}
	label := mName
	provW := 0
	if mProv != "" {
		provW = lMeasureWidth(a.fonts.small, mProv) + s(10)
	}
	mW := lMeasureWidth(a.fonts.small, label+" ▾") + provW + s(24)
	if mW > rc.W()*46/100 {
		mW = rc.W() * 46 / 100
	}
	mRC := linRect{sendRC.L - mW - s(8), rc.T + s(3), sendRC.L - s(8), rc.B - s(3)}
	if mRC.L > attRC.R+s(6) {
		lDrawRoundBox(img, mRC, s(7), lColSide, lColLine)
		if mProv != "" && mW > provW+s(48) {
			pillRC := linRect{mRC.R - provW - s(18), mRC.T + s(4), mRC.R - s(18), mRC.B - s(4)}
			lDrawRoundBox(img, pillRC, s(4), lRGB(26, 24, 38), lColLine)
			lDrawStr(img, a.fonts.small, lColDim, mProv, pillRC, alignCenter, true)
			lDrawStr(img, a.fonts.small, lColText, label, linRect{mRC.L + s(8), mRC.T, pillRC.L - s(6), mRC.B}, alignLeft, true)
			lDrawStr(img, a.fonts.small, lColDim, "▾", linRect{mRC.R - s(16), mRC.T, mRC.R - s(4), mRC.B}, alignCenter, false)
		} else {
			lDrawStr(img, a.fonts.small, lColText, label+" ▾", linRect{mRC.L + s(8), mRC.T, mRC.R - s(8), mRC.B}, alignCenter, true)
		}
		a.addHit(mRC, "models", 0)
	}
}

func (a *linGUIApp) paintFooter(img *image.RGBA, rc linRect, s func(int) int) {
	pad := s(12)
	modeW := maxInt(lMeasureWidth(a.fonts.small, T("Full access"))+s(18), s(80))
	modeRC := linRect{rc.L + pad, rc.T + s(5), rc.L + pad + modeW, rc.B - s(5)}
	if a.isHover(len(a.hits)) {
		lDrawRoundBox(img, modeRC, s(5), lColHover, lColNone)
	}
	lDrawStr(img, a.fonts.small, lColGreen, T("Full access"), modeRC, alignCenter, true)
	a.addHit(modeRC, "mode", 0)

	cur := a.st.current()
	agName := T(defaultAgents[cur.Agent])
	agW := lMeasureWidth(a.fonts.small, agName) + s(18)
	agRC := linRect{modeRC.R + s(8), rc.T + s(5), modeRC.R + s(8) + agW, rc.B - s(5)}
	if a.isHover(len(a.hits)) {
		lDrawRoundBox(img, agRC, s(5), lColHover, lColNone)
	}
	lDrawStr(img, a.fonts.small, lColDim, agName, agRC, alignCenter, true)
	a.addHit(agRC, "agents", 0)

	stepTxt := fmt.Sprintf(T("%d / %d steps"), cur.Steps, a.st.MaxSteps)
	stepW := lMeasureWidth(a.fonts.small, stepTxt) + s(10)
	stepRC := linRect{rc.R - pad - stepW, rc.T + s(5), rc.R - pad, rc.B - s(5)}
	lDrawStr(img, a.fonts.small, lColDim, stepTxt, stepRC, alignRight, false)

	zPlusRC := linRect{stepRC.L - s(34), rc.T + s(6), stepRC.L - s(8), rc.B - s(6)}
	if a.isHover(len(a.hits)) {
		lDrawRoundBox(img, zPlusRC, s(5), lColHover, lColLine)
	}
	lDrawStr(img, a.fonts.small, lColText, "A+", zPlusRC, alignCenter, false)
	a.addHit(zPlusRC, "zoom_in", 0)

	zPctTxt := fmt.Sprintf("%d%%", a.st.Zoom)
	zPctRC := linRect{zPlusRC.L - s(46), rc.T + s(6), zPlusRC.L - s(2), rc.B - s(6)}
	if a.isHover(len(a.hits)) {
		lDrawRoundBox(img, zPctRC, s(5), lColHover, lColNone)
	}
	lDrawStr(img, a.fonts.small, lColDim, zPctTxt, zPctRC, alignCenter, false)
	a.addHit(zPctRC, "zoom_reset", 0)

	zMinRC := linRect{zPctRC.L - s(28), rc.T + s(6), zPctRC.L - s(2), rc.B - s(6)}
	if a.isHover(len(a.hits)) {
		lDrawRoundBox(img, zMinRC, s(5), lColHover, lColLine)
	}
	lDrawStr(img, a.fonts.small, lColText, "A−", zMinRC, alignCenter, false)
	a.addHit(zMinRC, "zoom_out", 0)
}

func (a *linGUIApp) handleAction(action string, idx int) {
	switch action {
	case "toggle_sidebar":
		a.st.Sidebar = !a.st.Sidebar
		a.savePrefs()
	case "focus_mode":
		a.toggleFocusMode()
	case "fresh":
		a.st.current().Draft = a.inputEdit.String()
		a.st.fresh()
		a.scrollY = 0
		a.inputEdit.SetText(a.st.current().Draft)
		a.saveSessions()
	case "select_tab", "session_item":
		a.st.current().Draft = a.inputEdit.String()
		a.st.selectTab(idx)
		a.scrollY = 999999
		a.inputEdit.SetText(a.st.current().Draft)
		a.saveSessions()
	case "close_tab":
		a.st.current().Draft = a.inputEdit.String()
		a.st.closeTab(idx)
		a.scrollY = 999999
		a.inputEdit.SetText(a.st.current().Draft)
		a.saveSessions()
	case "preset":
		if idx >= 0 && idx < len(defaultPresets) {
			txt := T(defaultPresets[idx])
			a.inputEdit.SetText(txt)
			a.st.current().Draft = txt
		}
	case "send":
		a.submitInput()
	case "copy_msg":
		cur := a.st.current()
		if idx >= 0 && idx < len(cur.Log) {
			a.x11.setClipboard(cur.Log[idx].Reply)
			a.showToast(T("Copied"))
		}
	case "edit_msg":
		cur := a.st.current()
		if idx >= 0 && idx < len(cur.Log) {
			a.inputEdit.SetText(cur.Log[idx].User)
			cur.Draft = cur.Log[idx].User
		}
	case "zoom_in":
		a.adjustZoom(10, false)
	case "zoom_out":
		a.adjustZoom(-10, false)
	case "zoom_reset":
		a.adjustZoom(0, true)
	case "settings":
		a.openSettingsModal()
	case "check_updates":
		a.openUpdatesModal()
	case "search":
		a.openSearchModal()
	case "agents":
		a.openAgentsModal()
	case "models":
		a.openModelsModal()
	case "tools":
		a.openToolsModal()
	case "skills":
		a.openSkillsModal()
	case "open_url":
		if idx >= 0 && idx < len(a.chatURLs) {
			openPage(a.chatURLs[idx])
		}
	case "scheduler":
		a.openSchedulerModal()
	case "files", "workspace":
		a.openFilesModal()
	case "attach":
		a.openAttachModal()
	case "lang_menu":
		a.showLanguagePopup()
	case "session_info":
		a.openSessionModal()
	case "mode":
		a.openInfoModal(T("Full access enabled"), T("File writes and shell commands run without per-action confirmation. The Windows build runs elevated as Administrator. File contents and command outputs may be sent to OpenCode Go."))
	}
}

func (a *linGUIApp) showLanguagePopup() {
	var items []linMenuItem
	for i, l := range guiLangs {
		lbl := l.Name
		if l.Code == curLang {
			lbl = "✓ " + lbl
		}
		items = append(items, linMenuItem{label: lbl, action: "set_lang", idx: i})
	}
	a.showPopupMenu(a.langBtnRC.L-a.st.scale(80), a.langBtnRC.B+4, items)
}

func (a *linGUIApp) showSessionContextMenu(idx, x, y int) {
	items := []linMenuItem{
		{label: T("Rename"), action: "ctx_rename", idx: idx},
		{label: T("Clear session"), action: "ctx_clear", idx: idx},
		{sep: true},
		{label: T("Delete session"), action: "ctx_delete", idx: idx},
	}
	a.showPopupMenu(x, y, items)
}

func (a *linGUIApp) chatPosAt(mx, my int) (chatSelPos, bool) {
	if len(a.chatLines) == 0 {
		return chatSelPos{}, false
	}
	best := -1
	bestDist := 1 << 30
	for i := range a.chatLines {
		ln := &a.chatLines[i]
		if my >= ln.y && my < ln.y+ln.h {
			return chatSelPos{line: i, col: ln.colAtX(mx)}, true
		}
		cy := ln.y + ln.h/2
		d := my - cy
		if d < 0 {
			d = -d
		}
		if d < bestDist {
			bestDist = d
			best = i
		}
	}
	if best >= 0 {
		return chatSelPos{line: best, col: a.chatLines[best].colAtX(mx)}, true
	}
	return chatSelPos{}, false
}

func (a *linGUIApp) selectedChatText() string {
	if !a.chatSel.hasSelection() || len(a.chatLines) == 0 {
		return ""
	}
	s, e := a.chatSel.ordered()
	if s.line < 0 {
		s.line = 0
	}
	if e.line >= len(a.chatLines) {
		e.line = len(a.chatLines) - 1
	}
	var b strings.Builder
	for i := s.line; i <= e.line; i++ {
		if i > s.line {
			b.WriteByte('\n')
		}
		rn := a.chatLines[i].runes
		c0, c1 := lineSelectionCols(i, len(rn), a.chatSel)
		if c1 > c0 {
			b.WriteString(string(rn[c0:c1]))
		}
	}
	return b.String()
}

func (a *linGUIApp) showChatContextMenu(x, y int) {
	var items []linMenuItem
	if a.chatSel.hasSelection() {
		items = append(items, linMenuItem{label: T("Copy"), action: "ctx_copy_sel"}, linMenuItem{sep: true})
	}
	items = append(items,
		linMenuItem{label: T("Copy last reply"), action: "ctx_copy_last"},
		linMenuItem{sep: true},
		linMenuItem{label: T("Export Markdown..."), action: "ctx_export_md"},
		linMenuItem{label: T("Export JSON..."), action: "ctx_export_json"},
		linMenuItem{sep: true},
		linMenuItem{label: T("Clear session"), action: "ctx_clear", idx: a.st.Active},
	)
	a.showPopupMenu(x, y, items)
}

func (a *linGUIApp) showPopupMenu(x, y int, items []linMenuItem) {
	s := a.st.scale
	w := s(170)
	h := 12
	for _, it := range items {
		if it.sep {
			h += 9
			continue
		}
		tw := lMeasureWidth(a.fonts.small, it.label) + s(28)
		if tw > w {
			w = tw
		}
		h += s(30)
	}
	if x+w > a.w-8 {
		x = a.w - w - 8
	}
	if y+h > a.h-8 {
		y = a.h - h - 8
	}
	if x < 8 {
		x = 8
	}
	if y < 8 {
		y = 8
	}
	a.popup = &linPopupMenu{x: x, y: y, w: w, h: h, items: items}
}

func (a *linGUIApp) paintPopupMenu(img *image.RGBA, s func(int) int) {
	p := a.popup
	lDrawRoundBox(img, linRect{p.x, p.y, p.x + p.w, p.y + p.h}, s(8), lColCard, lColLineInput)
	iy := p.y + 6
	itemH := s(30)
	for _, it := range p.items {
		if it.sep {
			lDrawHLine(img, p.x+8, p.x+p.w-8, iy+4, lColLine)
			iy += 9
			continue
		}
		lDrawStr(img, a.fonts.small, lColText, it.label, linRect{p.x + s(12), iy, p.x + p.w - s(10), iy + itemH}, alignLeft, true)
		iy += itemH
	}
}

func (a *linGUIApp) handlePopupAction(action string, idx int) {
	switch action {
	case "set_lang":
		if idx >= 0 && idx < len(guiLangs) {
			setLang(guiLangs[idx].Code)
			a.st.Lang = curLang
			a.savePrefs()
		}
	case "ctx_rename":
		a.st.selectTab(idx)
		a.openSessionModal()
	case "ctx_clear":
		if a.st.Working {
			a.showToast(T("Wait for the current task to finish"))
			return
		}
		a.st.clearSession(idx)
		a.scrollY = 0
		a.saveSessions()
		a.showToast(T("Session cleared"))
	case "ctx_delete":
		if a.st.Working {
			a.showToast(T("Wait for the current task to finish"))
			return
		}
		a.st.current().Draft = a.inputEdit.String()
		a.st.deleteSession(idx)
		a.scrollY = 999999
		a.inputEdit.SetText(a.st.current().Draft)
		a.saveSessions()
		a.showToast(T("Session deleted"))
	case "ctx_copy_sel":
		if sel := a.selectedChatText(); sel != "" {
			a.x11.setClipboard(sel)
			a.showToast(T("Copied"))
		}
	case "ctx_copy_last":
		cur := a.st.current()
		if len(cur.Log) > 0 {
			a.x11.setClipboard(cur.Log[len(cur.Log)-1].Reply)
			a.showToast(T("Copied last reply"))
		}
	case "ctx_export_md":
		a.exportCurrentSession(true)
	case "ctx_export_json":
		a.exportCurrentSession(false)
	case "pick_slash":
		if idx >= 0 && idx < len(a.slashItems) {
			txt := "/" + a.slashItems[idx].Name + " "
			a.inputEdit.SetText(txt)
			a.st.current().Draft = txt
			a.dirty = true
		}
	}
}

func (a *linGUIApp) checkSlashPopup() {
	if a.modal != nil {
		return
	}
	v := a.inputEdit.String()
	if !strings.HasPrefix(v, "/") || strings.Contains(v, " ") || strings.Contains(v, "\n") {
		if a.popup != nil {
			a.popup = nil
			a.dirty = true
		}
		return
	}
	hits := filterSkills(strings.TrimPrefix(v, "/"))
	if len(hits) == 0 {
		a.popup = nil
		a.dirty = true
		return
	}
	a.slashItems = hits
	var items []linMenuItem
	for i, sk := range hits {
		label := "/" + sk.Name
		if !sk.Builtin {
			label += " [learned]"
		}
		items = append(items, linMenuItem{label: label, action: "pick_slash", idx: i})
	}
	py := a.h - a.st.scale(150+len(items)*26)
	if py < a.st.scale(40) {
		py = a.st.scale(40)
	}
	px := a.st.scale(20)
	if a.st.Sidebar && !a.focusMode {
		px = a.sideRect.R + a.st.scale(20)
	}
	a.showPopupMenu(px, py, items)
	a.dirty = true
}

func (a *linGUIApp) openAttachModal() {
	s := a.st.scale
	ed := newLinTextEdit("", false, false, "/path/to/photo.png or document.txt")
	m := &linModal{
		kind:      "attach",
		title:     T("Attach file"),
		w:         s(520),
		h:         s(230),
		edits:     []*linTextEdit{ed},
		focusEdit: 0,
	}
	doAttach := func() {
		p := strings.TrimSpace(ed.String())
		if p == "" {
			a.modal = nil
			return
		}
		doc, img, name, err := loadAttachmentFile(p)
		if err != nil {
			a.showToast(err.Error())
			return
		}
		if img != "" {
			a.pendingImages = append(a.pendingImages, img)
		}
		if doc != "" {
			a.pendingDocs = append(a.pendingDocs, doc)
		}
		a.pendingNames = append(a.pendingNames, name)
		a.modal = nil
		a.dirty = true
		a.showToast("Attached: " + name)
	}
	m.submitFn = func(mod *linModal) { doAttach() }
	m.paintFn = func(mod *linModal, img *image.RGBA, rc linRect, s func(int) int) {
		pad := s(16)
		y := rc.T + pad
		lDrawStr(img, a.fonts.small, lColDim, "Image (PNG/JPG/WEBP) or text document path:", linRect{rc.L + pad, y, rc.R - pad, y + s(20)}, alignLeft, true)
		y += s(26)
		ed.rc = linRect{rc.L + pad, y, rc.R - pad, y + s(32)}
		ed.draw(img, a.fonts.body, mod.focusEdit == 0, a.caretOn, true)
		y += s(46)
		btnW := s(100)
		a.drawModalBtn(mod, img, linRect{rc.R - pad - btnW, y, rc.R - pad, y + s(32)}, "Attach", "do_attach", 0, true, s)
		if len(a.pendingNames) > 0 {
			a.drawModalBtn(mod, img, linRect{rc.L + pad, y, rc.L + pad + s(110), y + s(32)}, "Clear all", "clear_att", 0, false, s)
		}
	}
	m.clickFn = func(mod *linModal, action string, idx int) {
		switch action {
		case "close":
			a.modal = nil
		case "do_attach":
			doAttach()
		case "clear_att":
			a.pendingImages = nil
			a.pendingDocs = nil
			a.pendingNames = nil
			a.modal = nil
			a.dirty = true
		}
	}
	a.modal = m
	a.dirty = true
}

func (a *linGUIApp) exportCurrentSession(md bool) {
	name := defaultExportName(md)
	dest := filepath.Join(a.st.CWD, name)
	// Try native Linux save dialog if zenity or kdialog is available
	if p, err := exec.LookPath("zenity"); err == nil {
		if out, err := exec.Command(p, "--file-selection", "--save", "--confirm-overwrite", "--filename="+dest).Output(); err == nil {
			if s := strings.TrimSpace(string(out)); s != "" {
				dest = s
			}
		} else {
			return
		}
	}
	var data []byte
	if md {
		data = []byte(a.st.exportMarkdown(a.st.Active))
	} else {
		var err error
		data, err = a.st.exportJSON(a.st.Active)
		if err != nil {
			a.showToast(T("Export failed: ") + err.Error())
			return
		}
	}
	if err := os.WriteFile(dest, data, 0600); err != nil {
		a.showToast(T("Write failed: ") + err.Error())
		return
	}
	a.showToast(T("Saved: ") + filepath.Base(dest))
}

func (a *linGUIApp) submitInput() {
	v := strings.TrimSpace(a.inputEdit.String())
	if v == "" && len(a.pendingImages) == 0 && len(a.pendingDocs) == 0 {
		return
	}
	a.popup = nil
	fullText := v
	if strings.HasPrefix(v, "/") {
		parts := strings.SplitN(v, " ", 2)
		cmd := parts[0]
		arg := ""
		if len(parts) > 1 {
			arg = strings.TrimSpace(parts[1])
		}
		if expanded, _, ok := expandSkillInput(v); ok {
			fullText = expanded
		} else {
			a.inputEdit.SetText("")
			a.st.current().Draft = ""
			switch cmd {
			case "/clear":
				if !a.st.Working {
					a.st.clearSession(a.st.Active)
					a.scrollY = 0
					a.saveSessions()
					a.showToast(T("Session cleared"))
				}
			case "/exit", "/quit":
				a.handleAction("close_tab", a.st.Active)
			case "/save":
				md := strings.HasSuffix(strings.ToLower(arg), ".md") || arg == ""
				a.exportCurrentSession(md)
			case "/model":
				if arg != "" {
					idx := a.st.ensureModel(arg)
					a.st.current().Model = idx
					a.cfg.Model = a.st.ModelIDs[idx]
					a.savePrefs()
					a.showToast(T("Model: ") + a.st.Models[idx])
				} else {
					a.openModelsModal()
				}
			case "/skills":
				a.openSkillsModal()
			case "/learn":
				nm, pr, _ := strings.Cut(arg, " ")
				sk, err := saveUserSkill(nm, "", pr)
				if err != nil {
					a.showToast("Usage: /learn <name> <instructions>")
				} else {
					a.showToast("Learned /" + sk.Name)
				}
			case "/auto":
				a.handleAction("mode", 0)
			default:
				a.openInfoModal(T("Commands"), formatSkillsSummary())
			}
			return
		}
	}

	if !a.st.activeProviderReady() {
		a.openSettingsModal()
		return
	}
	if a.st.Working {
		a.showToast(T("A task is already running"))
		return
	}

	imgs := append([]string(nil), a.pendingImages...)
	docs := append([]string(nil), a.pendingDocs...)
	names := append([]string(nil), a.pendingNames...)
	a.pendingImages = nil
	a.pendingDocs = nil
	a.pendingNames = nil
	if len(docs) > 0 {
		if fullText != "" {
			fullText += "\n\n"
		}
		fullText += strings.Join(docs, "\n\n")
	}
	if fullText == "" && len(imgs) > 0 {
		fullText = "Inspect the attached image(s)."
	}
	displayUser := v
	if displayUser == "" {
		displayUser = "(attachment)"
	}
	if len(names) > 0 {
		displayUser += "\n📎 " + strings.Join(names, ", ")
	}

	cur := a.st.current()
	if len(cur.Log) == 0 {
		titleSrc := v
		if titleSrc == "" {
			titleSrc = "Attachment"
		}
		cur.Name = sessionTitleFromPrompt(titleSrc)
	}
	cur.Log = append(cur.Log, uiMsg{
		User:     displayUser,
		Agent:    defaultAgents[cur.Agent],
		Provider: a.st.activeProviderName(),
		Reply:    T("Working…"),
	})
	msgIdx := len(cur.Log) - 1
	cur.Draft = ""
	cur.Steps = 0
	a.inputEdit.SetText("")
	a.st.Working = true
	a.activeSID = cur.SID
	a.scrollY = 999999
	a.dirty = true

	cfg := a.cfg
	if cur.Model >= 0 && cur.Model < len(a.st.ModelIDs) {
		cfg.Model = a.st.ModelIDs[cur.Model]
	}
	profile := defaultAgents[cur.Agent] + " Reply in " + langAIName() + " unless the user writes in another language. " + a.st.Memory
	hist := append([]message(nil), cur.History...)
	if len(hist) == 0 {
		hist = []message{{Role: "system", Content: instructions + " " + profile}}
	}
	startLen := len(hist)
	hist = append(hist, message{Role: "user", Content: fullText, Images: imgs})
	disCopy := map[string]bool{}
	for k, val := range a.st.Disabled {
		if val {
			disCopy[k] = true
		}
	}
	sid := cur.SID
	maxSteps := a.st.MaxSteps

	go func() {
		sessionID = "vaio-" + sid
		disabled = disCopy
		var liveLines []string
		next, err := turnWithLimit(cfg, hist, maxSteps, func(step int, desc string) {
			var joined string
			liveLines, joined = appendLiveLog(liveLines, fmt.Sprintf("#%d %s", step, desc), 5)
			select {
			case a.progCh <- joined:
			default:
			}
		})
		res := &linTaskResult{
			sid:     sid,
			msgIdx:  msgIdx,
			history: next,
			err:     err,
		}
		if err == nil && len(next) > startLen {
			var calls []string
			for _, m := range next[startLen:] {
				for _, c := range m.Calls {
					calls = append(calls, c.Function.Name)
				}
			}
			res.calls = calls
			res.reply = formatAssistantReply(next[len(next)-1])
		}
		a.doneCh <- res
	}()
}

func (a *linGUIApp) handleTaskDone(res *linTaskResult) {
	a.st.Working = false
	a.activeSID = ""
	for _, s := range a.st.Items {
		if s.SID == res.sid {
			if res.msgIdx >= 0 && res.msgIdx < len(s.Log) {
				if res.err != nil {
					s.Log[res.msgIdx].Reply = T("Error · ") + res.err.Error() + T(" • Completed actions were not rolled back.")
					s.Log[res.msgIdx].Err = true
				} else {
					s.Log[res.msgIdx].Reply = res.reply
					s.Log[res.msgIdx].Calls = res.calls
					s.History = res.history
					s.Steps = len(res.calls)
				}
			}
			break
		}
	}
	a.scrollY = 999999
	a.saveSessions()
	a.dirty = true
}
