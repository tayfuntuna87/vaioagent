//go:build linux

package main

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Pure-Go X11 wire protocol client (CGO_ENABLED=0, zero external dependencies).
// Designed for low-spec Linux X11 desktops (e.g., Debian 12 / antiX on Sony Vaio P).

type xEventKind int

const (
	xEvExpose xEventKind = iota + 1
	xEvConfigure
	xEvKeyPress
	xEvButtonPress
	xEvButtonRelease
	xEvMotion
	xEvLeave
	xEvClose
	xEvClipboardPaste
)

type xEvent struct {
	Kind      xEventKind
	X, Y      int
	W, H      int
	Button    byte
	Keycode   byte
	State     uint16
	Keysym    uint32
	Rune      rune
	Clipboard string
}

// X11 modifier masks
const (
	xModShift   = 1 << 0
	xModLock    = 1 << 1
	xModControl = 1 << 2
	xModMod1    = 1 << 3 // Alt
	xModMod5    = 1 << 7 // AltGr / ISO_Level3_Shift
)

// Common X11 KeySyms
const (
	xkBackSpace = 0xff08
	xkTab       = 0xff09
	xkReturn    = 0xff0d
	xkEscape    = 0xff1b
	xkDelete    = 0xffff
	xkHome      = 0xff50
	xkLeft      = 0xff51
	xkUp        = 0xff52
	xkRight     = 0xff53
	xkDown      = 0xff54
	xkPageUp    = 0xff55
	xkPageDown  = 0xff56
	xkEnd       = 0xff57
	xkF11       = 0xffc8
	xkKPEnter   = 0xff8d
	xkISOBackTab = 0xfe20
)

type x11Conn struct {
	conn   net.Conn
	r      *bufio.Reader
	mu     sync.Mutex
	closed bool

	ridBase      uint32
	ridMask      uint32
	ridNext      uint32
	root         uint32
	rootVisual   uint32
	rootDepth    byte
	screenW      uint16
	screenH      uint16
	maxReqBytes  int
	minKeycode   byte
	maxKeycode   byte
	keysymsPerKC int
	keysyms      []uint32

	win uint32
	gc  uint32

	seq uint16

	// Interned atoms
	atomWMProtocols   uint32
	atomWMDelete      uint32
	atomNetWMName     uint32
	atomUTF8String    uint32
	atomNetWMIcon     uint32
	atomNetWMState    uint32
	atomNetWMFullscr  uint32
	atomClipboard     uint32
	atomTargets       uint32
	atomString        uint32
	atomVaioClip      uint32

	// Clipboard state
	clipMu   sync.Mutex
	clipText string

	// Synchronous reply coordination
	replyMu sync.Mutex
	replies map[uint16]chan []byte

	events chan xEvent
}

func parseDisplay(disp string) (network, addr string, dispNum int, err error) {
	disp = strings.TrimSpace(disp)
	if disp == "" {
		return "", "", 0, errors.New("DISPLAY is not set")
	}
	colon := strings.LastIndexByte(disp, ':')
	if colon < 0 {
		return "", "", 0, fmt.Errorf("invalid DISPLAY %q", disp)
	}
	host := disp[:colon]
	numPart := disp[colon+1:]
	if dot := strings.IndexByte(numPart, '.'); dot >= 0 {
		numPart = numPart[:dot]
	}
	n, err := strconv.Atoi(numPart)
	if err != nil || n < 0 {
		return "", "", 0, fmt.Errorf("invalid DISPLAY number in %q", disp)
	}
	if host == "" || host == "unix" || strings.HasPrefix(host, "/") {
		return "unix", fmt.Sprintf("/tmp/.X11-unix/X%d", n), n, nil
	}
	return "tcp", fmt.Sprintf("%s:%d", host, 6000+n), n, nil
}

func readXAuthority(dispNum int) (string, []byte) {
	path := os.Getenv("XAUTHORITY")
	if path == "" {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			path = filepath.Join(home, ".Xauthority")
		}
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", nil
	}
	wantNum := strconv.Itoa(dispNum)
	host, _ := os.Hostname()

	readStr := func(pos int) (string, int, bool) {
		if pos+2 > len(b) {
			return "", pos, false
		}
		l := int(binary.BigEndian.Uint16(b[pos : pos+2]))
		pos += 2
		if pos+l > len(b) {
			return "", pos, false
		}
		return string(b[pos : pos+l]), pos + l, true
	}

	var fallbackName string
	var fallbackData []byte
	pos := 0
	for pos+2 <= len(b) {
		family := binary.BigEndian.Uint16(b[pos : pos+2])
		pos += 2
		addr, p1, ok := readStr(pos)
		if !ok {
			break
		}
		num, p2, ok := readStr(p1)
		if !ok {
			break
		}
		name, p3, ok := readStr(p2)
		if !ok {
			break
		}
		data, p4, ok := readStr(p3)
		if !ok {
			break
		}
		pos = p4
		if name != "MIT-MAGIC-COOKIE-1" {
			continue
		}
		if fallbackName == "" && (num == "" || num == wantNum) {
			fallbackName = name
			fallbackData = []byte(data)
		}
		if (num == wantNum || num == "") && (family == 256 || family == 65535 || addr == host || addr == "localhost" || addr == "") {
			return name, []byte(data)
		}
	}
	return fallbackName, fallbackData
}

