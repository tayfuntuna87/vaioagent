//go:build windows

package main

import (
	"fmt"
	"strings"
	"unsafe"
)

type bubblePair struct {
	userEdit  uintptr
	replyEdit uintptr
	userTxt   string
	replyRaw  string
	replyTxt  string
	replyErr  bool
	replyZoom int
	userRC    winRect
	replyRC   winRect
	copyRC    winRect
	hdrY      int32
	callsTxt  string
	callsY    int32
}

var (
	chatViewCB     uintptr
	bubbleEditCB   uintptr
	colUserBord    = rgb(72, 64, 95)
	colDivider     = rgb(30, 28, 41)
	colScrollBar   = rgb(96, 90, 118)
	colScrollBarHi = rgb(168, 138, 224)
	colScrollTrack = rgb(18, 17, 26)
	scrollDragging bool
	scrollDragOffY int32
	scrollHover    bool
	copyHoverIdx   = -1
)

func toCRLF(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\n", "\r\n")
}

func (a *guiApp) registerChatViewClass() {
	if chatViewCB == 0 {
		chatViewCB = syscallNewCallbackSafe(chatViewWndProc)
	}
	if bubbleEditCB == 0 {
		bubbleEditCB = syscallNewCallbackSafe(bubbleEditWndProc)
	}
	cursorH, _, _ := procLoadCursorW.Call(0, idcArrow)
	wc := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		Style:         csHRedraw | csVRedraw,
		LpfnWndProc:   chatViewCB,
		HInstance:     a.hInst,
		HCursor:       cursorH,
		HbrBackground: 0,
		LpszClassName: u16("VaioAgentChatView"),
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
}

func (a *guiApp) createBubbleEdit(parent uintptr, text string, id int) uintptr {
	ed, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(u16("EDIT"))),
		uintptr(unsafe.Pointer(u16(toCRLF(text)))),
		wsChild|wsVisible|esMultiline|esReadOnly,
		0, 0, 100, 20,
		parent, uintptr(id), a.hInst, 0,
	)
	procSendMessageW.Call(ed, wmSetFont, a.fBody, 1)
	orig, _, _ := procSetWindowLongW.Call(ed, ^uintptr(3), bubbleEditCB)
	if a.origBubbleWnd == 0 {
		a.origBubbleWnd = orig
	}
	return ed
}

func (a *guiApp) createReplyRichEdit(parent uintptr, text string, isErr bool, id int) (uintptr, string) {
	cls := ensureRichEdit()
	ed, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(u16(cls))),
		0,
		wsChild|wsVisible|esMultiline|esReadOnly,
		0, 0, 100, 20,
		parent, uintptr(id), a.hInst, 0,
	)
	if cls == "EDIT" {
		procSendMessageW.Call(ed, wmSetFont, a.fBody, 1)
	} else {
		procSendMessageW.Call(ed, emSetBkgndColor, 0, colBg)
		procSendMessageW.Call(ed, emSetEventMask, 0, enmLink)
		procSendMessageW.Call(ed, emAutoURLDetect, 1, 0)
	}
	plain := setRichMarkdown(ed, text, a.st.Zoom, isErr)
	if cls == "EDIT" {
		orig, _, _ := procSetWindowLongW.Call(ed, ^uintptr(3), bubbleEditCB)
		if a.origBubbleWnd == 0 {
			a.origBubbleWnd = orig
		}
	} else {
		orig, _, _ := procSetWindowLongW.Call(ed, ^uintptr(3), bubbleEditCB)
		if a.origRichWnd == 0 {
			a.origRichWnd = orig
		}
		if a.richEdits == nil {
			a.richEdits = map[uintptr]bool{}
		}
		a.richEdits[ed] = true
	}
	return ed, plain
}

func (a *guiApp) clearBubbles() {
	for _, b := range a.bubbles {
		if b.userEdit != 0 {
			procDestroyWindow.Call(b.userEdit)
		}
		if b.replyEdit != 0 {
			delete(a.richEdits, b.replyEdit)
			procDestroyWindow.Call(b.replyEdit)
		}
	}
	a.bubbles = nil
	a.bubbleSID = ""
}

