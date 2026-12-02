package main

// RIPscrip (Remote Imaging Protocol) graphics. Ported from SyncTERM's
// ripper.c (GPL-2.0-or-later, Copyright Stephen Hurd and contributors):
// the command parser, the per-command argument rules, the BGI-exact drawing
// and the text window all follow that source. The picture is a 640x350
// canvas of EGA palette indices that is scaled onto the screen's pixel layer.

import (
	"time"
)

type ripRect struct{ sx, sy, ex, ey int }

type ripState struct {
	version int // 1 = RIPscrip 1.54, 3 = RIPscrip 3.0

	px  []uint8   // ripW*ripH palette indices (0..15)
	pal [16]uint8 // EGA palette: index into ripEGAPalette

	// drawing state
	x, y              int
	color             int
	fontNum, fontSize int
	fontVert          bool
	xor               bool
	fillColor         int
	fillStyle         int
	fillPat           [8]uint8
	linePat           uint16
	lineStyle         int
	lineWidth         int
	vp                ripRect
	borders           bool
	arc               []ripPt
	arcOn             bool

	// text window (character cells)
	textDisabled bool
	tcw, tch     int // cell size in pixels
	twin         struct{ x0, y0, x1, y1 int }
	tx, ty       int // cursor, relative to the window
	wrap         bool
	tfg, tbg     int
	tbold        bool
	saveX, saveY int
	escBuf       []byte
	inEsc        bool

	// command assembly
	active bool // a RIP command has been seen; text goes to the canvas
	buf    []byte
	inCmd  bool
	prev   byte // previous raw byte
	ebc    bool // swallow the byte after a dispatched command (the LF)

	// mouse regions and buttons
	fields  []*ripField // newest first
	bstyle  ripButton
	clip    *ripImage
	pressed *ripField
	hotkeys bool
	tabOn   bool

	dirty    bool
	lastW    int
	lastH    int
	lastGfx  *uint32
	reply    func([]byte)
	gotoSent time.Time
}

func newRip(version int) *ripState {
	r := &ripState{version: version}
	r.px = make([]uint8, ripW*ripH)
	r.reset()
	return r
}

func (r *ripState) setTextFont(size int) {
	switch size {
	case 1:
		r.tcw, r.tch = 7, 8
	case 2:
		r.tcw, r.tch = 8, 14
	case 3:
		r.tcw, r.tch = 7, 14
	case 4:
		r.tcw, r.tch = 16, 14
	default:
		r.tcw, r.tch = 8, 8
	}
}

// reset is RIP_RESET_WINDOWS (!|*).
func (r *ripState) reset() {
	r.vp = ripRect{0, 0, ripW - 1, ripH - 1}
	r.borders = true
	r.textDisabled = false
	r.pal = [16]uint8{0, 1, 2, 3, 4, 5, 20, 7, 56, 57, 58, 59, 60, 61, 62, 63}
	r.setTextFont(0)
	r.twin.x0, r.twin.y0 = 0, 0
	r.twin.x1, r.twin.y1 = ripW/r.tcw-1, ripH/r.tch-1
	r.tx, r.ty = 0, 0
	r.wrap = true
	r.tfg, r.tbg, r.tbold = 15, 0, false
	r.eraseView()
	r.eraseText()
	r.fields = nil
	r.tabOn, r.hotkeys = true, true
}

// initDraw sets the state a new connection starts with.
func (r *ripState) initDraw() {
	r.color = 15
	r.fontNum, r.fontSize, r.fontVert = 0, 1, false
	r.xor = false
	r.fillColor = 15
	r.fillStyle = 1
	r.fillPat = ripFillPatterns[1]
	r.linePat = 0xFFFF
	r.lineStyle = 0
	r.lineWidth = 1
	r.x, r.y = 0, 0
	r.reset()
	r.color = 15
	r.fillColor = 15
}

func (r *ripState) eraseView() {
	if r.noViewport() {
		return
	}
	for y := r.vp.sy; y <= r.vp.ey && y < ripH; y++ {
		for x := r.vp.sx; x <= r.vp.ex && x < ripW; x++ {
			r.px[y*ripW+x] = 0
		}
	}
	r.dirty = true
}

// ---- command parsing ----