func pad4(n int) int {
	return (4 - (n % 4)) % 4
}

func connectX11() (*x11Conn, error) {
	netw, addr, dispNum, err := parseDisplay(os.Getenv("DISPLAY"))
	if err != nil {
		return nil, err
	}
	nc, err := net.DialTimeout(netw, addr, 3*time.Second)
	if err != nil {
		return nil, err
	}

	authName, authData := readXAuthority(dispNum)
	// Build X11 connection setup request (little-endian 'l')
	buf := make([]byte, 0, 12+len(authName)+len(authData)+8)
	buf = append(buf, 'l', 0)
	buf = appendU16(buf, 11) // major
	buf = appendU16(buf, 0)  // minor
	buf = appendU16(buf, uint16(len(authName)))
	buf = appendU16(buf, uint16(len(authData)))
	buf = appendU16(buf, 0)
	buf = append(buf, []byte(authName)...)
	buf = append(buf, make([]byte, pad4(len(authName)))...)
	buf = append(buf, authData...)
	buf = append(buf, make([]byte, pad4(len(authData)))...)

	if _, err := nc.Write(buf); err != nil {
		nc.Close()
		return nil, err
	}

	r := bufio.NewReaderSize(nc, 64*1024)
	hdr := make([]byte, 8)
	if _, err := io.ReadFull(r, hdr); err != nil {
		nc.Close()
		return nil, err
	}
	extraLen := int(binary.LittleEndian.Uint16(hdr[6:8])) * 4
	body := make([]byte, extraLen)
	if _, err := io.ReadFull(r, body); err != nil {
		nc.Close()
		return nil, err
	}
	if hdr[0] != 1 {
		nc.Close()
		reasonLen := int(hdr[1])
		if reasonLen > len(body) {
			reasonLen = len(body)
		}
		return nil, fmt.Errorf("X11 auth/connect failed: %s", string(body[:reasonLen]))
	}
	if len(body) < 32 {
		nc.Close()
		return nil, errors.New("X11 setup reply too short")
	}

	x := &x11Conn{
		conn:        nc,
		r:           r,
		ridBase:     binary.LittleEndian.Uint32(body[4:8]),
		ridMask:     binary.LittleEndian.Uint32(body[8:12]),
		maxReqBytes: int(binary.LittleEndian.Uint16(body[18:20])) * 4,
		minKeycode:  body[26],
		maxKeycode:  body[27],
		replies:     map[uint16]chan []byte{},
		events:      make(chan xEvent, 256),
	}
	if x.maxReqBytes < 4096 {
		x.maxReqBytes = 4096
	}
	vendorLen := int(binary.LittleEndian.Uint16(body[16:18]))
	numFormats := int(body[21])
	pos := 32 + vendorLen + pad4(vendorLen) + numFormats*8
	if pos+40 > len(body) {
		nc.Close()
		return nil, errors.New("X11 screen info truncated")
	}
	x.root = binary.LittleEndian.Uint32(body[pos : pos+4])
	x.screenW = binary.LittleEndian.Uint16(body[pos+20 : pos+22])
	x.screenH = binary.LittleEndian.Uint16(body[pos+22 : pos+24])
	x.rootVisual = binary.LittleEndian.Uint32(body[pos+32 : pos+36])
	x.rootDepth = body[pos+38]

	go x.readLoop()

	// Intern atoms
	x.atomWMProtocols = x.internAtom("WM_PROTOCOLS")
	x.atomWMDelete = x.internAtom("WM_DELETE_WINDOW")
	x.atomNetWMName = x.internAtom("_NET_WM_NAME")
	x.atomUTF8String = x.internAtom("UTF8_STRING")
	x.atomNetWMIcon = x.internAtom("_NET_WM_ICON")
	x.atomNetWMState = x.internAtom("_NET_WM_STATE")
	x.atomNetWMFullscr = x.internAtom("_NET_WM_STATE_FULLSCREEN")
	x.atomClipboard = x.internAtom("CLIPBOARD")
	x.atomTargets = x.internAtom("TARGETS")
	x.atomString = x.internAtom("STRING")
	x.atomVaioClip = x.internAtom("VAIO_CLIP")

	x.loadKeyboardMapping()
	return x, nil
}

