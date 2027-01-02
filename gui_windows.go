//go:build windows

package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"unsafe"
)

//go:embed vaio_hero.png
var heroPNG []byte

const (
	wmAppProgress = wmApp + 1
	wmAppDone     = wmApp + 2
	timerToastID  = 1
	editInputID   = 101
	editChatID    = 102

	ctxDeleteSession = 2001
	ctxRenameSession = 2002
	ctxClearSession  = 2003
	ctxCopyLast      = 2010
	ctxExportMD      = 2011
	ctxExportJSON    = 2012
)

type hitRegion struct {
	rc     winRect
	action string
	idx    int
	cursor int
}

type guiApp struct {
	hInst uintptr
	hwnd  uintptr
	edit  uintptr
	chat  uintptr
	cfg   config
	st    *uiState

	prefsPath    string
	sessionsPath string

	// Fonts recreated whenever zoom changes.
	fBody  uintptr
	fSmall uintptr
	fBold  uintptr
	fTitle uintptr
	fLogo  uintptr
	fMono  uintptr

	// Dark brushes for child EDIT controls.
	brInput uintptr
	brPanel uintptr
	brBg    uintptr
	brCard  uintptr

	// Chat bubble viewport controls.
	bubbles       []*bubblePair
	bubbleSID     string
	origBubbleWnd uintptr
	origRichWnd   uintptr
	richEdits     map[uintptr]bool

	// Embedded VAIO hero wordmark bitmap.
	heroBmp uintptr
	heroW   int32
	heroH   int32

	// Focus mode (F11 fullscreen distraction-free).
	focusMode  bool
	savedStyle uintptr
	savedRect  winRect

	// Layout & interaction state.
	hits        []hitRegion
	hoverIdx    int
	tracking    bool
	scrollY     int32
	contentH    int32
	stageRect   winRect
	toast       string
	origEditWnd uintptr
	origChatWnd uintptr

	// Active background task communication.
	mu        sync.Mutex
	progText  string
	doneRes   *guiTaskResult
	activeSID string

	// Pending attachments
	pendingImages []string
	pendingDocs   []string
	pendingNames  []string
}

type guiTaskResult struct {
	sid     string
	msgIdx  int
	history []message
	reply   string
	calls   []string
	err     error
}

var (
	theGUI     *guiApp
	mainWndCB  = syscallNewCallbackSafe(mainWndProc)
	editWndCB  = syscallNewCallbackSafe(editWndProc)
	modalWndCB = syscallNewCallbackSafe(modalWndProc)
)

func syscallNewCallbackSafe(fn any) uintptr {
	return newWinCallback(fn)
}

func runGUI(c config) bool {
	runtime.LockOSThread()
	if con, _, _ := procGetConsoleWindow.Call(); con != 0 {
		procShowWindow.Call(con, swHide)
	}
	if cwd, err := os.Getwd(); err == nil && strings.EqualFold(cwd, filepath.Join(os.Getenv("SystemRoot"), "System32")) {
		if exe, err := os.Executable(); err == nil {
			_ = os.Chdir(filepath.Dir(exe))
		}
	}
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

	hInst, _, _ := procGetModuleHandleW.Call(0)
	app := &guiApp{
		hInst:        hInst,
		cfg:          c,
		st:           st,
		prefsPath:    pp,
		sessionsPath: sp,
		hoverIdx:     -1,
	}
	theGUI = app
	app.rebuildBrushes()
	app.rebuildFonts()
	app.loadHeroBitmap()

	iconBigH, _, _ := procLoadImageW.Call(hInst, 1, imageIcon, 32, 32, lrDefaultColor)
	iconSmH, _, _ := procLoadImageW.Call(hInst, 1, imageIcon, 16, 16, lrDefaultColor)
	cursorH, _, _ := procLoadCursorW.Call(0, idcArrow)

	className := u16("VaioAgentMainWnd")
	wc := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		Style:         csHRedraw | csVRedraw,
		LpfnWndProc:   mainWndCB,
		HInstance:     hInst,
		HIcon:         iconBigH,
		HCursor:       cursorH,
		HbrBackground: 0,
		LpszClassName: className,
		HIconSm:       iconSmH,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	modalClass := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		Style:         csHRedraw | csVRedraw,
		LpfnWndProc:   modalWndCB,
		HInstance:     hInst,
		HIcon:         iconBigH,
		HCursor:       cursorH,
		HbrBackground: 0,
		LpszClassName: u16("VaioAgentModalWnd"),
		HIconSm:       iconSmH,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&modalClass)))
	app.registerChatViewClass()

	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(u16("Vaio Agent v"+appVersion))),
		wsOverlappedWindow|wsClipChildren|wsVisible,
		cwUseDefault, cwUseDefault,
		1060, 660,
		0, 0, hInst, 0,
	)
	if hwnd == 0 {
		showMsgBox(0, "Vaio Agent", "Failed to create window.", mbOK|mbIconError)
		return true
	}
	app.hwnd = hwnd
	if iconBigH != 0 {
		procSendMessageW.Call(hwnd, wmSetIcon, iconBig, iconBigH)
	}
	if iconSmH != 0 {
		procSendMessageW.Call(hwnd, wmSetIcon, iconSmall, iconSmH)
	}
	procShowWindow.Call(hwnd, swShow)
	procUpdateWindow.Call(hwnd)

	if st.SyntheticReady {
		go func(k string) {
			if list, err := fetchSyntheticModels(k); err == nil && len(list) > 0 {
				st.mergeModels(list)
			}
		}(c.SyntheticKey)
	}
	go func() {
		if list, err := fetchOpenCodeFreeModels(); err == nil && len(list) > 0 {
			st.mergeModels(list)
		}
	}()
	if !st.anyProviderReady() {
		app.showToast(T("Enter your OpenCode Go API key to get started."))
		app.openSettingsDialog()
	}

	var msg winMsg
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
	app.savePrefs()
	app.saveSessions()
	app.clearBubbles()
	if app.heroBmp != 0 {
		procDeleteObject.Call(app.heroBmp)
		app.heroBmp = 0
	}
	app.freeFonts()
	app.freeBrushes()
	return true
}

func (a *guiApp) loadHeroBitmap() {
	img, err := png.Decode(bytes.NewReader(heroPNG))
	if err != nil {
		return
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return
	}
	bgra := make([]byte, w*h*4)
	idx := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			bgra[idx] = byte(bl >> 8)
			bgra[idx+1] = byte(g >> 8)
			bgra[idx+2] = byte(r >> 8)
			bgra[idx+3] = 255
			idx += 4
		}
	}
	var bmi bitmapInfo
	bmi.Header = bitmapInfoHeader{
		Size:        uint32(unsafe.Sizeof(bitmapInfoHeader{})),
		Width:       int32(w),
		Height:      -int32(h),
		Planes:      1,
		BitCount:    32,
		Compression: biRGB,
	}
	var bits uintptr
	hbmp, _, _ := procCreateDIBSection.Call(0, uintptr(unsafe.Pointer(&bmi)), dibRGBColors, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hbmp == 0 || bits == 0 {
		if hbmp != 0 {
			procDeleteObject.Call(hbmp)
		}
		return
	}
	procRtlMoveMemory.Call(bits, uintptr(unsafe.Pointer(&bgra[0])), uintptr(len(bgra)))
	a.heroBmp = hbmp
	a.heroW = int32(w)
	a.heroH = int32(h)
}

func (a *guiApp) savePrefs() {
	if a.prefsPath != "" {
		_ = saveUIPrefs(a.prefsPath, a.st.prefs())
	}
}

func (a *guiApp) saveSessions() {
	if a.sessionsPath != "" {
		_ = saveSessions(a.sessionsPath, a.st)
	}
}

func (a *guiApp) rebuildBrushes() {
	a.freeBrushes()
	a.brBg, _, _ = procCreateSolidBrush.Call(colBg)
	a.brPanel, _, _ = procCreateSolidBrush.Call(colSide)
	a.brInput, _, _ = procCreateSolidBrush.Call(colInput)
	a.brCard, _, _ = procCreateSolidBrush.Call(colCard)
}

func (a *guiApp) freeBrushes() {
	for _, b := range []uintptr{a.brBg, a.brPanel, a.brInput, a.brCard} {
		if b != 0 {
			procDeleteObject.Call(b)
		}
	}
	a.brBg, a.brPanel, a.brInput, a.brCard = 0, 0, 0, 0
}

