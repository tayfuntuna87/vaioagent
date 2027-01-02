//go:build linux

package main

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"os/exec"
	"strings"
)

func (a *linGUIApp) paintModalOverlay(img *image.RGBA, cr linRect, s func(int) int) {
	m := a.modal
	if m == nil {
		return
	}
	// Translucent dark backdrop
	lFillRect(img, cr, color.RGBA{R: 0, G: 0, B: 0, A: 165})

	mw := minInt(m.w, a.w-24)
	mh := minInt(m.h, a.h-24)
	mx := (a.w - mw) / 2
	my := (a.h - mh) / 2
	cardRC := linRect{mx, my, mx + mw, my + mh}

	m.hits = m.hits[:0]
	lDrawRoundBox(img, cardRC, s(12), lColSide, lColLineInput)

	// Header bar
	hdrH := s(44)
	lDrawStr(img, a.fonts.bold, lColText, m.title, linRect{cardRC.L + s(16), cardRC.T, cardRC.R - s(46), cardRC.T + hdrH}, alignLeft, true)
	closeRC := linRect{cardRC.R - s(38), cardRC.T + s(8), cardRC.R - s(10), cardRC.T + hdrH - s(8)}
	if a.hoverIdx == len(m.hits) {
		lDrawRoundBox(img, closeRC, s(6), lColHover, lColNone)
	}
	lDrawStr(img, a.fonts.body, lColDim, "×", closeRC, alignCenter, false)
	m.hits = append(m.hits, linHit{rc: closeRC, action: "close"})
	lDrawHLine(img, cardRC.L+s(10), cardRC.R-s(10), cardRC.T+hdrH, lColLine)

	bodyRC := linRect{cardRC.L, cardRC.T + hdrH + 1, cardRC.R, cardRC.B}
	if m.paintFn != nil {
		m.paintFn(m, img, bodyRC, s)
	}
}

func (a *linGUIApp) drawModalBtn(m *linModal, img *image.RGBA, rc linRect, label, action string, idx int, primary bool, s func(int) int) {
	bg := lColCard
	fg := lColText
	border := lColLineInput
	if primary {
		bg = lColPurple
		fg = lColPurpleInk
		border = lColNone
	}
	if a.hoverIdx == len(m.hits) {
		if primary {
			bg = lColPurpleHi
		} else {
			bg = lColHover
			border = lColPurple
		}
	}
	lDrawRoundBox(img, rc, s(7), bg, border)
	f := a.fonts.small
	if primary {
		f = a.fonts.bold
	}
	lDrawStr(img, f, fg, label, rc, alignCenter, true)
	m.hits = append(m.hits, linHit{rc: rc, action: action, idx: idx})
}

func (a *linGUIApp) drawModalListItem(m *linModal, img *image.RGBA, rc linRect, title, sub, action string, idx int, selected bool, s func(int) int) {
	bg := lColBg
	border := lColLine
	if selected {
		bg = lColCard
		border = lColPurple
	} else if a.hoverIdx == len(m.hits) {
		bg = lColHover
		border = lColLineInput
	}
	lDrawRoundBox(img, rc, s(8), bg, border)
	lDrawStr(img, a.fonts.bold, lColText, title, linRect{rc.L + s(12), rc.T + s(5), rc.R - s(12), rc.T + s(24)}, alignLeft, true)
	if sub != "" {
		lDrawStr(img, a.fonts.small, lColDim, sub, linRect{rc.L + s(12), rc.T + s(24), rc.R - s(12), rc.B - s(4)}, alignLeft, true)
	}
	m.hits = append(m.hits, linHit{rc: rc, action: action, idx: idx})
}

func (a *linGUIApp) openInfoModal(title, body string) {
	s := a.st.scale
	m := &linModal{
		title:     title,
		w:         s(520),
		h:         s(320),
		kind:      "info",
		focusEdit: -1,
	}
	m.paintFn = func(m *linModal, img *image.RGBA, rc linRect, s func(int) int) {
		pad := s(18)
		lDrawWrapped(img, a.fonts.body, lColText, body, linRect{rc.L + pad, rc.T + pad, rc.R - pad, rc.B - s(54)}, rc)
		btnRC := linRect{rc.R - pad - s(100), rc.B - pad - s(32), rc.R - pad, rc.B - pad}
		a.drawModalBtn(m, img, btnRC, T("Close"), "close", 0, true, s)
	}
	m.clickFn = func(m *linModal, action string, idx int) {
		if action == "close" {
			a.modal = nil
		}
	}
	a.modal = m
}

// ---------- Updates Modal ----------

