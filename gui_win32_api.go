//go:build windows

package main

import (
	"syscall"
	"unicode/utf16"
	"unsafe"
)

var (
	dllUser32   = syscall.NewLazyDLL("user32.dll")
	dllGdi32    = syscall.NewLazyDLL("gdi32.dll")
	dllKernel32 = syscall.NewLazyDLL("kernel32.dll")
	dllComdlg32 = syscall.NewLazyDLL("comdlg32.dll")
	dllShell32  = syscall.NewLazyDLL("shell32.dll")
	dllOle32    = syscall.NewLazyDLL("ole32.dll")

	procGetModuleHandleW   = dllKernel32.NewProc("GetModuleHandleW")
	procGetConsoleWindow   = dllKernel32.NewProc("GetConsoleWindow")
	procRegisterClassExW   = dllUser32.NewProc("RegisterClassExW")
	procCreateWindowExW    = dllUser32.NewProc("CreateWindowExW")
	procDestroyWindow      = dllUser32.NewProc("DestroyWindow")
	procShowWindow         = dllUser32.NewProc("ShowWindow")
	procUpdateWindow       = dllUser32.NewProc("UpdateWindow")
	procGetMessageW        = dllUser32.NewProc("GetMessageW")
	procTranslateMessage   = dllUser32.NewProc("TranslateMessage")
	procDispatchMessageW   = dllUser32.NewProc("DispatchMessageW")
	procPostQuitMessage    = dllUser32.NewProc("PostQuitMessage")
	procPostMessageW       = dllUser32.NewProc("PostMessageW")
	procSendMessageW       = dllUser32.NewProc("SendMessageW")
	procDefWindowProcW     = dllUser32.NewProc("DefWindowProcW")
	procCallWindowProcW    = dllUser32.NewProc("CallWindowProcW")
	procSetWindowLongW     = dllUser32.NewProc("SetWindowLongW")
	procGetWindowLongW     = dllUser32.NewProc("GetWindowLongW")
	procBeginPaint         = dllUser32.NewProc("BeginPaint")
	procEndPaint           = dllUser32.NewProc("EndPaint")
	procInvalidateRect     = dllUser32.NewProc("InvalidateRect")
	procGetClientRect      = dllUser32.NewProc("GetClientRect")
	procGetWindowRect      = dllUser32.NewProc("GetWindowRect")
	procMoveWindow         = dllUser32.NewProc("MoveWindow")
	procSetWindowPos       = dllUser32.NewProc("SetWindowPos")
	procMonitorFromWindow  = dllUser32.NewProc("MonitorFromWindow")
	procGetMonitorInfoW    = dllUser32.NewProc("GetMonitorInfoW")
	procLoadCursorW        = dllUser32.NewProc("LoadCursorW")
	procLoadImageW         = dllUser32.NewProc("LoadImageW")
	procSetCursor          = dllUser32.NewProc("SetCursor")
	procFillRect           = dllUser32.NewProc("FillRect")
	procFrameRect          = dllUser32.NewProc("FrameRect")
	procDrawTextW          = dllUser32.NewProc("DrawTextW")
	procGetWindowTextLenW  = dllUser32.NewProc("GetWindowTextLengthW")
	procGetWindowTextW     = dllUser32.NewProc("GetWindowTextW")
	procSetWindowTextW     = dllUser32.NewProc("SetWindowTextW")
	procSetFocus           = dllUser32.NewProc("SetFocus")
	procGetFocus           = dllUser32.NewProc("GetFocus")
	procSetCapture         = dllUser32.NewProc("SetCapture")
	procReleaseCapture     = dllUser32.NewProc("ReleaseCapture")
	procEnableWindow       = dllUser32.NewProc("EnableWindow")
	procGetKeyState        = dllUser32.NewProc("GetKeyState")
	procSetScrollInfo      = dllUser32.NewProc("SetScrollInfo")
	procTrackMouseEvent    = dllUser32.NewProc("TrackMouseEvent")
	procMessageBoxW        = dllUser32.NewProc("MessageBoxW")
	procOpenClipboard      = dllUser32.NewProc("OpenClipboard")
	procCloseClipboard     = dllUser32.NewProc("CloseClipboard")
	procEmptyClipboard     = dllUser32.NewProc("EmptyClipboard")
	procSetClipboardData   = dllUser32.NewProc("SetClipboardData")
	procGlobalAlloc        = dllKernel32.NewProc("GlobalAlloc")
	procGlobalLock         = dllKernel32.NewProc("GlobalLock")
	procGlobalUnlock       = dllKernel32.NewProc("GlobalUnlock")
	procRtlMoveMemory      = dllKernel32.NewProc("RtlMoveMemory")
	procSetTimer           = dllUser32.NewProc("SetTimer")
	procKillTimer          = dllUser32.NewProc("KillTimer")
	procSetForegroundWin   = dllUser32.NewProc("SetForegroundWindow")
	procClientToScreen     = dllUser32.NewProc("ClientToScreen")
	procCreatePopupMenu    = dllUser32.NewProc("CreatePopupMenu")
	procAppendMenuW        = dllUser32.NewProc("AppendMenuW")
	procTrackPopupMenu     = dllUser32.NewProc("TrackPopupMenu")
	procDestroyMenu        = dllUser32.NewProc("DestroyMenu")
	procSystemParametersW  = dllUser32.NewProc("SystemParametersInfoW")

	procCreateSolidBrush   = dllGdi32.NewProc("CreateSolidBrush")
	procCreatePen          = dllGdi32.NewProc("CreatePen")
	procCreateFontIndirect = dllGdi32.NewProc("CreateFontIndirectW")
	procCreateCompatDC     = dllGdi32.NewProc("CreateCompatibleDC")
	procCreateCompatBmp    = dllGdi32.NewProc("CreateCompatibleBitmap")
	procSelectObject       = dllGdi32.NewProc("SelectObject")
	procDeleteObject       = dllGdi32.NewProc("DeleteObject")
	procDeleteDC           = dllGdi32.NewProc("DeleteDC")
	procBitBlt             = dllGdi32.NewProc("BitBlt")
	procStretchBlt         = dllGdi32.NewProc("StretchBlt")
	procSetStretchBltMode  = dllGdi32.NewProc("SetStretchBltMode")
	procSetBrushOrgEx      = dllGdi32.NewProc("SetBrushOrgEx")
	procCreateDIBSection   = dllGdi32.NewProc("CreateDIBSection")
	procSetBkMode          = dllGdi32.NewProc("SetBkMode")
	procSetBkColor         = dllGdi32.NewProc("SetBkColor")
	procSetTextColor       = dllGdi32.NewProc("SetTextColor")
	procRoundRect          = dllGdi32.NewProc("RoundRect")
	procEllipse            = dllGdi32.NewProc("Ellipse")
	procPolygon            = dllGdi32.NewProc("Polygon")
	procMoveToEx           = dllGdi32.NewProc("MoveToEx")
	procLineTo             = dllGdi32.NewProc("LineTo")
	procGetStockObject     = dllGdi32.NewProc("GetStockObject")
	procGetDeviceCaps      = dllGdi32.NewProc("GetDeviceCaps")

	procGetSaveFileNameW   = dllComdlg32.NewProc("GetSaveFileNameW")
	procGetOpenFileNameW   = dllComdlg32.NewProc("GetOpenFileNameW")
	procSHBrowseForFolderW = dllShell32.NewProc("SHBrowseForFolderW")
	procSHGetPathFromIDW   = dllShell32.NewProc("SHGetPathFromIDListW")
	procCoTaskMemFree      = dllOle32.NewProc("CoTaskMemFree")
	procShellExecuteW      = dllShell32.NewProc("ShellExecuteW")
)