func (a *guiApp) rebuildFonts() {
	a.freeFonts()
	s := a.st.scale
	a.fBody = makeFont("Segoe UI", int32(s(15)), fwNormal)
	a.fSmall = makeFont("Segoe UI", int32(s(13)), fwNormal)
	a.fBold = makeFont("Segoe UI", int32(s(15)), fwSemiBold)
	a.fTitle = makeFont("Segoe UI", int32(s(30)), fwSemiBold)
	a.fLogo = makeFont("Segoe UI", int32(s(20)), fwBold)
	a.fMono = makeFont("Consolas", int32(s(13)), fwNormal)
	if a.edit != 0 {
		procSendMessageW.Call(a.edit, wmSetFont, a.fBody, 1)
	}
	a.updateBubbleFonts()
}

func (a *guiApp) freeFonts() {
	for _, f := range []uintptr{a.fBody, a.fSmall, a.fBold, a.fTitle, a.fLogo, a.fMono} {
		if f != 0 {
			procDeleteObject.Call(f)
		}
	}
	a.fBody, a.fSmall, a.fBold, a.fTitle, a.fLogo, a.fMono = 0, 0, 0, 0, 0, 0
}

func (a *guiApp) showToast(t string) {
	a.toast = t
	procKillTimer.Call(a.hwnd, timerToastID)
	procSetTimer.Call(a.hwnd, timerToastID, 2600, 0)
	a.redraw()
}

func (a *guiApp) redraw() {
	if a.hwnd != 0 {
		a.syncBubbles(true)
		procInvalidateRect.Call(a.hwnd, 0, 0)
	}
}

func (a *guiApp) adjustZoom(delta int, reset bool) {
	next := a.st.Zoom + delta
	if reset {
		next = 100
	}
	z := a.st.setZoom(next)
	a.rebuildFonts()
	a.layoutControls()
	a.savePrefs()
	a.showToast(fmt.Sprintf(T("UI Scale: %d%%"), z))
}

func (a *guiApp) syncDraftFromEdit() {
	if a.edit != 0 {
		a.st.current().Draft = getWindowText(a.edit)
	}
}

func (a *guiApp) syncEditFromDraft() {
	if a.edit != 0 {
		setWindowText(a.edit, a.st.current().Draft)
	}
}

func (a *guiApp) toggleFocusMode() {
	if a.hwnd == 0 {
		return
	}
	if !a.focusMode {
		a.savedStyle, _, _ = procGetWindowLongW.Call(a.hwnd, ^uintptr(15))
		procGetWindowRect.Call(a.hwnd, uintptr(unsafe.Pointer(&a.savedRect)))
		mon, _, _ := procMonitorFromWindow.Call(a.hwnd, monitorDefaultToNearest)
		var mi monitorInfo
		mi.CbSize = uint32(unsafe.Sizeof(mi))
		if ok, _, _ := procGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi))); ok != 0 {
			newStyle := a.savedStyle &^ uintptr(wsOverlappedWindow)
			newStyle |= uintptr(wsPopup | wsClipChildren | wsVisible)
			procSetWindowLongW.Call(a.hwnd, ^uintptr(15), newStyle)
			r := mi.RcMonitor
			procSetWindowPos.Call(a.hwnd, hwndTop, uintptr(r.Left), uintptr(r.Top), uintptr(r.w()), uintptr(r.h()), swpFrameChanged|swpShowWindow)
			a.focusMode = true
			a.layoutControls()
			a.showToast(T("Focus Mode • Press F11 or Esc to exit"))
		}
	} else {
		procSetWindowLongW.Call(a.hwnd, ^uintptr(15), a.savedStyle)
		r := a.savedRect
		procSetWindowPos.Call(a.hwnd, hwndTop, uintptr(r.Left), uintptr(r.Top), uintptr(r.w()), uintptr(r.h()), swpFrameChanged|swpShowWindow)
		a.focusMode = false
		a.layoutControls()
		a.showToast(T("Focus Mode off"))
	}
	procSetFocus.Call(a.edit)
	a.redraw()
}

func (a *guiApp) layoutControls() {
	if a.hwnd == 0 || a.edit == 0 {
		return
	}
	var cr winRect
	procGetClientRect.Call(a.hwnd, uintptr(unsafe.Pointer(&cr)))
	s := func(v int) int32 { return int32(a.st.scale(v)) }

	if a.focusMode {
		boxMargin := s(28)
		boxW := cr.w() - boxMargin*2
		if boxW < 220 {
			boxW = cr.w() - 16
		}
		editH := s(64)
		barH := s(34)
		boxH := editH + barH + s(16)
		boxX := (cr.w() - boxW) / 2
		boxY := cr.h() - boxH - s(16)
		pad := s(14)
		procMoveWindow.Call(a.edit, uintptr(boxX+pad), uintptr(boxY+s(10)), uintptr(boxW-pad*2), uintptr(editH), 1)
		if a.chat != 0 {
			chatH := boxY - s(16)
			if chatH < 40 {
				chatH = 40
			}
			procMoveWindow.Call(a.chat, 0, uintptr(s(8)), uintptr(cr.w()), uintptr(chatH), 1)
			a.layoutBubbles(false)
		}
		return
	}

	sideW := int32(0)
	if a.st.Sidebar {
		sideW = s(230)
		if sideW > cr.w()*40/100 {
			sideW = cr.w() * 40 / 100
		}
	}
	mainX := sideW
	mainW := cr.w() - mainX
	navH := s(44)
	footerH := s(36)
	boxMargin := s(18)
	boxW := mainW - boxMargin*2
	if boxW < 180 {
		boxW = mainW - 16
		boxMargin = 8
	}
	editH := s(54)
	barH := s(40)
	boxH := editH + barH + s(18)
	boxX := mainX + (mainW-boxW)/2
	boxY := cr.h() - footerH - boxH - s(12)

	pad := s(12)
	procMoveWindow.Call(a.edit, uintptr(boxX+pad), uintptr(boxY+s(10)), uintptr(boxW-pad*2), uintptr(editH), 1)
	if a.chat != 0 {
		chatH := boxY - navH - s(10)
		if chatH < 40 {
			chatH = 40
		}
		procMoveWindow.Call(a.chat, uintptr(mainX), uintptr(navH+s(4)), uintptr(mainW), uintptr(chatH), 1)
		a.layoutBubbles(false)
	}
}

var (
	colBg        = rgb(8, 7, 13)
	colSide      = rgb(17, 17, 25)
	colInput     = rgb(25, 25, 33)
	colCard      = rgb(33, 32, 45)
	colHover     = rgb(36, 33, 49)
	colTabOn     = rgb(19, 18, 28)
	colLine      = rgb(45, 44, 57)
	colLineInput = rgb(94, 91, 107)
	colPurple    = rgb(200, 164, 255)
	colPurpleHi  = rgb(213, 190, 255)
	colPurpleInk = rgb(16, 9, 27)
	colText      = rgb(246, 245, 252)
	colDim       = rgb(169, 167, 186)
	colGreen     = rgb(118, 239, 173)
	colAmber     = rgb(237, 189, 114)
	colRed       = rgb(255, 128, 144)
)

func (a *guiApp) addHit(rc winRect, action string, idx int, cursor int) {
	a.hits = append(a.hits, hitRegion{rc: rc, action: action, idx: idx, cursor: cursor})
}

func (a *guiApp) isHover(idx int) bool {
	return a.hoverIdx == idx
}