func megaDigit(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'A' && c <= 'Z':
		return int(c-'A') + 10
	case c >= 'a' && c <= 'z':
		return int(c-'a') + 10
	}
	return -1
}

// parseMega reads up to width base-36 digits. It returns the value and the
// count consumed, or -1 if the text is not a number.
func parseMega(s string, width int) (int, int) {
	v, i := 0, 0
	for ; i < width; i++ {
		if i >= len(s) {
			if i > 0 {
				break
			}
			return -1, 0
		}
		c := s[i]
		if d := megaDigit(c); d >= 0 {
			v = v*36 + d
		} else if c == '-' {
			v *= 36
		} else if i > 0 && c == '|' {
			break
		} else {
			return -1, 0
		}
	}
	if i == 0 {
		return -1, 0
	}
	return v, i
}

type ripDesc struct {
	level int
	cmd   byte
	desc  string
}

var ripDescs = []ripDesc{
	{0, 'H', ""}, {0, '>', ""}, {0, 'E', ""}, {0, 'e', ""},
	{0, 'c', "2#"}, {0, 'm', "2#2#"}, {0, 'g', "2#2#"}, {0, 'T', "++"},
	{0, 'Y', "2#2#2#1#1#"}, {0, 'w', "2#2#2#2#1#1#"}, {0, 'v', "2#2#2#2#"},
	{0, 'L', "2#2#2#2#"}, {0, 'R', "2#2#2#2#"}, {0, 'C', "2#2#2#"},
	{0, 'A', "2#2#2#2#2#"}, {0, 'O', "2#2#2#2#2#2#"}, {0, 'P', "2#2#2#+2#"},
	{0, 'B', "2#2#2#2#"}, {0, 'F', "2#2#2#"}, {0, 'W', "1#"}, {0, 'o', "2#2#2#2#"},
	{0, 'S', "2#2#"}, {0, 's', "2#2#2#2#2#2#2#2#2#"}, {0, 'p', "2#2#2#+2#"},
	{0, '=', "2#4#2#"}, {0, 'X', "2#2#"}, {0, 'Q', "2#2#2#2#2#2#2#2#2#2#2#2#2#2#2#2#"},
	{0, '@', "2#2#++"}, {0, '*', ""}, {0, '#', ""}, {0, 'Z', "2#2#2#2#2#2#2#2#2#"},
	{0, 'V', "2#2#2#2#2#2#"}, {0, 'I', "2#2#2#2#2#"}, {0, 'i', "2#2#2#2#2#2#"},
	{0, 'a', "2#2#"}, {0, 'l', "2#2#2#+2#"}, {0, 'N', "2#"}, {0, 'f', "2#2#"},
	{0, 'j', "2#2#"}, {0, 'K', "2#2#2#2#"},
	{1, 'K', ""}, {1, 'E', ""},
	{1, 'B', "2#2#2#4#2#2#2#2#2#2#2#2#2#2#6#"},
	{1, 'M', "2#2#2#2#2#1#1#4#1#"},
	{1, 'U', "2#2#2#2#2#1#1#++"},
	{1, 'C', "2#2#2#2#1#"},
	{1, 'P', "2#2#2#1#"},
	{1, 'G', "2#2#2#2#2#2#"},
}

func findRipDesc(level int, cmd byte) (string, bool) {
	for _, d := range ripDescs {
		if d.level == level && d.cmd == cmd {
			return d.desc, true
		}
	}
	return "", false
}

// parseRipArgs applies a descriptor; ok=false means the command is dropped.
func parseRipArgs(args, desc string) (vals []int, text string, hasText, ok bool) {
	off := 0
	for i := 0; i < len(desc); {
		if desc[i] == '+' {
			i++
			if i < len(desc) && desc[i] == '+' {
				t := args[off:]
				if t == "" {
					t = " "
				}
				return vals, t, true, true
			}
			if i+1 >= len(desc) || desc[i] < '1' || desc[i] > '9' || desc[i+1] != '#' {
				return nil, "", false, false
			}
			w := int(desc[i] - '0')
			i += 2
			for off < len(args) {
				v, n := parseMega(args[off:], w)
				if v < 0 || n == 0 {
					break
				}
				vals = append(vals, v)
				off += n
				if len(vals) > 1024 {
					break
				}
			}
			if off < len(args) {
				return nil, "", false, false
			}
			continue
		}
		if desc[i] < '1' || desc[i] > '9' || i+1 >= len(desc) || desc[i+1] != '#' {
			return nil, "", false, false
		}
		w := int(desc[i] - '0')
		i += 2
		v, n := parseMega(args[off:], w)
		if v < 0 {
			return nil, "", false, false
		}
		vals = append(vals, v)
		off += n
	}
	return vals, args[off:], false, true
}