func (a *linGUIApp) openUpdatesModal() {
	s := a.st.scale
	a.updChecking = true
	a.updDownloading = false
	a.updErr = ""
	a.updStatusMsg = ""

	go func() {
		info, err := checkForUpdates()
		a.updCheckCh <- linUpdateCheckRes{info: info, err: err}
	}()

	m := &linModal{
		title:     T("Updates") + " • Vaio Agent v" + appVersion,
		w:         s(540),
		h:         s(370),
		kind:      "updates",
		focusEdit: -1,
	}
	m.paintFn = func(m *linModal, img *image.RGBA, rc linRect, s func(int) int) {
		pad := s(18)
		y := rc.T + pad

		lDrawStr(img, a.fonts.small, lColDim, T("Current version: ")+"v"+normalizeVersion(appVersion), linRect{rc.L + pad, y, rc.R - pad, y + s(22)}, alignLeft, true)
		y += s(26)

		if a.updChecking {
			lDrawStr(img, a.fonts.bold, lColPurple, T("Checking for updates…"), linRect{rc.L + pad, y, rc.R - pad, y + s(26)}, alignLeft, true)
		} else if a.updErr != "" {
			lDrawWrapped(img, a.fonts.body, lColRed, T("Update check failed: ")+a.updErr, linRect{rc.L + pad, y, rc.R - pad, rc.B - s(70)}, rc)
		} else if a.updInfo != nil {
			info := a.updInfo
			lDrawStr(img, a.fonts.small, lColDim, T("Latest version: ")+"v"+info.LatestVersion, linRect{rc.L + pad, y, rc.R - pad, y + s(22)}, alignLeft, true)
			y += s(28)
			if info.UpdateAvail {
				lDrawStr(img, a.fonts.bold, lColGreen, T("New version available!"), linRect{rc.L + pad, y, rc.R - pad, y + s(24)}, alignLeft, true)
			} else {
				lDrawStr(img, a.fonts.bold, lColGreen, T("You are up to date!"), linRect{rc.L + pad, y, rc.R - pad, y + s(24)}, alignLeft, true)
			}
			y += s(30)
			if info.ReleaseNotes != "" {
				notesRC := linRect{rc.L + pad, y, rc.R - pad, rc.B - s(88)}
				lDrawRoundBox(img, notesRC, s(8), lColBg, lColLine)
				lDrawWrapped(img, a.fonts.small, lColText, info.ReleaseNotes, linRect{notesRC.L + s(10), notesRC.T + s(8), notesRC.R - s(10), notesRC.B - s(8)}, notesRC)
			}
		}

		if a.updDownloading {
			lDrawStr(img, a.fonts.small, lColPurple, T("Downloading update…"), linRect{rc.L + pad, rc.B - s(80), rc.R - pad, rc.B - s(56)}, alignLeft, true)
		} else if a.updStatusMsg != "" {
			lDrawStr(img, a.fonts.small, lColGreen, a.updStatusMsg, linRect{rc.L + pad, rc.B - s(80), rc.R - pad, rc.B - s(56)}, alignLeft, true)
		}

		// Footer buttons
		btnH := s(34)
		by := rc.B - pad - btnH
		a.drawModalBtn(m, img, linRect{rc.L + pad, by, rc.L + pad + s(94), by + btnH}, T("Close"), "close", 0, false, s)

		openW := s(164)
		openRC := linRect{rc.R - pad - openW, by, rc.R - pad, by + btnH}
		if a.updInfo != nil && a.updInfo.UpdateAvail && !a.updDownloading {
			dlW := s(156)
			dlRC := linRect{rc.R - pad - dlW, by, rc.R - pad, by + btnH}
			a.drawModalBtn(m, img, dlRC, T("Download & Install"), "dl_update", 0, true, s)
			openRC = linRect{dlRC.L - s(10) - openW, by, dlRC.L - s(10), by + btnH}
			a.drawModalBtn(m, img, openRC, T("Open Download Page"), "open_release", 0, false, s)
		} else {
			a.drawModalBtn(m, img, openRC, T("Open Download Page"), "open_release", 0, false, s)
		}
	}
	m.clickFn = func(m *linModal, action string, idx int) {
		switch action {
		case "close":
			a.modal = nil
		case "open_release":
			u := updateReleaseURL
			if a.updInfo != nil && a.updInfo.ReleaseURL != "" {
				u = a.updInfo.ReleaseURL
			}
			openPage(u)
			a.showToast(T("Opened download page in browser."))
		case "dl_update":
			if a.updInfo != nil && !a.updDownloading {
				a.updDownloading = true
				a.updStatusMsg = ""
				info := *a.updInfo
				go func() {
					a.updDlCh <- downloadOrInstallUpdate(info)
				}()
			}
		}
	}
	a.modal = m
}

func (a *linGUIApp) fetchFreeModelsAsync(silent bool) {
	if !silent {
		a.showToast(T("Working…"))
	}
	go func() {
		list, err := fetchOpenCodeFreeModels()
		a.modCh <- linModelsRes{models: list, err: err, silent: silent}
	}()
}

func (a *linGUIApp) fetchSyntheticModelsAsync(silent bool) {
	key := strings.TrimSpace(a.cfg.SyntheticKey)
	if key == "" {
		if !silent {
			a.showToast(T("Enter your API key first."))
		}
		return
	}
	if !silent {
		a.showToast(T("Working…"))
	}
	go func(k string) {
		list, err := fetchSyntheticModels(k)
		a.modCh <- linModelsRes{models: list, err: err, silent: silent}
	}(key)
}

// ---------- Settings Modal (Responsive 2-column) ----------

