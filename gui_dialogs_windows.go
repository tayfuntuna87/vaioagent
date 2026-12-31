//go:build windows

package main

import (
	"fmt"
	"os"
	"strings"
	"syscall"
	"unsafe"
)

func newWinCallback(fn any) uintptr {
	return syscall.NewCallback(fn)
}

type modalState struct {
	app      *guiApp
	hwnd     uintptr
	title    string
	hits     []hitRegion
	hoverIdx int
	tracking bool
	edits    []uintptr
	paintFn  func(m *modalState, hdc uintptr, cr winRect, s func(int) int32)
	layoutFn func(m *modalState, cr winRect, s func(int) int32)
	clickFn  func(m *modalState, action string, idx int)
	rclickFn func(m *modalState, action string, idx int, x, y int32)
	cmdFn    func(m *modalState, id int, code int)
}

var curModal *modalState

func (a *guiApp) activeWorkArea() winRect {
	mon, _, _ := procMonitorFromWindow.Call(a.hwnd, monitorDefaultToNearest)
	var mi monitorInfo
	mi.CbSize = uint32(unsafe.Sizeof(mi))
	if ok, _, _ := procGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi))); ok != 0 {
		return mi.RcWork
	}
	return winRect{0, 0, 1280, 720}
}

func (a *guiApp) runModalRect(title string, w, h int32, setup func(m *modalState)) {
	if curModal != nil {
		return
	}
	wa := a.activeWorkArea()
	if w > wa.w()-40 {
		w = wa.w() - 40
	}
	if h > wa.h()-40 {
		h = wa.h() - 40
	}
	var pr winRect
	procGetWindowRect.Call(a.hwnd, uintptr(unsafe.Pointer(&pr)))
	x := pr.Left + (pr.w()-w)/2
	y := pr.Top + (pr.h()-h)/2
	if x < wa.Left+12 {
		x = wa.Left + 12
	}
	if y < wa.Top+12 {
		y = wa.Top + 12
	}
	if x+w > wa.Right-12 {
		x = wa.Right - w - 12
	}
	if y+h > wa.Bottom-12 {
		y = wa.Bottom - h - 12
	}

	m := &modalState{app: a, title: title, hoverIdx: -1}
	curModal = m
	hwnd, _, _ := procCreateWindowExW.Call(
		wsExToolWindow,
		uintptr(unsafe.Pointer(u16("VaioAgentModalWnd"))),
		uintptr(unsafe.Pointer(u16(title))),
		wsPopup|wsCaption|wsSysMenu|wsClipChildren|wsVisible,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h),
		a.hwnd, 0, a.hInst, 0,
	)
	if hwnd == 0 {
		curModal = nil
		return
	}
	m.hwnd = hwnd
	if setup != nil {
		setup(m)
	}
	m.relayout()
	procEnableWindow.Call(a.hwnd, 0)
	procShowWindow.Call(hwnd, swShow)
	procUpdateWindow.Call(hwnd)
	procInvalidateRect.Call(hwnd, 0, 0)

	var msg winMsg
	for curModal == m {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			procPostQuitMessage.Call(msg.WParam)
			break
		}
		if msg.Message == wmKeyDown && int(msg.WParam) == vkA && keyDown(vkControl) {
			if focused, _, _ := procGetFocus.Call(); focused != 0 {
				for _, ed := range m.edits {
					if ed == focused {
						procSendMessageW.Call(ed, emSetSel, 0, ^uintptr(0))
						goto nextMsg
					}
				}
			}
		}
		if msg.Message == wmChar && msg.WParam == 1 {
			continue
		}
		if msg.Message == wmKeyDown && msg.WParam == vkEscape {
			m.close()
			continue
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	nextMsg:
	}
	procEnableWindow.Call(a.hwnd, 1)
	procSetForegroundWin.Call(a.hwnd)
	a.redraw()
}

func (a *guiApp) runModal(title string, width, height int, setup func(m *modalState)) {
	s := a.st.scale
	a.runModalRect(title, int32(s(width)), int32(s(height)), setup)
}

func (m *modalState) relayout() {
	if m.hwnd == 0 {
		return
	}
	for _, ed := range m.edits {
		procSendMessageW.Call(ed, wmSetFont, m.app.fBody, 1)
	}
	if m.layoutFn != nil {
		var cr winRect
		procGetClientRect.Call(m.hwnd, uintptr(unsafe.Pointer(&cr)))
		s := func(v int) int32 { return int32(m.app.st.scale(v)) }
		m.layoutFn(m, cr, s)
	}
}

func (m *modalState) close() {
	if curModal != m {
		return
	}
	hwnd := m.hwnd
	curModal = nil
	procDestroyWindow.Call(hwnd)
}

func (m *modalState) redraw() {
	if m.hwnd != 0 {
		procInvalidateRect.Call(m.hwnd, 0, 0)
	}
}

func (m *modalState) addHit(rc winRect, action string, idx int) {
	m.hits = append(m.hits, hitRegion{rc: rc, action: action, idx: idx, cursor: idcHand})
}

func (m *modalState) isHover(idx int) bool {
	return m.hoverIdx == idx
}

func (m *modalState) makeEdit(id int, text string, x, y, w, h int32, extra uint32) uintptr {
	ed, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(u16("EDIT"))),
		uintptr(unsafe.Pointer(u16(text))),
		uintptr(wsChild|wsVisible|wsTabStop|wsBorder|extra),
		uintptr(x), uintptr(y), uintptr(w), uintptr(h),
		m.hwnd, uintptr(id), m.app.hInst, 0,
	)
	procSendMessageW.Call(ed, wmSetFont, m.app.fBody, 1)
	m.edits = append(m.edits, ed)
	return ed
}

func (m *modalState) drawButton(hdc uintptr, rc winRect, label, action string, idx int, primary bool, s func(int) int32) {
	bg := colCard
	fg := colText
	border := colLineInput
	if primary {
		bg = colPurple
		fg = colPurpleInk
		border = 0xFFFFFFFF
	}
	if m.isHover(len(m.hits)) {
		if primary {
			bg = colPurpleHi
		} else {
			bg = colHover
			border = colPurple
		}
	}
	drawRoundBox(hdc, rc, s(7), bg, border)
	f := m.app.fSmall
	if primary {
		f = m.app.fBold
	}
	drawStr(hdc, f, fg, label, rc, dtCenter|dtVCenter|dtSingleLine|dtEndEllipsis)
	m.addHit(rc, action, idx)
}