func (a *guiApp) updateBubbleFonts() {
	for _, b := range a.bubbles {
		if b.userEdit != 0 {
			procSendMessageW.Call(b.userEdit, wmSetFont, a.fBody, 1)
		}
		if b.replyEdit != 0 {
			if richEditClass == "EDIT" {
				procSendMessageW.Call(b.replyEdit, wmSetFont, a.fBody, 1)
			} else if b.replyZoom != a.st.Zoom {
				b.replyTxt = setRichMarkdown(b.replyEdit, b.replyRaw, a.st.Zoom, b.replyErr)
				b.replyZoom = a.st.Zoom
			}
		}
	}
}

func (a *guiApp) syncBubbles(scrollBottom bool) {
	if a.chat == 0 {
		return
	}
	cur := a.st.current()
	if len(cur.Log) == 0 {
		procShowWindow.Call(a.chat, swHide)
		if len(a.bubbles) > 0 {
			a.clearBubbles()
		}
		a.scrollY = 0
		a.contentH = 0
		return
	}
	procShowWindow.Call(a.chat, swShow)

	if a.bubbleSID != cur.SID || len(a.bubbles) > len(cur.Log) {
		a.clearBubbles()
		a.bubbleSID = cur.SID
	}
	changed := false
	for i := 0; i < len(cur.Log); i++ {
		m := cur.Log[i]
		uTxt := toCRLF(m.User)
		if i >= len(a.bubbles) {
			uEd := a.createBubbleEdit(a.chat, m.User, 5000+i*2)
			rEd, plain := a.createReplyRichEdit(a.chat, m.Reply, m.Err, 5001+i*2)
			bp := &bubblePair{
				userEdit:  uEd,
				replyEdit: rEd,
				userTxt:   uTxt,
				replyRaw:  m.Reply,
				replyTxt:  plain,
				replyErr:  m.Err,
				replyZoom: a.st.Zoom,
				callsTxt:  strings.Join(m.Calls, " → "),
			}
			a.bubbles = append(a.bubbles, bp)
			changed = true
		} else {
			bp := a.bubbles[i]
			if bp.userTxt != uTxt {
				bp.userTxt = uTxt
				setWindowText(bp.userEdit, uTxt)
				changed = true
			}
			if bp.replyRaw != m.Reply || bp.replyErr != m.Err || bp.replyZoom != a.st.Zoom {
				bp.replyRaw = m.Reply
				bp.replyErr = m.Err
				bp.replyZoom = a.st.Zoom
				bp.replyTxt = setRichMarkdown(bp.replyEdit, m.Reply, a.st.Zoom, m.Err)
				changed = true
			}
			bp.callsTxt = strings.Join(m.Calls, " → ")
		}
	}
	a.layoutBubbles(scrollBottom && changed)
	procInvalidateRect.Call(a.chat, 0, 0)
}

func (a *guiApp) measureBubbleTextH(hdc uintptr, text string, width int32) int32 {
	if width <= 8 {
		return int32(a.st.scale(24))
	}
	h := measureStrHeight(hdc, a.fBody, text, width)
	// Add generous breathing room so Win32 EDIT line leading never clips the last line.
	lines := strings.Count(text, "\n") + 1
	extra := int32(lines * a.st.scale(2))
	if extra < int32(a.st.scale(6)) {
		extra = int32(a.st.scale(6))
	}
	if extra > int32(a.st.scale(32)) {
		extra = int32(a.st.scale(32))
	}
	minH := int32(a.st.scale(22))
	if h+extra < minH {
		return minH
	}
	return h + extra
}