func (a *guiApp) paint(hdc uintptr, cr winRect) {
	a.hits = a.hits[:0]
	s := func(v int) int32 { return int32(a.st.scale(v)) }

	fillSolid(hdc, cr, colBg)

	if a.focusMode {
		boxMargin := s(28)
		boxW := cr.w() - boxMargin*2
		if boxW < 220 {
			boxW = cr.w() - 16
		}
		editH := s(64)
		barH := s(34)
		boxH := editH + barH + s(16)
		boxX := (cr.w() - boxW) / 2
		boxY := cr.h() - boxH - s(16)
		boxRC := winRect{boxX, boxY, boxX + boxW, boxY + boxH}
		drawRoundBox(hdc, boxRC, s(14), colInput, colLineInput)
		drawHLine(hdc, boxX+s(10), boxX+boxW-s(10), boxY+editH+s(12), colLine)

		// Minimal input bar: subtle exit hint on left + Send on right
		barRC := winRect{boxX + s(12), boxY + editH + s(14), boxX + boxW - s(12), boxY + boxH - s(4)}
		hintRC := winRect{barRC.Left, barRC.Top + s(2), barRC.Left + s(180), barRC.Bottom - s(2)}
		drawStr(hdc, a.fSmall, colDim, T("F11 / Esc · Exit Focus"), hintRC, dtLeft|dtVCenter|dtSingleLine)
		a.addHit(hintRC, "focus_mode", 0, idcHand)

		sendW := s(84)
		sendRC := winRect{barRC.Right - sendW, barRC.Top + s(2), barRC.Right, barRC.Bottom - s(2)}
		sendBg := colPurple
		sendLabel := T("Send")
		sendFg := colPurpleInk
		if a.st.Working {
			sendBg = colCard
			sendLabel = "…"
			sendFg = colDim
		} else if a.isHover(len(a.hits)) {
			sendBg = colPurpleHi
		}
		drawRoundBox(hdc, sendRC, s(8), sendBg, 0xFFFFFFFF)
		drawStr(hdc, a.fBold, sendFg, sendLabel, sendRC, dtCenter|dtVCenter|dtSingleLine)
		a.addHit(sendRC, T("Send"), 0, idcHand)

		// Fullscreen chat / hero stage
		a.stageRect = winRect{0, s(8), cr.w(), boxY - s(10)}
		cur := a.st.current()
		if len(cur.Log) == 0 {
			a.paintHero(hdc, a.stageRect, s)
		}

		// Toast notification
		if a.toast != "" {
			tw := measureStrWidth(hdc, a.fSmall, a.toast) + s(28)
			if tw > cr.w()-s(40) {
				tw = cr.w() - s(40)
			}
			th := s(34)
			tx := (cr.w() - tw) / 2
			ty := boxY - th - s(12)
			tr := winRect{tx, ty, tx + tw, ty + th}
			drawRoundBox(hdc, tr, s(10), rgb(54, 52, 67), colLineInput)
			drawStr(hdc, a.fSmall, colText, a.toast, tr, dtCenter|dtVCenter|dtSingleLine|dtEndEllipsis)
		}
		return
	}

	sideW := int32(0)
	if a.st.Sidebar {
		sideW = s(230)
		if sideW > cr.w()*40/100 {
			sideW = cr.w() * 40 / 100
		}
		sideRC := winRect{0, 0, sideW, cr.h()}
		fillSolid(hdc, sideRC, colSide)
		drawVLine(hdc, sideW-1, 0, cr.h(), colLine)
		a.paintSidebar(hdc, sideRC, s)
	}

	mainX := sideW
	mainW := cr.w() - mainX
	navH := s(44)
	footerH := s(36)

	// Top nav / tab bar
	navRC := winRect{mainX, 0, cr.w(), navH}
	fillSolid(hdc, navRC, colBg)
	drawHLine(hdc, mainX, cr.w(), navH-1, colLine)
	a.paintTabs(hdc, navRC, s)

	// Input box frame
	boxMargin := s(18)
	boxW := mainW - boxMargin*2
	if boxW < 180 {
		boxW = mainW - 16
		boxMargin = 8
	}
	editH := s(54)
	barH := s(40)
	boxH := editH + barH + s(18)
	boxX := mainX + (mainW-boxW)/2
	boxY := cr.h() - footerH - boxH - s(12)
	boxRC := winRect{boxX, boxY, boxX + boxW, boxY + boxH}
	drawRoundBox(hdc, boxRC, s(14), colInput, colLineInput)
	drawHLine(hdc, boxX+s(10), boxX+boxW-s(10), boxY+editH+s(14), colLine)
	a.paintInputBar(hdc, winRect{boxX + s(10), boxY + editH + s(16), boxX + boxW - s(10), boxY + boxH - s(4)}, s)

	// Stage (Hero or native selectable Chat EDIT control)
	a.stageRect = winRect{mainX, navH, cr.w(), boxY - s(6)}
	cur := a.st.current()
	if len(cur.Log) == 0 {
		a.paintHero(hdc, a.stageRect, s)
	}

	// Footer
	footRC := winRect{mainX, cr.h() - footerH, cr.w(), cr.h()}
	fillSolid(hdc, footRC, colBg)
	drawHLine(hdc, mainX, cr.w(), footRC.Top, colLine)
	a.paintFooter(hdc, footRC, s)

	// Toast notification
	if a.toast != "" {
		tw := measureStrWidth(hdc, a.fSmall, a.toast) + s(28)
		if tw > mainW-s(40) {
			tw = mainW - s(40)
		}
		th := s(34)
		tx := mainX + (mainW-tw)/2
		ty := boxY - th - s(12)
		tr := winRect{tx, ty, tx + tw, ty + th}
		drawRoundBox(hdc, tr, s(10), rgb(54, 52, 67), colLineInput)
		drawStr(hdc, a.fSmall, colText, a.toast, tr, dtCenter|dtVCenter|dtSingleLine|dtEndEllipsis)
	}
}