const (
	wsOverlappedWindow = 0x00CF0000
	wsVisible          = 0x10000000
	wsChild            = 0x40000000
	wsClipChildren     = 0x02000000
	wsTabStop          = 0x00010000
	wsVScroll          = 0x00200000
	wsBorder           = 0x00800000
	wsPopup            = 0x80000000
	wsCaption          = 0x00C00000
	wsSysMenu          = 0x00080000
	wsExClientEdge     = 0x00000200
	wsExToolWindow     = 0x00000080

	esMultiline   = 0x0004
	esAutoVScroll = 0x0040
	esAutoHScroll = 0x0080
	esWantReturn  = 0x1000
	esPassword    = 0x0020
	esReadOnly    = 0x0800

	bsAutoCheckBox = 0x0003
	bsPushButton   = 0x0000
	bsDefPushBtn   = 0x0001

	bmGetCheck = 0x00F0
	bmSetCheck = 0x00F1
	bstChecked = 1

	swHide    = 0
	swShow    = 5
	swRestore = 9

	wmCreate         = 0x0001
	wmDestroy        = 0x0002
	wmSize           = 0x0005
	wmSetFocus       = 0x0007
	wmPaint          = 0x000F
	wmClose          = 0x0010
	wmEraseBkgnd     = 0x0014
	wmSetFont        = 0x0030
	wmGetMinMaxInfo  = 0x0024
	wmCommand        = 0x0111
	wmKeyDown        = 0x0100
	wmChar           = 0x0102
	wmTimer          = 0x0113
	wmCtlColorEdit   = 0x0133
	wmCtlColorBtn    = 0x0135
	wmCtlColorStatic = 0x0138
	wmMouseMove      = 0x0200
	wmLButtonDown    = 0x0201
	wmLButtonUp      = 0x0202
	wmRButtonUp      = 0x0205
	wmMouseWheel     = 0x020A
	wmMouseLeave     = 0x02A3
	wmApp            = 0x8000

	emSetMargins   = 0x00D3
	emSetSel       = 0x00B1
	emScrollCaret  = 0x00B7
	ecLeftMargin   = 1
	ecRightMargin  = 2
	emSetCueBanner = 0x1501

	gwlWndProc = -4
	gwlStyle   = -16

	swpFrameChanged = 0x0020
	swpNoZOrder     = 0x0004
	swpShowWindow   = 0x0040
	hwndTop         = 0

	monitorDefaultToNearest = 2

	csHRedraw = 0x0002
	csVRedraw = 0x0001

	idcArrow = 32512
	idcHand  = 32649
	idcIBeam = 32513

	imageIcon = 1
	lrDefaultColor = 0x00000000

	transparent      = 1
	srcCopy          = 0x00CC0020
	halftoneMode     = 4
	dibRGBColors     = 0
	biRGB            = 0
	psSolid     = 0
	nullBrush   = 5
	nullPen     = 8
	fwNormal    = 400
	fwSemiBold  = 600
	fwBold      = 700
	defaultCharset = 1
	clearTypeQuality = 5

	dtLeft        = 0x00000000
	dtCenter      = 0x00000001
	dtRight       = 0x00000002
	dtVCenter     = 0x00000004
	dtWordBreak   = 0x00000010
	dtSingleLine  = 0x00000020
	dtCalcRect    = 0x00000400
	dtNoPrefix    = 0x00000800
	dtEndEllipsis = 0x00008000

	vkReturn  = 0x0D
	vkEscape  = 0x1B
	vkShift   = 0x10
	vkControl = 0x11
	vkPrior   = 0x21
	vkNext    = 0x22
	vkEnd     = 0x23
	vkHome    = 0x24
	vkUp      = 0x26
	vkDown    = 0x28
	vkPlus   = 0xBB
	vkAdd    = 0x6B
	vkMinus  = 0xBD
	vkSub    = 0x6D
	vk0      = 0x30
	vkNum0   = 0x60
	vkA      = 0x41
	vkB      = 0x42
	vkK      = 0x4B
	vkN      = 0x4E
	vkW      = 0x57
	vkComma  = 0xBC
	vkF11    = 0x7A

	tmeLeave = 0x00000002

	mbOK          = 0x00000000
	mbYesNo       = 0x00000004
	mbIconInfo    = 0x00000040
	mbIconWarning = 0x00000030
	mbIconError   = 0x00000010
	idYes         = 6

	cfUnicodeText = 13
	gmemMoveable  = 0x0002

	mfString     = 0x00000000
	mfSeparator  = 0x00000800
	tpmRightBtn  = 0x0002
	tpmReturnCmd = 0x0100

	ofnOverwritePrompt = 0x00000002
	ofnNoChangeDir     = 0x00000008
	ofnPathMustExist   = 0x00000800

	bifReturnOnlyFSDirs = 0x00000001
	bifNewDialogStyle   = 0x00000040
	bifEditBox          = 0x00000010

	wmSetIcon = 0x0080
	iconSmall = 0
	iconBig   = 1

	logPixelSY = 90
	cwUseDefault = 0x80000000
)

