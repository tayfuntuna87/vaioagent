//go:build linux

package main

import (
	"image"
	"image/color"
	"math"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

type linRect struct {
	L, T, R, B int
}

func (r linRect) W() int { return r.R - r.L }
func (r linRect) H() int { return r.B - r.T }
func (r linRect) contains(x, y int) bool {
	return x >= r.L && x < r.R && y >= r.T && y < r.B
}
func (r linRect) intersect(o linRect) linRect {
	res := linRect{
		L: maxInt(r.L, o.L),
		T: maxInt(r.T, o.T),
		R: minInt(r.R, o.R),
		B: minInt(r.B, o.B),
	}
	if res.R < res.L {
		res.R = res.L
	}
	if res.B < res.T {
		res.B = res.T
	}
	return res
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func lRGB(r, g, b uint8) color.RGBA { return color.RGBA{R: r, G: g, B: b, A: 255} }

var (
	lColBg        = lRGB(8, 7, 13)
	lColSide      = lRGB(17, 17, 25)
	lColInput     = lRGB(25, 25, 33)
	lColCard      = lRGB(33, 32, 45)
	lColHover     = lRGB(36, 33, 49)
	lColTabOn     = lRGB(19, 18, 28)
	lColLine      = lRGB(45, 44, 57)
	lColLineInput = lRGB(94, 91, 107)
	lColPurple    = lRGB(200, 164, 255)
	lColPurpleHi  = lRGB(213, 190, 255)
	lColPurpleInk = lRGB(16, 9, 27)
	lColText      = lRGB(246, 245, 252)
	lColDim       = lRGB(169, 167, 186)
	lColGreen     = lRGB(118, 239, 173)
	lColAmber     = lRGB(237, 189, 114)
	lColRed       = lRGB(255, 128, 144)
	lColUserBg    = lRGB(37, 34, 54)
	lColUserLine  = lRGB(60, 55, 84)
	lColBotBg     = lRGB(20, 19, 29)
	lColBotLine   = lRGB(43, 41, 56)
	lColCodeBg    = lRGB(35, 32, 50)
	lColCodeFg    = lRGB(216, 186, 255)
	lColPreBg     = lRGB(9, 9, 17)
	lColHeading   = lRGB(234, 219, 255)
	lColToastBg   = lRGB(54, 52, 67)
	lColSelBg     = lRGB(92, 68, 140)
	lColNone      = color.RGBA{}
)

var (
	otRegular *opentype.Font
	otBold    *opentype.Font
	otItalic  *opentype.Font
	otMono    *opentype.Font
)

func initOpenTypeFonts() {
	if otRegular != nil {
		return
	}
	otRegular, _ = opentype.Parse(goregular.TTF)
	otBold, _ = opentype.Parse(gobold.TTF)
	otItalic, _ = opentype.Parse(goitalic.TTF)
	otMono, _ = opentype.Parse(gomono.TTF)
}

type linFonts struct {
	body    font.Face
	small   font.Face
	bold    font.Face
	italic  font.Face
	title   font.Face
	logo    font.Face
	mono    font.Face
	heading font.Face
}

func makeOTFace(f *opentype.Font, px float64) font.Face {
	if f == nil {
		return nil
	}
	if px < 9 {
		px = 9
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{
		Size:    px,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return nil
	}
	return face
}

func buildLinFonts(scale func(int) int) linFonts {
	initOpenTypeFonts()
	return linFonts{
		body:    makeOTFace(otRegular, float64(scale(14))),
		small:   makeOTFace(otRegular, float64(scale(12))),
		bold:    makeOTFace(otBold, float64(scale(14))),
		italic:  makeOTFace(otItalic, float64(scale(14))),
		title:   makeOTFace(otBold, float64(scale(26))),
		logo:    makeOTFace(otBold, float64(scale(18))),
		mono:    makeOTFace(otMono, float64(scale(12))),
		heading: makeOTFace(otBold, float64(scale(16))),
	}
}

func (lf *linFonts) close() {
	for _, f := range []font.Face{lf.body, lf.small, lf.bold, lf.italic, lf.title, lf.logo, lf.mono, lf.heading} {
		if f != nil {
			_ = f.Close()
		}
	}
}

func faceLineHeight(f font.Face) int {
	if f == nil {
		return 16
	}
	h := f.Metrics().Height.Ceil()
	if h < 12 {
		h = 12
	}
	return h
}

func faceAscent(f font.Face) int {
	if f == nil {
		return 12
	}
	return f.Metrics().Ascent.Ceil()
}

func lMeasureWidth(f font.Face, s string) int {
	if f == nil || s == "" {
		return 0
	}
	return font.MeasureString(f, s).Ceil()
}

func lFillRect(img *image.RGBA, rc linRect, c color.RGBA) {
	if c.A == 0 {
		return
	}
	b := img.Bounds()
	x0 := maxInt(rc.L, b.Min.X)
	y0 := maxInt(rc.T, b.Min.Y)
	x1 := minInt(rc.R, b.Max.X)
	y1 := minInt(rc.B, b.Max.Y)
	if x0 >= x1 || y0 >= y1 {
		return
	}
	if c.A == 255 {
		for y := y0; y < y1; y++ {
			off := y*img.Stride + x0*4
			for x := x0; x < x1; x++ {
				img.Pix[off] = c.R
				img.Pix[off+1] = c.G
				img.Pix[off+2] = c.B
				img.Pix[off+3] = 255
				off += 4
			}
		}
		return
	}
	a := uint32(c.A)
	inv := 255 - a
	for y := y0; y < y1; y++ {
		off := y*img.Stride + x0*4
		for x := x0; x < x1; x++ {
			img.Pix[off] = uint8((uint32(c.R)*a + uint32(img.Pix[off])*inv) / 255)
			img.Pix[off+1] = uint8((uint32(c.G)*a + uint32(img.Pix[off+1])*inv) / 255)
			img.Pix[off+2] = uint8((uint32(c.B)*a + uint32(img.Pix[off+2])*inv) / 255)
			img.Pix[off+3] = 255
			off += 4
		}
	}
}

func lDrawHLine(img *image.RGBA, x1, x2, y int, c color.RGBA) {
	lFillRect(img, linRect{x1, y, x2, y + 1}, c)
}

func lDrawVLine(img *image.RGBA, x, y1, y2 int, c color.RGBA) {
	lFillRect(img, linRect{x, y1, x + 1, y2}, c)
}

func setPixBlend(img *image.RGBA, x, y int, c color.RGBA, alpha uint8) {
	b := img.Bounds()
	if x < b.Min.X || x >= b.Max.X || y < b.Min.Y || y >= b.Max.Y || alpha == 0 {
		return
	}
	off := y*img.Stride + x*4
	if alpha == 255 {
		img.Pix[off] = c.R
		img.Pix[off+1] = c.G
		img.Pix[off+2] = c.B
		img.Pix[off+3] = 255
		return
	}
	a := uint32(alpha)
	inv := 255 - a
	img.Pix[off] = uint8((uint32(c.R)*a + uint32(img.Pix[off])*inv) / 255)
	img.Pix[off+1] = uint8((uint32(c.G)*a + uint32(img.Pix[off+1])*inv) / 255)
	img.Pix[off+2] = uint8((uint32(c.B)*a + uint32(img.Pix[off+2])*inv) / 255)
	img.Pix[off+3] = 255
}

func lDrawRoundBox(img *image.RGBA, rc linRect, radius int, fill, border color.RGBA) {
	w, h := rc.W(), rc.H()
	if w <= 0 || h <= 0 {
		return
	}
	if radius < 0 {
		radius = 0
	}
	if radius > w/2 {
		radius = w / 2
	}
	if radius > h/2 {
		radius = h / 2
	}
	if radius <= 1 {
		if fill.A > 0 {
			lFillRect(img, rc, fill)
		}
		if border.A > 0 {
			lDrawHLine(img, rc.L, rc.R, rc.T, border)
			lDrawHLine(img, rc.L, rc.R, rc.B-1, border)
			lDrawVLine(img, rc.L, rc.T, rc.B, border)
			lDrawVLine(img, rc.R-1, rc.T, rc.B, border)
		}
		return
	}

	b := img.Bounds()
	x0 := maxInt(rc.L, b.Min.X)
	y0 := maxInt(rc.T, b.Min.Y)
	x1 := minInt(rc.R, b.Max.X)
	y1 := minInt(rc.B, b.Max.Y)
	if x0 >= x1 || y0 >= y1 {
		return
	}

	// Fast middle bands
	if fill.A > 0 {
		lFillRect(img, linRect{rc.L, rc.T + radius, rc.R, rc.B - radius}, fill)
		lFillRect(img, linRect{rc.L + radius, rc.T, rc.R - radius, rc.T + radius}, fill)
		lFillRect(img, linRect{rc.L + radius, rc.B - radius, rc.R - radius, rc.B}, fill)
	}
	if border.A > 0 {
		lDrawHLine(img, rc.L+radius, rc.R-radius, rc.T, border)
		lDrawHLine(img, rc.L+radius, rc.R-radius, rc.B-1, border)
		lDrawVLine(img, rc.L, rc.T+radius, rc.B-radius, border)
		lDrawVLine(img, rc.R-1, rc.T+radius, rc.B-radius, border)
	}

	// 4 rounded corners
	rf := float64(radius)
	drawCorner := func(cx, cy float64, bx0, by0, bx1, by1 int) {
		for y := maxInt(by0, y0); y < minInt(by1, y1); y++ {
			dy := (float64(y) + 0.5) - cy
			for x := maxInt(bx0, x0); x < minInt(bx1, x1); x++ {
				dx := (float64(x) + 0.5) - cx
				dist := math.Sqrt(dx*dx + dy*dy)
				if dist <= rf {
					if border.A > 0 && dist >= rf-1.15 {
						setPixBlend(img, x, y, border, border.A)
					} else if fill.A > 0 {
						setPixBlend(img, x, y, fill, fill.A)
					}
				} else if dist < rf+0.8 {
					a := uint8(float64(255) * (rf + 0.8 - dist) / 0.8)
					if border.A > 0 {
						setPixBlend(img, x, y, border, a)
					} else if fill.A > 0 {
						setPixBlend(img, x, y, fill, a)
					}
				}
			}
		}
	}
	drawCorner(float64(rc.L+radius), float64(rc.T+radius), rc.L, rc.T, rc.L+radius, rc.T+radius)
	drawCorner(float64(rc.R-radius), float64(rc.T+radius), rc.R-radius, rc.T, rc.R, rc.T+radius)
	drawCorner(float64(rc.L+radius), float64(rc.B-radius), rc.L, rc.B-radius, rc.L+radius, rc.B)
	drawCorner(float64(rc.R-radius), float64(rc.B-radius), rc.R-radius, rc.B-radius, rc.R, rc.B)
}

func lDrawDot(img *image.RGBA, cx, cy, r int, c color.RGBA) {
	rf := float64(r)
	for y := cy - r - 1; y <= cy+r+1; y++ {
		dy := float64(y - cy)
		for x := cx - r - 1; x <= cx+r+1; x++ {
			dx := float64(x - cx)
			d := math.Sqrt(dx*dx + dy*dy)
			if d <= rf {
				setPixBlend(img, x, y, c, 255)
			} else if d < rf+0.9 {
				setPixBlend(img, x, y, c, uint8(255*(rf+0.9-d)/0.9))
			}
		}
	}
}

func lDrawVLogo(img *image.RGBA, x, y, w, h int, c color.RGBA) {
	if w <= 0 || h <= 0 {
		return
	}
	// Polygon matching Vaio V: (0,0)-(29%,0)-(50%,64%)-(72%,0)-(100%,0)-(64%,100%)-(36%,100%)
	pts := [][2]float64{
		{float64(x), float64(y)},
		{float64(x) + float64(w)*0.29, float64(y)},
		{float64(x) + float64(w)*0.50, float64(y) + float64(h)*0.64},
		{float64(x) + float64(w)*0.72, float64(y)},
		{float64(x) + float64(w), float64(y)},
		{float64(x) + float64(w)*0.64, float64(y) + float64(h)},
		{float64(x) + float64(w)*0.36, float64(y) + float64(h)},
	}
	for py := y; py < y+h; py++ {
		fy := float64(py) + 0.5
		var xs []float64
		for i := 0; i < len(pts); i++ {
			p1 := pts[i]
			p2 := pts[(i+1)%len(pts)]
			if (p1[1] <= fy && p2[1] > fy) || (p2[1] <= fy && p1[1] > fy) {
				t := (fy - p1[1]) / (p2[1] - p1[1])
				xs = append(xs, p1[0]+t*(p2[0]-p1[0]))
			}
		}
		// Simple bubble sort (at most 4 intersections)
		for i := 0; i < len(xs); i++ {
			for j := i + 1; j < len(xs); j++ {
				if xs[j] < xs[i] {
					xs[i], xs[j] = xs[j], xs[i]
				}
			}
		}
		for i := 0; i+1 < len(xs); i += 2 {
			lDrawHLine(img, int(xs[i]), int(xs[i+1])+1, py, c)
		}
	}
}

func lDrawImageScaled(dst *image.RGBA, src image.Image, rc linRect) {
	if src == nil || rc.W() <= 0 || rc.H() <= 0 {
		return
	}
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	dw, dh := rc.W(), rc.H()
	db := dst.Bounds()
	x0 := maxInt(rc.L, db.Min.X)
	y0 := maxInt(rc.T, db.Min.Y)
	x1 := minInt(rc.R, db.Max.X)
	y1 := minInt(rc.B, db.Max.Y)
	for y := y0; y < y1; y++ {
		sy := sb.Min.Y + (y-rc.T)*sh/dh
		off := y*dst.Stride + x0*4
		for x := x0; x < x1; x++ {
			sx := sb.Min.X + (x-rc.L)*sw/dw
			r, g, bl, a := src.At(sx, sy).RGBA()
			if a > 0 {
				dst.Pix[off] = uint8(r >> 8)
				dst.Pix[off+1] = uint8(g >> 8)
				dst.Pix[off+2] = uint8(bl >> 8)
				dst.Pix[off+3] = 255
			}
			off += 4
		}
	}
}

type textAlign int

const (
	alignLeft textAlign = iota
	alignCenter
	alignRight
)

func truncateEllipsis(f font.Face, s string, maxW int) string {
	if maxW <= 0 || lMeasureWidth(f, s) <= maxW {
		return s
	}
	ell := "…"
	ew := lMeasureWidth(f, ell)
	if ew >= maxW {
		return ""
	}
	runes := []rune(s)
	lo, hi := 0, len(runes)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if lMeasureWidth(f, string(runes[:mid]))+ew <= maxW {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return string(runes[:lo]) + ell
}

func lDrawStr(img *image.RGBA, f font.Face, col color.RGBA, s string, rc linRect, align textAlign, ellipsis bool) {
	if f == nil || s == "" || rc.W() <= 0 || rc.H() <= 0 {
		return
	}
	if ellipsis {
		s = truncateEllipsis(f, s, rc.W())
	}
	tw := lMeasureWidth(f, s)
	x := rc.L
	switch align {
	case alignCenter:
		x = rc.L + (rc.W()-tw)/2
	case alignRight:
		x = rc.R - tw
	}
	lh := faceLineHeight(f)
	y := rc.T + (rc.H()-lh)/2 + faceAscent(f)

	clip := image.Rect(rc.L, rc.T, rc.R, rc.B).Intersect(img.Bounds())
	if clip.Empty() {
		return
	}
	sub := img.SubImage(clip).(*image.RGBA)
	d := &font.Drawer{
		Dst:  sub,
		Src:  image.NewUniform(col),
		Face: f,
		Dot:  fixed.P(x, y),
	}
	d.DrawString(s)
}

func lWrapPlain(f font.Face, s string, maxW int) []string {
	if maxW < 24 {
		maxW = 24
	}
	s = strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
	rawLines := strings.Split(s, "\n")
	var out []string
	for _, line := range rawLines {
		if line == "" {
			out = append(out, "")
			continue
		}
		if lMeasureWidth(f, line) <= maxW {
			out = append(out, line)
			continue
		}
		runes := []rune(line)
		start := 0
		for start < len(runes) {
			end := start + 1
			lastSpace := -1
			for end <= len(runes) {
				if runes[end-1] == ' ' {
					lastSpace = end - 1
				}
				if lMeasureWidth(f, string(runes[start:end])) > maxW {
					if lastSpace > start {
						end = lastSpace
					} else if end > start+1 {
						end--
					}
					break
				}
				end++
			}
			if end > len(runes) {
				end = len(runes)
			}
			out = append(out, strings.TrimRight(string(runes[start:end]), " "))
			start = end
			for start < len(runes) && runes[start] == ' ' && lastSpace == end {
				start++
			}
		}
	}
	return out
}

type chatSelPos struct {
	line int
	col  int
}

type chatSelRange struct {
	active bool
	a, b   chatSelPos
}

func (sr chatSelRange) ordered() (chatSelPos, chatSelPos) {
	if sr.a.line < sr.b.line || (sr.a.line == sr.b.line && sr.a.col <= sr.b.col) {
		return sr.a, sr.b
	}
	return sr.b, sr.a
}

func (sr chatSelRange) hasSelection() bool {
	return sr.active && (sr.a.line != sr.b.line || sr.a.col != sr.b.col)
}

type chatTextLine struct {
	x, y, w, h int
	runes      []rune
	face       font.Face
	msgIdx     int
}

func (ln *chatTextLine) colAtX(mx int) int {
	if len(ln.runes) == 0 || mx <= ln.x {
		return 0
	}
	rel := mx - ln.x
	for i := 1; i <= len(ln.runes); i++ {
		if lMeasureWidth(ln.face, string(ln.runes[:i])) >= rel {
			prev := lMeasureWidth(ln.face, string(ln.runes[:i-1]))
			cur := lMeasureWidth(ln.face, string(ln.runes[:i]))
			if rel-prev < cur-rel {
				return i - 1
			}
			return i
		}
	}
	return len(ln.runes)
}

func lineSelectionCols(lineIdx, nRunes int, sel chatSelRange) (int, int) {
	if !sel.hasSelection() {
		return 0, 0
	}
	s, e := sel.ordered()
	if lineIdx < s.line || lineIdx > e.line {
		return 0, 0
	}
	c0 := 0
	c1 := nRunes
	if lineIdx == s.line {
		c0 = minInt(maxInt(s.col, 0), nRunes)
	}
	if lineIdx == e.line {
		c1 = minInt(maxInt(e.col, 0), nRunes)
	}
	if c1 <= c0 {
		return 0, 0
	}
	return c0, c1
}

func lDrawWrappedSel(img *image.RGBA, f font.Face, col color.RGBA, s string, rc linRect, clip linRect, msgIdx int, sel chatSelRange, outLines *[]chatTextLine) int {
	lines := lWrapPlain(f, s, rc.W())
	lh := faceLineHeight(f) + 3
	asc := faceAscent(f)
	effClip := image.Rect(clip.L, clip.T, clip.R, clip.B).Intersect(img.Bounds())
	var sub *image.RGBA
	if !effClip.Empty() {
		sub = img.SubImage(effClip).(*image.RGBA)
	}
	y := rc.T
	for _, ln := range lines {
		rn := []rune(ln)
		lineIdx := -1
		if outLines != nil {
			lineIdx = len(*outLines)
			*outLines = append(*outLines, chatTextLine{
				x: rc.L, y: y, w: rc.W(), h: lh,
				runes: rn, face: f, msgIdx: msgIdx,
			})
		}
		if sub != nil && y+lh >= clip.T && y <= clip.B {
			if lineIdx >= 0 {
				c0, c1 := lineSelectionCols(lineIdx, len(rn), sel)
				if c1 > c0 {
					sx1 := rc.L + lMeasureWidth(f, string(rn[:c0]))
					sx2 := rc.L + lMeasureWidth(f, string(rn[:c1]))
					lFillRect(img, linRect{sx1, y, sx2, y + lh}.intersect(clip), lColSelBg)
				}
			}
			d := &font.Drawer{
				Dst:  sub,
				Src:  image.NewUniform(col),
				Face: f,
				Dot:  fixed.P(rc.L, y+asc),
			}
			d.DrawString(ln)
		}
		y += lh
	}
	return len(lines) * lh
}

func lDrawWrapped(img *image.RGBA, f font.Face, col color.RGBA, s string, rc linRect, clip linRect) int {
	return lDrawWrappedSel(img, f, col, s, rc, clip, -1, chatSelRange{}, nil)
}

// Styled markdown block rendering for Vaio replies
type mdVisualLine struct {
	spans  []mdSpan
	isCode bool
	height int
}

func layoutMarkdown(fonts *linFonts, src string, maxW int) ([]mdVisualLine, int) {
	if maxW < 60 {
		maxW = 60
	}
	spans := parseMarkdown(src)
	var lines []mdVisualLine
	cur := mdVisualLine{}
	curX := 0

	faceFor := func(st mdStyle) font.Face {
		switch st {
		case mdBold, mdBoldItalic:
			return fonts.bold
		case mdItalic:
			return fonts.italic
		case mdCode, mdCodeBlock:
			return fonts.mono
		case mdHeading:
			return fonts.heading
		default:
			return fonts.body
		}
	}

	flush := func() {
		h := faceLineHeight(fonts.body) + 4
		for _, sp := range cur.spans {
			fh := faceLineHeight(faceFor(sp.Style)) + 4
			if fh > h {
				h = fh
			}
			if sp.Style == mdCodeBlock {
				cur.isCode = true
			}
		}
		cur.height = h
		lines = append(lines, cur)
		cur = mdVisualLine{}
		curX = 0
	}

	for _, sp := range spans {
		f := faceFor(sp.Style)
		txt := strings.ReplaceAll(sp.Text, "\r\n", "\n")
		parts := strings.Split(txt, "\n")
		for pi, part := range parts {
			if pi > 0 {
				flush()
			}
			if part == "" {
				continue
			}
			padX := 0
			if sp.Style == mdCode {
				padX = 8
			}
			// Split by words if needed
			words := splitKeepSpaces(part)
			for _, wd := range words {
				w := lMeasureWidth(f, wd) + padX
				if curX > 0 && curX+w > maxW {
					flush()
					wd = strings.TrimLeft(wd, " ")
					if wd == "" {
						continue
					}
					w = lMeasureWidth(f, wd) + padX
				}
				if w > maxW {
					// Character-wrap long unbroken tokens (URLs, paths, code)
					runes := []rune(wd)
					for len(runes) > 0 {
						take := 1
						for take < len(runes) && lMeasureWidth(f, string(runes[:take+1]))+padX <= maxW-curX {
							take++
						}
						chunk := string(runes[:take])
						cur.spans = append(cur.spans, mdSpan{Text: chunk, Style: sp.Style})
						curX += lMeasureWidth(f, chunk) + padX
						runes = runes[take:]
						if len(runes) > 0 {
							flush()
						}
					}
					continue
				}
				cur.spans = append(cur.spans, mdSpan{Text: wd, Style: sp.Style})
				curX += w
			}
		}
	}
	if len(cur.spans) > 0 || len(lines) == 0 {
		flush()
	}
	totalH := 0
	for _, ln := range lines {
		totalH += ln.height
	}
	return lines, totalH
}

func splitKeepSpaces(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == ' ' {
			if i > start {
				out = append(out, s[start:i])
			}
			out = append(out, " ")
			start = i + 1
		}
	}
	if start < len(s) {
		out = append(out, s[start:])
	}
	return out
}

func drawMarkdownLinesSel(img *image.RGBA, fonts *linFonts, lines []mdVisualLine, x, y, maxW int, clip linRect, isErr bool, msgIdx int, sel chatSelRange, outLines *[]chatTextLine) {
	effClip := image.Rect(clip.L, clip.T, clip.R, clip.B).Intersect(img.Bounds())
	var sub *image.RGBA
	if !effClip.Empty() {
		sub = img.SubImage(effClip).(*image.RGBA)
	}
	curY := y
	for _, ln := range lines {
		var plainBuf strings.Builder
		for _, sp := range ln.spans {
			plainBuf.WriteString(sp.Text)
		}
		rn := []rune(plainBuf.String())
		lineIdx := -1
		if outLines != nil {
			lineIdx = len(*outLines)
			fRef := fonts.body
			if ln.isCode {
				fRef = fonts.mono
			}
			*outLines = append(*outLines, chatTextLine{
				x: x, y: curY, w: maxW, h: ln.height,
				runes: rn, face: fRef, msgIdx: msgIdx,
			})
		}
		if sub != nil && curY+ln.height >= clip.T && curY <= clip.B {
			if ln.isCode {
				codeRC := linRect{x - 4, curY - 1, x + maxW + 4, curY + ln.height + 1}.intersect(clip)
				lFillRect(img, codeRC, lColPreBg)
			}
			c0, c1 := 0, 0
			if lineIdx >= 0 {
				c0, c1 = lineSelectionCols(lineIdx, len(rn), sel)
			}
			curX := x
			runePos := 0
			for _, sp := range ln.spans {
				f := fonts.body
				col := lColText
				if isErr {
					col = lColRed
				} else {
					switch sp.Style {
					case mdBold, mdBoldItalic:
						f = fonts.bold
					case mdItalic:
						f = fonts.italic
					case mdHeading:
						f = fonts.heading
						col = lColHeading
					case mdCode:
						f = fonts.mono
						col = lColCodeFg
					case mdCodeBlock:
						f = fonts.mono
						col = lRGB(230, 227, 245)
					case mdQuote:
						col = lColDim
					}
				}
				spRunes := []rune(sp.Text)
				tw := lMeasureWidth(f, sp.Text)
				if sp.Style == mdCode {
					pill := linRect{curX, curY + 1, curX + tw + 8, curY + ln.height - 2}.intersect(clip)
					lDrawRoundBox(img, pill, 4, lColCodeBg, lColNone)
					curX += 4
				}
				// Highlight selected portion of this span
				if c1 > c0 {
					a := maxInt(c0, runePos) - runePos
					b := minInt(c1, runePos+len(spRunes)) - runePos
					if b > a {
						sx1 := curX + lMeasureWidth(f, string(spRunes[:a]))
						sx2 := curX + lMeasureWidth(f, string(spRunes[:b]))
						lFillRect(img, linRect{sx1, curY, sx2, curY + ln.height}.intersect(clip), lColSelBg)
					}
				}
				d := &font.Drawer{
					Dst:  sub,
					Src:  image.NewUniform(col),
					Face: f,
					Dot:  fixed.P(curX, curY+faceAscent(f)+1),
				}
				d.DrawString(sp.Text)
				curX += tw
				if sp.Style == mdCode {
					curX += 4
				}
				runePos += len(spRunes)
			}
		}
		curY += ln.height
	}
}

func drawMarkdownLines(img *image.RGBA, fonts *linFonts, lines []mdVisualLine, x, y, maxW int, clip linRect, isErr bool) {
	drawMarkdownLinesSel(img, fonts, lines, x, y, maxW, clip, isErr, -1, chatSelRange{}, nil)
}

// ---------- In-app UTF-8 TextEdit Widget ----------

type linTextEdit struct {
	text        []rune
	cursor      int
	selAnchor   int // -1 if no selection
	multiline   bool
	password    bool
	placeholder string
	rc          linRect
	scrollY     int
	scrollX     int
	lastFace    font.Face
	lastCaretRC linRect
}

type editVisLine struct {
	start int
	end   int
}

func (e *linTextEdit) wrapVisualLines(f font.Face, maxW int) []editVisLine {
	disp := e.displayRunes()
	if maxW < 24 {
		maxW = 24
	}
	var out []editVisLine
	pStart := 0
	for i := 0; i <= len(disp); i++ {
		if i < len(disp) && disp[i] != '\n' {
			continue
		}
		// Wrap paragraph disp[pStart:i] to fit maxW
		if i == pStart || f == nil {
			out = append(out, editVisLine{pStart, i})
		} else {
			cur := pStart
			for cur < i {
				if lMeasureWidth(f, string(disp[cur:i])) <= maxW {
					out = append(out, editVisLine{cur, i})
					break
				}
				end := cur + 1
				lastSpace := -1
				for end <= i {
					if disp[end-1] == ' ' {
						lastSpace = end - 1
					}
					if lMeasureWidth(f, string(disp[cur:end])) > maxW {
						if lastSpace >= cur {
							end = lastSpace + 1
						} else if end > cur+1 {
							end--
						}
						break
					}
					end++
				}
				if end <= cur {
					end = cur + 1
				}
				if end > i {
					end = i
				}
				out = append(out, editVisLine{cur, end})
				cur = end
			}
		}
		pStart = i + 1
	}
	if len(out) == 0 {
		out = append(out, editVisLine{0, 0})
	}
	return out
}

func (e *linTextEdit) cursorVisualLine(lns []editVisLine) int {
	for i, ls := range lns {
		if e.cursor >= ls.start && e.cursor < ls.end {
			return i
		}
		if e.cursor == ls.end {
			if i == len(lns)-1 || lns[i+1].start > ls.end {
				return i
			}
		}
	}
	return len(lns) - 1
}

func newLinTextEdit(text string, multiline, password bool, placeholder string) *linTextEdit {
	r := []rune(text)
	return &linTextEdit{
		text:        r,
		cursor:      len(r),
		selAnchor:   -1,
		multiline:   multiline,
		password:    password,
		placeholder: placeholder,
	}
}

func (e *linTextEdit) String() string { return string(e.text) }

func (e *linTextEdit) SetText(s string) {
	e.text = []rune(s)
	e.cursor = len(e.text)
	e.selAnchor = -1
	e.scrollX = 0
	e.scrollY = 0
}

func (e *linTextEdit) hasSel() bool {
	return e.selAnchor >= 0 && e.selAnchor != e.cursor
}

func (e *linTextEdit) selRange() (int, int) {
	if !e.hasSel() {
		return e.cursor, e.cursor
	}
	if e.selAnchor < e.cursor {
		return e.selAnchor, e.cursor
	}
	return e.cursor, e.selAnchor
}

func (e *linTextEdit) selectedText() string {
	a, b := e.selRange()
	if a == b {
		return ""
	}
	return string(e.text[a:b])
}

func (e *linTextEdit) deleteSelection() bool {
	if !e.hasSel() {
		return false
	}
	a, b := e.selRange()
	e.text = append(e.text[:a], e.text[b:]...)
	e.cursor = a
	e.selAnchor = -1
	return true
}

func (e *linTextEdit) insertString(s string) {
	if !e.multiline {
		s = strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", " "), "\n", " ")
	} else {
		s = strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
	}
	e.deleteSelection()
	ins := []rune(s)
	out := make([]rune, 0, len(e.text)+len(ins))
	out = append(out, e.text[:e.cursor]...)
	out = append(out, ins...)
	out = append(out, e.text[e.cursor:]...)
	e.text = out
	e.cursor += len(ins)
}

func (e *linTextEdit) handleKey(ev xEvent, clipSet func(string), clipReq func()) (changed bool, submitted bool) {
	ctrl := (ev.State & xModControl) != 0
	shift := (ev.State & xModShift) != 0

	if ctrl {
		switch ev.Keysym {
		case 'a', 'A':
			e.selAnchor = 0
			e.cursor = len(e.text)
			return false, false
		case 'c', 'C':
			if s := e.selectedText(); s != "" && !e.password {
				clipSet(s)
			}
			return false, false
		case 'x', 'X':
			if s := e.selectedText(); s != "" && !e.password {
				clipSet(s)
				e.deleteSelection()
				return true, false
			}
			return false, false
		case 'v', 'V':
			clipReq()
			return false, false
		}
		return false, false
	}

	moveCursor := func(next int) {
		if next < 0 {
			next = 0
		}
		if next > len(e.text) {
			next = len(e.text)
		}
		if shift {
			if e.selAnchor < 0 {
				e.selAnchor = e.cursor
			}
		} else {
			e.selAnchor = -1
		}
		e.cursor = next
	}

	switch ev.Keysym {
	case xkReturn, xkKPEnter:
		if e.multiline && shift {
			e.insertString("\n")
			return true, false
		}
		return false, true
	case xkBackSpace:
		if e.deleteSelection() {
			return true, false
		}
		if e.cursor > 0 {
			e.text = append(e.text[:e.cursor-1], e.text[e.cursor:]...)
			e.cursor--
			return true, false
		}
		return false, false
	case xkDelete:
		if e.deleteSelection() {
			return true, false
		}
		if e.cursor < len(e.text) {
			e.text = append(e.text[:e.cursor], e.text[e.cursor+1:]...)
			return true, false
		}
		return false, false
	case xkLeft:
		moveCursor(e.cursor - 1)
		return false, false
	case xkRight:
		moveCursor(e.cursor + 1)
		return false, false
	case xkHome:
		if e.multiline && e.lastFace != nil {
			lns := e.wrapVisualLines(e.lastFace, maxInt(24, e.rc.W()-16))
			li := e.cursorVisualLine(lns)
			moveCursor(lns[li].start)
			return false, false
		}
		i := e.cursor
		for i > 0 && e.text[i-1] != '\n' {
			i--
		}
		moveCursor(i)
		return false, false
	case xkEnd:
		if e.multiline && e.lastFace != nil {
			lns := e.wrapVisualLines(e.lastFace, maxInt(24, e.rc.W()-16))
			li := e.cursorVisualLine(lns)
			moveCursor(lns[li].end)
			return false, false
		}
		i := e.cursor
		for i < len(e.text) && e.text[i] != '\n' {
			i++
		}
		moveCursor(i)
		return false, false
	case xkUp:
		if e.multiline {
			lns := e.wrapVisualLines(e.lastFace, maxInt(24, e.rc.W()-16))
			li := e.cursorVisualLine(lns)
			if li > 0 {
				col := e.cursor - lns[li].start
				target := lns[li-1].start + col
				if target > lns[li-1].end {
					target = lns[li-1].end
				}
				moveCursor(target)
			} else {
				moveCursor(0)
			}
		}
		return false, false
	case xkDown:
		if e.multiline {
			lns := e.wrapVisualLines(e.lastFace, maxInt(24, e.rc.W()-16))
			li := e.cursorVisualLine(lns)
			if li+1 < len(lns) {
				col := e.cursor - lns[li].start
				target := lns[li+1].start + col
				if target > lns[li+1].end {
					target = lns[li+1].end
				}
				moveCursor(target)
			} else {
				moveCursor(len(e.text))
			}
		}
		return false, false
	}

	if ev.Rune >= 0x20 {
		e.insertString(string(ev.Rune))
		return true, false
	}
	return false, false
}

func (e *linTextEdit) displayRunes() []rune {
	if !e.password {
		return e.text
	}
	out := make([]rune, len(e.text))
	for i := range out {
		out[i] = '•'
	}
	return out
}

func (e *linTextEdit) clickAt(f font.Face, mx, my int) {
	e.selAnchor = -1
	if len(e.text) == 0 {
		e.cursor = 0
		return
	}
	disp := e.displayRunes()
	if !e.multiline {
		relX := mx - (e.rc.L + 8) + e.scrollX
		best := len(disp)
		for i := 0; i <= len(disp); i++ {
			w := lMeasureWidth(f, string(disp[:i]))
			if w >= relX {
				best = i
				break
			}
		}
		e.cursor = best
		return
	}
	lh := faceLineHeight(f) + 3
	lns := e.wrapVisualLines(f, maxInt(24, e.rc.W()-16))
	lineIdx := (my - (e.rc.T + 4) + e.scrollY) / lh
	if lineIdx < 0 {
		lineIdx = 0
	}
	if lineIdx >= len(lns) {
		lineIdx = len(lns) - 1
	}
	ls := lns[lineIdx]
	relX := mx - (e.rc.L + 8)
	best := ls.end
	for k := ls.start; k <= ls.end; k++ {
		if lMeasureWidth(f, string(disp[ls.start:k])) >= relX {
			best = k
			break
		}
	}
	e.cursor = best
}

func (e *linTextEdit) draw(img *image.RGBA, f font.Face, focused bool, caretOn bool, drawBox bool) {
	e.lastFace = f
	if drawBox {
		border := lColLine
		if focused {
			border = lColPurple
		}
		lDrawRoundBox(img, e.rc, 7, lColInput, border)
	} else {
		lFillRect(img, e.rc, lColInput)
	}
	inner := linRect{e.rc.L + 8, e.rc.T + 4, e.rc.R - 8, e.rc.B - 4}
	if inner.W() <= 4 || inner.H() <= 4 {
		return
	}
	clip := image.Rect(inner.L, inner.T, inner.R, inner.B).Intersect(img.Bounds())
	if clip.Empty() {
		return
	}
	disp := e.displayRunes()
	if len(disp) == 0 && e.placeholder != "" {
		lDrawStr(img, f, lColDim, e.placeholder, linRect{inner.L, inner.T, inner.R, inner.T + faceLineHeight(f) + 4}, alignLeft, true)
	}

	sub := img.SubImage(clip).(*image.RGBA)
	lh := faceLineHeight(f) + 3
	asc := faceAscent(f)
	selA, selB := e.selRange()

	if !e.multiline {
		// Keep cursor visible horizontally
		cx := lMeasureWidth(f, string(disp[:e.cursor]))
		if cx-e.scrollX > inner.W()-6 {
			e.scrollX = cx - inner.W() + 12
		}
		if cx-e.scrollX < 0 {
			e.scrollX = maxInt(0, cx-12)
		}
		baseY := inner.T + (inner.H()-lh)/2
		if selA < selB {
			sx1 := inner.L + lMeasureWidth(f, string(disp[:selA])) - e.scrollX
			sx2 := inner.L + lMeasureWidth(f, string(disp[:selB])) - e.scrollX
			lFillRect(img, linRect{sx1, baseY, sx2, baseY + lh}.intersect(inner), lColSelBg)
		}
		if len(disp) > 0 {
			d := &font.Drawer{Dst: sub, Src: image.NewUniform(lColText), Face: f, Dot: fixed.P(inner.L-e.scrollX, baseY+asc+1)}
			d.DrawString(string(disp))
		}
		caretX := inner.L + cx - e.scrollX
		e.lastCaretRC = linRect{caretX - 1, baseY, caretX + 3, baseY + lh}.intersect(inner)
		if focused && caretOn {
			lFillRect(img, linRect{caretX, baseY + 1, caretX + 2, baseY + lh - 1}.intersect(inner), lColPurple)
		}
		return
	}

	// Multiline word-wrapped rendering
	lns := e.wrapVisualLines(f, inner.W())
	curLine := e.cursorVisualLine(lns)
	cy := curLine * lh
	if cy-e.scrollY > inner.H()-lh {
		e.scrollY = cy - inner.H() + lh
	}
	if cy-e.scrollY < 0 {
		e.scrollY = cy
	}

	for i, ls := range lns {
		ly := inner.T + i*lh - e.scrollY
		if ly+lh < inner.T || ly > inner.B {
			continue
		}
		if selA < selB && selB > ls.start && selA < ls.end {
			a := maxInt(selA, ls.start)
			b := minInt(selB, ls.end)
			sx1 := inner.L + lMeasureWidth(f, string(disp[ls.start:a]))
			sx2 := inner.L + lMeasureWidth(f, string(disp[ls.start:b]))
			lFillRect(img, linRect{sx1, ly, sx2, ly + lh}.intersect(inner), lColSelBg)
		}
		if ls.end > ls.start {
			d := &font.Drawer{Dst: sub, Src: image.NewUniform(lColText), Face: f, Dot: fixed.P(inner.L, ly+asc+1)}
			d.DrawString(string(disp[ls.start:ls.end]))
		}
		if i == curLine {
			cx := inner.L + lMeasureWidth(f, string(disp[ls.start:e.cursor]))
			e.lastCaretRC = linRect{cx - 1, ly, cx + 3, ly + lh}.intersect(inner)
			if focused && caretOn {
				lFillRect(img, linRect{cx, ly + 1, cx + 2, ly + lh - 1}.intersect(inner), lColPurple)
			}
		}
	}
}