func (a *linGUIApp) openSettingsModal() {
	curModel := ""
	if cur := a.st.current(); cur.Model >= 0 && cur.Model < len(a.st.ModelIDs) {
		curModel = a.st.ModelIDs[cur.Model]
	}
	edKey := newLinTextEdit("", false, true, T("OpenCode Go API key"))
	edSynKey := newLinTextEdit("", false, true, T("Synthetic API key"))
	edModel := newLinTextEdit(curModel, false, false, T("Custom model ID…"))
	edNote := newLinTextEdit(a.st.Memory, true, false, T("Memory / Local Note (system prompt)"))

	keyStatus := T("Key required")
	if a.st.Ready {
		keyStatus = T("Ready")
	}
	synStatus := T("Key required")
	if a.st.SyntheticReady {
		synStatus = T("Ready")
	}

	dlgW := minInt(maxInt(a.w*88/100, 680), 1080)
	dlgH := minInt(maxInt(a.h*92/100, 510), 690)

	saveKeyInput := func(requireNonEmpty bool) bool {
		k := strings.TrimSpace(edKey.String())
		if k == "" {
			if requireNonEmpty {
				keyStatus = T("Enter your API key first.")
				return false
			}
			return true
		}
		if len(k) > 4096 || strings.IndexFunc(k, func(r rune) bool { return r < 33 || r > 126 }) >= 0 {
			keyStatus = T("Invalid API key format.")
			return false
		}
		if err := storeKey(k); err != nil {
			keyStatus = T("Could not save key: ") + err.Error()
			return false
		}
		a.cfg.Key = k
		a.st.Ready = true
		edKey.SetText("")
		keyStatus = T("Ready")
		return true
	}

	saveSynKeyInput := func(requireNonEmpty bool) bool {
		k := strings.TrimSpace(edSynKey.String())
		if k == "" {
			if requireNonEmpty {
				synStatus = T("Enter your API key first.")
				return false
			}
			return true
		}
		if len(k) > 4096 || strings.IndexFunc(k, func(r rune) bool { return r < 33 || r > 126 }) >= 0 {
			synStatus = T("Invalid API key format.")
			return false
		}
		if err := storeSyntheticKey(k); err != nil {
			synStatus = T("Could not save key: ") + err.Error()
			return false
		}
		a.cfg.SyntheticKey = k
		a.st.SyntheticReady = true
		a.st.mergeModels(defaultSyntheticModels)
		edSynKey.SetText("")
		synStatus = T("Ready")
		a.fetchSyntheticModelsAsync(false)
		return true
	}

	m := &linModal{
		title:     T("Settings • Vaio Agent v") + appVersion,
		w:         dlgW,
		h:         dlgH,
		kind:      "settings",
		edits:     []*linTextEdit{edKey, edSynKey, edModel, edNote},
		focusEdit: 0,
	}

	m.paintFn = func(m *linModal, img *image.RGBA, rc linRect, s func(int) int) {
		pad := 14
		gap := 14
		innerPad := 12
		colW := (rc.W() - pad*2 - gap) / 2
		lX := rc.L + pad
		rX := lX + colW + gap

		btnH := minInt(maxInt(s(28), 26), 34)
		editH := minInt(maxInt(s(27), 25), 34)
		footerH := btnH + 16
		footerY := rc.B - footerH
		topY := rc.T + 10
		cardGap := 8
		availH := footerY - topY - 8 - cardGap*2

		c1H := availH * 47 / 100
		c2H := availH * 19 / 100
		c3H := availH - c1H - c2H
		c1 := linRect{lX, topY, lX + colW, topY + c1H}
		c2 := linRect{lX, c1.B + cardGap, lX + colW, c1.B + cardGap + c2H}
		c3 := linRect{lX, c2.B + cardGap, lX + colW, c2.B + cardGap + c3H}

		c4H := availH * 36 / 100
		c5H := availH * 20 / 100
		c6H := availH - c4H - c5H
		c4 := linRect{rX, topY, rX + colW, topY + c4H}
		c5 := linRect{rX, c4.B + cardGap, rX + colW, c4.B + cardGap + c5H}
		c6 := linRect{rX, c5.B + cardGap, rX + colW, c5.B + cardGap + c6H}

		// Card 1: OpenCode Go + Synthetic Go API Keys
		lDrawRoundBox(img, c1, 10, lColBg, lColLine)
		halfC1 := c1.T + c1.H()/2

		// Row 1: OpenCode Go
		lDrawStr(img, a.fonts.bold, lColPurple, T("OpenCode Go • API Key")+" ("+keyStatus+")", linRect{c1.L + innerPad, c1.T + 6, c1.R - innerPad, c1.T + 26}, alignLeft, true)
		ocBtnY := halfC1 - 5 - btnH
		edKey.rc = linRect{c1.L + innerPad, ocBtnY - 5 - editH, c1.R - innerPad, ocBtnY - 5}
		edKey.draw(img, a.fonts.body, m.focusEdit == 0, a.caretOn, true)
		saveKeyRC := linRect{c1.L + innerPad, ocBtnY, c1.L + innerPad + 104, ocBtnY + btnH}
		a.drawModalBtn(m, img, saveKeyRC, T("Save key"), "save_key", 0, true, s)
		if a.st.Ready {
			a.drawModalBtn(m, img, linRect{saveKeyRC.R + 8, ocBtnY, saveKeyRC.R + 92, ocBtnY + btnH}, T("Remove"), "del_key", 0, false, s)
		}

		// Row 2: Synthetic Go
		lDrawHLine(img, c1.L+innerPad, c1.R-innerPad, halfC1+1, lColLine)
		lDrawStr(img, a.fonts.bold, lColAmber, T("Synthetic Go • API Key")+" ("+synStatus+")", linRect{c1.L + innerPad, halfC1 + 5, c1.R - innerPad, halfC1 + 25}, alignLeft, true)
		syBtnY := c1.B - 8 - btnH
		edSynKey.rc = linRect{c1.L + innerPad, syBtnY - 5 - editH, c1.R - innerPad, syBtnY - 5}
		edSynKey.draw(img, a.fonts.body, m.focusEdit == 1, a.caretOn, true)
		saveSynRC := linRect{c1.L + innerPad, syBtnY, c1.L + innerPad + 104, syBtnY + btnH}
		a.drawModalBtn(m, img, saveSynRC, T("Save key"), "save_syn_key", 0, true, s)
		if a.st.SyntheticReady {
			delSynRC := linRect{saveSynRC.R + 8, syBtnY, saveSynRC.R + 86, syBtnY + btnH}
			a.drawModalBtn(m, img, delSynRC, T("Remove"), "del_syn_key", 0, false, s)
			fetchSynRC := linRect{delSynRC.R + 8, syBtnY, c1.R - innerPad, syBtnY + btnH}
			if fetchSynRC.W() >= 76 {
				a.drawModalBtn(m, img, fetchSynRC, "↻ "+T("Fetch Synthetic models"), "fetch_syn_models", 0, false, s)
			}
		}

		// Card 2: Model
		lDrawRoundBox(img, c2, 10, lColBg, lColLine)
		mY := c2.B - innerPad - editH
		listBtnRC := linRect{c2.R - innerPad - 82, mY, c2.R - innerPad, mY + editH}
		edModel.rc = linRect{c2.L + innerPad, mY, listBtnRC.L - 8, mY + editH}
		lDrawStr(img, a.fonts.bold, lColText, T("Model ID (custom model supported)"), linRect{c2.L + innerPad, c2.T + 6, c2.R - innerPad, mY - 2}, alignLeft, true)
		edModel.draw(img, a.fonts.body, m.focusEdit == 2, a.caretOn, true)
		a.drawModalBtn(m, img, listBtnRC, T("List ▾"), "pick_model", 0, false, s)

		// Card 3: Agent Tools (2x2)
		lDrawRoundBox(img, c3, 10, lColBg, lColLine)
		lDrawStr(img, a.fonts.bold, lColText, T("Agent Tools (enable / disable)"), linRect{c3.L + innerPad, c3.T + 6, c3.R - innerPad, c3.T + 26}, alignLeft, true)
		tTop := c3.T + 28
		tAvailH := c3.B - 8 - tTop
		tGap := 6
		tBtnH := minInt(maxInt((tAvailH-tGap)/2, 22), 38)
		halfW := (c3.W() - innerPad*2 - 8) / 2
		for i, name := range defaultTools {
			row := i / 2
			col := i % 2
			bx := c3.L + innerPad + col*(halfW+8)
			by := tTop + row*(tBtnH+tGap)
			on := !a.st.Disabled[name]
			lbl := "✓ " + name
			if !on {
				lbl = "✕ " + name
			}
			a.drawModalBtn(m, img, linRect{bx, by, bx + halfW, by + tBtnH}, lbl, "toggle_tool", i, on, s)
		}

		// Card 4: Appearance & Limits
		lDrawRoundBox(img, c4, 10, lColBg, lColLine)
		lDrawStr(img, a.fonts.bold, lColPurple, T("Appearance & Limits"), linRect{c4.L + innerPad, c4.T + 8, c4.R - innerPad, c4.T + 30}, alignLeft, true)
		rowTop := c4.T + 34
		rowStep := (c4.B - 10 - rowTop) / 3
		lblW := 124
		r1Y := rowTop + (rowStep-btnH)/2
		lDrawStr(img, a.fonts.small, lColText, fmt.Sprintf(T("UI Scale: %d%%"), a.st.Zoom), linRect{c4.L + innerPad, r1Y, c4.L + innerPad + lblW, r1Y + btnH}, alignLeft, true)
		bx := c4.L + innerPad + lblW + 4
		a.drawModalBtn(m, img, linRect{bx, r1Y, bx + 44, r1Y + btnH}, "A−", "zoom_out", 0, false, s)
		a.drawModalBtn(m, img, linRect{bx + 50, r1Y, bx + 110, r1Y + btnH}, "100%", "zoom_reset", 0, false, s)
		a.drawModalBtn(m, img, linRect{bx + 116, r1Y, bx + 164, r1Y + btnH}, "A+", "zoom_in", 0, false, s)

		r2Y := rowTop + rowStep + (rowStep-btnH)/2
		lDrawStr(img, a.fonts.small, lColText, fmt.Sprintf(T("Max steps: %d"), a.st.MaxSteps), linRect{c4.L + innerPad, r2Y, c4.L + innerPad + lblW, r2Y + btnH}, alignLeft, true)
		a.drawModalBtn(m, img, linRect{bx, r2Y, bx + 44, r2Y + btnH}, "−5", "steps_dec", 0, false, s)
		a.drawModalBtn(m, img, linRect{bx + 50, r2Y, bx + 100, r2Y + btnH}, "+5", "steps_inc", 0, false, s)

		r3Y := rowTop + rowStep*2 + (rowStep-btnH)/2
		sideLbl := T("Sidebar: Visible")
		if !a.st.Sidebar {
			sideLbl = T("Sidebar: Hidden")
		}
		a.drawModalBtn(m, img, linRect{c4.L + innerPad, r3Y, c4.L + innerPad + 168, r3Y + btnH}, sideLbl, "toggle_side", 0, false, s)

		// Card 5: Working Folder
		lDrawRoundBox(img, c5, 10, lColBg, lColLine)
		fY := c5.B - innerPad - btnH
		cwdBtnRC := linRect{c5.R - innerPad - 96, fY, c5.R - innerPad, fY + btnH}
		lDrawStr(img, a.fonts.bold, lColText, T("Working folder"), linRect{c5.L + innerPad, c5.T + 8, c5.R - innerPad, fY - 2}, alignLeft, true)
		lDrawStr(img, a.fonts.small, lColDim, a.st.CWD, linRect{c5.L + innerPad, fY, cwdBtnRC.L - 8, fY + btnH}, alignLeft, true)
		a.drawModalBtn(m, img, cwdBtnRC, T("Change…"), "pick_cwd", 0, false, s)

		// Card 6: Memory / Local Note
		lDrawRoundBox(img, c6, 10, lColBg, lColLine)
		lDrawStr(img, a.fonts.bold, lColText, T("Memory / Local Note (system prompt)"), linRect{c6.L + innerPad, c6.T + 8, c6.R - innerPad, c6.T + 30}, alignLeft, true)
		edNote.rc = linRect{c6.L + innerPad, c6.T + 32, c6.R - innerPad, c6.B - 10}
		edNote.draw(img, a.fonts.body, m.focusEdit == 3, a.caretOn, true)

		// Footer bar
		lDrawHLine(img, rc.L+pad, rc.R-pad, footerY, lColLine)
		abY := footerY + (footerH-btnH)/2
		closeBtnRC := linRect{rc.L + pad, abY, rc.L + pad + 96, abY + btnH}
		updBtnRC := linRect{closeBtnRC.R + 10, abY, closeBtnRC.R + 190, abY + btnH}
		saveAllRC := linRect{rc.R - pad - 150, abY, rc.R - pad, abY + btnH}
		a.drawModalBtn(m, img, closeBtnRC, T("Close"), "close", 0, false, s)
		a.drawModalBtn(m, img, updBtnRC, "↻ "+T("Check for Updates"), "check_updates", 0, false, s)
		a.drawModalBtn(m, img, saveAllRC, T("Save & Close"), "save_all", 0, true, s)
	}

	m.clickFn = func(m *linModal, action string, idx int) {
		switch action {
		case "close":
			a.modal = nil
		case "check_updates":
			a.openUpdatesModal()
		case "save_key":
			if saveKeyInput(true) {
				a.showToast(T("API key saved"))
			}
		case "del_key":
			if err := storeKey(""); err != nil {
				keyStatus = T("Could not remove key: ") + err.Error()
				return
			}
			a.cfg.Key = ""
			a.st.Ready = false
			keyStatus = T("Key required")
			a.showToast(T("API key removed"))
		case "save_syn_key":
			if saveSynKeyInput(true) {
				a.showToast(T("Synthetic key saved"))
			}
		case "del_syn_key":
			if err := storeSyntheticKey(""); err != nil {
				synStatus = T("Could not remove key: ") + err.Error()
				return
			}
			a.cfg.SyntheticKey = ""
			a.st.SyntheticReady = false
			synStatus = T("Key required")
			a.showToast(T("Synthetic key removed"))
		case "fetch_syn_models":
			a.fetchSyntheticModelsAsync(false)
		case "pick_model":
			a.openModelsModal()
		case "toggle_tool":
			if idx >= 0 && idx < len(defaultTools) {
				a.st.toggleTool(defaultTools[idx])
				a.savePrefs()
			}
		case "zoom_out":
			a.adjustZoom(-10, false)
		case "zoom_in":
			a.adjustZoom(10, false)
		case "zoom_reset":
			a.adjustZoom(0, true)
		case "steps_dec":
			if a.st.MaxSteps > 10 {
				a.st.MaxSteps -= 5
				if a.st.MaxSteps < 10 {
					a.st.MaxSteps = 10
				}
				a.savePrefs()
			}
		case "steps_inc":
			if a.st.MaxSteps < 200 {
				a.st.MaxSteps += 5
				if a.st.MaxSteps > 200 {
					a.st.MaxSteps = 200
				}
				a.savePrefs()
			}
		case "toggle_side":
			a.st.Sidebar = !a.st.Sidebar
			a.savePrefs()
		case "pick_cwd":
			a.pickWorkingFolderLinux()
		case "save_all":
			if !saveKeyInput(false) || !saveSynKeyInput(false) {
				return
			}
			if mid := strings.TrimSpace(edModel.String()); mid != "" {
				mi := a.st.ensureModel(mid)
				a.st.current().Model = mi
				a.cfg.Model = a.st.ModelIDs[mi]
			}
			a.st.Memory = strings.TrimSpace(edNote.String())
			a.savePrefs()
			a.saveSessions()
			a.showToast(T("Settings saved"))
			a.modal = nil
		}
	}
	a.modal = m
}