func appendU16(b []byte, v uint16) []byte {
	return append(b, byte(v), byte(v>>8))
}

func appendU32(b []byte, v uint32) []byte {
	return append(b, byte(v), byte(v>>8), byte(v>>16), byte(v>>24))
}

func (x *x11Conn) allocID() uint32 {
	x.mu.Lock()
	defer x.mu.Unlock()
	id := x.ridBase | (x.ridNext & x.ridMask)
	x.ridNext++
	return id
}

func (x *x11Conn) sendReq(req []byte) (uint16, error) {
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.closed {
		return 0, errors.New("X11 connection closed")
	}
	x.seq++
	seq := x.seq
	_, err := x.conn.Write(req)
	return seq, err
}

func (x *x11Conn) sendAndWait(req []byte) ([]byte, error) {
	ch := make(chan []byte, 1)
	x.mu.Lock()
	if x.closed {
		x.mu.Unlock()
		return nil, errors.New("X11 connection closed")
	}
	x.seq++
	seq := x.seq
	x.replyMu.Lock()
	x.replies[seq] = ch
	x.replyMu.Unlock()
	_, err := x.conn.Write(req)
	x.mu.Unlock()
	if err != nil {
		x.replyMu.Lock()
		delete(x.replies, seq)
		x.replyMu.Unlock()
		return nil, err
	}
	select {
	case rep, ok := <-ch:
		if !ok {
			return nil, errors.New("X11 closed")
		}
		return rep, nil
	case <-time.After(3 * time.Second):
		x.replyMu.Lock()
		delete(x.replies, seq)
		x.replyMu.Unlock()
		return nil, errors.New("X11 reply timeout")
	}
}

func (x *x11Conn) internAtom(name string) uint32 {
	p := pad4(len(name))
	reqLen := uint16((8 + len(name) + p) / 4)
	req := make([]byte, 0, int(reqLen)*4)
	req = append(req, 16, 0) // InternAtom, only_if_exists=0
	req = appendU16(req, reqLen)
	req = appendU16(req, uint16(len(name)))
	req = appendU16(req, 0)
	req = append(req, []byte(name)...)
	req = append(req, make([]byte, p)...)
	rep, err := x.sendAndWait(req)
	if err != nil || len(rep) < 12 {
		return 0
	}
	return binary.LittleEndian.Uint32(rep[8:12])
}

func (x *x11Conn) loadKeyboardMapping() {
	count := int(x.maxKeycode) - int(x.minKeycode) + 1
	if count <= 0 {
		return
	}
	req := make([]byte, 8)
	req[0] = 101 // GetKeyboardMapping
	binary.LittleEndian.PutUint16(req[2:4], 2)
	req[4] = x.minKeycode
	req[5] = byte(count)
	rep, err := x.sendAndWait(req)
	if err != nil || len(rep) < 32 {
		return
	}
	perKC := int(rep[1])
	data := rep[32:]
	n := len(data) / 4
	ks := make([]uint32, n)
	for i := 0; i < n; i++ {
		ks[i] = binary.LittleEndian.Uint32(data[i*4 : i*4+4])
	}
	x.mu.Lock()
	x.keysymsPerKC = perKC
	x.keysyms = ks
	x.mu.Unlock()
}

func (x *x11Conn) lookupKeysym(kc byte, state uint16) uint32 {
	x.mu.Lock()
	per := x.keysymsPerKC
	ks := x.keysyms
	minKC := x.minKeycode
	x.mu.Unlock()
	if per <= 0 || kc < minKC {
		return 0
	}
	base := int(kc-minKC) * per
	if base >= len(ks) {
		return 0
	}
	col := 0
	shift := (state & xModShift) != 0
	caps := (state & xModLock) != 0
	altgr := (state & xModMod5) != 0
	if altgr && per >= 5 {
		col = 4
		if shift && per >= 6 {
			col = 5
		}
	} else if altgr && per >= 3 {
		col = 2
		if shift && per >= 4 {
			col = 3
		}
	} else if shift && per >= 2 {
		col = 1
	}
	if base+col >= len(ks) {
		col = 0
	}
	sym := ks[base+col]
	if sym == 0 && col > 0 {
		sym = ks[base]
	}
	// Handle CapsLock for basic letters
	if caps && !altgr {
		if !shift && sym >= 'a' && sym <= 'z' {
			sym -= 32
		} else if shift && sym >= 'A' && sym <= 'Z' {
			sym += 32
		}
	}
	return sym
}