func (a *guiApp) layoutBubbles(scrollBottom bool) {
	if a.chat == 0 || len(a.bubbles) == 0 {
		return
	}
	var cr winRect
	procGetClientRect.Call(a.chat, uintptr(unsafe.Pointer(&cr)))
	if cr.w() <= 20 || cr.h() <= 10 {
		return
	}
	s := func(v int) int32 { return int32(a.st.scale(v)) }

	hdc, _, _ := procCreateCompatDC.Call(0)
	defer procDeleteDC.Call(hdc)

	maxW := cr.w() - s(40)
	capW := s(900)
	if a.focusMode {
		capW = cr.w() - s(64)
		if capW > s(1240) {
			capW = s(1240)
		}
	}
	if maxW > capW {
		maxW = capW
	}
	if maxW < s(180) {
		maxW = cr.w() - s(16)
	}
	baseX := (cr.w() - maxW) / 2

	// First pass: calculate total height for accurate scroll clamping.
	y := s(16)
	for i, bp := range a.bubbles {
		if i > 0 {
			y += s(20)
		}
		uMaxW := maxW * 78 / 100
		if uMaxW < s(120) {
			uMaxW = maxW
		}
		// Compute tight bubble width for short user messages!
		lines := strings.Split(strings.ReplaceAll(bp.userTxt, "\r\n", "\n"), "\n")
		maxLineW := int32(0)
		for _, ln := range lines {
			lw := measureStrWidth(hdc, a.fBody, ln)
			if lw > maxLineW {
				maxLineW = lw
			}
		}
		uW := maxLineW + s(32)
		if uW > uMaxW {
			uW = uMaxW
		}
		if uW < s(72) {
			uW = s(72)
		}
		uTextH := a.measureBubbleTextH(hdc, bp.userTxt, uW-s(28))
		uBoxH := uTextH + s(18)
		uBoxX := baseX + maxW - uW
		bp.userRC = winRect{uBoxX, y, uBoxX + uW, y + uBoxH}
		y += uBoxH + s(14)

		bp.hdrY = y
		y += s(24)

		if bp.callsTxt != "" {
			bp.callsY = y
			y += s(22)
		} else {
			bp.callsY = -1
		}

		rW := maxW - s(16)
		rTextH := a.measureBubbleTextH(hdc, bp.replyTxt, rW) + s(10)
		// Extra vertical headroom for RichEdit headings/code blocks so bottom line never clips.
		if richEditClass != "EDIT" && (strings.Contains(bp.replyRaw, "# ") || strings.Contains(bp.replyRaw, "```")) {
			rTextH += s(16)
		}
		bp.replyRC = winRect{baseX, y, baseX + rW, y + rTextH}
		y += rTextH + s(12)

		// Small T("Copy reply") button below each Vaio response
		copyW := s(96)
		copyH := s(24)
		bp.copyRC = winRect{baseX, y, baseX + copyW, y + copyH}
		y += copyH + s(14)
	}
	y += s(12)
	a.contentH = y
	maxScroll := a.contentH - cr.h()
	if maxScroll < 0 {
		maxScroll = 0
	}
	if scrollBottom {
		a.scrollY = maxScroll
	}
	if a.scrollY > maxScroll {
		a.scrollY = maxScroll
	}
	if a.scrollY < 0 {
		a.scrollY = 0
	}

	// Second pass: place child EDIT controls at scrolled coordinates.
	for _, bp := range a.bubbles {
		ur := bp.userRC
		ux := ur.Left + s(14)
		uy := ur.Top + s(9) - a.scrollY
		uw := ur.w() - s(28)
		uh := ur.h() - s(18)
		procMoveWindow.Call(bp.userEdit, uintptr(ux), uintptr(uy), uintptr(uw), uintptr(uh), 1)

		rr := bp.replyRC
		rx := rr.Left
		ry := rr.Top - a.scrollY
		procMoveWindow.Call(bp.replyEdit, uintptr(rx), uintptr(ry), uintptr(rr.w()), uintptr(rr.h()), 1)
	}
}