// ---- stream filter ----

// feed handles one raw byte. It returns true when the byte was consumed
// (RIP command text, or text drawn on the canvas) and false when the normal
// terminal should process it.
func (r *ripState) feed(p *Parser, c byte) bool {
	prev := r.prev
	r.prev = c
	if r.inCmd {
		return r.feedCmd(p, c)
	}
	// introducer?
	if c == '!' || c == 0x01 || c == 0x02 {
		if prev != '\\' {
			bol := c != '!' || prev == 0 || prev == '\r' || prev == '\n' || prev == 0x0b
			if !bol {
				if r.active {
					bol = r.tx == 0
				} else {
					bol = p.S.CX == 0
				}
			}
			if bol {
				r.inCmd = true
				r.buf = append(r.buf[:0], c)
				return true
			}
		}
	}
	if r.active {
		r.ebcCheck(&c)
		if c != 0 {
			r.text(p, c)
		}
		return true
	}
	return false
}

func (r *ripState) ebcCheck(c *byte) {
	if r.ebc {
		r.ebc = false
		if *c != 0x0b {
			*c = 0
		}
	}
}

// delimiterIsData: a '|' or CR preceded by an odd number of backslashes.
func (r *ripState) delimiterIsData() bool {
	n := 0
	for i := len(r.buf); i > 0 && r.buf[i-1] == '\\'; i-- {
		n++
	}
	return n&1 != 0
}

func (r *ripState) feedCmd(p *Parser, c byte) bool {
	if b0 := r.buf[0]; len(r.buf) == 1 && c != '|' && (b0 == '!' || b0 == 0x01 || b0 == 0x02) {
		// a bogus introducer: it was ordinary text
		r.inCmd = false
		r.buf = r.buf[:0]
		r.ebc = false
		r.prev = c
		if r.active {
			r.text(p, b0)
			r.text(p, c)
			return true
		}
		p.ripBypass = true
		p.feedByte(b0)
		p.feedByte(c)
		p.ripBypass = false
		return true
	}
	if len(r.buf) == 1 && r.buf[0] == '|' && (c == '!' || c == 0x01 || c == 0x02) {
		r.buf = r.buf[:0]
	}
	switch {
	case c == '\n':
		return true
	case c == '\r':
		if r.delimiterIsData() {
			r.buf = r.buf[:len(r.buf)-1]
			return true
		}
		r.dispatch(p)
		r.inCmd = false
		r.buf = r.buf[:0]
		return true
	case c == '|':
		if r.delimiterIsData() {
			r.buf = append(r.buf, c)
			return true
		}
		r.dispatch(p)
		r.buf = append(r.buf[:0], '|')
		return true
	}
	if len(r.buf) < 8192 {
		r.buf = append(r.buf, c)
	}
	return true
}

func (r *ripState) dispatch(p *Parser) {
	r.ebc = true
	b := r.buf
	if len(b) < 2 {
		return
	}
	// unescape
	out := make([]byte, 0, len(b))
	for i := 0; i < len(b); i++ {
		if b[i] == '\\' && i+1 < len(b) {
			n := b[i+1]
			i++
			if n == '|' {
				out = append(out, 0xFF)
			} else {
				out = append(out, n)
			}
		} else {
			out = append(out, b[i])
		}
	}
	b = out
	if len(b) < 2 {
		return
	}
	i := 0
	switch b[0] {
	case '!', 0x01, 0x02:
		if b[1] != '|' {
			return
		}
		i = 2
	case '|':
		i = 1
	default:
		return
	}
	level, sub := 0, 0
	if i < len(b) && b[i] >= '1' && b[i] <= '9' {
		level = int(b[i] - '0')
		i++
		if i < len(b) && b[i] >= '1' && b[i] <= '9' {
			sub = int(b[i] - '0')
			i++
		}
	}
	if i >= len(b) {
		return
	}
	cmd := b[i]
	i++
	args := b[i:]
	for k := range args {
		if args[k] == 0xFF {
			args[k] = '|'
		}
	}
	if !r.active {
		r.active = true
		p.S.CursorVisible = false
		r.dirty = true
	}
	r.command(p, level, sub, cmd, string(args))
}