func (a *linGUIApp) pickWorkingFolderLinux() {
	// Try native folder picker (zenity / yad / kdialog) first
	var out []byte
	var err error
	if p, e := exec.LookPath("zenity"); e == nil {
		out, err = exec.Command(p, "--file-selection", "--directory", "--filename="+a.st.CWD+"/").Output()
	} else if p, e := exec.LookPath("yad"); e == nil {
		out, err = exec.Command(p, "--file-selection", "--directory", "--filename="+a.st.CWD+"/").Output()
	} else if p, e := exec.LookPath("kdialog"); e == nil {
		out, err = exec.Command(p, "--getexistingdirectory", a.st.CWD).Output()
	} else {
		// No external picker available; open Files modal where path can be typed directly
		a.openFilesModal()
		return
	}
	if err != nil {
		return
	}
	dir := strings.TrimSpace(string(out))
	if dir == "" {
		return
	}
	if err := os.Chdir(dir); err != nil {
		a.showToast(T("Could not open folder: ") + err.Error())
		return
	}
	if cwd, err := os.Getwd(); err == nil {
		a.st.CWD = cwd
	}
	a.showToast(T("Folder updated"))
}

// ---------- Search Sessions Modal ----------

func (a *linGUIApp) openSearchModal() {
	s := a.st.scale
	ed := newLinTextEdit("", false, false, T("Search sessions… (right-click: delete)"))
	m := &linModal{
		title:     T("Search sessions"),
		w:         s(500),
		h:         s(440),
		kind:      "search",
		edits:     []*linTextEdit{ed},
		focusEdit: 0,
	}
	m.paintFn = func(m *linModal, img *image.RGBA, rc linRect, s func(int) int) {
		pad := s(16)
		ed.rc = linRect{rc.L + pad, rc.T + pad, rc.R - pad, rc.T + pad + s(32)}
		ed.draw(img, a.fonts.body, m.focusEdit == 0, a.caretOn, true)

		indices := a.st.filterSessions(ed.String())
		y := ed.rc.B + s(12)
		if len(indices) == 0 {
			lDrawStr(img, a.fonts.small, lColDim, T("No matching sessions."), linRect{rc.L + pad, y, rc.R - pad, y + s(26)}, alignLeft, true)
			return
		}
		for _, idx := range indices {
			if y+s(48) > rc.B-pad {
				break
			}
			it := a.st.Items[idx]
			sub := fmt.Sprintf(T("%d turns"), len(it.Log))
			a.drawModalListItem(m, img, linRect{rc.L + pad, y, rc.R - pad, y + s(46)}, displayName(it.Name), sub, "pick", idx, idx == a.st.Active, s)
			y += s(52)
		}
	}
	m.clickFn = func(m *linModal, action string, idx int) {
		switch action {
		case "close":
			a.modal = nil
		case "pick":
			a.st.current().Draft = a.inputEdit.String()
			a.st.selectTab(idx)
			a.scrollY = 999999
			a.inputEdit.SetText(a.st.current().Draft)
			a.saveSessions()
			a.modal = nil
		}
	}
	m.rclickFn = func(m *linModal, action string, idx, x, y int) {
		if action == "pick" {
			a.showSessionContextMenu(idx, x, y)
		}
	}
	a.modal = m
}