type winPoint struct {
	X, Y int32
}

type winRect struct {
	Left, Top, Right, Bottom int32
}

func (r winRect) w() int32 { return r.Right - r.Left }
func (r winRect) h() int32 { return r.Bottom - r.Top }
func (r winRect) contains(x, y int32) bool {
	return x >= r.Left && x < r.Right && y >= r.Top && y < r.Bottom
}

type wndClassExW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type winMsg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      winPoint
}

type paintStruct struct {
	Hdc         uintptr
	FErase      int32
	RcPaint     winRect
	FRestore    int32
	FIncUpdate  int32
	RgbReserved [32]byte
}

type logFontW struct {
	Height         int32
	Width          int32
	Escapement     int32
	Orientation    int32
	Weight         int32
	Italic         byte
	Underline      byte
	StrikeOut      byte
	CharSet        byte
	OutPrecision   byte
	ClipPrecision  byte
	Quality        byte
	PitchAndFamily byte
	FaceName       [32]uint16
}

type trackMouseEvt struct {
	CbSize      uint32
	DwFlags     uint32
	HwndTrack   uintptr
	DwHoverTime uint32
}

type minMaxInfo struct {
	Reserved     winPoint
	MaxSize      winPoint
	MaxPosition  winPoint
	MinTrackSize winPoint
	MaxTrackSize winPoint
}