// command runs one RIP command.
func (r *ripState) command(p *Parser, level, sub int, cmd byte, args string) {
	if level != 0 || sub != 0 {
		r.levelCommand(p, level, sub, cmd, args)
		return
	}
	desc, ok := findRipDesc(0, cmd)
	if !ok {
		return
	}
	v, text, _, ok := parseRipArgs(args, desc)
	if !ok {
		return
	}
	n := len(v)
	need := func(k int) bool { return n >= k }
	if r.version == 1 {
		// RIPscrip 1.54 coordinates are 16-bit words
		switch cmd {
		case '@', 'm', 'X', 'j':
			signAll(v, 0, 2)
		case 'A', 'I', 'O', 'V', 'i':
			signAll(v, 0, 4)
		case 'C', 'o', 'F':
			signAll(v, 0, 2)
		case 'B', 'K', 'L', 'R', 'v':
			signAll(v, 0, 4)
		case 'P', 'p', 'l':
			if n < 3 || v[0] < 2 || v[0] > (n-1)/2 || (n-1)&1 != 0 {
				return
			}
			signAll(v, 1, 511)
		case 'Z':
			signAll(v, 0, 8)
		case 'c':
			if n > 0 {
				v[0] &= 15
			}
		}
	}
	switch cmd {
	case '#':
	case '*':
		r.reset()
	case 'H':
		r.tx, r.ty = 0, 0
	case '>':
		r.eraseEOL()
	case 'E':
		r.eraseView()
	case 'e':
		r.eraseText()
	case 'c':
		if need(1) && v[0] <= 255 {
			r.color = v[0] & 15
		}
	case 'g':
		if need(2) {
			r.gotoXY(signedByte(v[0]), signedByte(v[1]))
		}
	case 'm':
		if need(2) {
			if r.version != 1 && (v[0] > r.vp.ex-r.vp.sx+1 || v[1] > r.vp.ey-r.vp.sy+1) {
				return
			}
			r.x, r.y = v[0], v[1]
		}
	case 'T':
		r.writeText(text)
	case '@':
		if need(2) {
			r.x, r.y = v[0], v[1]
			r.writeText(text)
		}
	case 'Y':
		if !need(3) {
			return
		}
		if r.version == 1 {
			if v[0] > 10 {
				v[0], v[2] = 0, 1
			} else {
				v[2] &= 255
				if v[2] < 1 || v[2] > 10 {
					v[2] = r.fontSize
				}
			}
			v[1] &= 255
		}
		if v[0] <= 10 {
			r.fontNum = v[0]
		}
		if v[1] >= 0 {
			r.fontVert = v[1] != 0
		}
		if v[2] > 0 && v[2] <= 10 {
			r.fontSize = v[2]
		}
	case 'w':
		if !need(6) {
			return
		}
		if v[0] == 0 && v[1] == 0 && v[2] == 0 && v[3] == 0 {
			r.textDisabled = true
			return
		}
		r.textDisabled = false
		if v[4] > 1 {
			return
		}
		r.textWindow(v[0], v[1], v[2], v[3], v[4], v[5])
	case 'v':
		if !need(4) {
			return
		}
		if !(v[0] == 0 && v[1] == 0 && v[2] == 0 && v[3] == 0) {
			if r.version == 1 {
				if v[0] > v[2] {
					v[0], v[2] = v[2], v[0]
				}
				if v[1] > v[3] {
					v[1], v[3] = v[3], v[1]
				}
				if v[0] >= ripW {
					v[0] = ripW - 1
				}
				if v[1] >= ripH {
					v[1] = ripH - 1
				}
			}
			if v[2] >= ripW {
				v[2] = ripW - 1
			}
			if v[3] >= ripH {
				v[3] = ripH - 1
			}
			if v[0] < 0 || v[1] < 0 || v[0] > v[2] || v[1] > v[3] ||
				(r.version != 1 && (v[0] == v[2] || v[1] == v[3])) {
				return
			}
		}
		r.vp = ripRect{v[0], v[1], v[2], v[3]}
	case 'L':
		if need(4) {
			r.drawLine(v[0], v[1], v[2], v[3])
		}
	case 'R':
		if need(4) {
			r.drawLine(v[0], v[1], v[2], v[1])
			r.drawLine(v[2], v[1], v[2], v[3])
			r.drawLine(v[2], v[3], v[0], v[3])
			r.drawLine(v[0], v[3], v[0], v[1])
		}
	case 'B', 'K':
		if r.noViewport() || !need(4) {
			return
		}
		if v[0] > v[2] {
			v[0], v[2] = v[2], v[0]
		}
		if v[1] > v[3] {
			v[1], v[3] = v[3], v[1]
		}
		for y := v[1]; y <= v[3]; y++ {
			for x := v[0]; x <= v[2]; x++ {
				r.fillPixel(x, y)
			}
		}
		if cmd == 'K' && r.borders {
			r.drawLine(v[0], v[1], v[2], v[1])
			r.drawLine(v[2], v[1], v[2], v[3])
			r.drawLine(v[2], v[3], v[0], v[3])
			r.drawLine(v[0], v[3], v[0], v[1])
		}
	case 'C':
		if r.noViewport() || !need(3) {
			return
		}
		r.fullEllipse(v[0], v[1], 0, 360, v[2], circleYRadius(v[2]), false, uint8(r.color))
	case 'A':
		if r.noViewport() || !need(5) {
			return
		}
		r.fullEllipse(v[0], v[1], v[2], v[3], v[4], circleYRadius(v[4]), false, uint8(r.color))
	case 'O', 'V':
		if need(6) {
			r.fullEllipse(v[0], v[1], v[2], v[3], v[4], v[5], false, uint8(r.color))
		}
	case 'o':
		if need(4) {
			r.fullEllipse(v[0], v[1], 0, 360, v[2], v[3], true, uint8(r.color))
		}
	case 'I':
		if r.noViewport() || !need(5) {
			return
		}
		r.pieSlice(v[0], v[1], v[2], v[3], v[4], circleYRadius(v[4]))
	case 'i':
		if !need(6) || (v[4] == 0 && v[5] == 0) {
			return
		}
		r.pieSlice(v[0], v[1], v[2], v[3], v[4], v[5])
	case 'P', 'p', 'l':
		if r.noViewport() || n <= 1 || (n-1)&1 != 0 {
			return
		}
		np := v[0]
		if np < 2 || np > (n-1)/2 {
			return
		}
		raw := make([]ripPt, 0, np+1)
		for i := 0; i < np; i++ {
			raw = append(raw, ripPt{v[1+i*2], v[2+i*2]})
		}
		switch cmd {
		case 'l':
			for i := 1; i < np; i++ {
				r.drawLine(raw[i-1].x, raw[i-1].y, raw[i].x, raw[i].y)
			}
		case 'P':
			raw = append(raw, raw[0])
			r.polyOutline(collectVertices(raw, false))
		case 'p':
			raw = append(raw, raw[0])
			buf := collectVertices(raw, true)
			r.scanlinePolyFill(buf)
			if r.color != 0 {
				r.polyOutline(buf)
			}
		}
	case 'F':
		if need(3) {
			r.floodFill(v[0], v[1], v[2])
		}
	case 'W':
		if need(1) {
			if v[0] == 0 {
				r.xor = false
			} else if v[0] == 1 {
				r.xor = true
			}
		}
	case 'X':
		if !r.noViewport() && need(2) {
			r.setPixel(v[0], v[1], uint8(r.color))
		}
	case 'j':
		if !r.noViewport() && need(2) {
			r.drawLine(v[0], v[1], v[0], v[1])
		}
	case 'S':
		if !need(2) || v[0] > 0x0b || v[1] > 255 {
			return
		}
		r.fillColor = v[1] & 15
		r.fillStyle = v[0]
		r.fillPat = ripFillPatterns[v[0]]
	case 's':
		if !need(9) {
			return
		}
		for i := 0; i < 8; i++ {
			r.fillPat[i] = uint8(v[i])
		}
		if v[8] < 0 || v[8] > 255 {
			return
		}
		r.fillColor = v[8] & 15
		r.fillStyle = -1
	case '=':
		if !need(3) || v[0] > 4 || v[2] > 3 {
			return
		}
		if v[0] < 4 {
			r.linePat = ripLinePatterns[v[0]]
		} else {
			r.linePat = uint16(v[1])
		}
		r.lineStyle = v[0]
		r.lineWidth = v[2]
	case 'Z':
		if !need(9) {
			return
		}
		if v[8] <= 0 {
			if r.version == 1 {
				v[8] = 200
			} else {
				v[8] = 0x3FC
			}
		}
		r.bezier(v[0], v[1], v[2], v[3], v[4], v[5], v[6], v[7], v[8])
	case 'Q':
		if !need(16) {
			return
		}
		for i := 0; i < 16; i++ {
			if r.version != 1 && v[i] > 63 {
				break
			}
			r.pal[i] = uint8(v[i] & 63)
		}
		r.dirty = true
	case 'a':
		if !need(2) || v[0] > 15 {
			return
		}
		if r.version != 1 && v[1] > 63 {
			return
		}
		r.pal[v[0]] = uint8(v[1] & 63)
		r.dirty = true
	case 'N':
		if need(1) {
			r.borders = v[0] != 0
		}
	case 'f':
		// world frame (RIPscrip 2): the canvas stays 640x350
	}
}