// ---------- Agents Modal ----------

func (a *linGUIApp) openAgentsModal() {
	s := a.st.scale
	m := &linModal{
		title:     T("Agents"),
		w:         s(460),
		h:         s(330),
		kind:      "agents",
		focusEdit: -1,
	}
	m.paintFn = func(m *linModal, img *image.RGBA, rc linRect, s func(int) int) {
		pad := s(16)
		y := rc.T + pad
		cur := a.st.current()
		for i, name := range defaultAgents {
			sub := T(defaultAgentDs[i])
			if cur.Agent == i {
				sub = T("✓ Selected · ") + sub
			}
			a.drawModalListItem(m, img, linRect{rc.L + pad, y, rc.R - pad, y + s(50)}, T(name), sub, "pick", i, cur.Agent == i, s)
			y += s(58)
		}
	}
	m.clickFn = func(m *linModal, action string, idx int) {
		switch action {
		case "close":
			a.modal = nil
		case "pick":
			if idx >= 0 && idx < len(defaultAgents) {
				a.st.current().Agent = idx
				a.saveSessions()
				a.modal = nil
			}
		}
	}
	a.modal = m
}

// ---------- Tools Modal ----------

func (a *linGUIApp) openToolsModal() {
	s := a.st.scale
	m := &linModal{
		title:     T("Tools"),
		w:         s(460),
		h:         s(340),
		kind:      "tools",
		focusEdit: -1,
	}
	m.paintFn = func(m *linModal, img *image.RGBA, rc linRect, s func(int) int) {
		pad := s(16)
		y := rc.T + pad
		for i, name := range defaultTools {
			on := !a.st.Disabled[name]
			stTxt := T("Enabled")
			if !on {
				stTxt = T("Disabled")
			}
			a.drawModalListItem(m, img, linRect{rc.L + pad, y, rc.R - pad, y + s(50)}, name, stTxt+" · "+T(defaultToolDs[i]), "toggle", i, on, s)
			y += s(58)
		}
	}
	m.clickFn = func(m *linModal, action string, idx int) {
		switch action {
		case "close":
			a.modal = nil
		case "toggle":
			if idx >= 0 && idx < len(defaultTools) {
				a.st.toggleTool(defaultTools[idx])
				a.savePrefs()
			}
		}
	}
	a.modal = m
}

func (a *linGUIApp) openSkillsModal() {
	s := a.st.scale
	edRename := newLinTextEdit("", false, false, T("Rename skill")+" (new name)")
	selectedOld := ""
	m := &linModal{
		title:     T("Skills"),
		w:         s(540),
		h:         s(480),
		kind:      "skills",
		edits:     []*linTextEdit{edRename},
		focusEdit: -1,
	}
	applyRename := func() {
		if selectedOld == "" {
			return
		}
		nn := strings.TrimSpace(edRename.String())
		if nn == "" {
			return
		}
		sk, err := renameUserSkill(selectedOld, nn)
		if err != nil {
			a.showToast(err.Error())
			return
		}
		selectedOld = ""
		edRename.SetText("")
		m.focusEdit = -1
		a.showToast("Renamed to /" + sk.Name)
	}
	m.submitFn = func(mod *linModal) { applyRename() }
	m.paintFn = func(mod *linModal, img *image.RGBA, rc linRect, s func(int) int) {
		pad := s(16)
		y := rc.T + pad
		custom := userSkillsList()
		lDrawStr(img, a.fonts.small, lColDim, "Custom skills (click to use, Rename or Delete):", linRect{rc.L + pad, y, rc.R - pad, y + s(20)}, alignLeft, true)
		y += s(24)
		if selectedOld != "" {
			btnW := s(90)
			saveRC := linRect{rc.R - pad - btnW, y, rc.R - pad, y + s(30)}
			edRename.rc = linRect{rc.L + pad, y, saveRC.L - s(8), y + s(30)}
			edRename.draw(img, a.fonts.body, mod.focusEdit == 0, a.caretOn, true)
			a.drawModalBtn(mod, img, saveRC, T("Save"), "apply_rename", 0, true, s)
			y += s(38)
		} else {
			edRename.rc = linRect{}
		}
		if len(custom) == 0 {
			lDrawStr(img, a.fonts.small, lColDim, T("No custom skills yet"), linRect{rc.L + pad, y, rc.R - pad, y + s(22)}, alignLeft, true)
			y += s(30)
		} else {
			for i, sk := range custom {
				if y+s(46) > rc.B-pad {
					break
				}
				delW := s(54)
				renW := s(72)
				delRC := linRect{rc.R - pad - delW, y + s(8), rc.R - pad, y + s(38)}
				renRC := linRect{delRC.L - s(6) - renW, y + s(8), delRC.L - s(6), y + s(38)}
				itemRC := linRect{rc.L + pad, y, renRC.L - s(6), y + s(46)}
				a.drawModalListItem(mod, img, itemRC, "/"+sk.Name, sk.Description, "use_custom", i, selectedOld == sk.Name, s)
				a.drawModalBtn(mod, img, renRC, T("Rename"), "start_rename", i, false, s)
				a.drawModalBtn(mod, img, delRC, T("Del"), "del_custom", i, false, s)
				y += s(52)
			}
		}
		y += s(8)
		if y+s(24) < rc.B-pad {
			lDrawStr(img, a.fonts.small, lColDim, "Built-in skills (/goal, /learn, /skills…):", linRect{rc.L + pad, y, rc.R - pad, y + s(20)}, alignLeft, true)
			y += s(24)
			for i, sk := range builtinSkills() {
				if y+s(42) > rc.B-pad {
					break
				}
				a.drawModalListItem(mod, img, linRect{rc.L + pad, y, rc.R - pad, y + s(42)}, "/"+sk.Name, sk.Description, "use_builtin", i, false, s)
				y += s(46)
			}
		}
	}
	m.clickFn = func(mod *linModal, action string, idx int) {
		custom := userSkillsList()
		switch action {
		case "close":
			a.modal = nil
		case "apply_rename":
			applyRename()
		case "start_rename":
			if idx >= 0 && idx < len(custom) {
				selectedOld = custom[idx].Name
				edRename.SetText(selectedOld)
				mod.focusEdit = 0
			}
		case "del_custom":
			if idx >= 0 && idx < len(custom) {
				nm := custom[idx].Name
				deleteUserSkill(nm)
				if selectedOld == nm {
					selectedOld = ""
					mod.focusEdit = -1
				}
				a.showToast("Removed /" + nm)
			}
		case "use_custom":
			if idx >= 0 && idx < len(custom) {
				txt := "/" + custom[idx].Name + " "
				a.inputEdit.SetText(txt)
				a.st.current().Draft = txt
				a.modal = nil
			}
		case "use_builtin":
			bs := builtinSkills()
			if idx >= 0 && idx < len(bs) {
				txt := "/" + bs[idx].Name + " "
				a.inputEdit.SetText(txt)
				a.st.current().Draft = txt
				a.modal = nil
			}
		}
	}
	a.modal = m
}