type openFileNameW struct {
	LStructSize       uint32
	HwndOwner         uintptr
	HInstance         uintptr
	LpstrFilter       *uint16
	LpstrCustomFilter *uint16
	NMaxCustFilter    uint32
	NFilterIndex      uint32
	LpstrFile         *uint16
	NMaxFile          uint32
	LpstrFileTitle    *uint16
	NMaxFileTitle     uint32
	LpstrInitialDir   *uint16
	LpstrTitle        *uint16
	Flags             uint32
	NFileOffset       uint16
	NFileExtension    uint16
	LpstrDefExt       *uint16
	LCustData         uintptr
	LpfnHook          uintptr
	LpTemplateName    *uint16
}

type browseInfoW struct {
	HwndOwner      uintptr
	PidlRoot       uintptr
	PszDisplayName *uint16
	LpszTitle      *uint16
	UlFlags        uint32
	Lpfn           uintptr
	LParam         uintptr
	IImage         int32
}

type bitmapInfoHeader struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

type bitmapInfo struct {
	Header bitmapInfoHeader
	Colors [1]uint32
}

type monitorInfo struct {
	CbSize    uint32
	RcMonitor winRect
	RcWork    winRect
	DwFlags   uint32
}

func u16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func u16Slice(s string) []uint16 {
	return utf16.Encode([]rune(s))
}

