package main

// RIPscrip text window (the part of the screen that shows ordinary BBS
// text on top of the pictures) and the code that puts the canvas onto the
// screen's pixel layer. Behaviour follows SyncTERM's ripper.c.

import "strconv"

func (r *ripState) glyphRow(ch byte, row int) (bits uint16, width int) {
	switch r.tcw<<8 | r.tch {
	case 8<<8 | 8:
		return uint16(font8x8[int(ch)*8+row]), 8
	case 7<<8 | 8:
		return uint16(ripFont7x8[int(ch)*8+row]), 7
	case 16<<8 | 14:
		b := font8x14[int(ch)*14+row]
		var w uint16
		for i := 0; i < 8; i++ {
			if b&(0x80>>uint(i)) != 0 {
				w |= 3 << uint(14-i*2)
			}
		}
		return w, 16
	case 7<<8 | 14:
		return uint16(font8x14[int(ch)*14+row]), 7
	}
	return uint16(font8x14[int(ch)*14+row]), 8
}

// drawCell paints one character cell (window relative) on the canvas.
func (r *ripState) drawCell(cx, cy int, ch byte, fg, bg int) {
	ax := (r.twin.x0 + cx) * r.tcw
	ay := (r.twin.y0 + cy) * r.tch
	for row := 0; row < r.tch; row++ {
		bits, w := r.glyphRow(ch, row)
		for col := 0; col < r.tcw; col++ {
			c := bg
			if bits&(1<<uint(w-1-col)) != 0 {
				c = fg
			}
			r.setRaw(ax+col, ay+row, uint8(c))
		}
	}
}

func (r *ripState) winCols() int { return r.twin.x1 - r.twin.x0 + 1 }
func (r *ripState) winRows() int { return r.twin.y1 - r.twin.y0 + 1 }

func (r *ripState) fillRectPx(x0, y0, x1, y1 int, c uint8) {
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			r.setRaw(x, y, c)
		}
	}
}

func (r *ripState) eraseText() {
	r.fillRectPx(r.twin.x0*r.tcw, r.twin.y0*r.tch,
		(r.twin.x1+1)*r.tcw-1, (r.twin.y1+1)*r.tch-1, uint8(r.tbg))
	r.tx, r.ty = 0, 0
}

func (r *ripState) eraseEOL() {
	r.fillRectPx((r.twin.x0+r.tx)*r.tcw, (r.twin.y0+r.ty)*r.tch,
		(r.twin.x1+1)*r.tcw-1, (r.twin.y0+r.ty+1)*r.tch-1, uint8(r.tbg))
}

func (r *ripState) gotoXY(x, y int) {
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	if x >= r.winCols() {
		x = r.winCols() - 1
	}
	if y >= r.winRows() {
		y = r.winRows() - 1
	}
	r.tx, r.ty = x, y
}

func (r *ripState) scrollUp() {
	x0, y0 := r.twin.x0*r.tcw, r.twin.y0*r.tch
	x1, y1 := (r.twin.x1+1)*r.tcw, (r.twin.y1+1)*r.tch
	for y := y0; y+r.tch < y1 && y+r.tch < ripH; y++ {
		copy(r.px[y*ripW+x0:y*ripW+x1], r.px[(y+r.tch)*ripW+x0:(y+r.tch)*ripW+x1])
	}
	r.fillRectPx(x0, y1-r.tch, x1-1, y1-1, uint8(r.tbg))
	r.dirty = true
}

func (r *ripState) lineFeed() {
	r.ty++
	if r.ty >= r.winRows() {
		r.ty = r.winRows() - 1
		r.scrollUp()
	}
}

func (r *ripState) putChar(ch byte) {
	if r.tx >= r.winCols() {
		if r.wrap {
			r.tx = 0
			r.lineFeed()
		} else {
			r.tx = r.winCols() - 1
		}
	}
	fg := r.tfg
	if r.tbold && fg < 8 {
		fg += 8
	}
	r.drawCell(r.tx, r.ty, ch, fg, r.tbg)
	r.tx++
}

// RIP text uses the standard attribute order for ANSI colors.
var ripANSIColor = [8]int{0, 4, 2, 6, 1, 5, 3, 7}

// text feeds one byte of ordinary BBS text to the text window.
func (r *ripState) text(p *Parser, c byte) {
	if r.inEsc {
		r.escByte(p, c)
		return
	}
	if r.textDisabled {
		return
	}
	switch c {
	case 0x1b:
		r.inEsc = true
		r.escBuf = r.escBuf[:0]
	case '\r':
		r.tx = 0
	case '\n':
		r.lineFeed()
	case 0x0b:
		if r.ty > 0 {
			r.ty--
		}
	case '\b':
		if r.tx > 0 {
			r.tx--
		}
	case '\t':
		r.tx = (r.tx + 8) &^ 7
		if r.tx >= r.winCols() {
			r.tx = r.winCols() - 1
		}
	case 0x0c:
		r.eraseText()
	case 7, 0, 0x0e, 0x0f:
	default:
		r.putChar(c)
	}
	r.dirty = true
}

func (r *ripState) escByte(p *Parser, c byte) {
	if len(r.escBuf) == 0 {
		if c == '[' {
			r.escBuf = append(r.escBuf, c)
			return
		}
		r.inEsc = false
		if c == 'c' {
			r.eraseText()
		}
		return
	}
	if c >= 0x20 && c <= 0x3f && c != '!' {
		if len(r.escBuf) < 64 {
			r.escBuf = append(r.escBuf, c)
		}
		return
	}
	params := string(r.escBuf[1:])
	r.inEsc = false
	r.csi(p, params, c)
}