// ---------- Models Modal ----------

func (a *linGUIApp) openModelsModal() {
	s := a.st.scale
	ed := newLinTextEdit("", false, false, T("Custom model ID…"))
	edName := newLinTextEdit("", false, false, "Display name (e.g. Qwen4 Local)")
	edAddr := newLinTextEdit("", false, false, "127.0.0.1:1235 or http://host:port/v1")
	edLocalID := newLinTextEdit("", false, false, "Model ID (optional)")
	edLocalKey := newLinTextEdit("", true, false, "API key (optional)")
	statusMsg := ""
	m := &linModal{
		title:     T("Select model"),
		w:         s(600),
		h:         s(620),
		kind:      "models",
		edits:     []*linTextEdit{ed, edName, edAddr, edLocalID, edLocalKey},
		focusEdit: 0,
	}
	useCustom := func() {
		id := strings.TrimSpace(ed.String())
		if id == "" {
			return
		}
		idx := a.st.ensureModel(id)
		a.st.current().Model = idx
		a.cfg.Model = a.st.ModelIDs[idx]
		a.savePrefs()
		a.saveSessions()
		a.modal = nil
	}
	m.submitFn = func(m *linModal) {
		if m.focusEdit >= 1 {
			cm := customModel{
				Name:    strings.TrimSpace(edName.String()),
				BaseURL: strings.TrimSpace(edAddr.String()),
				ModelID: strings.TrimSpace(edLocalID.String()),
				APIKey:  strings.TrimSpace(edLocalKey.String()),
			}
			idx, err := a.st.addCustomModel(cm)
			if err != nil {
				statusMsg = err.Error()
				return
			}
			a.st.current().Model = idx
			a.cfg.Model = a.st.ModelIDs[idx]
			a.savePrefs()
			a.saveSessions()
			a.showToast("Added local model: " + a.st.Models[idx])
			a.modal = nil
			return
		}
		useCustom()
	}
	m.paintFn = func(m *linModal, img *image.RGBA, rc linRect, s func(int) int) {
		pad := s(16)
		y := rc.T + pad
		cur := a.st.current()
		// Top fetch buttons row (Free + Synthetic)
		if a.st.SyntheticReady {
			half := (rc.W() - pad*2 - s(8)) / 2
			a.drawModalBtn(m, img, linRect{rc.L + pad, y, rc.L + pad + half, y + s(30)}, "↻ "+T("Fetch Free Models"), "fetch_free", 0, false, s)
			a.drawModalBtn(m, img, linRect{rc.L + pad + half + s(8), y, rc.R - pad, y + s(30)}, "↻ "+T("Fetch Synthetic models"), "fetch_syn", 0, false, s)
		} else {
			a.drawModalBtn(m, img, linRect{rc.L + pad, y, rc.R - pad, y + s(30)}, "↻ "+T("Fetch Free Models"), "fetch_free", 0, false, s)
		}
		y += s(38)
		localCardH := s(222)
		localCardTop := rc.B - pad - localCardH
		customRowY := localCardTop - s(40)
		maxListY := customRowY - s(8)
		startIdx := m.scrollY / maxInt(1, s(50))
		if startIdx < 0 {
			startIdx = 0
		}
		if startIdx >= len(a.st.Models) {
			startIdx = maxInt(0, len(a.st.Models)-1)
		}
		for i := startIdx; i < len(a.st.Models); i++ {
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
			titleWithProv := a.st.Models[i] + "  ·  " + prov
			if isLocal {
				delW := s(54)
				a.drawModalListItem(m, img, linRect{rc.L + pad, y, rc.R - pad - delW - s(6), y + s(44)}, titleWithProv, sub, "pick", i, cur.Model == i, s)
				a.drawModalBtn(m, img, linRect{rc.R - pad - delW, y + s(6), rc.R - pad, y + s(38)}, T("Del"), "del_local", i, false, s)
			} else {
				a.drawModalListItem(m, img, linRect{rc.L + pad, y, rc.R - pad, y + s(44)}, titleWithProv, sub, "pick", i, cur.Model == i, s)
			}
			y += s(50)
		}

		useRC := linRect{rc.R - pad - s(80), customRowY, rc.R - pad, customRowY + s(32)}
		ed.rc = linRect{rc.L + pad, customRowY, useRC.L - s(8), customRowY + s(32)}
		ed.draw(img, a.fonts.body, m.focusEdit == 0, a.caretOn, true)
		a.drawModalBtn(m, img, useRC, T("Use"), "custom", 0, true, s)

		// Local / custom OpenAI-compatible server card with explicit visible labels above every input box
		card := linRect{rc.L + pad, localCardTop, rc.R - pad, rc.B - pad}
		lDrawRoundBox(img, card, s(10), lColBg, lColLine)
		lDrawStr(img, a.fonts.bold, lColPurple, "Local / Custom LLM Server (OpenAI-compatible)", linRect{card.L + s(10), card.T + s(8), card.R - s(10), card.T + s(26)}, alignLeft, true)
		half := (card.W() - s(28)) / 2
		lx := card.L + s(10)
		rx := lx + half + s(8)
		lDrawStr(img, a.fonts.small, lColText, "Display name (e.g. Qwen4 Local)", linRect{lx, card.T + s(30), lx + half, card.T + s(48)}, alignLeft, true)
		lDrawStr(img, a.fonts.small, lColText, "Server IP:Port (e.g. 127.0.0.1:1235)", linRect{rx, card.T + s(30), rx + half, card.T + s(48)}, alignLeft, true)
		edName.rc = linRect{lx, card.T + s(50), lx + half, card.T + s(78)}
		edAddr.rc = linRect{rx, card.T + s(50), rx + half, card.T + s(78)}
		lDrawStr(img, a.fonts.small, lColText, "Model ID (optional, auto-detected)", linRect{lx, card.T + s(86), lx + half, card.T + s(104)}, alignLeft, true)
		lDrawStr(img, a.fonts.small, lColText, "API key (optional, leave empty)", linRect{rx, card.T + s(86), rx + half, card.T + s(104)}, alignLeft, true)
		edLocalID.rc = linRect{lx, card.T + s(106), lx + half, card.T + s(134)}
		edLocalKey.rc = linRect{rx, card.T + s(106), rx + half, card.T + s(134)}
		edName.draw(img, a.fonts.small, m.focusEdit == 1, a.caretOn, true)
		edAddr.draw(img, a.fonts.small, m.focusEdit == 2, a.caretOn, true)
		edLocalID.draw(img, a.fonts.small, m.focusEdit == 3, a.caretOn, true)
		edLocalKey.draw(img, a.fonts.small, m.focusEdit == 4, a.caretOn, true)

		btnY := card.T + s(144)
		a.drawModalBtn(m, img, linRect{lx, btnY, lx + s(134), btnY + s(30)}, "Detect model", "detect_local", 0, false, s)
		a.drawModalBtn(m, img, linRect{lx + s(142), btnY, lx + s(294), btnY + s(30)}, "Add & select", "add_local", 0, true, s)
		hint := "Tip: Start your local server first, type 127.0.0.1:1235, click Detect model, then Add & select."
		if statusMsg != "" {
			hint = statusMsg
		}
		lDrawStr(img, a.fonts.small, lColDim, hint, linRect{lx, btnY + s(36), card.R - s(10), card.B - s(6)}, alignLeft, true)
	}
	m.clickFn = func(m *linModal, action string, idx int) {
		switch action {
		case "close":
			a.modal = nil
		case "fetch_syn":
			a.fetchSyntheticModelsAsync(false)
		case "fetch_free":
			a.fetchFreeModelsAsync(false)
		case "pick":
			if idx >= 0 && idx < len(a.st.ModelIDs) {
				a.st.current().Model = idx
				a.cfg.Model = a.st.ModelIDs[idx]
				a.savePrefs()
				a.saveSessions()
				a.modal = nil
			}
		case "custom":
			useCustom()
		case "del_local":
			if idx >= 0 && idx < len(a.st.ModelIDs) {
				if a.st.removeCustomModel(a.st.ModelIDs[idx]) {
					a.savePrefs()
					a.saveSessions()
					statusMsg = "Local model removed."
				}
			}
		case "detect_local":
			models, normURL, err := fetchLocalServerModels(edAddr.String(), edLocalKey.String())
			if err != nil {
				statusMsg = err.Error()
				return
			}
			edAddr.SetText(normURL)
			if len(models) > 0 {
				edLocalID.SetText(models[0])
				if strings.TrimSpace(edName.String()) == "" {
					edName.SetText(models[0])
				}
				statusMsg = "Detected: " + strings.Join(models, ", ")
			} else {
				statusMsg = "Connected to " + normURL + " (no models returned)."
			}
		case "add_local":
			cm := customModel{
				Name:    strings.TrimSpace(edName.String()),
				BaseURL: strings.TrimSpace(edAddr.String()),
				ModelID: strings.TrimSpace(edLocalID.String()),
				APIKey:  strings.TrimSpace(edLocalKey.String()),
			}
			mi, err := a.st.addCustomModel(cm)
			if err != nil {
				statusMsg = err.Error()
				return
			}
			a.st.current().Model = mi
			a.cfg.Model = a.st.ModelIDs[mi]
			a.savePrefs()
			a.saveSessions()
			a.showToast("Added local model: " + a.st.Models[mi])
			a.modal = nil
		}
	}
	a.modal = m
}