func signAll(v []int, first, count int) {
	for i := first; i < len(v) && i < first+count; i++ {
		v[i] = signedWord(v[i])
	}
}

func signedByte(w int) int {
	b := w & 0xff
	if b < 0x80 {
		return b
	}
	return b - 0x100
}

// ---- stroke / bitmap text ----

func (r *ripState) strokeFont() []byte {
	if r.fontNum < 1 || r.fontNum > 10 {
		return nil
	}
	return ripStrokeFonts[r.fontNum-1]
}

func u16at(b []byte, o int) int {
	if o+1 >= len(b) {
		return 0
	}
	return int(b[o]) | int(b[o+1])<<8
}

func (r *ripState) charWidthRaw(ch byte) int {
	if r.fontNum == 0 {
		return 8
	}
	f := r.strokeFont()
	if f == nil || len(f) < 0x91 {
		return 0
	}
	fchar := int(f[0x84])
	if int(ch) < fchar {
		return 0
	}
	nchars := u16at(f, 0x81)
	chnum := int(ch) - fchar
	if chnum >= nchars {
		return 0
	}
	o := 0x90 + nchars*2 + chnum
	if o >= len(f) {
		return 0
	}
	return int(f[o])
}

func (r *ripState) charWidth(ch byte) int {
	if r.fontNum == 0 {
		return 8 * r.fontSize
	}
	return r.charWidthRaw(ch) * ripStrokeMults[r.fontSize] / ripStrokeDivs[r.fontSize]
}