func (a *guiApp) paintChatView(hdc uintptr, cr winRect) {
	s := func(v int) int32 { return int32(a.st.scale(v)) }
	fillSolid(hdc, cr, colBg)

	cur := a.st.current()
	for i, bp := range a.bubbles {
		if i >= len(cur.Log) {
			break
		}
		m := cur.Log[i]

		// Subtle divider between turns
		if i > 0 {
			divY := bp.userRC.Top - s(11) - a.scrollY
			if divY >= 0 && divY <= cr.Bottom {
				drawHLine(hdc, bp.replyRC.Left, bp.userRC.Right, divY, colDivider)
			}
		}

		// User message rounded bubble (right-aligned dark purple card)
		ur := winRect{bp.userRC.Left, bp.userRC.Top - a.scrollY, bp.userRC.Right, bp.userRC.Bottom - a.scrollY}
		if ur.Bottom >= 0 && ur.Top <= cr.Bottom {
			drawRoundBox(hdc, ur, s(12), colCard, colUserBord)
		}

		// Assistant header: purple Vaio + dim agent metadata
		hy := bp.hdrY - a.scrollY
		if hy+s(22) >= 0 && hy <= cr.Bottom {
			drawStr(hdc, a.fBold, colPurple, "Vaio", winRect{bp.replyRC.Left, hy, bp.replyRC.Right, hy + s(20)}, dtLeft|dtVCenter|dtSingleLine)
			vw := measureStrWidth(hdc, a.fBold, "Vaio")
			prov := m.Provider
			if prov == "" {
				prov = a.st.activeProviderName()
			}
			sub := fmt.Sprintf("  ·  %s  ·  %s", T(m.Agent), prov)
			drawStr(hdc, a.fSmall, colDim, sub, winRect{bp.replyRC.Left + vw, hy, bp.replyRC.Right, hy + s(20)}, dtLeft|dtVCenter|dtSingleLine)
		}

		// Tool call pills line
		if bp.callsY >= 0 && bp.callsTxt != "" {
			cy := bp.callsY - a.scrollY
			if cy+s(20) >= 0 && cy <= cr.Bottom {
				drawStr(hdc, a.fMono, colPurpleHi, T("Tools: ")+bp.callsTxt, winRect{bp.replyRC.Left, cy, bp.replyRC.Right, cy + s(18)}, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
			}
		}

		// Small T("Copy reply") button right below Vaio's response
		cpyRC := winRect{bp.copyRC.Left, bp.copyRC.Top - a.scrollY, bp.copyRC.Right, bp.copyRC.Bottom - a.scrollY}
		if cpyRC.Bottom >= 0 && cpyRC.Top <= cr.Bottom {
			bg := rgb(22, 21, 34)
			bord := colLine
			fg := colDim
			if copyHoverIdx == i {
				bg = colHover
				bord = colPurple
				fg = colText
			}
			drawRoundBox(hdc, cpyRC, s(6), bg, bord)
			drawStr(hdc, a.fSmall, fg, T("Copy reply"), cpyRC, dtCenter|dtVCenter|dtSingleLine)
		}
	}

	// Sleek interactive dark scrollbar on the right edge
	if trackRC, thumbRC, maxScroll := a.scrollBarRects(cr); maxScroll > 0 {
		s := func(v int) int32 { return int32(a.st.scale(v)) }
		drawRoundBox(hdc, trackRC, s(4), colScrollTrack, 0xFFFFFFFF)
		col := colScrollBar
		if scrollDragging || scrollHover {
			col = colScrollBarHi
		}
		drawRoundBox(hdc, thumbRC, s(4), col, 0xFFFFFFFF)
	}
}

func (a *guiApp) scrollBarRects(cr winRect) (trackRC, thumbRC winRect, maxScroll int32) {
	maxScroll = a.contentH - cr.h()
	if maxScroll <= 0 || a.contentH <= 0 {
		return winRect{}, winRect{}, 0
	}
	s := func(v int) int32 { return int32(a.st.scale(v)) }
	barW := s(9)
	pad := s(4)
	trackRC = winRect{cr.Right - barW - pad, s(6), cr.Right - pad, cr.Bottom - s(6)}
	trackH := trackRC.h()
	thumbH := trackH * cr.h() / a.contentH
	if thumbH < s(32) {
		thumbH = s(32)
	}
	if thumbH > trackH {
		thumbH = trackH
	}
	avail := trackH - thumbH
	thumbY := trackRC.Top
	if avail > 0 {
		thumbY += avail * a.scrollY / maxScroll
	}
	thumbRC = winRect{trackRC.Left, thumbY, trackRC.Right, thumbY + thumbH}
	return trackRC, thumbRC, maxScroll
}

func (a *guiApp) setChatScroll(next int32) {
	if a.chat == 0 || len(a.bubbles) == 0 {
		return
	}
	var cr winRect
	procGetClientRect.Call(a.chat, uintptr(unsafe.Pointer(&cr)))
	maxScroll := a.contentH - cr.h()
	if maxScroll < 0 {
		maxScroll = 0
	}
	if next < 0 {
		next = 0
	}
	if next > maxScroll {
		next = maxScroll
	}
	if next != a.scrollY {
		a.scrollY = next
		a.layoutBubbles(false)
		procInvalidateRect.Call(a.chat, 0, 0)
	}
}

func (a *guiApp) scrollChatBy(delta int32) {
	a.setChatScroll(a.scrollY + delta)
}

func (a *guiApp) handleChatScrollKey(vk uintptr) bool {
	if a.chat == 0 || len(a.bubbles) == 0 {
		return false
	}
	var cr winRect
	procGetClientRect.Call(a.chat, uintptr(unsafe.Pointer(&cr)))
	step := int32(a.st.scale(52))
	page := cr.h() * 85 / 100
	if page < step {
		page = step
	}
	switch int(vk) {
	case vkUp:
		a.scrollChatBy(-step)
		return true
	case vkDown:
		a.scrollChatBy(step)
		return true
	case vkPrior:
		a.scrollChatBy(-page)
		return true
	case vkNext:
		a.scrollChatBy(page)
		return true
	case vkHome:
		a.setChatScroll(0)
		return true
	case vkEnd:
		a.setChatScroll(a.contentH)
		return true
	}
	return false
}

func chatViewWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	a := theGUI
	if a == nil {
		r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
		return r
	}
	switch msg {
	case wmEraseBkgnd:
		return 1

	case wmPaint:
		var ps paintStruct
		hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		var cr winRect
		procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&cr)))
		memDC, _, _ := procCreateCompatDC.Call(hdc)
		memBmp, _, _ := procCreateCompatBmp.Call(hdc, uintptr(cr.w()), uintptr(cr.h()))
		oldBmp, _, _ := procSelectObject.Call(memDC, memBmp)
		a.paintChatView(memDC, cr)
		procBitBlt.Call(hdc, 0, 0, uintptr(cr.w()), uintptr(cr.h()), memDC, 0, 0, srcCopy)
		procSelectObject.Call(memDC, oldBmp)
		procDeleteObject.Call(memBmp)
		procDeleteDC.Call(memDC)
		procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0

	case wmCtlColorStatic:
		for _, bp := range a.bubbles {
			if lParam == bp.userEdit {
				procSetTextColor.Call(wParam, colText)
				procSetBkColor.Call(wParam, colCard)
				return a.brCard
			}
			if lParam == bp.replyEdit {
				if bp.replyErr {
					procSetTextColor.Call(wParam, colRed)
				} else {
					procSetTextColor.Call(wParam, colText)
				}
				procSetBkColor.Call(wParam, colBg)
				return a.brBg
			}
		}

	case wmMouseWheel:
		delta := hiWord(wParam)
		a.scrollChatBy(-delta * int32(a.st.scale(52)) / 120)
		return 0

	case wmLButtonDown:
		x, y := loWord(lParam), hiWord(lParam)
		procSetFocus.Call(hwnd)
		var cr winRect
		procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&cr)))
		trackRC, thumbRC, maxScroll := a.scrollBarRects(cr)
		if maxScroll > 0 {
			hitLeft := trackRC.Left - int32(a.st.scale(8))
			if x >= hitLeft && x <= cr.Right && y >= trackRC.Top && y <= trackRC.Bottom {
				if y >= thumbRC.Top && y <= thumbRC.Bottom {
					scrollDragging = true
					scrollDragOffY = y - thumbRC.Top
					procSetCapture.Call(hwnd)
					procInvalidateRect.Call(hwnd, 0, 0)
				} else if y < thumbRC.Top {
					a.scrollChatBy(-cr.h() * 85 / 100)
				} else {
					a.scrollChatBy(cr.h() * 85 / 100)
				}
				return 0
			}
		}
		// Check T("Copy reply") buttons
		cur := a.st.current()
		for i, bp := range a.bubbles {
			if i >= len(cur.Log) {
				break
			}
			cpyRC := winRect{bp.copyRC.Left, bp.copyRC.Top - a.scrollY, bp.copyRC.Right, bp.copyRC.Bottom - a.scrollY}
			if cpyRC.contains(x, y) {
				copyToClipboard(a.hwnd, cur.Log[i].Reply)
				a.showToast(T("Reply copied"))
				return 0
			}
		}
		return 0

	case wmMouseMove:
		x, y := loWord(lParam), hiWord(lParam)
		var cr winRect
		procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&cr)))
		trackRC, thumbRC, maxScroll := a.scrollBarRects(cr)
		if scrollDragging && maxScroll > 0 {
			avail := trackRC.h() - thumbRC.h()
			if avail > 0 {
				pos := y - scrollDragOffY - trackRC.Top
				if pos < 0 {
					pos = 0
				}
				if pos > avail {
					pos = avail
				}
				a.setChatScroll(pos * maxScroll / avail)
			}
			return 0
		}
		hover := maxScroll > 0 && x >= trackRC.Left-int32(a.st.scale(8)) && y >= thumbRC.Top && y <= thumbRC.Bottom
		newCopyHover := -1
		for i, bp := range a.bubbles {
			cpyRC := winRect{bp.copyRC.Left, bp.copyRC.Top - a.scrollY, bp.copyRC.Right, bp.copyRC.Bottom - a.scrollY}
			if cpyRC.contains(x, y) {
				newCopyHover = i
				ch, _, _ := procLoadCursorW.Call(0, idcHand)
				procSetCursor.Call(ch)
				break
			}
		}
		if hover != scrollHover || newCopyHover != copyHoverIdx {
			scrollHover = hover
			copyHoverIdx = newCopyHover
			procInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0

	case wmLButtonUp:
		if scrollDragging {
			scrollDragging = false
			procReleaseCapture.Call()
			procInvalidateRect.Call(hwnd, 0, 0)
			return 0
		}
		return 0

	case wmNotify:
		if lParam != 0 {
			var hdr nmHdr
			procRtlMoveMemory.Call(uintptr(unsafe.Pointer(&hdr)), lParam, unsafe.Sizeof(hdr))
			if hdr.Code == enLink {
				var el enLinkMsg
				procRtlMoveMemory.Call(uintptr(unsafe.Pointer(&el)), lParam, unsafe.Sizeof(el))
				if el.Msg == wmLButtonUp {
					if u := strings.TrimSpace(readRichTextRange(el.Nmhdr.HwndFrom, el.Chrg.CpMin, el.Chrg.CpMax)); u != "" {
						openPage(u)
						return 1
					}
				}
			}
		}

	case wmRButtonUp:
		x, y := loWord(lParam), hiWord(lParam)
		a.showChatContextMenu(x, y)
		return 0

	case wmKeyDown:
		if a.handleChatScrollKey(wParam) {
			return 0
		}
		if a.handleShortcut(wParam) {
			return 0
		}
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func bubbleEditWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	a := theGUI
	if a != nil {
		switch msg {
		case wmMouseWheel:
			delta := hiWord(wParam)
			a.scrollChatBy(-delta * int32(a.st.scale(52)) / 120)
			return 0
		case wmKeyDown:
			if int(wParam) == vkA && keyDown(vkControl) {
				procSendMessageW.Call(hwnd, emSetSel, 0, ^uintptr(0))
				return 0
			}
			if a.handleChatScrollKey(wParam) {
				return 0
			}
			if a.handleShortcut(wParam) {
				return 0
			}
		case wmChar:
			if wParam == 1 {
				return 0
			}
		}
		if a.richEdits[hwnd] && a.origRichWnd != 0 {
			r, _, _ := procCallWindowProcW.Call(a.origRichWnd, hwnd, uintptr(msg), wParam, lParam)
			return r
		}
		if a.origBubbleWnd != 0 {
			r, _, _ := procCallWindowProcW.Call(a.origBubbleWnd, hwnd, uintptr(msg), wParam, lParam)
			return r
		}
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}