func rgb(r, g, b byte) uintptr {
	return uintptr(uint32(r) | uint32(g)<<8 | uint32(b)<<16)
}

func hiWord(v uintptr) int32 {
	return int32(int16((v >> 16) & 0xFFFF))
}

func loWord(v uintptr) int32 {
	return int32(int16(v & 0xFFFF))
}

func keyDown(vk int) bool {
	r, _, _ := procGetKeyState.Call(uintptr(vk))
	return int16(r) < 0
}

func getWindowText(hwnd uintptr) string {
	n, _, _ := procGetWindowTextLenW.Call(hwnd)
	if n == 0 {
		return ""
	}
	buf := make([]uint16, n+1)
	procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), n+1)
	return syscall.UTF16ToString(buf)
}

func setWindowText(hwnd uintptr, s string) {
	procSetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(u16(s))))
}

func copyToClipboard(hwnd uintptr, text string) {
	encoded := utf16.Encode([]rune(text + "\x00"))
	bytesLen := uintptr(len(encoded) * 2)
	ok, _, _ := procOpenClipboard.Call(hwnd)
	if ok == 0 {
		return
	}
	defer procCloseClipboard.Call()
	procEmptyClipboard.Call()
	hMem, _, _ := procGlobalAlloc.Call(gmemMoveable, bytesLen)
	if hMem == 0 {
		return
	}
	ptr, _, _ := procGlobalLock.Call(hMem)
	if ptr == 0 {
		return
	}
	procRtlMoveMemory.Call(ptr, uintptr(unsafe.Pointer(&encoded[0])), bytesLen)
	procGlobalUnlock.Call(hMem)
	procSetClipboardData.Call(cfUnicodeText, hMem)
}

func makeFont(face string, heightPx int32, weight int32) uintptr {
	var lf logFontW
	lf.Height = -heightPx
	lf.Weight = weight
	lf.CharSet = defaultCharset
	lf.Quality = clearTypeQuality
	name := utf16.Encode([]rune(face))
	if len(name) > 31 {
		name = name[:31]
	}
	copy(lf.FaceName[:], name)
	h, _, _ := procCreateFontIndirect.Call(uintptr(unsafe.Pointer(&lf)))
	return h
}

func fillSolid(hdc uintptr, rc winRect, color uintptr) {
	br, _, _ := procCreateSolidBrush.Call(color)
	procFillRect.Call(hdc, uintptr(unsafe.Pointer(&rc)), br)
	procDeleteObject.Call(br)
}

func drawRoundBox(hdc uintptr, rc winRect, radius int32, fillColor, borderColor uintptr) {
	br, _, _ := procCreateSolidBrush.Call(fillColor)
	var pen uintptr
	if borderColor == 0xFFFFFFFF {
		pen, _, _ = procGetStockObject.Call(nullPen)
	} else {
		pen, _, _ = procCreatePen.Call(psSolid, 1, borderColor)
	}
	oldBr, _, _ := procSelectObject.Call(hdc, br)
	oldPen, _, _ := procSelectObject.Call(hdc, pen)
	procRoundRect.Call(hdc, uintptr(rc.Left), uintptr(rc.Top), uintptr(rc.Right), uintptr(rc.Bottom), uintptr(radius), uintptr(radius))
	procSelectObject.Call(hdc, oldBr)
	procSelectObject.Call(hdc, oldPen)
	procDeleteObject.Call(br)
	if borderColor != 0xFFFFFFFF {
		procDeleteObject.Call(pen)
	}
}

func drawHLine(hdc uintptr, x1, x2, y int32, color uintptr) {
	pen, _, _ := procCreatePen.Call(psSolid, 1, color)
	old, _, _ := procSelectObject.Call(hdc, pen)
	procMoveToEx.Call(hdc, uintptr(x1), uintptr(y), 0)
	procLineTo.Call(hdc, uintptr(x2), uintptr(y))
	procSelectObject.Call(hdc, old)
	procDeleteObject.Call(pen)
}

