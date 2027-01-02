//go:build windows

package main

import (
	"syscall"
	"unicode/utf16"
	"unsafe"
)

const (
	emSetBkgndColor = 0x0443
	emSetCharFormat = 0x0444
	emReplaceSel    = 0x00C2
	emExSetSel      = 0x0437
	emAutoURLDetect = 0x045B
	emSetEventMask  = 0x0445
	emGetTextRange  = 0x044B
	enmLink         = 0x04000000
	enLink          = 0x070B
	wmNotify        = 0x004E
	scfSelection    = 0x0001
	scfAll          = 0x0004

	cfmBold      = 0x00000001
	cfmItalic    = 0x00000002
	cfmBackColor = 0x04000000
	cfmColor     = 0x40000000
	cfmFace      = 0x20000000
	cfmSize      = 0x80000000
	cfmCharSet   = 0x08000000

	cfeBold   = 0x0001
	cfeItalic = 0x0002
)

// Exact 32-bit Windows CHARFORMAT2W layout (116 bytes on GOARCH=386).
type charFormat2W struct {
	CbSize          uint32
	DwMask          uint32
	DwEffects       uint32
	YHeight         int32
	YOffset         int32
	CrTextColor     uint32
	BCharSet        byte
	BPitchAndFamily byte
	SzFaceName      [32]uint16
	WWeight         uint16
	SSpacing        int16
	CrBackColor     uint32
	Lcid            uint32
	DwReserved      uint32
	SStyle          int16
	WKerning        uint16
	BUnderlineType  byte
	BAnimation      byte
	BRevAuthor      byte
	BUnderlineColor byte
}

var (
	richEditLoaded bool
	richEditClass  = "EDIT"
	procLoadLibW   = dllKernel32.NewProc("LoadLibraryW")
)

func ensureRichEdit() string {
	if richEditLoaded {
		return richEditClass
	}
	richEditLoaded = true
	if h, _, _ := procLoadLibW.Call(uintptr(unsafe.Pointer(u16("msftedit.dll")))); h != 0 {
		richEditClass = "RICHEDIT50W"
		return richEditClass
	}
	if h, _, _ := procLoadLibW.Call(uintptr(unsafe.Pointer(u16("riched20.dll")))); h != 0 {
		richEditClass = "RichEdit20W"
		return richEditClass
	}
	richEditClass = "EDIT"
	return richEditClass
}

func makeCF(face string, heightTwips int32, color uintptr, bgColor uintptr, hasBG bool, bold, italic bool) charFormat2W {
	var cf charFormat2W
	cf.CbSize = uint32(unsafe.Sizeof(cf))
	cf.DwMask = cfmFace | cfmSize | cfmColor | cfmCharSet | cfmBold | cfmItalic
	cf.YHeight = heightTwips
	cf.CrTextColor = uint32(color)
	cf.BCharSet = defaultCharset
	if bold {
		cf.DwEffects |= cfeBold
	}
	if italic {
		cf.DwEffects |= cfeItalic
	}
	if hasBG {
		cf.DwMask |= cfmBackColor
		cf.CrBackColor = uint32(bgColor)
	}
	name := utf16.Encode([]rune(face))
	if len(name) > 31 {
		name = name[:31]
	}
	copy(cf.SzFaceName[:], name)
	return cf
}