func (a *guiApp) paintSidebar(hdc uintptr, rc winRect, s func(int) int32) {
	pad := s(12)
	y := s(12)

	// Header: V logo + Vaio Agent + collapse button
	drawVLogo(hdc, pad+s(2), y+s(4), s(26), s(20), colPurple)
	drawStr(hdc, a.fLogo, colText, "Vaio Agent", winRect{pad + s(36), y, rc.Right - s(42), y + s(24)}, dtLeft|dtVCenter|dtSingleLine)
	drawStr(hdc, a.fSmall, colDim, "by Tayfun Tuna", winRect{pad + s(36), y + s(21), rc.Right - s(42), y + s(35)}, dtLeft|dtVCenter|dtSingleLine)
	colBtn := winRect{rc.Right - s(38), y, rc.Right - s(8), y + s(30)}
	if a.isHover(len(a.hits)) {
		drawRoundBox(hdc, colBtn, s(6), colHover, 0xFFFFFFFF)
	}
	drawStr(hdc, a.fBody, colDim, "«", colBtn, dtCenter|dtVCenter|dtSingleLine)
	a.addHit(colBtn, "toggle_sidebar", 0, idcHand)
	y += s(44)

	// New session button
	newBtn := winRect{pad, y, rc.Right - pad, y + s(36)}
	bg := colPurple
	if a.isHover(len(a.hits)) {
		bg = colPurpleHi
	}
	drawRoundBox(hdc, newBtn, s(8), bg, 0xFFFFFFFF)
	drawStr(hdc, a.fBold, colPurpleInk, T("+  New session"), newBtn, dtCenter|dtVCenter|dtSingleLine)
	a.addHit(newBtn, "fresh", 0, idcHand)
	y += s(48)

	// Nav buttons
	navItems := []struct {
		label  string
		action string
	}{
		{T("Search  (Ctrl+K)"), "search"},
		{T("Agents"), T("Agents")},
		{T("Tools"), T("Tools")},
		{T("Skills"), "skills"},
		{T("Scheduler"), T("Scheduler")},
		{T("Files"), T("Files")},
	}
	for _, it := range navItems {
		r := winRect{pad, y, rc.Right - pad, y + s(32)}
		if a.isHover(len(a.hits)) {
			drawRoundBox(hdc, r, s(7), colHover, 0xFFFFFFFF)
		}
		drawStr(hdc, a.fBody, colText, it.label, winRect{r.Left + s(10), r.Top, r.Right - s(8), r.Bottom}, dtLeft|dtVCenter|dtSingleLine)
		a.addHit(r, it.action, 0, idcHand)
		y += s(34)
	}

	y += s(6)
	drawHLine(hdc, pad, rc.Right-pad, y, colLine)
	y += s(10)

	drawStr(hdc, a.fSmall, colDim, T("Recent sessions"), winRect{pad + s(6), y, rc.Right - pad, y + s(20)}, dtLeft|dtVCenter|dtSingleLine)
	y += s(24)

	bottomReserve := s(90)
	maxListY := rc.Bottom - bottomReserve
	indices := a.st.filterSessions("")
	if len(indices) == 0 {
		drawStr(hdc, a.fSmall, colDim, T("No sessions yet"), winRect{pad + s(6), y, rc.Right - pad, y + s(24)}, dtLeft|dtVCenter|dtSingleLine)
	} else {
		for _, idx := range indices {
			if y+s(30) > maxListY {
				break
			}
			r := winRect{pad, y, rc.Right - pad, y + s(30)}
			if idx == a.st.Active {
				drawRoundBox(hdc, r, s(7), colCard, colLine)
			} else if a.isHover(len(a.hits)) {
				drawRoundBox(hdc, r, s(7), colHover, 0xFFFFFFFF)
			}
			name := displayName(a.st.Items[idx].Name)
			drawStr(hdc, a.fSmall, colText, name, winRect{r.Left + s(10), r.Top, r.Right - s(8), r.Bottom}, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
			a.addHit(r, "session_item", idx, idcHand)
			y += s(32)
		}
	}

	// Bottom Check for Updates + Settings buttons
	setLineY := rc.Bottom - bottomReserve + s(4)
	drawHLine(hdc, pad, rc.Right-pad, setLineY, colLine)
	updBtn := winRect{pad, setLineY + s(8), rc.Right - pad, setLineY + s(40)}
	if a.isHover(len(a.hits)) {
		drawRoundBox(hdc, updBtn, s(7), colHover, 0xFFFFFFFF)
	}
	drawStr(hdc, a.fSmall, colPurple, "↻  "+T("Check for Updates"), winRect{updBtn.Left + s(10), updBtn.Top, updBtn.Right - s(8), updBtn.Bottom}, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
	a.addHit(updBtn, "check_updates", 0, idcHand)

	setBtn := winRect{pad, updBtn.Bottom + s(4), rc.Right - pad, rc.Bottom - s(8)}
	if a.isHover(len(a.hits)) {
		drawRoundBox(hdc, setBtn, s(7), colHover, 0xFFFFFFFF)
	}
	drawStr(hdc, a.fBold, colText, T("⚙  Settings  (Ctrl+,)"), winRect{setBtn.Left + s(10), setBtn.Top, setBtn.Right - s(8), setBtn.Bottom}, dtLeft|dtVCenter|dtSingleLine)
	a.addHit(setBtn, "settings", 0, idcHand)
}

func (a *guiApp) paintTabs(hdc uintptr, rc winRect, s func(int) int32) {
	x := rc.Left + s(8)
	if !a.st.Sidebar {
		openRC := winRect{x, rc.Top + s(6), x + s(34), rc.Bottom - s(6)}
		if a.isHover(len(a.hits)) {
			drawRoundBox(hdc, openRC, s(6), colHover, 0xFFFFFFFF)
		}
		drawStr(hdc, a.fBody, colText, "≡", openRC, dtCenter|dtVCenter|dtSingleLine)
		a.addHit(openRC, "toggle_sidebar", 0, idcHand)
		x += s(40)
	}

	// Right side controls: Status + Session button
	sessW := s(72)
	sessRC := winRect{rc.Right - sessW - s(8), rc.Top + s(6), rc.Right - s(8), rc.Bottom - s(6)}
	if a.isHover(len(a.hits)) {
		drawRoundBox(hdc, sessRC, s(6), colHover, 0xFFFFFFFF)
	}
	drawStr(hdc, a.fSmall, colDim, T("Session"), sessRC, dtCenter|dtVCenter|dtSingleLine)
	a.addHit(sessRC, "session_info", 0, idcHand)

	langW := s(56)
	langRC := winRect{sessRC.Left - langW - s(4), rc.Top + s(6), sessRC.Left - s(4), rc.Bottom - s(6)}
	langBtnRC = langRC
	if a.isHover(len(a.hits)) {
		drawRoundBox(hdc, langRC, s(6), colHover, 0xFFFFFFFF)
	}
	drawStr(hdc, a.fSmall, colDim, strings.ToUpper(curLang)+" ▾", langRC, dtCenter|dtVCenter|dtSingleLine)
	a.addHit(langRC, "lang_menu", 0, idcHand)

	statusText := T("Key required")
	dotCol := colAmber
	if a.st.activeProviderReady() {
		statusText = T("Ready")
		dotCol = colGreen
	}
	provLbl := a.st.activeProviderName() + " · " + statusText
	statusW := measureStrWidth(hdc, a.fSmall, provLbl) + s(28)
	statusRC := winRect{langRC.Left - statusW - s(8), rc.Top + s(6), langRC.Left - s(8), rc.Bottom - s(6)}
	if statusRC.Left > x+s(90) {
		if a.isHover(len(a.hits)) {
			drawRoundBox(hdc, statusRC, s(6), colHover, 0xFFFFFFFF)
		}
		drawDot(hdc, statusRC.Left+s(10), (statusRC.Top+statusRC.Bottom)/2, s(4), dotCol)
		drawStr(hdc, a.fSmall, colDim, provLbl, winRect{statusRC.Left + s(20), statusRC.Top, statusRC.Right - s(4), statusRC.Bottom}, dtLeft|dtVCenter|dtSingleLine)
		a.addHit(statusRC, "settings", 0, idcHand)
	}

	maxTabX := statusRC.Left - s(40)
	if statusRC.Left <= x+s(90) {
		maxTabX = langRC.Left - s(40)
	}

	tabW := s(165)
	if n := len(a.st.Tabs); n > 0 {
		avail := maxTabX - x
		if avail > 0 && n*int(tabW) > int(avail) {
			tabW = avail / int32(n)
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
		tabRC := winRect{x, rc.Top, x + w, rc.Bottom - 1}
		if idx == a.st.Active {
			fillSolid(hdc, tabRC, colTabOn)
			fillSolid(hdc, winRect{tabRC.Left, tabRC.Bottom - s(3), tabRC.Right, tabRC.Bottom}, colPurple)
		} else if a.isHover(len(a.hits)) {
			fillSolid(hdc, tabRC, colHover)
		}
		textCol := colDim
		if idx == a.st.Active {
			textCol = colText
		}
		titleRC := winRect{tabRC.Left + s(10), tabRC.Top, tabRC.Right - s(28), tabRC.Bottom}
		drawStr(hdc, a.fSmall, textCol, displayName(a.st.Items[idx].Name), titleRC, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
		a.addHit(titleRC, "select_tab", idx, idcHand)

		closeRC := winRect{tabRC.Right - s(24), tabRC.Top + s(9), tabRC.Right - s(4), tabRC.Bottom - s(9)}
		if a.isHover(len(a.hits)) {
			drawRoundBox(hdc, closeRC, s(4), colCard, 0xFFFFFFFF)
		}
		drawStr(hdc, a.fSmall, colDim, "×", closeRC, dtCenter|dtVCenter|dtSingleLine)
		a.addHit(closeRC, "close_tab", idx, idcHand)
		x += w + s(2)
	}

	// + button
	plusRC := winRect{x + s(4), rc.Top + s(7), x + s(32), rc.Bottom - s(7)}
	if plusRC.Right < sessRC.Left {
		if a.isHover(len(a.hits)) {
			drawRoundBox(hdc, plusRC, s(6), colHover, 0xFFFFFFFF)
		}
		drawStr(hdc, a.fBody, colText, "+", plusRC, dtCenter|dtVCenter|dtSingleLine)
		a.addHit(plusRC, "fresh", 0, idcHand)
	}
}

func (a *guiApp) paintHero(hdc uintptr, rc winRect, s func(int) int32) {
	cx := (rc.Left + rc.Right) / 2
	cy := (rc.Top + rc.Bottom) / 2

	if a.heroBmp != 0 && a.heroW > 0 && a.heroH > 0 {
		drawW := rc.w() - s(36)
		if drawW > s(780) {
			drawW = s(780)
		}
		if drawW < s(220) {
			drawW = rc.w() - s(12)
		}
		drawH := drawW * a.heroH / a.heroW
		maxH := rc.h() * 44 / 100
		if drawH > maxH && maxH > s(48) {
			drawH = maxH
			drawW = drawH * a.heroW / a.heroH
		}
		totalH := drawH + s(10) + s(44) + s(20) + s(40)
		topY := rc.Top + (rc.h()-totalH)/2
		if topY < rc.Top+s(8) {
			topY = rc.Top + s(8)
		}
		dx := cx - drawW/2
		srcDC, _, _ := procCreateCompatDC.Call(hdc)
		oldBmp, _, _ := procSelectObject.Call(srcDC, a.heroBmp)
		procSetStretchBltMode.Call(hdc, halftoneMode)
		procSetBrushOrgEx.Call(hdc, 0, 0, 0)
		procStretchBlt.Call(hdc, uintptr(dx), uintptr(topY), uintptr(drawW), uintptr(drawH), srcDC, 0, 0, uintptr(a.heroW), uintptr(a.heroH), srcCopy)
		procSelectObject.Call(srcDC, oldBmp)
		procDeleteDC.Call(srcDC)

		titleY := topY + drawH + s(6)
		titleRC := winRect{rc.Left + s(20), titleY, rc.Right - s(20), titleY + s(44)}
		drawStr(hdc, a.fTitle, colText, T("What should we do today?"), titleRC, dtCenter|dtVCenter|dtSingleLine)
		by := titleY + s(44) + s(18)

		btnW := s(150)
		gap := s(14)
		totalW := btnW*3 + gap*2
		if totalW > rc.w()-s(32) {
			btnW = (rc.w() - s(32) - gap*2) / 3
			totalW = btnW*3 + gap*2
		}
		bx := cx - totalW/2
		for i, title := range defaultPresetTitles {
			br := winRect{bx, by, bx + btnW, by + s(40)}
			border := colLineInput
			bg := colSide
			if a.isHover(len(a.hits)) {
				bg = colHover
				border = colPurple
			}
			drawRoundBox(hdc, br, s(9), bg, border)
			drawStr(hdc, a.fBody, colText, T(title), br, dtCenter|dtVCenter|dtSingleLine|dtEndEllipsis)
			a.addHit(br, "preset", i, idcHand)
			bx += btnW + gap
		}
		return
	}

	cy -= s(16)
	drawVLogo(hdc, cx-s(36), cy-s(96), s(72), s(56), colPurple)
	titleRC := winRect{rc.Left + s(20), cy - s(26), rc.Right - s(20), cy + s(22)}
	drawStr(hdc, a.fTitle, colText, T("What should we do today?"), titleRC, dtCenter|dtVCenter|dtSingleLine)

	btnW := s(150)
	gap := s(14)
	totalW := btnW*3 + gap*2
	if totalW > rc.w()-s(32) {
		btnW = (rc.w() - s(32) - gap*2) / 3
		totalW = btnW*3 + gap*2
	}
	bx := cx - totalW/2
	by := cy + s(40)
	for i, title := range defaultPresetTitles {
		br := winRect{bx, by, bx + btnW, by + s(40)}
		border := colLineInput
		bg := colSide
		if a.isHover(len(a.hits)) {
			bg = colHover
			border = colPurple
		}
		drawRoundBox(hdc, br, s(9), bg, border)
		drawStr(hdc, a.fBody, colText, T(title), br, dtCenter|dtVCenter|dtSingleLine|dtEndEllipsis)
		a.addHit(br, "preset", i, idcHand)
		bx += btnW + gap
	}
}

func (a *guiApp) paintChat(hdc uintptr, rc winRect, cur *uiSession, s func(int) int32) {
	maxW := rc.w() - s(48)
	capW := s(860)
	if a.focusMode {
		capW = rc.w() - s(64)
		if capW > s(1280) {
			capW = s(1280)
		}
	}
	if maxW > capW {
		maxW = capW
	}
	if maxW < s(200) {
		maxW = rc.w() - s(16)
	}
	baseX := rc.Left + (rc.w()-maxW)/2
	y := rc.Top + s(16) - a.scrollY

	// Measure total content first so scroll clamps nicely.
	total := s(16)
	for _, m := range cur.Log {
		uW := maxW * 82 / 100
		uH := measureStrHeight(hdc, a.fBody, m.User, uW-s(28)) + s(20)
		total += uH + s(12)
		total += s(22) // Vaio header
		if len(m.Calls) > 0 {
			total += s(24)
		}
		rH := measureStrHeight(hdc, a.fBody, m.Reply, maxW-s(8))
		total += rH + s(10)
		total += s(28) // action row
		total += s(14)
	}
	total += s(16)
	a.contentH = total
	maxScroll := a.contentH - rc.h()
	if maxScroll < 0 {
		maxScroll = 0
	}
	if a.scrollY > maxScroll {
		a.scrollY = maxScroll
	}
	if a.scrollY < 0 {
		a.scrollY = 0
	}
	y = rc.Top + s(16) - a.scrollY

	for i, m := range cur.Log {
		// User bubble (right aligned)
		uMaxW := maxW * 82 / 100
		uTextW := measureStrWidth(hdc, a.fBody, m.User)
		uW := uTextW + s(30)
		if uW > uMaxW {
			uW = uMaxW
		}
		if uW < s(64) {
			uW = s(64)
		}
		uH := measureStrHeight(hdc, a.fBody, m.User, uW-s(28)) + s(18)
		uRC := winRect{baseX + maxW - uW, y, baseX + maxW, y + uH}
		if uRC.Bottom >= rc.Top && uRC.Top <= rc.Bottom {
			drawRoundBox(hdc, uRC, s(12), colCard, colLine)
			drawStr(hdc, a.fBody, colText, m.User, winRect{uRC.Left + s(14), uRC.Top + s(9), uRC.Right - s(14), uRC.Bottom - s(9)}, dtLeft|dtWordBreak)
		}
		y += uH + s(12)

		// Assistant header
		hdrRC := winRect{baseX, y, baseX + maxW, y + s(20)}
		if hdrRC.Bottom >= rc.Top && hdrRC.Top <= rc.Bottom {
			drawStr(hdc, a.fBold, colPurple, "Vaio", hdrRC, dtLeft|dtVCenter|dtSingleLine)
			prov := m.Provider
			if prov == "" {
				prov = a.st.activeProviderName()
			}
			sub := fmt.Sprintf("  ·  %s  ·  %s", T(m.Agent), prov)
			vw := measureStrWidth(hdc, a.fBold, "Vaio")
			drawStr(hdc, a.fSmall, colDim, sub, winRect{baseX + vw, y, baseX + maxW, y + s(20)}, dtLeft|dtVCenter|dtSingleLine)
		}
		y += s(22)

		if len(m.Calls) > 0 {
			callStr := strings.Join(m.Calls, " → ")
			cRC := winRect{baseX, y, baseX + maxW, y + s(20)}
			if cRC.Bottom >= rc.Top && cRC.Top <= rc.Bottom {
				drawStr(hdc, a.fMono, colPurpleHi, callStr, cRC, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
			}
			y += s(24)
		}

		// Reply body
		rH := measureStrHeight(hdc, a.fBody, m.Reply, maxW-s(8))
		if rH < s(20) {
			rH = s(20)
		}
		rRC := winRect{baseX, y, baseX + maxW - s(8), y + rH}
		if rRC.Bottom >= rc.Top && rRC.Top <= rc.Bottom {
			col := colText
			if m.Err {
				col = colRed
			}
			drawStr(hdc, a.fBody, col, m.Reply, rRC, dtLeft|dtWordBreak)
		}
		y += rH + s(8)

		// Action row (Copy / Reuse)
		if y+s(24) >= rc.Top && y <= rc.Bottom {
			cpRC := winRect{baseX, y, baseX + s(66), y + s(22)}
			if a.isHover(len(a.hits)) {
				drawRoundBox(hdc, cpRC, s(5), colHover, 0xFFFFFFFF)
			}
			drawStr(hdc, a.fSmall, colDim, T("Copy"), cpRC, dtCenter|dtVCenter|dtSingleLine)
			a.addHit(cpRC, "copy_msg", i, idcHand)

			edRC := winRect{baseX + s(72), y, baseX + s(138), y + s(22)}
			if a.isHover(len(a.hits)) {
				drawRoundBox(hdc, edRC, s(5), colHover, 0xFFFFFFFF)
			}
			drawStr(hdc, a.fSmall, colDim, T("Edit"), edRC, dtCenter|dtVCenter|dtSingleLine)
			a.addHit(edRC, "edit_msg", i, idcHand)
		}
		y += s(28) + s(14)
	}

	// Slim scrollbar indicator if scrollable
	if maxScroll > 0 {
		barW := s(6)
		trackH := rc.h() - s(16)
		thumbH := trackH * rc.h() / a.contentH
		if thumbH < s(28) {
			thumbH = s(28)
		}
		thumbY := rc.Top + s(8) + (trackH-thumbH)*a.scrollY/maxScroll
		thumbRC := winRect{rc.Right - barW - s(4), thumbY, rc.Right - s(4), thumbY + thumbH}
		drawRoundBox(hdc, thumbRC, barW/2, colLineInput, 0xFFFFFFFF)
	}
}

func (a *guiApp) paintInputBar(hdc uintptr, rc winRect, s func(int) int32) {
	// Left: working folder button
	cwdLabel := filepath.Base(a.st.CWD)
	if cwdLabel == "" || cwdLabel == "." {
		cwdLabel = a.st.CWD
	}
	fW := measureStrWidth(hdc, a.fSmall, cwdLabel) + s(26)
	if fW > rc.w()/3 {
		fW = rc.w() / 3
	}
	fRC := winRect{rc.Left, rc.Top + s(3), rc.Left + fW, rc.Bottom - s(3)}
	drawRoundBox(hdc, fRC, s(7), colSide, colLine)
	drawStr(hdc, a.fSmall, colText, cwdLabel, winRect{fRC.Left + s(8), fRC.Top, fRC.Right - s(8), fRC.Bottom}, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
	a.addHit(fRC, "workspace", 0, idcHand)

	// Attach button
	attLabel := "Attach"
	if len(a.pendingNames) > 0 {
		attLabel = fmt.Sprintf("Attach (%d)", len(a.pendingNames))
	}
	attW := measureStrWidth(hdc, a.fSmall, attLabel) + s(18)
	attRC := winRect{fRC.Right + s(6), rc.Top + s(3), fRC.Right + s(6) + attW, rc.Bottom - s(3)}
	drawRoundBox(hdc, attRC, s(7), colSide, colLine)
	drawStr(hdc, a.fSmall, colText, attLabel, attRC, dtCenter|dtVCenter|dtSingleLine)
	a.addHit(attRC, "attach", 0, idcHand)

	// Right: Send button
	sendW := s(74)
	sendRC := winRect{rc.Right - sendW, rc.Top + s(2), rc.Right, rc.Bottom - s(2)}
	sendBg := colPurple
	sendLabel := T("Send")
	if a.st.Working {
		sendBg = colCard
		sendLabel = "…"
	} else if a.isHover(len(a.hits)) {
		sendBg = colPurpleHi
	}
	sendFg := colPurpleInk
	if a.st.Working {
		sendFg = colDim
	}
	drawRoundBox(hdc, sendRC, s(8), sendBg, 0xFFFFFFFF)
	drawStr(hdc, a.fBold, sendFg, sendLabel, sendRC, dtCenter|dtVCenter|dtSingleLine)
	a.addHit(sendRC, T("Send"), 0, idcHand)

	// Model selector button (with subtle provider label)
	cur := a.st.current()
	mName := T("Model")
	if cur.Model >= 0 && cur.Model < len(a.st.Models) {
		mProv := modelProviderLabel(a.st.ModelIDs[cur.Model])
		mName = a.st.Models[cur.Model] + " · " + mProv
	}
	mW := measureStrWidth(hdc, a.fSmall, mName+" ▾") + s(24)
	if mW > rc.w()*46/100 {
		mW = rc.w() * 46 / 100
	}
	mRC := winRect{sendRC.Left - mW - s(8), rc.Top + s(3), sendRC.Left - s(8), rc.Bottom - s(3)}
	if mRC.Left > attRC.Right+s(6) {
		drawRoundBox(hdc, mRC, s(7), colSide, colLine)
		drawStr(hdc, a.fSmall, colText, mName+" ▾", winRect{mRC.Left + s(8), mRC.Top, mRC.Right - s(8), mRC.Bottom}, dtCenter|dtVCenter|dtSingleLine|dtEndEllipsis)
		a.addHit(mRC, "models", 0, idcHand)
	}
}

func (a *guiApp) paintFooter(hdc uintptr, rc winRect, s func(int) int32) {
	pad := s(12)
	modeW := measureStrWidth(hdc, a.fSmall, T("Full access")) + s(18)
	if modeW < s(80) {
		modeW = s(80)
	}
	modeRC := winRect{rc.Left + pad, rc.Top + s(5), rc.Left + pad + modeW, rc.Bottom - s(5)}
	if a.isHover(len(a.hits)) {
		drawRoundBox(hdc, modeRC, s(5), colHover, 0xFFFFFFFF)
	}
	drawStr(hdc, a.fSmall, colGreen, T("Full access"), modeRC, dtCenter|dtVCenter|dtSingleLine)
	a.addHit(modeRC, "mode", 0, idcHand)

	cur := a.st.current()
	agName := T(defaultAgents[cur.Agent])
	agW := measureStrWidth(hdc, a.fSmall, agName) + s(18)
	agRC := winRect{modeRC.Right + s(8), rc.Top + s(5), modeRC.Right + s(8) + agW, rc.Bottom - s(5)}
	if a.isHover(len(a.hits)) {
		drawRoundBox(hdc, agRC, s(5), colHover, 0xFFFFFFFF)
	}
	drawStr(hdc, a.fSmall, colDim, agName, agRC, dtCenter|dtVCenter|dtSingleLine)
	a.addHit(agRC, T("Agents"), 0, idcHand)

	// Right side: step counter + zoom controls
	stepTxt := fmt.Sprintf(T("%d / %d steps"), cur.Steps, a.st.MaxSteps)
	stepW := measureStrWidth(hdc, a.fSmall, stepTxt) + s(10)
	stepRC := winRect{rc.Right - pad - stepW, rc.Top + s(5), rc.Right - pad, rc.Bottom - s(5)}
	drawStr(hdc, a.fSmall, colDim, stepTxt, stepRC, dtRight|dtVCenter|dtSingleLine)

	zPlusRC := winRect{stepRC.Left - s(34), rc.Top + s(6), stepRC.Left - s(8), rc.Bottom - s(6)}
	if a.isHover(len(a.hits)) {
		drawRoundBox(hdc, zPlusRC, s(5), colHover, colLine)
	}
	drawStr(hdc, a.fSmall, colText, "A+", zPlusRC, dtCenter|dtVCenter|dtSingleLine)
	a.addHit(zPlusRC, "zoom_in", 0, idcHand)

	zPctTxt := fmt.Sprintf("%d%%", a.st.Zoom)
	zPctRC := winRect{zPlusRC.Left - s(46), rc.Top + s(6), zPlusRC.Left - s(2), rc.Bottom - s(6)}
	if a.isHover(len(a.hits)) {
		drawRoundBox(hdc, zPctRC, s(5), colHover, 0xFFFFFFFF)
	}
	drawStr(hdc, a.fSmall, colDim, zPctTxt, zPctRC, dtCenter|dtVCenter|dtSingleLine)
	a.addHit(zPctRC, "zoom_reset", 0, idcHand)

	zMinRC := winRect{zPctRC.Left - s(28), rc.Top + s(6), zPctRC.Left - s(2), rc.Bottom - s(6)}
	if a.isHover(len(a.hits)) {
		drawRoundBox(hdc, zMinRC, s(5), colHover, colLine)
	}
	drawStr(hdc, a.fSmall, colText, "A−", zMinRC, dtCenter|dtVCenter|dtSingleLine)
	a.addHit(zMinRC, "zoom_out", 0, idcHand)
}

func (a *guiApp) handleAction(action string, idx int) {
	switch action {
	case "toggle_sidebar":
		a.st.Sidebar = !a.st.Sidebar
		a.layoutControls()
		a.savePrefs()
		a.redraw()
	case "focus_mode":
		a.toggleFocusMode()
	case "fresh":
		a.syncDraftFromEdit()
		a.st.fresh()
		a.scrollY = 0
		a.syncEditFromDraft()
		a.saveSessions()
		procSetFocus.Call(a.edit)
		a.redraw()
	case "select_tab", "session_item":
		a.syncDraftFromEdit()
		a.st.selectTab(idx)
		a.scrollY = 999999
		a.syncEditFromDraft()
		a.saveSessions()
		a.redraw()
	case "close_tab":
		a.syncDraftFromEdit()
		a.st.closeTab(idx)
		a.scrollY = 999999
		a.syncEditFromDraft()
		a.saveSessions()
		a.redraw()
	case "preset":
		if idx >= 0 && idx < len(defaultPresets) {
			setWindowText(a.edit, T(defaultPresets[idx]))
			a.st.current().Draft = T(defaultPresets[idx])
			procSetFocus.Call(a.edit)
		}
	case T("Send"):
		a.submitInput()
	case "copy_msg":
		cur := a.st.current()
		if idx >= 0 && idx < len(cur.Log) {
			copyToClipboard(a.hwnd, cur.Log[idx].Reply)
			a.showToast(T("Copied"))
		}
	case "edit_msg":
		cur := a.st.current()
		if idx >= 0 && idx < len(cur.Log) {
			setWindowText(a.edit, cur.Log[idx].User)
			cur.Draft = cur.Log[idx].User
			procSetFocus.Call(a.edit)
		}
	case "zoom_in":
		a.adjustZoom(10, false)
	case "zoom_out":
		a.adjustZoom(-10, false)
	case "zoom_reset":
		a.adjustZoom(0, true)
	case "settings":
		a.openSettingsDialog()
	case "check_updates":
		a.openUpdatesDialog()
	case "search":
		a.openSearchDialog()
	case T("Agents"):
		a.openAgentsDialog()
	case "models":
		a.openModelsDialog()
	case T("Tools"):
		a.openToolsDialog()
	case "skills":
		a.openSkillsDialog()
	case T("Scheduler"):
		a.openSchedulerDialog()
	case T("Files"), "workspace":
		a.openFilesDialog()
	case "attach":
		if p, ok := openAttachFileDialog(a.hwnd, "Attach photo or document"); ok {
			doc, img, name, err := loadAttachmentFile(p)
			if err != nil {
				a.showToast(err.Error())
			} else {
				if img != "" {
					a.pendingImages = append(a.pendingImages, img)
				}
				if doc != "" {
					a.pendingDocs = append(a.pendingDocs, doc)
				}
				a.pendingNames = append(a.pendingNames, name)
				a.showToast("Attached: " + name)
				a.redraw()
			}
		}
	case "lang_menu":
		a.showLanguageMenu()
	case "session_info":
		a.openSessionDialog()
	case "mode":
		showMsgBox(a.hwnd, T("Full access enabled"), T("File writes and shell commands run without per-action confirmation. The Windows build runs elevated as Administrator. File contents and command outputs may be sent to OpenCode Go."), mbOK|mbIconInfo)
	}
}

var langBtnRC winRect

func (a *guiApp) showLanguageMenu() {
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)
	for i, l := range guiLangs {
		label := l.Name
		if l.Code == curLang {
			label = "✓ " + label
		}
		procAppendMenuW.Call(menu, mfString, uintptr(6000+i), uintptr(unsafe.Pointer(u16(label))))
	}
	pt := winPoint{langBtnRC.Left, langBtnRC.Bottom}
	procClientToScreen.Call(a.hwnd, uintptr(unsafe.Pointer(&pt)))
	procSetForegroundWin.Call(a.hwnd)
	cmd, _, _ := procTrackPopupMenu.Call(menu, tpmReturnCmd|tpmRightBtn, uintptr(pt.X), uintptr(pt.Y), 0, a.hwnd, 0)
	if cmd >= 6000 && int(cmd) < 6000+len(guiLangs) {
		code := guiLangs[int(cmd)-6000].Code
		setLang(code)
		a.st.Lang = code
		a.clearBubbles()
		a.layoutControls()
		a.savePrefs()
		a.redraw()
	}
}

func (a *guiApp) showSessionContextMenu(idx int, clientX, clientY int32) {
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)
	procAppendMenuW.Call(menu, mfString, ctxRenameSession, uintptr(unsafe.Pointer(u16(T("Rename")))))
	procAppendMenuW.Call(menu, mfString, ctxClearSession, uintptr(unsafe.Pointer(u16(T("Clear session")))))
	procAppendMenuW.Call(menu, mfSeparator, 0, 0)
	procAppendMenuW.Call(menu, mfString, ctxDeleteSession, uintptr(unsafe.Pointer(u16(T("Delete session")))))
	pt := winPoint{clientX, clientY}
	procClientToScreen.Call(a.hwnd, uintptr(unsafe.Pointer(&pt)))
	procSetForegroundWin.Call(a.hwnd)
	cmd, _, _ := procTrackPopupMenu.Call(menu, tpmReturnCmd|tpmRightBtn, uintptr(pt.X), uintptr(pt.Y), 0, a.hwnd, 0)
	switch cmd {
	case ctxDeleteSession:
		if a.st.Working {
			a.showToast(T("Wait for the current task to finish"))
			return
		}
		a.syncDraftFromEdit()
		a.st.deleteSession(idx)
		a.scrollY = 999999
		a.syncEditFromDraft()
		a.saveSessions()
		a.showToast(T("Session deleted"))
	case ctxClearSession:
		if a.st.Working {
			a.showToast(T("Wait for the current task to finish"))
			return
		}
		a.st.clearSession(idx)
		a.scrollY = 0
		a.saveSessions()
		a.showToast(T("Session cleared"))
	case ctxRenameSession:
		a.st.selectTab(idx)
		a.openSessionDialog()
	}
}

func (a *guiApp) showChatContextMenu(clientX, clientY int32) {
	cur := a.st.current()
	if len(cur.Log) == 0 {
		return
	}
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)
	procAppendMenuW.Call(menu, mfString, ctxCopyLast, uintptr(unsafe.Pointer(u16(T("Copy last reply")))))
	procAppendMenuW.Call(menu, mfSeparator, 0, 0)
	procAppendMenuW.Call(menu, mfString, ctxExportMD, uintptr(unsafe.Pointer(u16(T("Export Markdown...")))))
	procAppendMenuW.Call(menu, mfString, ctxExportJSON, uintptr(unsafe.Pointer(u16(T("Export JSON...")))))
	procAppendMenuW.Call(menu, mfSeparator, 0, 0)
	procAppendMenuW.Call(menu, mfString, ctxClearSession, uintptr(unsafe.Pointer(u16(T("Clear session")))))
	pt := winPoint{clientX, clientY}
	procClientToScreen.Call(a.hwnd, uintptr(unsafe.Pointer(&pt)))
	procSetForegroundWin.Call(a.hwnd)
	cmd, _, _ := procTrackPopupMenu.Call(menu, tpmReturnCmd|tpmRightBtn, uintptr(pt.X), uintptr(pt.Y), 0, a.hwnd, 0)
	switch cmd {
	case ctxCopyLast:
		copyToClipboard(a.hwnd, cur.Log[len(cur.Log)-1].Reply)
		a.showToast(T("Copied last reply"))
	case ctxExportMD:
		a.exportCurrentSession(true)
	case ctxExportJSON:
		a.exportCurrentSession(false)
	case ctxClearSession:
		if a.st.Working {
			a.showToast(T("Wait for the current task to finish"))
			return
		}
		a.st.clearSession(a.st.Active)
		a.scrollY = 0
		a.saveSessions()
		a.showToast(T("Session cleared"))
	}
}

func (a *guiApp) exportCurrentSession(md bool) {
	path, ok := saveFileDialog(a.hwnd, defaultExportName(md), md)
	if !ok {
		return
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
	if err := os.WriteFile(path, data, 0600); err != nil {
		a.showToast(T("Write failed: ") + err.Error())
		return
	}
	a.showToast(T("Saved: ") + filepath.Base(path))
}

func (a *guiApp) submitInput() {
	v := strings.TrimSpace(getWindowText(a.edit))
	if v == "" && len(a.pendingImages) == 0 && len(a.pendingDocs) == 0 {
		procSetFocus.Call(a.edit)
		return
	}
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
			setWindowText(a.edit, "")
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
					a.openModelsDialog()
				}
			case "/skills":
				a.openSkillsDialog()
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
				showMsgBox(a.hwnd, T("Commands"), formatSkillsSummary(), mbOK|mbIconInfo)
			}
			return
		}
	}

	if !a.st.activeProviderReady() {
		a.openSettingsDialog()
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
	setWindowText(a.edit, "")
	a.st.Working = true
	a.activeSID = cur.SID
	a.scrollY = 999999
	a.redraw()

	// Snapshot values for worker goroutine.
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
	hwnd := a.hwnd
	maxSteps := a.st.MaxSteps

	go func() {
		sessionID = "vaio-" + sid
		disabled = disCopy
		var liveLines []string
		next, err := turnWithLimit(cfg, hist, maxSteps, func(step int, desc string) {
			var joined string
			liveLines, joined = appendLiveLog(liveLines, fmt.Sprintf("#%d %s", step, desc), 5)
			a.mu.Lock()
			a.progText = joined
			a.mu.Unlock()
			procPostMessageW.Call(hwnd, wmAppProgress, 0, 0)
		})
		res := &guiTaskResult{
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
		a.mu.Lock()
		a.doneRes = res
		a.mu.Unlock()
		procPostMessageW.Call(hwnd, wmAppDone, 0, 0)
	}()
}

func (a *guiApp) handleTaskProgress() {
	a.mu.Lock()
	txt := a.progText
	a.mu.Unlock()
	for _, s := range a.st.Items {
		if s.SID == a.activeSID && len(s.Log) > 0 {
			s.Log[len(s.Log)-1].Reply = txt
			break
		}
	}
	a.redraw()
}

func (a *guiApp) handleTaskDone() {
	a.mu.Lock()
	res := a.doneRes
	a.doneRes = nil
	a.mu.Unlock()
	a.st.Working = false
	if res == nil {
		a.redraw()
		return
	}
	for _, s := range a.st.Items {
		if s.SID == res.sid && res.msgIdx < len(s.Log) {
			if res.err != nil {
				s.Log[res.msgIdx].Reply = T("Error · ") + res.err.Error() + T(" • Completed actions were not rolled back.")
				s.Log[res.msgIdx].Err = true
			} else {
				s.History = res.history
				s.Log[res.msgIdx].Reply = res.reply
				s.Log[res.msgIdx].Calls = res.calls
				s.Steps = len(res.calls)
			}
			break
		}
	}
	a.saveSessions()
	a.scrollY = 999999
	a.redraw()
}

func mainWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	a := theGUI
	if a == nil {
		r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
		return r
	}
	switch msg {
	case wmCreate:
		a.hwnd = hwnd
		a.edit, _, _ = procCreateWindowExW.Call(
			0,
			uintptr(unsafe.Pointer(u16("EDIT"))),
			0,
			wsChild|wsVisible|wsTabStop|esMultiline|esAutoVScroll|esWantReturn,
			0, 0, 100, 40,
			hwnd, editInputID, a.hInst, 0,
		)
		procSendMessageW.Call(a.edit, wmSetFont, a.fBody, 1)
		procSendMessageW.Call(a.edit, emSetCueBanner, 1, uintptr(unsafe.Pointer(u16("Type a task or / for commands (Shift+Enter: newline)"))))
		a.origEditWnd, _, _ = procSetWindowLongW.Call(a.edit, ^uintptr(3), editWndCB)

		a.chat, _, _ = procCreateWindowExW.Call(
			0,
			uintptr(unsafe.Pointer(u16("VaioAgentChatView"))),
			0,
			wsChild|wsClipChildren,
			0, 0, 100, 100,
			hwnd, editChatID, a.hInst, 0,
		)

		a.layoutControls()
		a.syncBubbles(true)
		return 0

	case wmGetMinMaxInfo:
		pt := winPoint{560, 400}
		procRtlMoveMemory.Call(lParam+unsafe.Offsetof(minMaxInfo{}.MinTrackSize), uintptr(unsafe.Pointer(&pt)), unsafe.Sizeof(pt))
		return 0

	case wmSize:
		a.layoutControls()
		a.redraw()
		return 0

	case wmSetFocus:
		if a.edit != 0 {
			procSetFocus.Call(a.edit)
		}
		return 0

	case wmEraseBkgnd:
		return 1

	case wmCtlColorEdit:
		procSetTextColor.Call(wParam, colText)
		procSetBkColor.Call(wParam, colInput)
		return a.brInput

	case wmCtlColorStatic:
		if lParam == a.chat {
			procSetTextColor.Call(wParam, colText)
			procSetBkColor.Call(wParam, colBg)
			return a.brBg
		}

	case wmPaint:
		var ps paintStruct
		hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		var cr winRect
		procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&cr)))
		memDC, _, _ := procCreateCompatDC.Call(hdc)
		memBmp, _, _ := procCreateCompatBmp.Call(hdc, uintptr(cr.w()), uintptr(cr.h()))
		oldBmp, _, _ := procSelectObject.Call(memDC, memBmp)
		a.paint(memDC, cr)
		procBitBlt.Call(hdc, 0, 0, uintptr(cr.w()), uintptr(cr.h()), memDC, 0, 0, srcCopy)
		procSelectObject.Call(memDC, oldBmp)
		procDeleteObject.Call(memBmp)
		procDeleteDC.Call(memDC)
		procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0

	case wmMouseMove:
		if !a.tracking {
			tme := trackMouseEvt{CbSize: uint32(unsafe.Sizeof(trackMouseEvt{})), DwFlags: tmeLeave, HwndTrack: hwnd}
			procTrackMouseEvent.Call(uintptr(unsafe.Pointer(&tme)))
			a.tracking = true
		}
		x, y := loWord(lParam), hiWord(lParam)
		found := -1
		curID := idcArrow
		for i := len(a.hits) - 1; i >= 0; i-- {
			if a.hits[i].rc.contains(x, y) {
				found = i
				curID = a.hits[i].cursor
				break
			}
		}
		ch, _, _ := procLoadCursorW.Call(0, uintptr(curID))
		procSetCursor.Call(ch)
		if found != a.hoverIdx {
			a.hoverIdx = found
			a.redraw()
		}
		return 0

	case wmMouseLeave:
		a.tracking = false
		if a.hoverIdx != -1 {
			a.hoverIdx = -1
			a.redraw()
		}
		return 0

	case wmLButtonDown:
		x, y := loWord(lParam), hiWord(lParam)
		for i := len(a.hits) - 1; i >= 0; i-- {
			if a.hits[i].rc.contains(x, y) {
				a.handleAction(a.hits[i].action, a.hits[i].idx)
				return 0
			}
		}
		return 0

	case wmRButtonUp:
		x, y := loWord(lParam), hiWord(lParam)
		for i := len(a.hits) - 1; i >= 0; i-- {
			if a.hits[i].rc.contains(x, y) && a.hits[i].action == "session_item" {
				a.showSessionContextMenu(a.hits[i].idx, x, y)
				return 0
			}
		}
		if a.stageRect.contains(x, y) {
			a.showChatContextMenu(x, y)
			return 0
		}
		return 0

	case wmMouseWheel:
		delta := hiWord(wParam)
		a.scrollChatBy(-delta * int32(a.st.scale(48)) / 120)
		return 0

	case wmKeyDown:
		if a.handleShortcut(wParam) {
			return 0
		}

	case wmTimer:
		if wParam == timerToastID {
			procKillTimer.Call(hwnd, timerToastID)
			a.toast = ""
			a.redraw()
		}
		return 0

	case wmAppProgress:
		a.handleTaskProgress()
		return 0

	case wmAppDone:
		a.handleTaskDone()
		return 0

	case wmClose:
		procDestroyWindow.Call(hwnd)
		return 0

	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func (a *guiApp) handleShortcut(vk uintptr) bool {
	if int(vk) == vkF11 {
		a.toggleFocusMode()
		return true
	}
	if int(vk) == vkEscape && a.focusMode {
		a.toggleFocusMode()
		return true
	}
	if int(vk) == 0x21 { // VK_PRIOR (PageUp)
		page := a.stageRect.h() * 85 / 100
		if page < int32(a.st.scale(120)) {
			page = int32(a.st.scale(120))
		}
		a.scrollChatBy(-page)
		return true
	}
	if int(vk) == 0x22 { // VK_NEXT (PageDown)
		page := a.stageRect.h() * 85 / 100
		if page < int32(a.st.scale(120)) {
			page = int32(a.st.scale(120))
		}
		a.scrollChatBy(page)
		return true
	}
	if !keyDown(vkControl) {
		return false
	}
	switch int(vk) {
	case 0x24: // VK_HOME (Ctrl+Home -> top of chat)
		a.scrollChatBy(-a.scrollY)
		return true
	case 0x23: // VK_END (Ctrl+End -> bottom of chat)
		a.scrollChatBy(a.contentH)
		return true
	case vkN:
		a.handleAction("fresh", 0)
		return true
	case vkW:
		a.handleAction("close_tab", a.st.Active)
		return true
	case vkK:
		a.handleAction("search", 0)
		return true
	case vkB:
		a.handleAction("toggle_sidebar", 0)
		return true
	case vkComma:
		a.handleAction("settings", 0)
		return true
	case vkPlus, vkAdd:
		a.adjustZoom(10, false)
		return true
	case vkMinus, vkSub:
		a.adjustZoom(-10, false)
		return true
	case vk0, vkNum0:
		a.adjustZoom(0, true)
		return true
	}
	return false
}