func keysymToRune(sym uint32) rune {
	if sym == 0 {
		return 0
	}
	// Direct Unicode keysym (0x01000000 | unicode)
	if (sym & 0xff000000) == 0x01000000 {
		r := rune(sym & 0x00ffffff)
		if r >= 0x20 {
			return r
		}
		return 0
	}
	// Latin-1
	if sym >= 0x0020 && sym <= 0x00ff {
		return rune(sym)
	}
	// Legacy X11 keysyms (Turkish, Cyrillic, European, etc.)
	if r, ok := legacyKeysymMap[sym]; ok {
		return r
	}
	// Numpad digits
	if sym >= 0xffb0 && sym <= 0xffb9 {
		return rune('0' + (sym - 0xffb0))
	}
	switch sym {
	case 0xffaa:
		return '*'
	case 0xffab:
		return '+'
	case 0xffad:
		return '-'
	case 0xffae:
		return '.'
	case 0xffaf:
		return '/'
	}
	return 0
}

var legacyKeysymMap = map[uint32]rune{
	// Turkish (Latin-5 / ISO 8859-9)
	0x02ab: 'Ğ', 0x02bb: 'ğ',
	0x02a9: 'İ', 0x02b9: 'ı',
	0x01aa: 'Ş', 0x01ba: 'ş',
	0x02aa: 'Ş', 0x02ba: 'ş',
	// Euro & common punctuation
	0x20ac: '€',
	// Cyrillic common range (0x06a1..0x06ff)
	0x06c0: 'ю', 0x06c1: 'а', 0x06c2: 'б', 0x06c3: 'ц', 0x06c4: 'д', 0x06c5: 'е',
	0x06c6: 'ф', 0x06c7: 'г', 0x06c8: 'х', 0x06c9: 'и', 0x06ca: 'й', 0x06cb: 'к',
	0x06cc: 'л', 0x06cd: 'м', 0x06ce: 'н', 0x06cf: 'о', 0x06d0: 'п', 0x06d1: 'я',
	0x06d2: 'р', 0x06d3: 'с', 0x06d4: 'т', 0x06d5: 'у', 0x06d6: 'ж', 0x06d7: 'в',
	0x06d8: 'ь', 0x06d9: 'ы', 0x06da: 'з', 0x06db: 'ш', 0x06dc: 'э', 0x06dd: 'щ',
	0x06de: 'ч', 0x06df: 'ъ',
	0x06e0: 'Ю', 0x06e1: 'А', 0x06e2: 'Б', 0x06e3: 'Ц', 0x06e4: 'Д', 0x06e5: 'Е',
	0x06e6: 'Ф', 0x06e7: 'Г', 0x06e8: 'Х', 0x06e9: 'И', 0x06ea: 'Й', 0x06eb: 'К',
	0x06ec: 'Л', 0x06ed: 'М', 0x06ee: 'Н', 0x06ef: 'О', 0x06f0: 'П', 0x06f1: 'Я',
	0x06f2: 'Р', 0x06f3: 'С', 0x06f4: 'Т', 0x06f5: 'У', 0x06f6: 'Ж', 0x06f7: 'В',
	0x06f8: 'Ь', 0x06f9: 'Ы', 0x06fa: 'З', 0x06fb: 'Ш', 0x06fc: 'Э', 0x06fd: 'Щ',
	0x06fe: 'Ч', 0x06ff: 'Ъ',
	0x06a3: 'ё', 0x06b3: 'Ё',
}