func setRichMarkdown(hwnd uintptr, src string, zoom int, isErr bool) string {
	spans := parseMarkdown(src)
	plain := markdownPlainText(spans)

	if richEditClass == "EDIT" {
		setWindowText(hwnd, toCRLF(plain))
		return plain
	}

	// Base font height in twips (1pt = 20 twips). ~10.5pt at 100% zoom matches Segoe UI 15px cleanly.
	baseTwips := int32((210*zoom + 50) / 100)
	if baseTwips < 150 {
		baseTwips = 150
	}
	codeTwips := int32((190*zoom + 50) / 100)
	headTwips := int32((255*zoom + 50) / 100)

	normalCol := colText
	if isErr {
		normalCol = colRed
	}
	colCodeFG := rgb(220, 198, 255)
	colCodeBG := rgb(28, 25, 43)
	colBlockBG := rgb(20, 19, 32)
	colHeadFG := rgb(232, 214, 255)
	colItalicFG := rgb(228, 224, 245)

	procSendMessageW.Call(hwnd, emSetBkgndColor, 0, colBg)

	// Clear existing content cleanly.
	procSendMessageW.Call(hwnd, emSetSel, 0, ^uintptr(0))
	procSendMessageW.Call(hwnd, emReplaceSel, 0, uintptr(unsafe.Pointer(u16(""))))

	// Apply default format across entire control.
	defCF := makeCF("Segoe UI", baseTwips, normalCol, colBg, false, false, false)
	procSendMessageW.Call(hwnd, emSetCharFormat, scfAll, uintptr(unsafe.Pointer(&defCF)))

	// Disable read-only momentarily? Not needed for EM_REPLACESEL if wParam=0 on RichEdit?
	// Actually RichEdit allows EM_REPLACESEL only when not ES_READONLY on some Win7 builds, so toggle safely via EM_SETREADONLY (0x00CF).
	const emSetReadOnly = 0x00CF
	procSendMessageW.Call(hwnd, emSetReadOnly, 0, 0)

	for _, sp := range spans {
		var cf charFormat2W
		switch sp.Style {
		case mdBold:
			cf = makeCF("Segoe UI", baseTwips, rgb(255, 255, 255), colBg, false, true, false)
		case mdItalic:
			cf = makeCF("Segoe UI", baseTwips, colItalicFG, colBg, false, false, true)
		case mdBoldItalic:
			cf = makeCF("Segoe UI", baseTwips, rgb(255, 255, 255), colBg, false, true, true)
		case mdCode:
			cf = makeCF("Consolas", codeTwips, colCodeFG, colCodeBG, true, false, false)
		case mdCodeBlock:
			cf = makeCF("Consolas", codeTwips, colCodeFG, colBlockBG, true, false, false)
		case mdHeading:
			cf = makeCF("Segoe UI", headTwips, colHeadFG, colBg, false, true, false)
		case mdQuote:
			cf = makeCF("Segoe UI", baseTwips, colItalicFG, colBg, false, false, true)
		default:
			cf = defCF
		}
		procSendMessageW.Call(hwnd, emSetCharFormat, scfSelection, uintptr(unsafe.Pointer(&cf)))
		procSendMessageW.Call(hwnd, emReplaceSel, 0, uintptr(unsafe.Pointer(u16(sp.Text))))
	}

	procSendMessageW.Call(hwnd, emSetReadOnly, 1, 0)
	procSendMessageW.Call(hwnd, emSetSel, 0, 0)
	return plain
}

type charRange struct {
	CpMin int32
	CpMax int32
}

type nmHdr struct {
	HwndFrom uintptr
	IDFrom   uintptr
	Code     uint32
}

type enLinkMsg struct {
	Nmhdr  nmHdr
	Msg    uint32
	WParam uintptr
	LParam uintptr
	Chrg   charRange
}

type textRangeW struct {
	Chrg      charRange
	LpstrText *uint16
}

func readRichTextRange(hwnd uintptr, cpMin, cpMax int32) string {
	if cpMax <= cpMin || cpMax-cpMin > 2048 {
		return ""
	}
	buf := make([]uint16, cpMax-cpMin+2)
	tr := textRangeW{
		Chrg:      charRange{CpMin: cpMin, CpMax: cpMax},
		LpstrText: &buf[0],
	}
	procSendMessageW.Call(hwnd, emGetTextRange, 0, uintptr(unsafe.Pointer(&tr)))
	return syscall.UTF16ToString(buf)
}

// Keep unused syscall import guarded if needed in future edits.
var _ = syscall.NewLazyDLL