func ripParams(s string) []int {
	var out []int
	cur, have := 0, false
	for i := 0; i < len(s); i++ {
		switch {
		case s[i] >= '0' && s[i] <= '9':
			cur = cur*10 + int(s[i]-'0')
			have = true
		case s[i] == ';':
			if !have {
				cur = -1
			}
			out = append(out, cur)
			cur, have = 0, false
		}
	}
	if have {
		out = append(out, cur)
	} else if len(s) > 0 && s[len(s)-1] == ';' {
		out = append(out, -1)
	}
	return out
}

func (r *ripState) csi(p *Parser, params string, final byte) {
	if final == '!' {
		a := ripParams(params)
		n := 0
		if len(a) > 0 && a[0] > 0 {
			n = a[0]
		}
		switch n {
		case 0:
			p.ripVersionReply()
		case 1:
			p.ripOff()
		}
		return
	}
	if len(params) > 0 && (params[0] == '?' || params[0] == '<' || params[0] == '=' || params[0] == '>') {
		return
	}
	a := ripParams(params)
	arg := func(i, def int) int {
		if i < len(a) && a[i] > 0 {
			return a[i]
		}
		return def
	}
	switch final {
	case 'm':
		if len(a) == 0 {
			a = []int{0}
		}
		for _, v := range a {
			switch {
			case v <= 0:
				r.tfg, r.tbg, r.tbold = 7, 0, false
			case v == 1:
				r.tbold = true
			case v == 22:
				r.tbold = false
			case v >= 30 && v <= 37:
				r.tfg = ripANSIColor[v-30]
			case v == 39:
				r.tfg = 7
			case v >= 40 && v <= 47:
				r.tbg = ripANSIColor[v-40]
			case v == 49:
				r.tbg = 0
			case v >= 90 && v <= 97:
				r.tfg = ripANSIColor[v-90] + 8
			case v >= 100 && v <= 107:
				r.tbg = ripANSIColor[v-100] + 8
			}
		}
	case 'H', 'f':
		r.gotoXY(arg(1, 1)-1, arg(0, 1)-1)
	case 'A':
		r.gotoXY(r.tx, r.ty-arg(0, 1))
	case 'B':
		r.gotoXY(r.tx, r.ty+arg(0, 1))
	case 'C':
		r.gotoXY(r.tx+arg(0, 1), r.ty)
	case 'D':
		r.gotoXY(r.tx-arg(0, 1), r.ty)
	case 'G':
		r.gotoXY(arg(0, 1)-1, r.ty)
	case 'J':
		if len(a) == 0 || a[0] == 2 || a[0] == 3 {
			r.eraseText()
		} else if a[0] == 0 {
			r.eraseEOL()
			r.fillRectPx(r.twin.x0*r.tcw, (r.twin.y0+r.ty+1)*r.tch,
				(r.twin.x1+1)*r.tcw-1, (r.twin.y1+1)*r.tch-1, uint8(r.tbg))
		}
	case 'K':
		if len(a) == 0 || a[0] == 0 {
			r.eraseEOL()
		}
	case 's':
		r.saveX, r.saveY = r.tx, r.ty
	case 'u':
		r.gotoXY(r.saveX, r.saveY)
	case 'n':
		if len(a) > 0 && a[0] == 6 {
			p.reply("\x1b[" + strconv.Itoa(r.ty+1) + ";" + strconv.Itoa(r.tx+1) + "R")
		}
	}
}

// textWindow is RIP_TEXT_WINDOW (!|w).
func (r *ripState) textWindow(x0, y0, x1, y1, wrap, size int) {
	r.wrap = wrap != 0
	if size >= 0 && size <= 4 {
		r.setTextFont(size)
	}
	maxX, maxY := ripW/r.tcw-1, ripH/r.tch-1
	if r.version == 1 {
		x0, y0, x1, y1 = signedByte(x0), signedByte(y0), signedByte(x1), signedByte(y1)
	}
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	if x1 > maxX {
		x1 = maxX
	}
	if y1 > maxY {
		y1 = maxY
	}
	if x1 < x0 {
		x1 = x0
	}
	if y1 < y0 {
		y1 = y0
	}
	r.twin.x0, r.twin.y0, r.twin.x1, r.twin.y1 = x0, y0, x1, y1
	r.tx, r.ty = 0, 0
}

// ---- screen output ----

func (r *ripState) rgb(idx uint8) uint32 {
	c := ripEGAPalette[r.pal[idx&15]&63]
	return 0xFF000000 | uint32(c[0]>>8)<<16 | uint32(c[1]>>8)<<8 | uint32(c[2]>>8)
}

// blit scales the canvas onto the screen's pixel layer.
func (r *ripState) blit(s *Screen) {
	W, H := s.Cols*s.CW, s.Rows*s.CH
	if W <= 0 || H <= 0 {
		return
	}
	redo := r.dirty || s.gfx == nil || r.lastW != W || r.lastH != H
	if !redo {
		return
	}
	s.ensureGfx()
	if len(s.gfx) != W*H {
		s.gfx = make([]uint32, W*H)
	}
	var pal [16]uint32
	for i := range pal {
		pal[i] = r.rgb(uint8(i))
	}
	for y := 0; y < H; y++ {
		row := s.gfx[y*W : (y+1)*W]
		src := r.px[(y*ripH/H)*ripW:]
		for x := range row {
			row[x] = pal[src[x*ripW/W]&15]
		}
	}
	r.lastW, r.lastH = W, H
	r.dirty = false
	s.Dirty = true
}