func (x *x11Conn) createWindow(w, h int, title string, iconImg image.Image) error {
	x.win = x.allocID()
	x.gc = x.allocID()

	// Event mask: KeyPress | ButtonPress | ButtonRelease | LeaveWindow | PointerMotion | Exposure | StructureNotify
	const evMask = 0x00000001 | 0x00000004 | 0x00000008 | 0x00000020 | 0x00000040 | 0x00008000 | 0x00020000
	const valMask = 0x00000002 | 0x00000800 // BackPixel | EventMask

	req := make([]byte, 0, 40)
	req = append(req, 1, x.rootDepth) // CreateWindow
	req = appendU16(req, 10)          // 40 bytes = 10 words
	req = appendU32(req, x.win)
	req = appendU32(req, x.root)
	req = appendU16(req, 40)
	req = appendU16(req, 40)
	req = appendU16(req, uint16(w))
	req = appendU16(req, uint16(h))
	req = appendU16(req, 0) // border width
	req = appendU16(req, 1) // InputOutput
	req = appendU32(req, x.rootVisual)
	req = appendU32(req, valMask)
	req = appendU32(req, 0x08070d) // dark bg pixel
	req = appendU32(req, evMask)
	if _, err := x.sendReq(req); err != nil {
		return err
	}

	// CreateGC
	gcReq := make([]byte, 0, 20)
	gcReq = append(gcReq, 55, 0) // CreateGC
	gcReq = appendU16(gcReq, 5)
	gcReq = appendU32(gcReq, x.gc)
	gcReq = appendU32(gcReq, x.win)
	gcReq = appendU32(gcReq, 0x00010000) // GraphicsExposures = false
	gcReq = appendU32(gcReq, 0)
	if _, err := x.sendReq(gcReq); err != nil {
		return err
	}

	// Set WM_PROTOCOLS = WM_DELETE_WINDOW
	if x.atomWMProtocols != 0 && x.atomWMDelete != 0 {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], x.atomWMDelete)
		x.changeProperty(x.atomWMProtocols, 4 /* ATOM */, 32, b[:])
	}

	// Set Window Title (WM_NAME + _NET_WM_NAME)
	x.setTitle(title)

	// Set _NET_WM_ICON if provided
	if iconImg != nil && x.atomNetWMIcon != 0 {
		x.setIcon(iconImg)
	}

	// MapWindow
	mapReq := make([]byte, 8)
	mapReq[0] = 8
	binary.LittleEndian.PutUint16(mapReq[2:4], 2)
	binary.LittleEndian.PutUint32(mapReq[4:8], x.win)
	_, err := x.sendReq(mapReq)
	return err
}

func (x *x11Conn) changeProperty(prop, typ uint32, format byte, data []byte) {
	if prop == 0 || typ == 0 {
		return
	}
	p := pad4(len(data))
	reqBytes := 24 + len(data) + p
	if reqBytes > x.maxReqBytes {
		return
	}
	nItems := uint32(len(data))
	if format == 16 {
		nItems /= 2
	} else if format == 32 {
		nItems /= 4
	}
	req := make([]byte, 0, reqBytes)
	req = append(req, 18, 0) // ChangeProperty, mode=Replace
	req = appendU16(req, uint16(reqBytes/4))
	req = appendU32(req, x.win)
	req = appendU32(req, prop)
	req = appendU32(req, typ)
	req = append(req, format, 0, 0, 0)
	req = appendU32(req, nItems)
	req = append(req, data...)
	req = append(req, make([]byte, p)...)
	_, _ = x.sendReq(req)
}

func (x *x11Conn) setTitle(title string) {
	x.changeProperty(39 /* WM_NAME */, 31 /* STRING */, 8, []byte(title))
	if x.atomNetWMName != 0 && x.atomUTF8String != 0 {
		x.changeProperty(x.atomNetWMName, x.atomUTF8String, 8, []byte(title))
	}
}

func (x *x11Conn) setIcon(img image.Image) {
	// Scale icon down to 32x32 ARGB for _NET_WM_ICON
	const sz = 32
	b := img.Bounds()
	bw, bh := b.Dx(), b.Dy()
	if bw <= 0 || bh <= 0 {
		return
	}
	out := make([]byte, (2+sz*sz)*4)
	binary.LittleEndian.PutUint32(out[0:4], sz)
	binary.LittleEndian.PutUint32(out[4:8], sz)
	off := 8
	for y := 0; y < sz; y++ {
		sy := b.Min.Y + y*bh/sz
		for xx := 0; xx < sz; xx++ {
			sx := b.Min.X + xx*bw/sz
			r, g, bl, a := img.At(sx, sy).RGBA()
			argb := (uint32(a>>8) << 24) | (uint32(r>>8) << 16) | (uint32(g>>8) << 8) | uint32(bl>>8)
			binary.LittleEndian.PutUint32(out[off:off+4], argb)
			off += 4
		}
	}
	x.changeProperty(x.atomNetWMIcon, 6 /* CARDINAL */, 32, out)
}

func (x *x11Conn) setFullscreen(enable bool) {
	if x.atomNetWMState == 0 || x.atomNetWMFullscr == 0 {
		return
	}
	action := uint32(0) // _NET_WM_STATE_REMOVE
	if enable {
		action = 1 // _NET_WM_STATE_ADD
	}
	ev := make([]byte, 32)
	ev[0] = 33 // ClientMessage
	ev[1] = 32 // format
	binary.LittleEndian.PutUint32(ev[4:8], x.win)
	binary.LittleEndian.PutUint32(ev[8:12], x.atomNetWMState)
	binary.LittleEndian.PutUint32(ev[12:16], action)
	binary.LittleEndian.PutUint32(ev[16:20], x.atomNetWMFullscr)
	binary.LittleEndian.PutUint32(ev[24:28], 1) // source = application

	req := make([]byte, 0, 44)
	req = append(req, 25, 0) // SendEvent
	req = appendU16(req, 11)
	req = appendU32(req, x.root)
	req = appendU32(req, 0x00180000) // SubstructureRedirect | SubstructureNotify
	req = append(req, ev...)
	_, _ = x.sendReq(req)
}