// ---------- Scheduler Modal ----------

func (a *linGUIApp) openSchedulerModal() {
	s := a.st.scale
	edTask := newLinTextEdit("", false, false, T("Task prompt…"))
	edTime := newLinTextEdit("09:00", false, false, "09:00")
	m := &linModal{
		title:     T("Scheduler (task drafts)"),
		w:         s(520),
		h:         s(430),
		kind:      "scheduler",
		edits:     []*linTextEdit{edTask, edTime},
		focusEdit: 0,
	}
	addJob := func() {
		txt := strings.TrimSpace(edTask.String())
		tm := strings.TrimSpace(edTime.String())
		if txt == "" || tm == "" {
			a.showToast(T("Task and time required"))
			return
		}
		a.st.Jobs = append(a.st.Jobs, uiJob{Text: txt, Time: tm})
		edTask.SetText("")
		a.savePrefs()
	}
	m.submitFn = func(m *linModal) { addJob() }
	m.paintFn = func(m *linModal, img *image.RGBA, rc linRect, s func(int) int) {
		pad := s(16)
		y := rc.T + s(12)
		lDrawStr(img, a.fonts.small, lColDim, T("Drafts are saved locally and do not run in the background."), linRect{rc.L + pad, y, rc.R - pad, y + s(20)}, alignLeft, true)
		y += s(26)
		addW := s(72)
		timeW := s(72)
		addRC := linRect{rc.R - pad - addW, y, rc.R - pad, y + s(32)}
		edTime.rc = linRect{addRC.L - s(8) - timeW, y, addRC.L - s(8), y + s(32)}
		edTask.rc = linRect{rc.L + pad, y, edTime.rc.L - s(8), y + s(32)}
		edTask.draw(img, a.fonts.body, m.focusEdit == 0, a.caretOn, true)
		edTime.draw(img, a.fonts.body, m.focusEdit == 1, a.caretOn, true)
		a.drawModalBtn(m, img, addRC, T("Add"), "add", 0, true, s)

		y += s(44)
		if len(a.st.Jobs) == 0 {
			lDrawStr(img, a.fonts.small, lColDim, T("No task drafts saved."), linRect{rc.L + pad, y, rc.R - pad, y + s(24)}, alignLeft, true)
			return
		}
		for i, j := range a.st.Jobs {
			if y+s(48) > rc.B-pad {
				break
			}
			delW := s(60)
			itemRC := linRect{rc.L + pad, y, rc.R - pad - delW - s(8), y + s(46)}
			delRC := linRect{itemRC.R + s(8), y + s(6), rc.R - pad, y + s(40)}
			a.drawModalListItem(m, img, itemRC, j.Text, T("Daily · ")+j.Time+T(" · Load draft"), "load", i, false, s)
			a.drawModalBtn(m, img, delRC, T("Del"), "del", i, false, s)
			y += s(52)
		}
	}
	m.clickFn = func(m *linModal, action string, idx int) {
		switch action {
		case "close":
			a.modal = nil
		case "add":
			addJob()
		case "load":
			if idx >= 0 && idx < len(a.st.Jobs) {
				a.inputEdit.SetText(a.st.Jobs[idx].Text)
				a.st.current().Draft = a.st.Jobs[idx].Text
				a.modal = nil
			}
		case "del":
			if idx >= 0 && idx < len(a.st.Jobs) {
				a.st.Jobs = append(a.st.Jobs[:idx], a.st.Jobs[idx+1:]...)
				a.savePrefs()
			}
		}
	}
	a.modal = m
}