func (a *guiApp) showSlashMenu() {
	list := allSkills()
	if len(list) == 0 {
		return
	}
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)
	for i, sk := range list {
		label := "/" + sk.Name
		if !sk.Builtin {
			label += " [learned]"
		}
		if sk.Description != "" {
			d := sk.Description
			if len([]rune(d)) > 48 {
				d = string([]rune(d)[:48]) + "…"
			}
			label += "  —  " + d
		}
		procAppendMenuW.Call(menu, mfString, uintptr(i+1), uintptr(unsafe.Pointer(u16(label))))
	}
	var rc winRect
	procGetWindowRect.Call(a.edit, uintptr(unsafe.Pointer(&rc)))
	cmd, _, _ := procTrackPopupMenu.Call(menu, tpmReturnCmd, uintptr(rc.Left), uintptr(rc.Top), 0, a.hwnd, 0)
	if cmd > 0 && int(cmd-1) < len(list) {
		txt := "/" + list[int(cmd-1)].Name + " "
		setWindowText(a.edit, txt)
		a.st.current().Draft = txt
		procSendMessageW.Call(a.edit, emSetSel, ^uintptr(0), ^uintptr(0))
		procSetFocus.Call(a.edit)
	}
}

func editWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	a := theGUI
	if a != nil {
		if msg == wmKeyDown {
			if int(wParam) == vkA && keyDown(vkControl) {
				procSendMessageW.Call(hwnd, emSetSel, 0, ^uintptr(0))
				return 0
			}
			if wParam == vkReturn && !keyDown(vkShift) {
				a.submitInput()
				return 0
			}
			if a.handleShortcut(wParam) {
				return 0
			}
		}
		if msg == wmChar && ((wParam == '\r' && !keyDown(vkShift)) || wParam == 1) {
			return 0
		}
		if msg == wmChar && wParam == '/' && strings.TrimSpace(getWindowText(hwnd)) == "" {
			a.showSlashMenu()
			return 0
		}
		r, _, _ := procCallWindowProcW.Call(a.origEditWnd, hwnd, uintptr(msg), wParam, lParam)
		return r
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}