func drawVLine(hdc uintptr, x, y1, y2 int32, color uintptr) {
	pen, _, _ := procCreatePen.Call(psSolid, 1, color)
	old, _, _ := procSelectObject.Call(hdc, pen)
	procMoveToEx.Call(hdc, uintptr(x), uintptr(y1), 0)
	procLineTo.Call(hdc, uintptr(x), uintptr(y2))
	procSelectObject.Call(hdc, old)
	procDeleteObject.Call(pen)
}

func drawDot(hdc uintptr, cx, cy, r int32, color uintptr) {
	br, _, _ := procCreateSolidBrush.Call(color)
	pen, _, _ := procGetStockObject.Call(nullPen)
	oldBr, _, _ := procSelectObject.Call(hdc, br)
	oldPen, _, _ := procSelectObject.Call(hdc, pen)
	procEllipse.Call(hdc, uintptr(cx-r), uintptr(cy-r), uintptr(cx+r), uintptr(cy+r))
	procSelectObject.Call(hdc, oldBr)
	procSelectObject.Call(hdc, oldPen)
	procDeleteObject.Call(br)
}

func drawVLogo(hdc uintptr, x, y, w, h int32, color uintptr) {
	pts := [7]winPoint{
		{x, y},
		{x + w*29/100, y},
		{x + w*50/100, y + h*64/100},
		{x + w*72/100, y},
		{x + w, y},
		{x + w*64/100, y + h},
		{x + w*36/100, y + h},
	}
	br, _, _ := procCreateSolidBrush.Call(color)
	pen, _, _ := procGetStockObject.Call(nullPen)
	oldBr, _, _ := procSelectObject.Call(hdc, br)
	oldPen, _, _ := procSelectObject.Call(hdc, pen)
	procPolygon.Call(hdc, uintptr(unsafe.Pointer(&pts[0])), uintptr(len(pts)))
	procSelectObject.Call(hdc, oldBr)
	procSelectObject.Call(hdc, oldPen)
	procDeleteObject.Call(br)
}

func drawStr(hdc uintptr, font uintptr, color uintptr, text string, rc winRect, flags uint32) {
	if text == "" {
		return
	}
	oldFont, _, _ := procSelectObject.Call(hdc, font)
	procSetBkMode.Call(hdc, transparent)
	procSetTextColor.Call(hdc, color)
	p := u16(text)
	procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(p)), ^uintptr(0), uintptr(unsafe.Pointer(&rc)), uintptr(flags|dtNoPrefix))
	procSelectObject.Call(hdc, oldFont)
}

func measureStrHeight(hdc uintptr, font uintptr, text string, width int32) int32 {
	if text == "" || width <= 0 {
		return 0
	}
	oldFont, _, _ := procSelectObject.Call(hdc, font)
	rc := winRect{0, 0, width, 0}
	p := u16(text)
	procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(p)), ^uintptr(0), uintptr(unsafe.Pointer(&rc)), uintptr(dtLeft|dtWordBreak|dtCalcRect|dtNoPrefix))
	procSelectObject.Call(hdc, oldFont)
	return rc.Bottom - rc.Top
}

func measureStrWidth(hdc uintptr, font uintptr, text string) int32 {
	if text == "" {
		return 0
	}
	oldFont, _, _ := procSelectObject.Call(hdc, font)
	rc := winRect{0, 0, 2000, 0}
	p := u16(text)
	procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(p)), ^uintptr(0), uintptr(unsafe.Pointer(&rc)), uintptr(dtLeft|dtSingleLine|dtCalcRect|dtNoPrefix))
	procSelectObject.Call(hdc, oldFont)
	return rc.Right - rc.Left
}

