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
	var edKey, edModel, edNote uintptr
	keyStatus := "Enter your OpenCode Go API key."
	if a.st.Ready {
		keyStatus = "Key saved (encrypted with Windows DPAPI). Enter a new key to replace it."
	}

	wa := a.activeWorkArea()
	// Smart adaptive sizing tailored to wide/compact screens like 1600x768.
	dlgW := wa.w() * 72 / 100
	if dlgW < 760 {
		dlgW = wa.w() - 48
	}
	if dlgW > 1120 {
		dlgW = 1120
	}
	dlgH := wa.h() * 78 / 100
	if dlgH < 460 {
		dlgH = wa.h() - 40
	}
	if dlgH > 680 {
		dlgH = 680
	}

	a.runModalRect("Settings • Vaio Agent v"+appVersion, dlgW, dlgH, func(m *modalState) {
		edKey = m.makeEdit(301, "", 0, 0, 100, 28, esPassword|esAutoHScroll)
		curModel := ""
		if cur := a.st.current(); cur.Model >= 0 && cur.Model < len(a.st.ModelIDs) {
			curModel = a.st.ModelIDs[cur.Model]
		}
		edModel = m.makeEdit(302, curModel, 0, 0, 100, 28, esAutoHScroll)
		edNote = m.makeEdit(303, a.st.Memory, 0, 0, 100, 64, esMultiline|esAutoVScroll|esWantReturn)
		procSendMessageW.Call(edKey, emSetCueBanner, 1, uintptr(unsafe.Pointer(u16("OpenCode Go API key"))))
		procSetFocus.Call(edKey)

		computeCols := func(cr winRect, s func(int) int32) (pad, gap, colW, lX, rX int32) {
			pad = s(22)
			gap = s(24)
			colW = (cr.w() - pad*2 - gap) / 2
			lX = pad
			rX = pad + colW + gap
			return
		}

		// Live reposition of all native EDIT controls whenever window resizes or zoom changes!
		m.layoutFn = func(m *modalState, cr winRect, s func(int) int32) {
			_, _, colW, lX, rX := computeCols(cr, s)
			editH := s(32)
			// Left column: API key + Model ID
			procMoveWindow.Call(edKey, uintptr(lX+s(12)), uintptr(s(108)), uintptr(colW-s(24)), uintptr(editH), 1)
			listBtnW := s(88)
			procMoveWindow.Call(edModel, uintptr(lX+s(12)), uintptr(s(242)), uintptr(colW-s(24)-listBtnW-s(8)), uintptr(editH), 1)
			// Right column: Memory / system note (expands dynamically to fill card height)
			noteTop := s(322)
			noteH := cr.Bottom - s(66) - noteTop
			if noteH < s(64) {
				noteH = s(64)
			}
			procMoveWindow.Call(edNote, uintptr(rX+s(12)), uintptr(noteTop), uintptr(colW-s(24)), uintptr(noteH), 1)
		}

		m.paintFn = func(m *modalState, hdc uintptr, cr winRect, s func(int) int32) {
			pad, _, colW, lX, rX := computeCols(cr, s)
			btnH := s(34)

			// ---- LEFT COLUMN ----
			// Card 1: OpenCode Go API Key
			c1 := winRect{lX, s(18), lX + colW, s(196)}
			drawRoundBox(hdc, c1, s(10), colBg, colLine)
			drawStr(hdc, m.app.fBold, colPurple, "OpenCode Go • API Key", winRect{lX + s(12), s(30), lX + colW - s(12), s(56)}, dtLeft|dtVCenter|dtSingleLine)
			drawStr(hdc, m.app.fSmall, colDim, keyStatus, winRect{lX + s(12), s(58), lX + colW - s(12), s(102)}, dtLeft|dtWordBreak)
			m.drawButton(hdc, winRect{lX + s(12), s(150), lX + s(156), s(150) + btnH}, "Save key", "save_key", 0, true, s)
			if a.st.Ready {
				m.drawButton(hdc, winRect{lX + s(166), s(150), lX + s(276), s(150) + btnH}, "Remove", "del_key", 0, false, s)
			}

			// Card 2: Model selection
			c2 := winRect{lX, s(208), lX + colW, s(292)}
			drawRoundBox(hdc, c2, s(10), colBg, colLine)
			drawStr(hdc, m.app.fBold, colText, "Model ID (custom model supported)", winRect{lX + s(12), s(216), lX + colW - s(12), s(240)}, dtLeft|dtVCenter|dtSingleLine)
			listBtnW := s(88)
			m.drawButton(hdc, winRect{lX + colW - s(12) - listBtnW, s(242), lX + colW - s(12), s(242) + s(32)}, "List ▾", "pick_model", 0, false, s)

			// Card 3: Tools toggle
			c3Bottom := cr.Bottom - s(60)
			if c3Bottom < s(410) {
				c3Bottom = s(410)
			}
			c3 := winRect{lX, s(304), lX + colW, c3Bottom}
			drawRoundBox(hdc, c3, s(10), colBg, colLine)
			drawStr(hdc, m.app.fBold, colText, "Agent Tools (enable / disable)", winRect{lX + s(12), s(314), lX + colW - s(12), s(338)}, dtLeft|dtVCenter|dtSingleLine)
			halfW := (colW - s(32)) / 2
			for i, name := range defaultTools {
				row := int32(i / 2)
				col := int32(i % 2)
				bx := lX + s(12) + col*(halfW+s(8))
				by := s(346) + row*(btnH+s(10))
				on := !a.st.Disabled[name]
				lbl := "✓ " + name
				if !on {
					lbl = "✕ " + name
				}
				m.drawButton(hdc, winRect{bx, by, bx + halfW, by + btnH}, lbl, "toggle_tool", i, on, s)
			}

			// ---- RIGHT COLUMN ----
			// Card 4: Appearance, Zoom, Max Steps, Sidebar
			c4 := winRect{rX, s(18), rX + colW, s(196)}
			drawRoundBox(hdc, c4, s(10), colBg, colLine)
			drawStr(hdc, m.app.fBold, colPurple, "Appearance & Limits", winRect{rX + s(12), s(30), rX + colW - s(12), s(56)}, dtLeft|dtVCenter|dtSingleLine)

			drawStr(hdc, m.app.fSmall, colText, fmt.Sprintf("UI Scale: %d%%", a.st.Zoom), winRect{rX + s(12), s(64), rX + s(140), s(64) + btnH}, dtLeft|dtVCenter|dtSingleLine)
			m.drawButton(hdc, winRect{rX + s(144), s(64), rX + s(194), s(64) + btnH}, "A−", "zoom_out", 0, false, s)
			m.drawButton(hdc, winRect{rX + s(202), s(64), rX + s(262), s(64) + btnH}, "100%", "zoom_reset", 0, false, s)
			m.drawButton(hdc, winRect{rX + s(270), s(64), rX + s(320), s(64) + btnH}, "A+", "zoom_in", 0, false, s)

			drawStr(hdc, m.app.fSmall, colText, fmt.Sprintf("Max steps: %d", a.st.MaxSteps), winRect{rX + s(12), s(108), rX + s(140), s(108) + btnH}, dtLeft|dtVCenter|dtSingleLine)
			m.drawButton(hdc, winRect{rX + s(144), s(108), rX + s(194), s(108) + btnH}, "−5", "steps_dec", 0, false, s)
			m.drawButton(hdc, winRect{rX + s(202), s(108), rX + s(252), s(108) + btnH}, "+5", "steps_inc", 0, false, s)

			sideLbl := "Sidebar: Visible"
			if !a.st.Sidebar {
				sideLbl = "Sidebar: Hidden"
			}
			m.drawButton(hdc, winRect{rX + s(12), s(150), rX + s(180), s(150) + btnH}, sideLbl, "toggle_side", 0, false, s)

			// Card 5: Working directory
			c5 := winRect{rX, s(208), rX + colW, s(280)}
			drawRoundBox(hdc, c5, s(10), colBg, colLine)
			drawStr(hdc, m.app.fBold, colText, "Working Folder", winRect{rX + s(12), s(216), rX + s(160), s(238)}, dtLeft|dtVCenter|dtSingleLine)
			drawStr(hdc, m.app.fSmall, colDim, a.st.CWD, winRect{rX + s(12), s(242), rX + colW - s(128), s(272)}, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
			m.drawButton(hdc, winRect{rX + colW - s(116), s(236), rX + colW - s(12), s(236) + btnH}, "Change…", "pick_cwd", 0, false, s)

			// Card 6: Memory / local note
			c6 := winRect{rX, s(292), rX + colW, cr.Bottom - s(58)}
			drawRoundBox(hdc, c6, s(10), colBg, colLine)
			drawStr(hdc, m.app.fBold, colText, "Memory / Local Note (added to system prompt)", winRect{rX + s(12), s(298), rX + colW - s(12), s(320)}, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)

			// Bottom action bar
			drawHLine(hdc, pad, cr.Right-pad, cr.Bottom-s(50), colLine)
			m.drawButton(hdc, winRect{cr.Right - pad - s(160), cr.Bottom - s(42), cr.Right - pad, cr.Bottom - s(42) + btnH}, "Save & Close", "save_all", 0, true, s)
			m.drawButton(hdc, winRect{pad, cr.Bottom - s(42), pad + s(110), cr.Bottom - s(42) + btnH}, "Close", "close", 0, false, s)
		}

		saveKeyInput := func(requireNonEmpty bool) bool {
			k := strings.TrimSpace(getWindowText(edKey))
			if k == "" {
				if requireNonEmpty {
					keyStatus = "Enter your API key first."
					m.redraw()
					return false
				}
				return true
			}
			if len(k) > 4096 || strings.IndexFunc(k, func(r rune) bool { return r < 33 || r > 126 }) >= 0 {
				keyStatus = "Invalid API key format."
				m.redraw()
				return false
			}
			if err := storeKey(k); err != nil {
				keyStatus = "Could not save key: " + err.Error()
				m.redraw()
				return false
			}
			a.cfg.Key = k
			a.st.Ready = true
			setWindowText(edKey, "")
			keyStatus = "Key saved and encrypted with DPAPI."
			return true
		}

		m.clickFn = func(m *modalState, action string, idx int) {
			switch action {
			case "save_key":
				if saveKeyInput(true) {
					a.showToast("API key saved")
					m.redraw()
				}
			case "del_key":
				if showMsgBox(m.hwnd, "Remove API key", "Remove the saved OpenCode Go API key?", mbYesNo|mbIconWarning) != idYes {
					return
				}
				if err := storeKey(""); err != nil {
					keyStatus = "Could not remove key: " + err.Error()
					m.redraw()
					return
				}
				a.cfg.Key = ""
				a.st.Ready = false
				keyStatus = "Saved API key removed."
				a.showToast("API key removed")
				m.redraw()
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
				if a.st.MaxSteps < 100 {
					a.st.MaxSteps += 5
					if a.st.MaxSteps > 100 {
						a.st.MaxSteps = 100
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
				if dir, ok := pickFolderDialog(m.hwnd, "Select working folder"); ok {
					if err := os.Chdir(dir); err == nil {
						a.st.CWD = dir
						a.showToast("Folder updated")
						m.redraw()
					} else {
						showMsgBox(m.hwnd, "Error", "Could not open folder: "+err.Error(), mbOK|mbIconError)
					}
				}
			case "save_all":
				if !saveKeyInput(false) {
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
				a.showToast("Settings saved")
				m.close()
			case "close":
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

	a.runModal("Search sessions", 460, 420, func(m *modalState) {
		ed = m.makeEdit(310, "", 0, 0, 100, 30, esAutoHScroll)
		procSendMessageW.Call(ed, emSetCueBanner, 1, uintptr(unsafe.Pointer(u16("Search sessions… (right-click: delete)"))))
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
				drawStr(hdc, m.app.fSmall, colDim, "No matching sessions.", winRect{s(20), y, cr.Right - s(20), y + s(30)}, dtLeft|dtVCenter|dtSingleLine)
				return
			}
			for _, idx := range results {
				if y+s(46) > cr.Bottom-s(16) {
					break
				}
				it := a.st.Items[idx]
				m.drawListItem(hdc, winRect{s(20), y, cr.Right - s(20), y + s(44)}, it.Name, fmt.Sprintf("%d turns", len(it.Log)), "open", idx, idx == a.st.Active, s)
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
			procAppendMenuW.Call(menu, mfString, ctxDeleteSession, uintptr(unsafe.Pointer(u16("Delete session"))))
			pt := winPoint{x, y}
			procClientToScreen.Call(m.hwnd, uintptr(unsafe.Pointer(&pt)))
			cmd, _, _ := procTrackPopupMenu.Call(menu, tpmReturnCmd|tpmRightBtn, uintptr(pt.X), uintptr(pt.Y), 0, m.hwnd, 0)
			if cmd == ctxDeleteSession {
				if a.st.Working {
					a.showToast("Wait for the current task to finish")
					return
				}
				a.st.deleteSession(idx)
				a.syncEditFromDraft()
				a.saveSessions()
				refresh()
				a.showToast("Session deleted")
				m.redraw()
			}
		}
	})
}

// ---------- Agents ----------

func (a *guiApp) openAgentsDialog() {
	a.runModal("Agents", 400, 310, func(m *modalState) {
		m.paintFn = func(m *modalState, hdc uintptr, cr winRect, s func(int) int32) {
			y := s(18)
			cur := a.st.current()
			for i, name := range defaultAgents {
				sub := defaultAgentDs[i]
				if cur.Agent == i {
					sub = "✓ Selected · " + sub
				}
				m.drawListItem(hdc, winRect{s(20), y, cr.Right - s(20), y + s(48)}, name, sub, "pick", i, cur.Agent == i, s)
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
	var edCustom uintptr
	a.runModal("Select model", 430, 380, func(m *modalState) {
		edCustom = m.makeEdit(320, "", 0, 0, 100, 30, esAutoHScroll)
		procSendMessageW.Call(edCustom, emSetCueBanner, 1, uintptr(unsafe.Pointer(u16("Custom model ID…"))))
		m.layoutFn = func(m *modalState, cr winRect, s func(int) int32) {
			procMoveWindow.Call(edCustom, uintptr(s(20)), uintptr(cr.Bottom-s(50)), uintptr(cr.w()-s(126)), uintptr(s(30)), 1)
		}
		m.paintFn = func(m *modalState, hdc uintptr, cr winRect, s func(int) int32) {
			y := s(16)
			cur := a.st.current()
			for i, name := range a.st.Models {
				if y+s(48) > cr.Bottom-s(60) {
					break
				}
				sub := a.st.ModelIDs[i]
				if cur.Model == i {
					sub = "✓ Selected · " + sub
				}
				m.drawListItem(hdc, winRect{s(20), y, cr.Right - s(20), y + s(44)}, name, sub, "pick", i, cur.Model == i, s)
				y += s(50)
			}
			m.drawButton(hdc, winRect{cr.Right - s(98), cr.Bottom - s(50), cr.Right - s(20), cr.Bottom - s(20)}, "Use", "custom", 0, true, s)
		}
		m.clickFn = func(m *modalState, action string, idx int) {
			if action == "pick" {
				a.st.current().Model = idx
				a.cfg.Model = a.st.ModelIDs[idx]
				a.savePrefs()
				a.saveSessions()
				m.close()
			} else if action == "custom" {
				id := strings.TrimSpace(getWindowText(edCustom))
				if id != "" {
					mi := a.st.ensureModel(id)
					a.st.current().Model = mi
					a.cfg.Model = a.st.ModelIDs[mi]
					a.savePrefs()
					a.saveSessions()
					m.close()
				}
			}
		}
	})
}

// ---------- Tools ----------

func (a *guiApp) openToolsDialog() {
	a.runModal("Tools", 400, 310, func(m *modalState) {
		m.paintFn = func(m *modalState, hdc uintptr, cr winRect, s func(int) int32) {
			y := s(18)
			for i, name := range defaultTools {
				on := !a.st.Disabled[name]
				stTxt := "Enabled"
				if !on {
					stTxt = "Disabled"
				}
				m.drawListItem(hdc, winRect{s(20), y, cr.Right - s(20), y + s(48)}, name, stTxt+" · "+defaultToolDs[i], "toggle", i, on, s)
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
	a.runModal("Scheduler (task drafts)", 480, 400, func(m *modalState) {
		edJob = m.makeEdit(330, "", 0, 0, 100, 30, esAutoHScroll)
		edTime = m.makeEdit(331, "09:00", 0, 0, 70, 30, esAutoHScroll)
		procSendMessageW.Call(edJob, emSetCueBanner, 1, uintptr(unsafe.Pointer(u16("Task prompt…"))))
		m.layoutFn = func(m *modalState, cr winRect, s func(int) int32) {
			procMoveWindow.Call(edJob, uintptr(s(20)), uintptr(s(40)), uintptr(cr.w()-s(190)), uintptr(s(30)), 1)
			procMoveWindow.Call(edTime, uintptr(cr.w()-s(162)), uintptr(s(40)), uintptr(s(70)), uintptr(s(30)), 1)
		}
		m.paintFn = func(m *modalState, hdc uintptr, cr winRect, s func(int) int32) {
			drawStr(hdc, m.app.fSmall, colDim, "Drafts are saved locally and do not run in the background.", winRect{s(20), s(14), cr.Right - s(20), s(36)}, dtLeft|dtVCenter|dtSingleLine)
			m.drawButton(hdc, winRect{cr.Right - s(84), s(40), cr.Right - s(20), s(70)}, "Add", "add", 0, true, s)
			y := s(84)
			if len(a.st.Jobs) == 0 {
				drawStr(hdc, m.app.fSmall, colDim, "No task drafts saved.", winRect{s(20), y, cr.Right - s(20), y + s(30)}, dtLeft|dtVCenter|dtSingleLine)
				return
			}
			for i, j := range a.st.Jobs {
				if y+s(46) > cr.Bottom-s(16) {
					break
				}
				m.drawListItem(hdc, winRect{s(20), y, cr.Right - s(84), y + s(44)}, j.Text, "Daily · "+j.Time+" · Load draft", "use", i, false, s)
				m.drawButton(hdc, winRect{cr.Right - s(76), y + s(6), cr.Right - s(20), y + s(38)}, "Del", "del", i, false, s)
				y += s(50)
			}
		}
		m.clickFn = func(m *modalState, action string, idx int) {
			switch action {
			case "add":
				txt := strings.TrimSpace(getWindowText(edJob))
				tm := strings.TrimSpace(getWindowText(edTime))
				if txt == "" || tm == "" {
					a.showToast("Task and time required")
					return
				}
				a.st.Jobs = append(a.st.Jobs, uiJob{Text: txt, Time: tm})
				a.savePrefs()
				setWindowText(edJob, "")
				m.redraw()
			case "use":
				if idx >= 0 && idx < len(a.st.Jobs) {
					setWindowText(a.edit, a.st.Jobs[idx].Text)
					a.st.current().Draft = a.st.Jobs[idx].Text
					m.close()
				}
			case "del":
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
	a.runModal("Files & workspace", 440, 290, func(m *modalState) {
		m.paintFn = func(m *modalState, hdc uintptr, cr winRect, s func(int) int32) {
			drawStr(hdc, m.app.fBold, colText, "Working folder", winRect{s(20), s(16), cr.Right - s(20), s(36)}, dtLeft|dtVCenter|dtSingleLine)
			drawStr(hdc, m.app.fSmall, colDim, a.st.CWD, winRect{s(20), s(38), cr.Right - s(20), s(64)}, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
			m.drawListItem(hdc, winRect{s(20), s(74), cr.Right - s(20), s(120)}, "List folder with agent", "Inserts a listing prompt into the input box", "list", 0, false, s)
			m.drawListItem(hdc, winRect{s(20), s(128), cr.Right - s(20), s(174)}, "Open in Explorer", a.st.CWD, "explorer", 0, false, s)
			m.drawListItem(hdc, winRect{s(20), s(182), cr.Right - s(20), s(228)}, "Change working folder", "Absolute paths can still access any folder", "pick", 0, false, s)
		}
		m.clickFn = func(m *modalState, action string, idx int) {
			switch action {
			case "list":
				p := "List the files in the current working directory."
				setWindowText(a.edit, p)
				a.st.current().Draft = p
				m.close()
			case "explorer":
				openInExplorer(a.st.CWD)
				m.close()
			case "pick":
				if dir, ok := pickFolderDialog(m.hwnd, "Select working folder"); ok {
					if err := os.Chdir(dir); err == nil {
						a.st.CWD = dir
						a.showToast("Folder updated")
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
	a.runModal("Session details", 440, 320, func(m *modalState) {
		edName = m.makeEdit(340, cur.Name, 0, 0, 100, 30, esAutoHScroll)
		m.layoutFn = func(m *modalState, cr winRect, s func(int) int32) {
			procMoveWindow.Call(edName, uintptr(s(20)), uintptr(s(18)), uintptr(cr.w()-s(146)), uintptr(s(30)), 1)
		}
		m.paintFn = func(m *modalState, hdc uintptr, cr winRect, s func(int) int32) {
			m.drawButton(hdc, winRect{cr.Right - s(118), s(18), cr.Right - s(20), s(48)}, "Rename", "rename", 0, true, s)
			m.drawListItem(hdc, winRect{s(20), s(66), cr.Right - s(20), s(112)}, "Export Markdown (.md)", fmt.Sprintf("%d turns", len(cur.Log)), "md", 0, false, s)
			m.drawListItem(hdc, winRect{s(20), s(120), cr.Right - s(20), s(166)}, "Export JSON (.json)", "Export full session log", "json", 0, false, s)
			m.drawListItem(hdc, winRect{s(20), s(174), cr.Right - s(20), s(220)}, "Clear history", "Deletes messages in this session only", "clear", 0, false, s)
			m.drawButton(hdc, winRect{cr.Right - s(110), cr.Bottom - s(46), cr.Right - s(20), cr.Bottom - s(14)}, "Close", "close", 0, false, s)
		}
		m.clickFn = func(m *modalState, action string, idx int) {
			switch action {
			case "rename":
				a.st.renameSession(a.st.Active, getWindowText(edName))
				a.saveSessions()
				a.showToast("Session renamed")
				m.redraw()
			case "md":
				a.exportCurrentSession(true)
			case "json":
				a.exportCurrentSession(false)
			case "clear":
				if a.st.Working {
					a.showToast("Wait for the current task to finish")
					return
				}
				a.st.clearSession(a.st.Active)
				a.scrollY = 0
				a.saveSessions()
				a.showToast("Session cleared")
				m.close()
			case "close":
				m.close()
			}
		}
	})
}