// putRGBA blits the entire *image.RGBA onto the X11 window.
func (x *x11Conn) putRGBA(img *image.RGBA) {
	if img == nil {
		return
	}
	b := img.Bounds()
	x.putRGBARect(img, linRect{b.Min.X, b.Min.Y, b.Max.X, b.Max.Y})
}

// putRGBARect blits ONLY the specified sub-rectangle of *image.RGBA onto the X11 window
// using chunked ZPixmap PutImage. Dramatically reduces CPU and X11 bandwidth for caret blinks and typing.
func (x *x11Conn) putRGBARect(img *image.RGBA, rc linRect) {
	if img == nil {
		return
	}
	b := img.Bounds()
	x0 := maxInt(rc.L, b.Min.X)
	y0 := maxInt(rc.T, b.Min.Y)
	x1 := minInt(rc.R, b.Max.X)
	y1 := minInt(rc.B, b.Max.Y)
	w := x1 - x0
	h := y1 - y0
	if w <= 0 || h <= 0 {
		return
	}
	rowBytes := w * 4
	maxPayload := x.maxReqBytes - 28
	if maxPayload < rowBytes {
		maxPayload = rowBytes
	}
	rowsPerChunk := maxPayload / rowBytes
	if rowsPerChunk < 1 {
		rowsPerChunk = 1
	}
	if rowsPerChunk > 64 {
		rowsPerChunk = 64
	}

	chunkBuf := make([]byte, 24+rowsPerChunk*rowBytes)
	for dy := 0; dy < h; dy += rowsPerChunk {
		ch := rowsPerChunk
		if dy+ch > h {
			ch = h - dy
		}
		reqBytes := 24 + ch*rowBytes
		chunkBuf[0] = 72 // PutImage
		chunkBuf[1] = 2  // ZPixmap
		binary.LittleEndian.PutUint16(chunkBuf[2:4], uint16(reqBytes/4))
		binary.LittleEndian.PutUint32(chunkBuf[4:8], x.win)
		binary.LittleEndian.PutUint32(chunkBuf[8:12], x.gc)
		binary.LittleEndian.PutUint16(chunkBuf[12:14], uint16(w))
		binary.LittleEndian.PutUint16(chunkBuf[14:16], uint16(ch))
		binary.LittleEndian.PutUint16(chunkBuf[16:18], uint16(x0))
		binary.LittleEndian.PutUint16(chunkBuf[18:20], uint16(y0+dy))
		chunkBuf[20] = 0
		chunkBuf[21] = x.rootDepth
		chunkBuf[22] = 0
		chunkBuf[23] = 0

		dst := 24
		for row := 0; row < ch; row++ {
			src := (y0+dy+row)*img.Stride + x0*4
			for col := 0; col < w; col++ {
				// Convert RGBA -> BGRX (standard X11 little-endian 24/32-bit TrueColor)
				chunkBuf[dst] = img.Pix[src+2]
				chunkBuf[dst+1] = img.Pix[src+1]
				chunkBuf[dst+2] = img.Pix[src]
				chunkBuf[dst+3] = 0xff
				src += 4
				dst += 4
			}
		}
		_, _ = x.sendReq(chunkBuf[:reqBytes])
	}
}

func (x *x11Conn) setClipboard(text string) {
	x.clipMu.Lock()
	x.clipText = text
	x.clipMu.Unlock()
	if x.atomClipboard != 0 {
		req := make([]byte, 16)
		req[0] = 22 // SetSelectionOwner
		binary.LittleEndian.PutUint16(req[2:4], 4)
		binary.LittleEndian.PutUint32(req[4:8], x.win)
		binary.LittleEndian.PutUint32(req[8:12], x.atomClipboard)
		binary.LittleEndian.PutUint32(req[12:16], 0) // CurrentTime
		_, _ = x.sendReq(req)
	}
	// Also populate xclip/xsel if installed (so clipboard persists even after closing)
	go func(s string) {
		if p, err := exec.LookPath("xclip"); err == nil {
			cmd := exec.Command(p, "-selection", "clipboard")
			cmd.Stdin = strings.NewReader(s)
			_ = cmd.Run()
		} else if p, err := exec.LookPath("xsel"); err == nil {
			cmd := exec.Command(p, "--clipboard", "--input")
			cmd.Stdin = strings.NewReader(s)
			_ = cmd.Run()
		}
	}(text)
}