func showMsgBox(hwnd uintptr, title, text string, flags uint32) uintptr {
	r, _, _ := procMessageBoxW.Call(hwnd, uintptr(unsafe.Pointer(u16(text))), uintptr(unsafe.Pointer(u16(title))), uintptr(flags))
	return r
}

func saveFileDialog(hwnd uintptr, defaultName string, md bool) (string, bool) {
	buf := make([]uint16, 1024)
	def := utf16.Encode([]rune(defaultName))
	if len(def) > 1000 {
		def = def[:1000]
	}
	copy(buf, def)
	var filter string
	var defExt string
	if md {
		filter = "Markdown (*.md)\x00*.md\x00" + T("All files") + " (*.*)\x00*.*\x00\x00"
		defExt = "md"
	} else {
		filter = "JSON (*.json)\x00*.json\x00" + T("All files") + " (*.*)\x00*.*\x00\x00"
		defExt = "json"
	}
	filterBuf := utf16.Encode([]rune(filter))
	var ofn openFileNameW
	ofn.LStructSize = uint32(unsafe.Sizeof(ofn))
	ofn.HwndOwner = hwnd
	ofn.LpstrFilter = &filterBuf[0]
	ofn.NFilterIndex = 1
	ofn.LpstrFile = &buf[0]
	ofn.NMaxFile = uint32(len(buf))
	ofn.LpstrTitle = u16(T("Export session"))
	ofn.Flags = ofnOverwritePrompt | ofnNoChangeDir | ofnPathMustExist
	ofn.LpstrDefExt = u16(defExt)
	ok, _, _ := procGetSaveFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	if ok == 0 {
		return "", false
	}
	return syscall.UTF16ToString(buf), true
}

func openAttachFileDialog(hwnd uintptr, title string) (string, bool) {
	buf := make([]uint16, 1024)
	filter := "Images & Docs (*.png;*.jpg;*.jpeg;*.webp;*.gif;*.txt;*.md;*.go;*.json;*.py;*.js;*.csv;*.log)\x00*.png;*.jpg;*.jpeg;*.webp;*.gif;*.bmp;*.txt;*.md;*.go;*.json;*.py;*.js;*.csv;*.log;*.xml;*.yaml;*.yml;*.html;*.css\x00" + T("All files") + " (*.*)\x00*.*\x00\x00"
	filterBuf := utf16.Encode([]rune(filter))
	var ofn openFileNameW
	ofn.LStructSize = uint32(unsafe.Sizeof(ofn))
	ofn.HwndOwner = hwnd
	ofn.LpstrFilter = &filterBuf[0]
	ofn.NFilterIndex = 1
	ofn.LpstrFile = &buf[0]
	ofn.NMaxFile = uint32(len(buf))
	ofn.LpstrTitle = u16(title)
	ofn.Flags = ofnNoChangeDir | ofnPathMustExist
	ok, _, _ := procGetOpenFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	if ok == 0 {
		return "", false
	}
	return syscall.UTF16ToString(buf), true
}

func pickFolderDialog(hwnd uintptr, title string) (string, bool) {
	display := make([]uint16, 260)
	var bi browseInfoW
	bi.HwndOwner = hwnd
	bi.PszDisplayName = &display[0]
	bi.LpszTitle = u16(title)
	bi.UlFlags = bifReturnOnlyFSDirs | bifNewDialogStyle | bifEditBox
	pidl, _, _ := procSHBrowseForFolderW.Call(uintptr(unsafe.Pointer(&bi)))
	if pidl == 0 {
		return "", false
	}
	defer procCoTaskMemFree.Call(pidl)
	path := make([]uint16, 1024)
	ok, _, _ := procSHGetPathFromIDW.Call(pidl, uintptr(unsafe.Pointer(&path[0])))
	if ok == 0 {
		return "", false
	}
	return syscall.UTF16ToString(path), true
}

func openInExplorer(path string) {
	procShellExecuteW.Call(0, uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16(path))), 0, 0, swShow)
}