func (r *ripState) writeChar(ch byte) {
	if r.noViewport() {
		return
	}
	if r.fontNum == 0 {
		size := r.fontSize
		if !r.fontVert {
			clip := 8*size - 2
			vw, vh := r.vp.ex-r.vp.sx, r.vp.ey-r.vp.sy
			if r.x < 0 || r.x >= vw-clip || r.y < 0 || r.y >= vh-clip {
				r.x += 8 * size
				return
			}
		}
		base := int(ch) * 8
		col := uint8(r.color)
		for y := 0; y < 8; y++ {
			bits := ripFont8x8[base+y]
			for x := 0; x < 8; x++ {
				if bits&(0x80>>uint(x)) == 0 {
					continue
				}
				for ys := 0; ys < size; ys++ {
					for xs := 0; xs < size; xs++ {
						if r.fontVert {
							r.setPixel(r.x+y*size+ys-8*size, r.y-x*size-xs-1, col)
						} else {
							r.setPixel(r.x+x*size+xs, r.y+y*size+ys, col)
						}
					}
				}
			}
		}
		if r.fontVert {
			r.y += 8 * size
		} else {
			r.x += 8 * size
		}
		return
	}
	f := r.strokeFont()
	if f == nil || len(f) < 0x91 {
		return
	}
	xs, ys := r.x, r.y
	fchar := int(f[0x84])
	if int(ch) < fchar {
		return
	}
	chnum := int(ch) - fchar
	nchars := u16at(f, 0x81)
	if chnum >= nchars {
		return
	}
	off := 0x80 + u16at(f, 0x85) + u16at(f, 0x90+chnum*2)
	mult, div := ripStrokeMults[r.fontSize], ripStrokeDivs[r.fontSize]
	yh := (int(int8(f[0x88])) - int(int8(f[0x8a]))) * mult / div
	origW, origP := r.lineWidth, r.linePat
	r.lineWidth, r.linePat = 1, 0xffff
	for oc := 1; oc != 0; {
		if off+1 >= len(f) {
			break
		}
		cx, cy := f[off], f[off+1]
		off += 2
		oc = int(cx>>6)&2 | int(cy>>7)&1
		cx &= 0x7f
		cy &= 0x7f
		sx, sy := int(cx), int(cy)
		if sx&0x40 != 0 {
			sx -= 0x80
		}
		if sy&0x40 != 0 {
			sy -= 0x80
		}
		bcx, bcy := sx*mult/div, sy*mult/div
		var dx, dy int
		if r.fontVert {
			dx, dy = yh-bcy, -bcx
		} else {
			dx, dy = bcx, yh-bcy
		}
		switch oc {
		case 3:
			r.drawLine(r.x, r.y, xs+dx, ys+dy)
			fallthrough
		case 2:
			r.x, r.y = xs+dx, ys+dy
		}
	}
	if r.fontVert {
		r.x = xs + yh
	} else {
		r.y = ys
	}
	r.lineWidth, r.linePat = origW, origP
}