// ---------- Files & Workspace Modal ----------

func (a *linGUIApp) openFilesModal() {
	s := a.st.scale
	edPath := newLinTextEdit(a.st.CWD, false, false, T("Working folder"))
	m := &linModal{
		title:     T("Files & workspace"),
		w:         s(520),
		h:         s(370),
		kind:      "files",
		edits:     []*linTextEdit{edPath},
		focusEdit: 0,
	}
	applyPath := func() {
		dir := strings.TrimSpace(edPath.String())
		if dir == "" {
			return
		}
		if err := os.Chdir(dir); err != nil {
			a.showToast(T("Could not open folder: ") + err.Error())
			return
		}
		if cwd, err := os.Getwd(); err == nil {
			a.st.CWD = cwd
			edPath.SetText(cwd)
		}
		a.showToast(T("Folder updated"))
	}
	m.submitFn = func(m *linModal) { applyPath() }
	m.paintFn = func(m *linModal, img *image.RGBA, rc linRect, s func(int) int) {
		pad := s(16)
		y := rc.T + pad
		lDrawStr(img, a.fonts.small, lColDim, T("Working folder"), linRect{rc.L + pad, y, rc.R - pad, y + s(20)}, alignLeft, true)
		y += s(24)
		btnW := s(96)
		applyRC := linRect{rc.R - pad - btnW, y, rc.R - pad, y + s(32)}
		edPath.rc = linRect{rc.L + pad, y, applyRC.L - s(8), y + s(32)}
		edPath.draw(img, a.fonts.body, m.focusEdit == 0, a.caretOn, true)
		a.drawModalBtn(m, img, applyRC, T("Change…"), "apply_cwd", 0, true, s)

		y += s(46)
		a.drawModalListItem(m, img, linRect{rc.L + pad, y, rc.R - pad, y + s(50)}, T("List folder with agent"), T("Inserts a listing prompt into the input box"), "list", 0, false, s)
		y += s(58)
		a.drawModalListItem(m, img, linRect{rc.L + pad, y, rc.R - pad, y + s(50)}, T("Open in File Manager"), a.st.CWD, "open_fm", 0, false, s)
		y += s(58)
		a.drawModalListItem(m, img, linRect{rc.L + pad, y, rc.R - pad, y + s(50)}, T("Change working folder"), T("Absolute paths can still access any folder"), "browse", 0, false, s)
	}
	m.clickFn = func(m *linModal, action string, idx int) {
		switch action {
		case "close":
			a.modal = nil
		case "apply_cwd":
			applyPath()
		case "list":
			txt := T("List the files in the current working directory.")
			a.inputEdit.SetText(txt)
			a.st.current().Draft = txt
			a.modal = nil
		case "open_fm":
			openPage(a.st.CWD)
		case "browse":
			a.pickWorkingFolderLinux()
			edPath.SetText(a.st.CWD)
		}
	}
	a.modal = m
}

// ---------- Session Details Modal ----------

func (a *linGUIApp) openSessionModal() {
	s := a.st.scale
	cur := a.st.current()
	edName := newLinTextEdit(displayName(cur.Name), false, false, T("Session"))
	m := &linModal{
		title:     T("Session details"),
		w:         s(480),
		h:         s(360),
		kind:      "session",
		edits:     []*linTextEdit{edName},
		focusEdit: 0,
	}
	doRename := func() {
		a.st.renameSession(a.st.Active, edName.String())
		a.saveSessions()
		a.showToast(T("Session renamed"))
		a.modal = nil
	}
	m.submitFn = func(m *linModal) { doRename() }
	m.paintFn = func(m *linModal, img *image.RGBA, rc linRect, s func(int) int) {
		pad := s(16)
		y := rc.T + pad
		saveW := s(96)
		saveRC := linRect{rc.R - pad - saveW, y, rc.R - pad, y + s(32)}
		edName.rc = linRect{rc.L + pad, y, saveRC.L - s(8), y + s(32)}
		edName.draw(img, a.fonts.body, m.focusEdit == 0, a.caretOn, true)
		a.drawModalBtn(m, img, saveRC, T("Rename"), "rename", 0, true, s)

		y += s(48)
		a.drawModalListItem(m, img, linRect{rc.L + pad, y, rc.R - pad, y + s(50)}, T("Export Markdown (.md)"), fmt.Sprintf(T("%d turns"), len(cur.Log)), "exp_md", 0, false, s)
		y += s(58)
		a.drawModalListItem(m, img, linRect{rc.L + pad, y, rc.R - pad, y + s(50)}, T("Export JSON (.json)"), T("Export full session log"), "exp_json", 0, false, s)
		y += s(58)
		a.drawModalListItem(m, img, linRect{rc.L + pad, y, rc.R - pad, y + s(50)}, T("Clear history"), T("Deletes messages in this session only"), "clear", 0, false, s)
	}
	m.clickFn = func(m *linModal, action string, idx int) {
		switch action {
		case "close":
			a.modal = nil
		case "rename":
			doRename()
		case "exp_md":
			a.modal = nil
			a.exportCurrentSession(true)
		case "exp_json":
			a.modal = nil
			a.exportCurrentSession(false)
		case "clear":
			if !a.st.Working {
				a.st.clearSession(a.st.Active)
				a.scrollY = 0
				a.saveSessions()
				a.showToast(T("Session cleared"))
				a.modal = nil
			}
		}
	}
	a.modal = m
}