func (x *x11Conn) requestClipboard() {
	if x.atomClipboard == 0 || x.atomUTF8String == 0 || x.atomVaioClip == 0 {
		return
	}
	req := make([]byte, 24)
	req[0] = 24 // ConvertSelection
	binary.LittleEndian.PutUint16(req[2:4], 6)
	binary.LittleEndian.PutUint32(req[4:8], x.win)
	binary.LittleEndian.PutUint32(req[8:12], x.atomClipboard)
	binary.LittleEndian.PutUint32(req[12:16], x.atomUTF8String)
	binary.LittleEndian.PutUint32(req[16:20], x.atomVaioClip)
	binary.LittleEndian.PutUint32(req[20:24], 0) // CurrentTime
	_, _ = x.sendReq(req)
}

func (x *x11Conn) getPropertyString(prop uint32) string {
	if prop == 0 {
		return ""
	}
	req := make([]byte, 24)
	req[0] = 20 // GetProperty
	req[1] = 1  // delete=true
	binary.LittleEndian.PutUint16(req[2:4], 6)
	binary.LittleEndian.PutUint32(req[4:8], x.win)
	binary.LittleEndian.PutUint32(req[8:12], prop)
	binary.LittleEndian.PutUint32(req[12:16], 0) // AnyPropertyType
	binary.LittleEndian.PutUint32(req[16:20], 0) // offset
	binary.LittleEndian.PutUint32(req[20:24], 65536)
	rep, err := x.sendAndWait(req)
	if err != nil || len(rep) < 32 {
		return ""
	}
	valLen := int(binary.LittleEndian.Uint32(rep[16:20]))
	if valLen <= 0 || 32+valLen > len(rep) {
		return ""
	}
	return string(rep[32 : 32+valLen])
}

func (x *x11Conn) handleSelectionRequest(ev []byte) {
	timeVal := binary.LittleEndian.Uint32(ev[4:8])
	requestor := binary.LittleEndian.Uint32(ev[12:16])
	selection := binary.LittleEndian.Uint32(ev[16:20])
	target := binary.LittleEndian.Uint32(ev[20:24])
	prop := binary.LittleEndian.Uint32(ev[24:28])
	if prop == 0 {
		prop = target
	}

	x.clipMu.Lock()
	txt := x.clipText
	x.clipMu.Unlock()

	replyProp := uint32(0)
	if target == x.atomTargets && x.atomTargets != 0 {
		var atoms [12]byte
		binary.LittleEndian.PutUint32(atoms[0:4], x.atomTargets)
		binary.LittleEndian.PutUint32(atoms[4:8], x.atomUTF8String)
		binary.LittleEndian.PutUint32(atoms[8:12], x.atomString)
		x.changeWindowProp(requestor, prop, 4 /* ATOM */, 32, atoms[:])
		replyProp = prop
	} else if target == x.atomUTF8String || target == x.atomString || target == 31 {
		x.changeWindowProp(requestor, prop, target, 8, []byte(txt))
		replyProp = prop
	}

	nev := make([]byte, 32)
	nev[0] = 31 // SelectionNotify
	binary.LittleEndian.PutUint32(nev[4:8], timeVal)
	binary.LittleEndian.PutUint32(nev[8:12], requestor)
	binary.LittleEndian.PutUint32(nev[12:16], selection)
	binary.LittleEndian.PutUint32(nev[16:20], target)
	binary.LittleEndian.PutUint32(nev[20:24], replyProp)

	req := make([]byte, 0, 44)
	req = append(req, 25, 0) // SendEvent
	req = appendU16(req, 11)
	req = appendU32(req, requestor)
	req = appendU32(req, 0)
	req = append(req, nev...)
	_, _ = x.sendReq(req)
}

func (x *x11Conn) changeWindowProp(win, prop, typ uint32, format byte, data []byte) {
	p := pad4(len(data))
	reqBytes := 24 + len(data) + p
	if reqBytes > x.maxReqBytes {
		return
	}
	nItems := uint32(len(data))
	if format == 32 {
		nItems /= 4
	}
	req := make([]byte, 0, reqBytes)
	req = append(req, 18, 0)
	req = appendU16(req, uint16(reqBytes/4))
	req = appendU32(req, win)
	req = appendU32(req, prop)
	req = appendU32(req, typ)
	req = append(req, format, 0, 0, 0)
	req = appendU32(req, nItems)
	req = append(req, data...)
	req = append(req, make([]byte, p)...)
	_, _ = x.sendReq(req)
}