func (m *modalState) drawListItem(hdc uintptr, rc winRect, title, sub, action string, idx int, selected bool, s func(int) int32) {
	bg := colSide
	border := colLine
	if selected {
		bg = colCard
		border = colPurple
	} else if m.isHover(len(m.hits)) {
		bg = colHover
		border = colLineInput
	}
	drawRoundBox(hdc, rc, s(8), bg, border)
	drawStr(hdc, m.app.fBold, colText, title, winRect{rc.Left + s(12), rc.Top + s(6), rc.Right - s(12), rc.Top + s(26)}, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
	if sub != "" {
		drawStr(hdc, m.app.fSmall, colDim, sub, winRect{rc.Left + s(12), rc.Top + s(26), rc.Right - s(12), rc.Bottom - s(6)}, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
	}
	m.addHit(rc, action, idx)
}

func modalWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	m := curModal
	if m == nil || (m.hwnd != 0 && m.hwnd != hwnd) {
		r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
		return r
	}
	switch msg {
	case wmEraseBkgnd:
		return 1

	case wmSize:
		m.relayout()
		m.redraw()
		return 0

	case wmCtlColorEdit:
		procSetTextColor.Call(wParam, colText)
		procSetBkColor.Call(wParam, colInput)
		return m.app.brInput

	case wmPaint:
		var ps paintStruct
		hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		var cr winRect
		procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&cr)))
		memDC, _, _ := procCreateCompatDC.Call(hdc)
		memBmp, _, _ := procCreateCompatBmp.Call(hdc, uintptr(cr.w()), uintptr(cr.h()))
		oldBmp, _, _ := procSelectObject.Call(memDC, memBmp)
		m.hits = m.hits[:0]
		fillSolid(memDC, cr, colSide)
		if m.paintFn != nil {
			s := func(v int) int32 { return int32(m.app.st.scale(v)) }
			m.paintFn(m, memDC, cr, s)
		}
		procBitBlt.Call(hdc, 0, 0, uintptr(cr.w()), uintptr(cr.h()), memDC, 0, 0, srcCopy)
		procSelectObject.Call(memDC, oldBmp)
		procDeleteObject.Call(memBmp)
		procDeleteDC.Call(memDC)
		procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0

	case wmMouseMove:
		if !m.tracking {
			tme := trackMouseEvt{CbSize: uint32(unsafe.Sizeof(trackMouseEvt{})), DwFlags: tmeLeave, HwndTrack: hwnd}
			procTrackMouseEvent.Call(uintptr(unsafe.Pointer(&tme)))
			m.tracking = true
		}
		x, y := loWord(lParam), hiWord(lParam)
		found := -1
		curID := idcArrow
		for i := len(m.hits) - 1; i >= 0; i-- {
			if m.hits[i].rc.contains(x, y) {
				found = i
				curID = m.hits[i].cursor
				break
			}
		}
		ch, _, _ := procLoadCursorW.Call(0, uintptr(curID))
		procSetCursor.Call(ch)
		if found != m.hoverIdx {
			m.hoverIdx = found
			m.redraw()
		}
		return 0

	case wmMouseLeave:
		m.tracking = false
		if m.hoverIdx != -1 {
			m.hoverIdx = -1
			m.redraw()
		}
		return 0

	case wmLButtonDown:
		x, y := loWord(lParam), hiWord(lParam)
		for i := len(m.hits) - 1; i >= 0; i-- {
			if m.hits[i].rc.contains(x, y) {
				if m.clickFn != nil {
					m.clickFn(m, m.hits[i].action, m.hits[i].idx)
				}
				return 0
			}
		}
		return 0

	case wmRButtonUp:
		x, y := loWord(lParam), hiWord(lParam)
		for i := len(m.hits) - 1; i >= 0; i-- {
			if m.hits[i].rc.contains(x, y) {
				if m.rclickFn != nil {
					m.rclickFn(m, m.hits[i].action, m.hits[i].idx, x, y)
				}
				return 0
			}
		}
		return 0

	case wmCommand:
		if m.cmdFn != nil {
			m.cmdFn(m, int(loWord(wParam)), int(hiWord(wParam)))
		}
		return 0

	case wmClose:
		m.close()
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

// ---------- Settings (Responsive 2-column, live zoom reflow) ----------