func (r *ripState) writeText(s string) {
	if r.fontVert {
		sx, sy := r.x, r.y
		tw := 0
		for i := 0; i < len(s); i++ {
			if s[i] == '\n' {
				continue
			}
			if r.fontNum == 0 {
				tw += 8 * r.fontSize
			} else {
				tw += r.charWidthRaw(s[i])
			}
		}
		if r.fontNum != 0 {
			tw = tw * ripStrokeMults[r.fontSize] / ripStrokeDivs[r.fontSize]
		}
		r.y += tw
		cy := r.y
		for i := 0; i < len(s); i++ {
			if s[i] == '\n' {
				continue
			}
			r.x, r.y = sx, cy
			r.writeChar(s[i])
			cy -= r.charWidth(s[i])
		}
		r.y = sy
		r.x = sx + tw
		return
	}
	for i := 0; i < len(s); i++ {
		if s[i] != '\n' {
			r.writeChar(s[i])
		}
	}
}

// ripVersionReply answers the ESC [ ! RIPscrip detection query.
func (p *Parser) ripVersionReply() {
	if p.RIPVer == 3 {
		p.reply("RIPSCRIP030001")
	} else if p.RIPVer != 0 {
		p.reply("RIPSCRIP015410")
	}
}

// ripOff is ESC [ 1 !: the host turns RIPscrip off for this call.
func (p *Parser) ripOff() {
	p.RIPVer = 0
	if p.rip != nil && p.rip.active {
		p.S.gfx = nil
		p.S.CursorVisible = true
		p.S.Dirty = true
	}
	p.rip = nil
}

var ripChoices = []string{"off", "1.54", "3.0"}

func ripChoice(s string) string {
	for _, c := range ripChoices {
		if c == s {
			return s
		}
	}
	return "off"
}

func ripVersionOf(s string) int {
	switch s {
	case "1.54":
		return 1
	case "3.0":
		return 3
	}
	return 0
}

// ripQuery handles ESC [ <n> !: 0 (or none) asks for the RIPscrip version,
// 1 turns RIPscrip off. Other numbers are ignored. It reports whether the
// sequence was RIP's.
func (p *Parser) ripQuery() bool {
	n := 0
	for _, c := range p.params {
		if c < '0' || c > '9' {
			return false
		}
		n = n*10 + int(c-'0')
		if n > 1000 {
			return false
		}
	}
	switch n {
	case 0:
		p.ripVersionReply()
	case 1:
		p.ripOff()
	}
	return true
}