func (x *x11Conn) close() {
	x.mu.Lock()
	if !x.closed {
		x.closed = true
		_ = x.conn.Close()
	}
	x.mu.Unlock()
}

func (x *x11Conn) readLoop() {
	defer func() {
		x.replyMu.Lock()
		for k, ch := range x.replies {
			close(ch)
			delete(x.replies, k)
		}
		x.replyMu.Unlock()
		close(x.events)
	}()

	pkt := make([]byte, 32)
	for {
		if _, err := io.ReadFull(x.r, pkt); err != nil {
			return
		}
		code := pkt[0] & 0x7f
		switch code {
		case 0: // Error
			seq := binary.LittleEndian.Uint16(pkt[2:4])
			x.replyMu.Lock()
			if ch, ok := x.replies[seq]; ok {
				delete(x.replies, seq)
				close(ch)
			}
			x.replyMu.Unlock()
		case 1: // Reply
			seq := binary.LittleEndian.Uint16(pkt[2:4])
			extra := int(binary.LittleEndian.Uint32(pkt[4:8])) * 4
			full := make([]byte, 32+extra)
			copy(full[:32], pkt)
			if extra > 0 {
				if _, err := io.ReadFull(x.r, full[32:]); err != nil {
					return
				}
			}
			x.replyMu.Lock()
			if ch, ok := x.replies[seq]; ok {
				delete(x.replies, seq)
				ch <- full
			}
			x.replyMu.Unlock()
		case 2: // KeyPress
			kc := pkt[1]
			state := binary.LittleEndian.Uint16(pkt[28:30])
			sym := x.lookupKeysym(kc, state)
			rn := keysymToRune(sym)
			x.pushEvent(xEvent{Kind: xEvKeyPress, Keycode: kc, State: state, Keysym: sym, Rune: rn})
		case 4: // ButtonPress
			btn := pkt[1]
			ex := int(int16(binary.LittleEndian.Uint16(pkt[24:26])))
			ey := int(int16(binary.LittleEndian.Uint16(pkt[26:28])))
			state := binary.LittleEndian.Uint16(pkt[28:30])
			x.pushEvent(xEvent{Kind: xEvButtonPress, Button: btn, X: ex, Y: ey, State: state})
		case 5: // ButtonRelease
			btn := pkt[1]
			ex := int(int16(binary.LittleEndian.Uint16(pkt[24:26])))
			ey := int(int16(binary.LittleEndian.Uint16(pkt[26:28])))
			state := binary.LittleEndian.Uint16(pkt[28:30])
			x.pushEvent(xEvent{Kind: xEvButtonRelease, Button: btn, X: ex, Y: ey, State: state})
		case 6: // MotionNotify
			ex := int(int16(binary.LittleEndian.Uint16(pkt[24:26])))
			ey := int(int16(binary.LittleEndian.Uint16(pkt[26:28])))
			state := binary.LittleEndian.Uint16(pkt[28:30])
			x.pushEvent(xEvent{Kind: xEvMotion, X: ex, Y: ey, State: state})
		case 8: // LeaveNotify
			x.pushEvent(xEvent{Kind: xEvLeave})
		case 12: // Expose
			if binary.LittleEndian.Uint16(pkt[16:18]) == 0 {
				x.pushEvent(xEvent{Kind: xEvExpose})
			}
		case 22: // ConfigureNotify
			w := int(binary.LittleEndian.Uint16(pkt[20:22]))
			h := int(binary.LittleEndian.Uint16(pkt[22:24]))
			x.pushEvent(xEvent{Kind: xEvConfigure, W: w, H: h})
		case 30: // SelectionRequest
			evCopy := append([]byte(nil), pkt...)
			go x.handleSelectionRequest(evCopy)
		case 31: // SelectionNotify
			prop := binary.LittleEndian.Uint32(pkt[20:24])
			if prop != 0 {
				go func(p uint32) {
					s := x.getPropertyString(p)
					if s != "" {
						x.pushEvent(xEvent{Kind: xEvClipboardPaste, Clipboard: s})
					}
				}(prop)
			}
		case 33: // ClientMessage
			if x.atomWMDelete != 0 && binary.LittleEndian.Uint32(pkt[12:16]) == x.atomWMDelete {
				x.pushEvent(xEvent{Kind: xEvClose})
			}
		case 34: // MappingNotify
			go x.loadKeyboardMapping()
		}
	}
}

func (x *x11Conn) pushEvent(ev xEvent) {
	select {
	case x.events <- ev:
	default:
	}
}