func (a *guiApp) openSettingsDialog() {
	var edKey, edGemKey, edSynKey, edModel, edNote uintptr
	keyStatus := T("Key required")
	if a.st.Ready {
		keyStatus = T("Ready")
	}
	gemStatus := T("Key required")
	if a.st.GeminiReady {
		gemStatus = T("Ready")
	}
	synStatus := T("Key required")
	if a.st.SyntheticReady {
		synStatus = T("Ready")
	}

	wa := a.activeWorkArea()
	// Spacious adaptive sizing tailored to wide/short screens like Sony Vaio P 1600x768.
	dlgW := wa.w() * 82 / 100
	if dlgW < 760 {
		dlgW = wa.w() - 32
	}
	if dlgW > 1180 {
		dlgW = 1180
	}
	dlgH := wa.h() * 92 / 100
	if dlgH < 500 {
		dlgH = wa.h() - 24
	}
	if dlgH > 720 {
		dlgH = 720
	}

	a.runModalRect(T("Settings • Vaio Agent v")+appVersion, dlgW, dlgH, func(m *modalState) {
		edKey = m.makeEdit(301, "", 0, 0, 100, 26, esPassword|esAutoHScroll)
		edGemKey = m.makeEdit(304, "", 0, 0, 100, 26, esPassword|esAutoHScroll)
		edSynKey = m.makeEdit(305, "", 0, 0, 100, 26, esPassword|esAutoHScroll)
		curModel := ""
		if cur := a.st.current(); cur.Model >= 0 && cur.Model < len(a.st.ModelIDs) {
			curModel = a.st.ModelIDs[cur.Model]
		}
		edModel = m.makeEdit(302, curModel, 0, 0, 100, 26, esAutoHScroll)
		edNote = m.makeEdit(303, a.st.Memory, 0, 0, 100, 64, esMultiline|esAutoVScroll|esWantReturn)
		procSendMessageW.Call(edKey, emSetCueBanner, 1, uintptr(unsafe.Pointer(u16(T("OpenCode Go API key")))))
		procSendMessageW.Call(edGemKey, emSetCueBanner, 1, uintptr(unsafe.Pointer(u16(T("Gemini API key")))))
		procSendMessageW.Call(edSynKey, emSetCueBanner, 1, uintptr(unsafe.Pointer(u16(T("Synthetic API key")))))
		procSetFocus.Call(edKey)

		type sLayout struct {
			pad, gap, colW, lX, rX   int32
			btnH, editH, innerPad    int32
			footerY                  int32
			c1, c2, c3, c4, c5, c6   winRect
			y2, y3                   int32
			keyEditRC, gemEditRC     winRect
			synEditRC                winRect
			modelEditRC              winRect
			listBtnRC, noteEditRC    winRect
			zoomLblRC, zoomMinRC     winRect
			zoomResetRC, zoomPlusRC  winRect
			stepLblRC, stepDecRC     winRect
			stepIncRC, sideBtnRC     winRect
			cwdTxtRC, cwdBtnRC       winRect
			saveKeyRC, delKeyRC      winRect
			saveGemRC, delGemRC      winRect
			fetchGemRC               winRect
			saveSynRC, delSynRC      winRect
			fetchSynRC               winRect
			closeBtnRC, saveAllBtnRC winRect
		}

		// Single source of truth for BOTH paintFn and layoutFn.
		// Every card is strictly partitioned from cr.h() so elements NEVER overlap at any zoom or resolution!
		calcLayout := func(cr winRect, s func(int) int32) sLayout {
			var l sLayout
			l.pad = 14
			l.gap = 14
			l.innerPad = 12
			l.colW = (cr.w() - l.pad*2 - l.gap) / 2
			l.lX = l.pad
			l.rX = l.pad + l.colW + l.gap

			l.btnH = s(26)
			if l.btnH < 24 {
				l.btnH = 24
			}
			if l.btnH > 32 {
				l.btnH = 32
			}
			l.editH = s(25)
			if l.editH < 23 {
				l.editH = 23
			}
			if l.editH > 30 {
				l.editH = 30
			}

			footerH := l.btnH + 14
			l.footerY = cr.Bottom - footerH
			topY := int32(8)
			cardGap := int32(8)
			availH := l.footerY - topY - 8 - cardGap*2

			// Left column: 3 stacked cards (Card 1 holds OpenCode Go + Gemini + Synthetic Go)
			c1H := availH * 56 / 100
			c2H := availH * 16 / 100
			c3H := availH - c1H - c2H
			l.c1 = winRect{l.lX, topY, l.lX + l.colW, topY + c1H}
			l.c2 = winRect{l.lX, l.c1.Bottom + cardGap, l.lX + l.colW, l.c1.Bottom + cardGap + c2H}
			l.c3 = winRect{l.lX, l.c2.Bottom + cardGap, l.lX + l.colW, l.c2.Bottom + cardGap + c3H}

			// Right column: 3 stacked cards
			c4H := availH * 36 / 100
			c5H := availH * 20 / 100
			c6H := availH - c4H - c5H
			l.c4 = winRect{l.rX, topY, l.rX + l.colW, topY + c4H}
			l.c5 = winRect{l.rX, l.c4.Bottom + cardGap, l.rX + l.colW, l.c4.Bottom + cardGap + c5H}
			l.c6 = winRect{l.rX, l.c5.Bottom + cardGap, l.rX + l.colW, l.c5.Bottom + cardGap + c6H}

			// Card 1 controls: 3 equal stacked rows (OpenCode Go, Gemini, Synthetic Go)
			secH := l.c1.h() / 3
			l.y2 = l.c1.Top + secH
			l.y3 = l.c1.Top + secH*2

			ocBtnY := l.y2 - 4 - l.btnH
			l.saveKeyRC = winRect{l.c1.Left + l.innerPad, ocBtnY, l.c1.Left + l.innerPad + 104, ocBtnY + l.btnH}
			l.delKeyRC = winRect{l.saveKeyRC.Right + 8, ocBtnY, l.saveKeyRC.Right + 86, ocBtnY + l.btnH}
			l.keyEditRC = winRect{l.c1.Left + l.innerPad, ocBtnY - 4 - l.editH, l.c1.Right - l.innerPad, ocBtnY - 4}

			gmBtnY := l.y3 - 4 - l.btnH
			l.saveGemRC = winRect{l.c1.Left + l.innerPad, gmBtnY, l.c1.Left + l.innerPad + 104, gmBtnY + l.btnH}
			l.delGemRC = winRect{l.saveGemRC.Right + 8, gmBtnY, l.saveGemRC.Right + 86, gmBtnY + l.btnH}
			l.fetchGemRC = winRect{l.delGemRC.Right + 8, gmBtnY, l.c1.Right - l.innerPad, gmBtnY + l.btnH}
			l.gemEditRC = winRect{l.c1.Left + l.innerPad, gmBtnY - 4 - l.editH, l.c1.Right - l.innerPad, gmBtnY - 4}

			syBtnY := l.c1.Bottom - 6 - l.btnH
			l.saveSynRC = winRect{l.c1.Left + l.innerPad, syBtnY, l.c1.Left + l.innerPad + 104, syBtnY + l.btnH}
			l.delSynRC = winRect{l.saveSynRC.Right + 8, syBtnY, l.saveSynRC.Right + 86, syBtnY + l.btnH}
			l.fetchSynRC = winRect{l.delSynRC.Right + 8, syBtnY, l.c1.Right - l.innerPad, syBtnY + l.btnH}
			l.synEditRC = winRect{l.c1.Left + l.innerPad, syBtnY - 4 - l.editH, l.c1.Right - l.innerPad, syBtnY - 4}

			// Card 2 controls: Model ID + List anchored vertically inside c2
			mY := l.c2.Bottom - l.innerPad - l.editH
			listW := int32(84)
			l.listBtnRC = winRect{l.c2.Right - l.innerPad - listW, mY, l.c2.Right - l.innerPad, mY + l.editH}
			l.modelEditRC = winRect{l.c2.Left + l.innerPad, mY, l.listBtnRC.Left - 10, mY + l.editH}

			// Card 4 controls: UI Scale / Max Steps / Sidebar evenly spaced inside c4
			rowTop := l.c4.Top + 34
			rowSpan := l.c4.Bottom - 8 - rowTop
			rowStep := rowSpan / 3
			lblW := int32(138)
			r1Y := rowTop + (rowStep-l.btnH)/2
			l.zoomLblRC = winRect{l.c4.Left + l.innerPad, r1Y, l.c4.Left + l.innerPad + lblW, r1Y + l.btnH}
			bx := l.zoomLblRC.Right + 6
			l.zoomMinRC = winRect{bx, r1Y, bx + 48, r1Y + l.btnH}
			l.zoomResetRC = winRect{l.zoomMinRC.Right + 8, r1Y, l.zoomMinRC.Right + 68, r1Y + l.btnH}
			l.zoomPlusRC = winRect{l.zoomResetRC.Right + 8, r1Y, l.zoomResetRC.Right + 56, r1Y + l.btnH}

			r2Y := rowTop + rowStep + (rowStep-l.btnH)/2
			l.stepLblRC = winRect{l.c4.Left + l.innerPad, r2Y, l.c4.Left + l.innerPad + lblW, r2Y + l.btnH}
			l.stepDecRC = winRect{bx, r2Y, bx + 48, r2Y + l.btnH}
			l.stepIncRC = winRect{l.stepDecRC.Right + 8, r2Y, l.stepDecRC.Right + 56, r2Y + l.btnH}

			r3Y := rowTop + rowStep*2 + (rowStep-l.btnH)/2
			l.sideBtnRC = winRect{l.c4.Left + l.innerPad, r3Y, l.c4.Left + l.innerPad + 186, r3Y + l.btnH}

			// Card 5 controls: Working Folder + Change
			chW := int32(104)
			fY := l.c5.Bottom - l.innerPad - l.btnH
			l.cwdBtnRC = winRect{l.c5.Right - l.innerPad - chW, fY, l.c5.Right - l.innerPad, fY + l.btnH}
			l.cwdTxtRC = winRect{l.c5.Left + l.innerPad, fY, l.cwdBtnRC.Left - 10, fY + l.btnH}

			// Card 6 controls: Memory multiline EDIT fills card cleanly
			l.noteEditRC = winRect{l.c6.Left + l.innerPad, l.c6.Top + 34, l.c6.Right - l.innerPad, l.c6.Bottom - 10}

			// Bottom action bar (strictly below all cards!)
			abY := l.footerY + (footerH-l.btnH)/2
			l.closeBtnRC = winRect{l.pad, abY, l.pad + 100, abY + l.btnH}
			l.saveAllBtnRC = winRect{cr.Right - l.pad - 150, abY, cr.Right - l.pad, abY + l.btnH}
			return l
		}

		// Live reposition of all native EDIT controls whenever window resizes or zoom changes!
		m.layoutFn = func(m *modalState, cr winRect, s func(int) int32) {
			l := calcLayout(cr, s)
			procMoveWindow.Call(edKey, uintptr(l.keyEditRC.Left), uintptr(l.keyEditRC.Top), uintptr(l.keyEditRC.w()), uintptr(l.keyEditRC.h()), 1)
			procMoveWindow.Call(edGemKey, uintptr(l.gemEditRC.Left), uintptr(l.gemEditRC.Top), uintptr(l.gemEditRC.w()), uintptr(l.gemEditRC.h()), 1)
			procMoveWindow.Call(edSynKey, uintptr(l.synEditRC.Left), uintptr(l.synEditRC.Top), uintptr(l.synEditRC.w()), uintptr(l.synEditRC.h()), 1)
			procMoveWindow.Call(edModel, uintptr(l.modelEditRC.Left), uintptr(l.modelEditRC.Top), uintptr(l.modelEditRC.w()), uintptr(l.modelEditRC.h()), 1)
			procMoveWindow.Call(edNote, uintptr(l.noteEditRC.Left), uintptr(l.noteEditRC.Top), uintptr(l.noteEditRC.w()), uintptr(l.noteEditRC.h()), 1)
		}

		m.paintFn = func(m *modalState, hdc uintptr, cr winRect, s func(int) int32) {
			l := calcLayout(cr, s)

			// Card 1: OpenCode Go + Gemini + Synthetic Go API Keys
			drawRoundBox(hdc, l.c1, 10, colBg, colLine)
			drawStr(hdc, m.app.fBold, colPurple, T("OpenCode Go • API Key")+" ("+keyStatus+")", winRect{l.c1.Left + l.innerPad, l.c1.Top + 4, l.c1.Right - l.innerPad, l.c1.Top + 22}, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
			m.drawButton(hdc, l.saveKeyRC, T("Save key"), "save_key", 0, true, s)
			if a.st.Ready {
				m.drawButton(hdc, l.delKeyRC, T("Remove"), "del_key", 0, false, s)
			}

			drawHLine(hdc, l.c1.Left+l.innerPad, l.c1.Right-l.innerPad, l.y2, colLine)
			drawStr(hdc, m.app.fBold, colGreen, T("Gemini API Key (Google AI Studio)")+" ("+gemStatus+")", winRect{l.c1.Left + l.innerPad, l.y2 + 4, l.c1.Right - l.innerPad, l.y2 + 22}, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
			m.drawButton(hdc, l.saveGemRC, T("Save key"), "save_gem_key", 0, true, s)
			if a.st.GeminiReady {
				m.drawButton(hdc, l.delGemRC, T("Remove"), "del_gem_key", 0, false, s)
				if l.fetchGemRC.w() >= 80 {
					m.drawButton(hdc, l.fetchGemRC, "↻ "+T("Fetch Gemini models"), "fetch_gem_models", 0, false, s)
				}
			}

			drawHLine(hdc, l.c1.Left+l.innerPad, l.c1.Right-l.innerPad, l.y3, colLine)
			drawStr(hdc, m.app.fBold, colAmber, T("Synthetic Go • API Key")+" ("+synStatus+")", winRect{l.c1.Left + l.innerPad, l.y3 + 4, l.c1.Right - l.innerPad, l.y3 + 22}, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
			m.drawButton(hdc, l.saveSynRC, T("Save key"), "save_syn_key", 0, true, s)
			if a.st.SyntheticReady {
				m.drawButton(hdc, l.delSynRC, T("Remove"), "del_syn_key", 0, false, s)
				if l.fetchSynRC.w() >= 80 {
					m.drawButton(hdc, l.fetchSynRC, "↻ "+T("Fetch Synthetic models"), "fetch_syn_models", 0, false, s)
				}
			}

			// Card 2: Model selection
			drawRoundBox(hdc, l.c2, 10, colBg, colLine)
			drawStr(hdc, m.app.fBold, colText, T("Model ID (custom model supported)"), winRect{l.c2.Left + l.innerPad, l.c2.Top + 10, l.c2.Right - l.innerPad, l.modelEditRC.Top - 6}, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
			m.drawButton(hdc, l.listBtnRC, T("List ▾"), "pick_model", 0, false, s)

			// Card 3: Agent Tools (2x2 grid sized strictly inside c3!)
			drawRoundBox(hdc, l.c3, 10, colBg, colLine)
			drawStr(hdc, m.app.fBold, colText, T("Agent Tools (enable / disable)"), winRect{l.c3.Left + l.innerPad, l.c3.Top + 10, l.c3.Right - l.innerPad, l.c3.Top + 34}, dtLeft|dtVCenter|dtSingleLine)
			tTop := l.c3.Top + 40
			tAvailH := l.c3.Bottom - 12 - tTop
			tGap := int32(10)
			tBtnH := (tAvailH - tGap) / 2
			if tBtnH > 46 {
				tBtnH = 46
			}
			if tBtnH < 26 {
				tBtnH = 26
			}
			halfW := (l.c3.w() - l.innerPad*2 - 10) / 2
			for i, name := range defaultTools {
				row := int32(i / 2)
				col := int32(i % 2)
				bx := l.c3.Left + l.innerPad + col*(halfW+10)
				by := tTop + row*(tBtnH+tGap)
				on := !a.st.Disabled[name]
				lbl := "✓ " + name
				if !on {
					lbl = "✕ " + name
				}
				m.drawButton(hdc, winRect{bx, by, bx + halfW, by + tBtnH}, lbl, "toggle_tool", i, on, s)
			}

			// Card 4: Appearance & Limits
			drawRoundBox(hdc, l.c4, 10, colBg, colLine)
			drawStr(hdc, m.app.fBold, colPurple, T("Appearance & Limits"), winRect{l.c4.Left + l.innerPad, l.c4.Top + 10, l.c4.Right - l.innerPad, l.c4.Top + 34}, dtLeft|dtVCenter|dtSingleLine)
			drawStr(hdc, m.app.fSmall, colText, fmt.Sprintf(T("UI Scale: %d%%"), a.st.Zoom), l.zoomLblRC, dtLeft|dtVCenter|dtSingleLine)
			m.drawButton(hdc, l.zoomMinRC, "A−", "zoom_out", 0, false, s)
			m.drawButton(hdc, l.zoomResetRC, "100%", "zoom_reset", 0, false, s)
			m.drawButton(hdc, l.zoomPlusRC, "A+", "zoom_in", 0, false, s)

			drawStr(hdc, m.app.fSmall, colText, fmt.Sprintf(T("Max steps: %d"), a.st.MaxSteps), l.stepLblRC, dtLeft|dtVCenter|dtSingleLine)
			m.drawButton(hdc, l.stepDecRC, "−5", "steps_dec", 0, false, s)
			m.drawButton(hdc, l.stepIncRC, "+5", "steps_inc", 0, false, s)

			sideLbl := T("Sidebar: Visible")
			if !a.st.Sidebar {
				sideLbl = T("Sidebar: Hidden")
			}
			m.drawButton(hdc, l.sideBtnRC, sideLbl, "toggle_side", 0, false, s)

			// Card 5: Working Folder
			drawRoundBox(hdc, l.c5, 10, colBg, colLine)
			drawStr(hdc, m.app.fBold, colText, T("Working folder"), winRect{l.c5.Left + l.innerPad, l.c5.Top + 10, l.c5.Right - l.innerPad, l.cwdBtnRC.Top - 4}, dtLeft|dtVCenter|dtSingleLine)
			drawStr(hdc, m.app.fSmall, colDim, a.st.CWD, l.cwdTxtRC, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
			m.drawButton(hdc, l.cwdBtnRC, T("Change…"), "pick_cwd", 0, false, s)

			// Card 6: Memory / Local Note
			drawRoundBox(hdc, l.c6, 10, colBg, colLine)
			drawStr(hdc, m.app.fBold, colText, T("Memory / Local Note (system prompt)"), winRect{l.c6.Left + l.innerPad, l.c6.Top + 10, l.c6.Right - l.innerPad, l.c6.Top + 32}, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)

			// Bottom action bar (strictly below all cards!)
			drawHLine(hdc, l.pad, cr.Right-l.pad, l.footerY, colLine)
			m.drawButton(hdc, l.saveAllBtnRC, T("Save & Close"), "save_all", 0, true, s)
			m.drawButton(hdc, l.closeBtnRC, T("Close"), "close", 0, false, s)
			updBtnRC := winRect{l.closeBtnRC.Right + 10, l.closeBtnRC.Top, l.closeBtnRC.Right + 196, l.closeBtnRC.Bottom}
			m.drawButton(hdc, updBtnRC, "↻ "+T("Check for Updates"), "check_updates", 0, false, s)
			drawStr(hdc, m.app.fSmall, colDim, "Vaio Agent • by Tayfun Tuna", winRect{updBtnRC.Right + 12, l.closeBtnRC.Top, l.saveAllBtnRC.Left - 12, l.closeBtnRC.Bottom}, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
		}

		saveKeyInput := func(requireNonEmpty bool) bool {
			k := strings.TrimSpace(getWindowText(edKey))
			if k == "" {
				if requireNonEmpty {
					keyStatus = T("Enter your API key first.")
					m.redraw()
					return false
				}
				return true
			}
			if len(k) > 4096 || strings.IndexFunc(k, func(r rune) bool { return r < 33 || r > 126 }) >= 0 {
				keyStatus = T("Invalid API key format.")
				m.redraw()
				return false
			}
			if err := storeKey(k); err != nil {
				keyStatus = T("Could not save key: ") + err.Error()
				m.redraw()
				return false
			}
			a.cfg.Key = k
			a.st.Ready = true
			setWindowText(edKey, "")
			keyStatus = T("Key saved and encrypted with DPAPI.")
			return true
		}

		saveGemKeyInput := func(requireNonEmpty bool) bool {
			k := strings.TrimSpace(getWindowText(edGemKey))
			if k == "" {
				if requireNonEmpty {
					gemStatus = T("Enter your API key first.")
					m.redraw()
					return false
				}
				return true
			}
			if len(k) > 4096 || strings.IndexFunc(k, func(r rune) bool { return r < 33 || r > 126 }) >= 0 {
				gemStatus = T("Invalid API key format.")
				m.redraw()
				return false
			}
			if err := storeGeminiKey(k); err != nil {
				gemStatus = T("Could not save key: ") + err.Error()
				m.redraw()
				return false
			}
			a.cfg.GeminiKey = k
			a.st.GeminiReady = true
			a.st.mergeGeminiModels(defaultGeminiModels)
			setWindowText(edGemKey, "")
			gemStatus = T("Ready")
			go func(gk string) {
				if list, err := fetchGeminiModels(gk); err == nil && len(list) > 0 {
					a.st.mergeGeminiModels(list)
					a.showToast(fmt.Sprintf(T("Gemini models loaded: %d"), len(list)))
				}
			}(k)
			return true
		}

		saveSynKeyInput := func(requireNonEmpty bool) bool {
			k := strings.TrimSpace(getWindowText(edSynKey))
			if k == "" {
				if requireNonEmpty {
					synStatus = T("Enter your API key first.")
					m.redraw()
					return false
				}
				return true
			}
			if len(k) > 4096 || strings.IndexFunc(k, func(r rune) bool { return r < 33 || r > 126 }) >= 0 {
				synStatus = T("Invalid API key format.")
				m.redraw()
				return false
			}
			if err := storeSyntheticKey(k); err != nil {
				synStatus = T("Could not save key: ") + err.Error()
				m.redraw()
				return false
			}
			a.cfg.SyntheticKey = k
			a.st.SyntheticReady = true
			a.st.mergeGeminiModels(defaultSyntheticModels)
			setWindowText(edSynKey, "")
			synStatus = T("Ready")
			go func(sk string) {
				if list, err := fetchSyntheticModels(sk); err == nil && len(list) > 0 {
					a.st.mergeGeminiModels(list)
					a.showToast(fmt.Sprintf("Synthetic: %d models", len(list)))
				}
			}(k)
			return true
		}

		m.clickFn = func(m *modalState, action string, idx int) {
			switch action {
			case "save_key":
				if saveKeyInput(true) {
					a.showToast(T("API key saved"))
					m.redraw()
				}
			case "del_key":
				if showMsgBox(m.hwnd, T("Remove API key"), T("Remove the saved OpenCode Go API key?"), mbYesNo|mbIconWarning) != idYes {
					return
				}
				if err := storeKey(""); err != nil {
					keyStatus = T("Could not remove key: ") + err.Error()
					m.redraw()
					return
				}
				a.cfg.Key = ""
				a.st.Ready = false
				keyStatus = T("Key required")
				a.showToast(T("API key removed"))
				m.redraw()
			case "save_gem_key":
				if saveGemKeyInput(true) {
					a.showToast(T("Gemini key saved"))
					m.redraw()
				}
			case "del_gem_key":
				if err := storeGeminiKey(""); err != nil {
					gemStatus = T("Could not remove key: ") + err.Error()
					m.redraw()
					return
				}
				a.cfg.GeminiKey = ""
				a.st.GeminiReady = false
				gemStatus = T("Key required")
				a.showToast(T("Gemini key removed"))
				m.redraw()
			case "fetch_gem_models":
				a.showToast(T("Fetching Gemini models…"))
				go func(gk string) {
					list, err := fetchGeminiModels(gk)
					if err != nil {
						a.showToast("Gemini: " + err.Error())
						return
					}
					a.st.mergeGeminiModels(list)
					a.showToast(fmt.Sprintf(T("Gemini models loaded: %d"), len(list)))
				}(a.cfg.GeminiKey)
			case "save_syn_key":
				if saveSynKeyInput(true) {
					a.showToast(T("Synthetic key saved"))
					m.redraw()
				}
			case "del_syn_key":
				if err := storeSyntheticKey(""); err != nil {
					synStatus = T("Could not remove key: ") + err.Error()
					m.redraw()
					return
				}
				a.cfg.SyntheticKey = ""
				a.st.SyntheticReady = false
				synStatus = T("Key required")
				a.showToast(T("Synthetic key removed"))
				m.redraw()
			case "fetch_syn_models":
				a.showToast(T("Working…"))
				go func(sk string) {
					list, err := fetchSyntheticModels(sk)
					if err != nil {
						a.showToast("Synthetic: " + err.Error())
						return
					}
					a.st.mergeGeminiModels(list)
					a.showToast(fmt.Sprintf("Synthetic: %d models", len(list)))
				}(a.cfg.SyntheticKey)
			case "pick_model":
				menu, _, _ := procCreatePopupMenu.Call()
				if menu == 0 {
					return
				}
				for i, name := range a.st.Models {
					procAppendMenuW.Call(menu, mfString, uintptr(4000+i), uintptr(unsafe.Pointer(u16(name+" ("+a.st.ModelIDs[i]+")"))))
				}
				var pr winRect
				procGetWindowRect.Call(edModel, uintptr(unsafe.Pointer(&pr)))
				cmd, _, _ := procTrackPopupMenu.Call(menu, tpmReturnCmd, uintptr(pr.Left), uintptr(pr.Bottom), 0, m.hwnd, 0)
				procDestroyMenu.Call(menu)
				if cmd >= 4000 && int(cmd-4000) < len(a.st.ModelIDs) {
					setWindowText(edModel, a.st.ModelIDs[cmd-4000])
				}
			case "zoom_out":
				a.adjustZoom(-10, false)
				m.relayout()
				m.redraw()
			case "zoom_in":
				a.adjustZoom(10, false)
				m.relayout()
				m.redraw()
			case "zoom_reset":
				a.adjustZoom(0, true)
				m.relayout()
				m.redraw()
			case "steps_dec":
				if a.st.MaxSteps > 10 {
					a.st.MaxSteps -= 5
					if a.st.MaxSteps < 10 {
						a.st.MaxSteps = 10
					}
					a.savePrefs()
					m.redraw()
				}
			case "steps_inc":
				if a.st.MaxSteps < 200 {
					a.st.MaxSteps += 5
					if a.st.MaxSteps > 200 {
						a.st.MaxSteps = 200
					}
					a.savePrefs()
					m.redraw()
				}
			case "toggle_side":
				a.st.Sidebar = !a.st.Sidebar
				a.layoutControls()
				a.savePrefs()
				m.redraw()
			case "toggle_tool":
				if idx >= 0 && idx < len(defaultTools) {
					a.st.toggleTool(defaultTools[idx])
					a.savePrefs()
					m.redraw()
				}
			case "pick_cwd":
				if dir, ok := pickFolderDialog(m.hwnd, T("Select working folder")); ok {
					if err := os.Chdir(dir); err == nil {
						a.st.CWD = dir
						a.showToast(T("Folder updated"))
						m.redraw()
					} else {
						showMsgBox(m.hwnd, T("Error"), T("Could not open folder: ")+err.Error(), mbOK|mbIconError)
					}
				}
			case "save_all":
				if !saveKeyInput(false) || !saveGemKeyInput(false) || !saveSynKeyInput(false) {
					return
				}
				mod := strings.TrimSpace(getWindowText(edModel))
				if mod != "" {
					mi := a.st.ensureModel(mod)
					a.st.current().Model = mi
					a.cfg.Model = a.st.ModelIDs[mi]
				}
				a.st.Memory = strings.TrimSpace(getWindowText(edNote))
				a.savePrefs()
				a.saveSessions()
				a.showToast(T("Settings saved"))
				m.close()
			case "check_updates":
				m.close()
				a.openUpdatesDialog()
			case T("Close"), "close":
				m.close()
			}
		}
	})
}

// ---------- Search (Ctrl+K) ----------

func (a *guiApp) openSearchDialog() {
	var ed uintptr
	var results []int
	refresh := func() {
		results = a.st.filterSessions(getWindowText(ed))
	}

	a.runModal(T("Search sessions"), 460, 420, func(m *modalState) {
		ed = m.makeEdit(310, "", 0, 0, 100, 30, esAutoHScroll)
		procSendMessageW.Call(ed, emSetCueBanner, 1, uintptr(unsafe.Pointer(u16(T("Search sessions… (right-click: delete)")))))
		procSetFocus.Call(ed)
		refresh()

		m.layoutFn = func(m *modalState, cr winRect, s func(int) int32) {
			procMoveWindow.Call(ed, uintptr(s(20)), uintptr(s(16)), uintptr(cr.w()-s(40)), uintptr(s(30)), 1)
		}
		m.cmdFn = func(m *modalState, id int, code int) {
			if id == 310 {
				refresh()
				m.redraw()
			}
		}
		m.paintFn = func(m *modalState, hdc uintptr, cr winRect, s func(int) int32) {
			y := s(58)
			if len(results) == 0 {
				drawStr(hdc, m.app.fSmall, colDim, T("No matching sessions."), winRect{s(20), y, cr.Right - s(20), y + s(30)}, dtLeft|dtVCenter|dtSingleLine)
				return
			}
			for _, idx := range results {
				if y+s(46) > cr.Bottom-s(16) {
					break
				}
				it := a.st.Items[idx]
				m.drawListItem(hdc, winRect{s(20), y, cr.Right - s(20), y + s(44)}, displayName(it.Name), fmt.Sprintf(T("%d turns"), len(it.Log)), "open", idx, idx == a.st.Active, s)
				y += s(50)
			}
		}

		m.clickFn = func(m *modalState, action string, idx int) {
			if action == "open" {
				a.syncDraftFromEdit()
				a.st.selectTab(idx)
				a.scrollY = 999999
				a.syncEditFromDraft()
				a.saveSessions()
				m.close()
			}
		}
		m.rclickFn = func(m *modalState, action string, idx int, x, y int32) {
			if action != "open" {
				return
			}
			menu, _, _ := procCreatePopupMenu.Call()
			if menu == 0 {
				return
			}
			defer procDestroyMenu.Call(menu)
			procAppendMenuW.Call(menu, mfString, ctxDeleteSession, uintptr(unsafe.Pointer(u16(T("Delete session")))))
			pt := winPoint{x, y}
			procClientToScreen.Call(m.hwnd, uintptr(unsafe.Pointer(&pt)))
			cmd, _, _ := procTrackPopupMenu.Call(menu, tpmReturnCmd|tpmRightBtn, uintptr(pt.X), uintptr(pt.Y), 0, m.hwnd, 0)
			if cmd == ctxDeleteSession {
				if a.st.Working {
					a.showToast(T("Wait for the current task to finish"))
					return
				}
				a.st.deleteSession(idx)
				a.syncEditFromDraft()
				a.saveSessions()
				refresh()
				a.showToast(T("Session deleted"))
				m.redraw()
			}
		}
	})
}

// ---------- Agents ----------

func (a *guiApp) openAgentsDialog() {
	a.runModal(T("Agents"), 400, 310, func(m *modalState) {
		m.paintFn = func(m *modalState, hdc uintptr, cr winRect, s func(int) int32) {
			y := s(18)
			cur := a.st.current()
			for i, name := range defaultAgents {
				sub := T(defaultAgentDs[i])
				if cur.Agent == i {
					sub = T("✓ Selected · ") + sub
				}
				m.drawListItem(hdc, winRect{s(20), y, cr.Right - s(20), y + s(48)}, T(name), sub, "pick", i, cur.Agent == i, s)
				y += s(56)
			}
		}

		m.clickFn = func(m *modalState, action string, idx int) {
			if action == "pick" {
				a.st.current().Agent = idx
				a.saveSessions()
				m.close()
			}
		}
	})
}

// ---------- Model ----------

func (a *guiApp) openModelsDialog() {
	var edCustom, edName, edAddr, edLocalID, edLocalKey uintptr
	statusMsg := ""
	a.runModal(T("Select model"), 600, 620, func(m *modalState) {
		edCustom = m.makeEdit(320, "", 0, 0, 100, 30, esAutoHScroll)
		edName = m.makeEdit(321, "", 0, 0, 100, 28, esAutoHScroll)
		edAddr = m.makeEdit(322, "", 0, 0, 100, 28, esAutoHScroll)
		edLocalID = m.makeEdit(323, "", 0, 0, 100, 28, esAutoHScroll)
		edLocalKey = m.makeEdit(324, "", 0, 0, 100, 28, esPassword|esAutoHScroll)

		m.layoutFn = func(m *modalState, cr winRect, s func(int) int32) {
			pad := s(18)
			boxTop := cr.Bottom - s(248)
			half := (cr.w() - pad*2 - s(28)) / 2
			procMoveWindow.Call(edCustom, uintptr(pad), uintptr(boxTop-s(42)), uintptr(cr.w()-pad*2-s(86)), uintptr(s(30)), 1)
			procMoveWindow.Call(edName, uintptr(pad+s(10)), uintptr(boxTop+s(52)), uintptr(half), uintptr(s(28)), 1)
			procMoveWindow.Call(edAddr, uintptr(pad+s(10)+half+s(8)), uintptr(boxTop+s(52)), uintptr(half), uintptr(s(28)), 1)
			procMoveWindow.Call(edLocalID, uintptr(pad+s(10)), uintptr(boxTop+s(108)), uintptr(half), uintptr(s(28)), 1)
			procMoveWindow.Call(edLocalKey, uintptr(pad+s(10)+half+s(8)), uintptr(boxTop+s(108)), uintptr(half), uintptr(s(28)), 1)
		}
		m.paintFn = func(m *modalState, hdc uintptr, cr winRect, s func(int) int32) {
			pad := s(18)
			y := s(14)
			cur := a.st.current()
			boxTop := cr.Bottom - s(248)
			maxListY := boxTop - s(66)
			for i, name := range a.st.Models {
				if y+s(44) > maxListY {
					break
				}
				id := a.st.ModelIDs[i]
				cm, isLocal := findCustomModel(id)
				prov := modelProviderLabel(id)
				sub := id
				if isLocal {
					sub = cm.BaseURL + " · " + id
				}
				if cur.Model == i {
					sub = T("✓ Selected · ") + sub
				}
				titleWithProv := name + "  ·  " + prov
				if isLocal {
					delW := s(54)
					m.drawListItem(hdc, winRect{pad, y, cr.Right - pad - delW - s(6), y + s(40)}, titleWithProv, sub, "pick", i, cur.Model == i, s)
					m.drawButton(hdc, winRect{cr.Right - pad - delW, y + s(5), cr.Right - pad, y + s(35)}, T("Del"), "del_local", i, false, s)
				} else {
					m.drawListItem(hdc, winRect{pad, y, cr.Right - pad, y + s(40)}, titleWithProv, sub, "pick", i, cur.Model == i, s)
				}
				y += s(46)
			}
			drawStr(hdc, m.app.fSmall, colDim, "Custom model ID (optional):", winRect{pad, boxTop - s(62), cr.Right - pad, boxTop - s(44)}, dtLeft|dtVCenter|dtSingleLine)
			m.drawButton(hdc, winRect{cr.Right - pad - s(78), boxTop - s(42), cr.Right - pad, boxTop - s(12)}, T("Use"), "custom", 0, true, s)

			// Local / custom OpenAI-compatible server card with explicit visible labels above every input box
			card := winRect{pad, boxTop, cr.Right - pad, cr.Bottom - s(14)}
			drawRoundBox(hdc, card, s(10), colBg, colLine)
			drawStr(hdc, m.app.fBold, colPurple, "Local / Custom LLM Server (OpenAI-compatible)", winRect{card.Left + s(10), card.Top + s(8), card.Right - s(10), card.Top + s(28)}, dtLeft|dtVCenter|dtSingleLine)

			half := (cr.w() - pad*2 - s(28)) / 2
			lx := card.Left + s(10)
			rx := lx + half + s(8)
			drawStr(hdc, m.app.fSmall, colText, "Display name (e.g. Qwen4 Local)", winRect{lx, card.Top + s(32), lx + half, card.Top + s(50)}, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
			drawStr(hdc, m.app.fSmall, colText, "Server IP:Port (e.g. 127.0.0.1:1235)", winRect{rx, card.Top + s(32), rx + half, card.Top + s(50)}, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
			drawStr(hdc, m.app.fSmall, colText, "Model ID (optional, auto-detected)", winRect{lx, card.Top + s(88), lx + half, card.Top + s(106)}, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
			drawStr(hdc, m.app.fSmall, colText, "API key (optional, leave empty for local)", winRect{rx, card.Top + s(88), rx + half, card.Top + s(106)}, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)

			by := card.Top + s(148)
			m.drawButton(hdc, winRect{lx, by, lx + s(134), by + s(32)}, "Detect model", "detect_local", 0, false, s)
			m.drawButton(hdc, winRect{lx + s(142), by, lx + s(296), by + s(32)}, "Add & select", "add_local", 0, true, s)
			if statusMsg != "" {
				drawStr(hdc, m.app.fSmall, colDim, statusMsg, winRect{lx, by + s(38), card.Right - s(10), card.Bottom - s(6)}, dtLeft|dtWordBreak|dtEndEllipsis)
			} else {
				drawStr(hdc, m.app.fSmall, colDim, "Tip: Start your local server first, type 127.0.0.1:1235, click Detect model, then Add & select.", winRect{lx, by + s(38), card.Right - s(10), card.Bottom - s(6)}, dtLeft|dtWordBreak|dtEndEllipsis)
			}
		}

		m.clickFn = func(m *modalState, action string, idx int) {
			switch action {
			case "pick":
				a.st.current().Model = idx
				a.cfg.Model = a.st.ModelIDs[idx]
				a.savePrefs()
				a.saveSessions()
				m.close()
			case "custom":
				id := strings.TrimSpace(getWindowText(edCustom))
				if id != "" {
					mi := a.st.ensureModel(id)
					a.st.current().Model = mi
					a.cfg.Model = a.st.ModelIDs[mi]
					a.savePrefs()
					a.saveSessions()
					m.close()
				}
			case "del_local":
				if idx >= 0 && idx < len(a.st.ModelIDs) {
					if a.st.removeCustomModel(a.st.ModelIDs[idx]) {
						a.savePrefs()
						a.saveSessions()
						statusMsg = "Local model removed."
						m.redraw()
					}
				}
			case "detect_local":
				addr := strings.TrimSpace(getWindowText(edAddr))
				key := strings.TrimSpace(getWindowText(edLocalKey))
				models, normURL, err := fetchLocalServerModels(addr, key)
				if err != nil {
					statusMsg = err.Error()
					m.redraw()
					return
				}
				setWindowText(edAddr, normURL)
				if len(models) > 0 {
					setWindowText(edLocalID, models[0])
					if strings.TrimSpace(getWindowText(edName)) == "" {
						setWindowText(edName, models[0])
					}
					statusMsg = "Detected: " + strings.Join(models, ", ")
				} else {
					statusMsg = "Connected to " + normURL + " (no models returned)."
				}
				m.redraw()
			case "add_local":
				cm := customModel{
					Name:    strings.TrimSpace(getWindowText(edName)),
					BaseURL: strings.TrimSpace(getWindowText(edAddr)),
					ModelID: strings.TrimSpace(getWindowText(edLocalID)),
					APIKey:  strings.TrimSpace(getWindowText(edLocalKey)),
				}
				mi, err := a.st.addCustomModel(cm)
				if err != nil {
					statusMsg = err.Error()
					m.redraw()
					return
				}
				a.st.current().Model = mi
				a.cfg.Model = a.st.ModelIDs[mi]
				a.savePrefs()
				a.saveSessions()
				a.showToast("Added local model: " + a.st.Models[mi])
				m.close()
			}
		}
	})
}

// ---------- Tools ----------

func (a *guiApp) openToolsDialog() {
	a.runModal(T("Tools"), 400, 310, func(m *modalState) {
		m.paintFn = func(m *modalState, hdc uintptr, cr winRect, s func(int) int32) {
			y := s(18)
			for i, name := range defaultTools {
				on := !a.st.Disabled[name]
				stTxt := T("Enabled")
				if !on {
					stTxt = T("Disabled")
				}
				m.drawListItem(hdc, winRect{s(20), y, cr.Right - s(20), y + s(48)}, name, stTxt+" · "+T(defaultToolDs[i]), "toggle", i, on, s)
				y += s(56)
			}
		}

		m.clickFn = func(m *modalState, action string, idx int) {
			if action == "toggle" && idx >= 0 && idx < len(defaultTools) {
				a.st.toggleTool(defaultTools[idx])
				a.savePrefs()
				m.redraw()
			}
		}
	})
}

// ---------- Scheduler ----------

func (a *guiApp) openSchedulerDialog() {
	var edJob, edTime uintptr
	a.runModal(T("Scheduler (task drafts)"), 480, 400, func(m *modalState) {
		edJob = m.makeEdit(330, "", 0, 0, 100, 30, esAutoHScroll)
		edTime = m.makeEdit(331, "09:00", 0, 0, 70, 30, esAutoHScroll)
		procSendMessageW.Call(edJob, emSetCueBanner, 1, uintptr(unsafe.Pointer(u16(T("Task prompt…")))))
		m.layoutFn = func(m *modalState, cr winRect, s func(int) int32) {
			procMoveWindow.Call(edJob, uintptr(s(20)), uintptr(s(40)), uintptr(cr.w()-s(190)), uintptr(s(30)), 1)
			procMoveWindow.Call(edTime, uintptr(cr.w()-s(162)), uintptr(s(40)), uintptr(s(70)), uintptr(s(30)), 1)
		}
		m.paintFn = func(m *modalState, hdc uintptr, cr winRect, s func(int) int32) {
			drawStr(hdc, m.app.fSmall, colDim, T("Drafts are saved locally and do not run in the background."), winRect{s(20), s(14), cr.Right - s(20), s(36)}, dtLeft|dtVCenter|dtSingleLine)
			m.drawButton(hdc, winRect{cr.Right - s(84), s(40), cr.Right - s(20), s(70)}, T("Add"), T("Add"), 0, true, s)
			y := s(84)
			if len(a.st.Jobs) == 0 {
				drawStr(hdc, m.app.fSmall, colDim, T("No task drafts saved."), winRect{s(20), y, cr.Right - s(20), y + s(30)}, dtLeft|dtVCenter|dtSingleLine)
				return
			}
			for i, j := range a.st.Jobs {
				if y+s(46) > cr.Bottom-s(16) {
					break
				}
				m.drawListItem(hdc, winRect{s(20), y, cr.Right - s(84), y + s(44)}, j.Text, T("Daily · ")+j.Time+T(" · Load draft"), T("Use"), i, false, s)
				m.drawButton(hdc, winRect{cr.Right - s(76), y + s(6), cr.Right - s(20), y + s(38)}, T("Del"), T("Del"), i, false, s)
				y += s(50)
			}
		}

		m.clickFn = func(m *modalState, action string, idx int) {
			switch action {
			case T("Add"):
				txt := strings.TrimSpace(getWindowText(edJob))
				tm := strings.TrimSpace(getWindowText(edTime))
				if txt == "" || tm == "" {
					a.showToast(T("Task and time required"))
					return
				}
				a.st.Jobs = append(a.st.Jobs, uiJob{Text: txt, Time: tm})
				a.savePrefs()
				setWindowText(edJob, "")
				m.redraw()
			case T("Use"):
				if idx >= 0 && idx < len(a.st.Jobs) {
					setWindowText(a.edit, a.st.Jobs[idx].Text)
					a.st.current().Draft = a.st.Jobs[idx].Text
					m.close()
				}
			case T("Del"):
				if idx >= 0 && idx < len(a.st.Jobs) {
					a.st.Jobs = append(a.st.Jobs[:idx], a.st.Jobs[idx+1:]...)
					a.savePrefs()
					m.redraw()
				}
			}
		}
	})
}

// ---------- Files ----------

func (a *guiApp) openFilesDialog() {
	a.runModal(T("Files & workspace"), 440, 290, func(m *modalState) {
		m.paintFn = func(m *modalState, hdc uintptr, cr winRect, s func(int) int32) {
			drawStr(hdc, m.app.fBold, colText, T("Working folder"), winRect{s(20), s(16), cr.Right - s(20), s(36)}, dtLeft|dtVCenter|dtSingleLine)
			drawStr(hdc, m.app.fSmall, colDim, a.st.CWD, winRect{s(20), s(38), cr.Right - s(20), s(64)}, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
			m.drawListItem(hdc, winRect{s(20), s(74), cr.Right - s(20), s(120)}, T("List folder with agent"), T("Inserts a listing prompt into the input box"), "list", 0, false, s)
			m.drawListItem(hdc, winRect{s(20), s(128), cr.Right - s(20), s(174)}, T("Open in Explorer"), a.st.CWD, "explorer", 0, false, s)
			m.drawListItem(hdc, winRect{s(20), s(182), cr.Right - s(20), s(228)}, T("Change working folder"), T("Absolute paths can still access any folder"), "pick", 0, false, s)
		}

		m.clickFn = func(m *modalState, action string, idx int) {
			switch action {
			case "list":
				p := T("List the files in the current working directory.")
				setWindowText(a.edit, p)
				a.st.current().Draft = p
				m.close()
			case "explorer":
				openInExplorer(a.st.CWD)
				m.close()
			case "pick":
				if dir, ok := pickFolderDialog(m.hwnd, T("Select working folder")); ok {
					if err := os.Chdir(dir); err == nil {
						a.st.CWD = dir
						a.showToast(T("Folder updated"))
						m.redraw()
					}
				}
			}
		}
	})
}

// ---------- Session ----------

func (a *guiApp) openSessionDialog() {
	var edName uintptr
	cur := a.st.current()
	a.runModal(T("Session details"), 440, 320, func(m *modalState) {
		edName = m.makeEdit(340, displayName(cur.Name), 0, 0, 100, 30, esAutoHScroll)
		m.layoutFn = func(m *modalState, cr winRect, s func(int) int32) {
			procMoveWindow.Call(edName, uintptr(s(20)), uintptr(s(18)), uintptr(cr.w()-s(146)), uintptr(s(30)), 1)
		}
		m.paintFn = func(m *modalState, hdc uintptr, cr winRect, s func(int) int32) {
			m.drawButton(hdc, winRect{cr.Right - s(118), s(18), cr.Right - s(20), s(48)}, T("Rename"), T("Rename"), 0, true, s)
			m.drawListItem(hdc, winRect{s(20), s(66), cr.Right - s(20), s(112)}, T("Export Markdown (.md)"), fmt.Sprintf(T("%d turns"), len(cur.Log)), "md", 0, false, s)
			m.drawListItem(hdc, winRect{s(20), s(120), cr.Right - s(20), s(166)}, T("Export JSON (.json)"), T("Export full session log"), "json", 0, false, s)
			m.drawListItem(hdc, winRect{s(20), s(174), cr.Right - s(20), s(220)}, T("Clear history"), T("Deletes messages in this session only"), "clear", 0, false, s)
			m.drawButton(hdc, winRect{cr.Right - s(110), cr.Bottom - s(46), cr.Right - s(20), cr.Bottom - s(14)}, T("Close"), T("Close"), 0, false, s)
		}

		m.clickFn = func(m *modalState, action string, idx int) {
			switch action {
			case T("Rename"):
				a.st.renameSession(a.st.Active, getWindowText(edName))
				a.saveSessions()
				a.showToast(T("Session renamed"))
				m.redraw()
			case "md":
				a.exportCurrentSession(true)
			case "json":
				a.exportCurrentSession(false)
			case "clear":
				if a.st.Working {
					a.showToast(T("Wait for the current task to finish"))
					return
				}
				a.st.clearSession(a.st.Active)
				a.scrollY = 0
				a.saveSessions()
				a.showToast(T("Session cleared"))
				m.close()
			case "check_updates":
				m.close()
				a.openUpdatesDialog()
			case T("Close"), "close":
				m.close()
			}
		}
	})
}

// ---------- Check for Updates Modal ----------

func (a *guiApp) openUpdatesDialog() {
	checking := true
	downloading := false
	var updInfo *updateInfo
	updErr := ""
	statusMsg := ""

	a.runModal(T("Updates")+" • Vaio Agent v"+appVersion, 540, 360, func(m *modalState) {
		go func() {
			info, err := checkForUpdates()
			checking = false
			if err != nil {
				updErr = err.Error()
			} else {
				cp := info
				updInfo = &cp
			}
			m.redraw()
		}()

		m.paintFn = func(m *modalState, hdc uintptr, cr winRect, s func(int) int32) {
			pad := s(18)
			y := pad
			drawStr(hdc, m.app.fSmall, colDim, T("Current version: ")+"v"+normalizeVersion(appVersion), winRect{pad, y, cr.Right - pad, y + s(22)}, dtLeft|dtVCenter|dtSingleLine)
			y += s(26)

			if checking {
				drawStr(hdc, m.app.fBold, colPurple, T("Checking for updates…"), winRect{pad, y, cr.Right - pad, y + s(26)}, dtLeft|dtVCenter|dtSingleLine)
			} else if updErr != "" {
				drawStr(hdc, m.app.fBody, colRed, T("Update check failed: ")+updErr, winRect{pad, y, cr.Right - pad, cr.Bottom - s(76)}, dtLeft|dtWordBreak)
			} else if updInfo != nil {
				drawStr(hdc, m.app.fSmall, colDim, T("Latest version: ")+"v"+updInfo.LatestVersion, winRect{pad, y, cr.Right - pad, y + s(22)}, dtLeft|dtVCenter|dtSingleLine)
				y += s(28)
				if updInfo.UpdateAvail {
					drawStr(hdc, m.app.fBold, colGreen, T("New version available!"), winRect{pad, y, cr.Right - pad, y + s(24)}, dtLeft|dtVCenter|dtSingleLine)
				} else {
					drawStr(hdc, m.app.fBold, colGreen, T("You are up to date!"), winRect{pad, y, cr.Right - pad, y + s(24)}, dtLeft|dtVCenter|dtSingleLine)
				}
				y += s(30)
				if updInfo.ReleaseNotes != "" {
					nrc := winRect{pad, y, cr.Right - pad, cr.Bottom - s(88)}
					drawRoundBox(hdc, nrc, s(8), colBg, colLine)
					drawStr(hdc, m.app.fSmall, colText, updInfo.ReleaseNotes, winRect{nrc.Left + s(10), nrc.Top + s(8), nrc.Right - s(10), nrc.Bottom - s(8)}, dtLeft|dtWordBreak)
				}
			}

			if downloading {
				drawStr(hdc, m.app.fSmall, colPurple, T("Downloading update…"), winRect{pad, cr.Bottom - s(80), cr.Right - pad, cr.Bottom - s(56)}, dtLeft|dtVCenter|dtSingleLine)
			} else if statusMsg != "" {
				drawStr(hdc, m.app.fSmall, colGreen, statusMsg, winRect{pad, cr.Bottom - s(80), cr.Right - pad, cr.Bottom - s(56)}, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
			}

			btnH := s(34)
			by := cr.Bottom - pad - btnH
			m.drawButton(hdc, winRect{pad, by, pad + s(94), by + btnH}, T("Close"), "close", 0, false, s)

			openW := s(164)
			openRC := winRect{cr.Right - pad - openW, by, cr.Right - pad, by + btnH}
			if updInfo != nil && updInfo.UpdateAvail && !downloading {
				dlW := s(156)
				dlRC := winRect{cr.Right - pad - dlW, by, cr.Right - pad, by + btnH}
				m.drawButton(hdc, dlRC, T("Download & Install"), "dl_update", 0, true, s)
				openRC = winRect{dlRC.Left - s(10) - openW, by, dlRC.Left - s(10), by + btnH}
				m.drawButton(hdc, openRC, T("Open Download Page"), "open_release", 0, false, s)
			} else {
				m.drawButton(hdc, openRC, T("Open Download Page"), "open_release", 0, false, s)
			}
		}


		m.clickFn = func(m *modalState, action string, idx int) {
			switch action {
			case "close":
				m.close()
			case "open_release":
				u := updateReleaseURL
				if updInfo != nil && updInfo.ReleaseURL != "" {
					u = updInfo.ReleaseURL
				}
				openPage(u)
				a.showToast(T("Opened download page in browser."))
			case "dl_update":
				if updInfo != nil && !downloading {
					downloading = true
					statusMsg = ""
					m.redraw()
					cp := *updInfo
					go func() {
						res := downloadOrInstallUpdate(cp)
						downloading = false
						statusMsg = res.Message
						a.showToast(res.Message)
						m.redraw()
						if res.Restarting {
							a.savePrefs()
							a.saveSessions()
							procPostMessageW.Call(m.hwnd, wmClose, 0, 0)
							procPostMessageW.Call(a.hwnd, wmClose, 0, 0)
						}
					}()
				}
			}
		}
	})
}
