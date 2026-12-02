package main

// RIPscrip mouse regions, buttons, the clipboard and host commands.
// Ported from SyncTERM's ripper.c (GPL-2.0-or-later).

import "strings"

type ripImage struct {
	w, h int
	pix  []uint8
}

type ripButton struct {
	width, height, bevelSize               int
	orient                                 int // 0 above, 1 left, 2 centre, 3 right, 4 below
	kind                                   int // 0 icon, 1 clipboard, 2 plain
	cfore, cdshadow, chigh, cshadow, csurf int
	culine, ccorner, group                 int
	invertable, resetafter, chisel         bool
	recessed, dropshadow, autostamp, bevel bool
	mouse, underlinehk, hot, vadjust       bool
	radiogroup, sunken, cbgroup, highlight bool
	explode, leftJustify, rightJustify     bool
	box                                    ripRect // absolute; ex/ey exclusive like SyncTERM
	icon, label, command                   string
	selected                               bool
	hotkey                                 byte
	highlightHK                            bool
	fontNum, fontSize                      int
	fontVert                               bool
}

const (
	btnIcon = iota
	btnClipboard
	btnPlain
)

type ripField struct {
	hot            bool
	x1, y1, x2, y2 int
	invertable     bool
	resetafter     bool
	command        string
	b              *ripButton
}

func (f *ripField) contains(x, y int) bool {
	if f.hot {
		return x >= f.x1 && x <= f.x2 && y >= f.y1 && y <= f.y2
	}
	b := f.b
	return x >= b.box.sx && x <= b.box.ex && y >= b.box.sy && y <= b.box.ey
}

func (r *ripState) fieldCapacity() bool {
	return r.version != 1 || len(r.fields) < 128
}

func (r *ripState) levelCommand(p *Parser, level, sub int, cmd byte, args string) {
	if sub != 0 || level != 1 {
		return
	}
	desc, ok := findRipDesc(level, cmd)
	if !ok {
		return
	}
	v, text, _, ok := parseRipArgs(args, desc)
	if !ok {
		return
	}
	n := len(v)
	if r.version == 1 {
		switch cmd {
		case 'C', 'T', 'U':
			signAll(v, 0, 4)
		case 'M':
			signAll(v, 1, 4)
		case 'G':
			signAll(v, 0, 6)
		case 'P':
			signAll(v, 0, 2)
		case 'B':
			if n >= 17 || n >= 15 {
				v[0], v[1] = signedWord(v[0]), signedWord(v[1])
				for i := 5; i <= 9 && i < n; i++ {
					v[i] &= 15
				}
				if n > 13 {
					v[12] &= 15
					v[13] &= 15
				}
			}
		}
	}
	switch cmd {
	case 'K':
		r.fields = nil
		r.pressed = nil
	case 'E':
	case 'M':
		if n < 7 || !r.fieldCapacity() || v[0] > 127 && r.version == 1 {
			return
		}
		x1, y1, x2, y2 := v[1], v[2], v[3], v[4]
		w, h := r.vp.ex-r.vp.sx, r.vp.ey-r.vp.sy
		if r.version == 1 {
			x1, y1 = min(x1, w), min(y1, h)
			x2, y2 = min(x2, w), min(y2, h)
		} else if x2 > w || y2 > h {
			return
		}
		if v[5] > 1 || v[6] > 1 {
			return
		}
		f := &ripField{hot: true, x1: x1 + r.vp.sx, y1: y1 + r.vp.sy, x2: x2 + r.vp.sx, y2: y2 + r.vp.sy,
			invertable: v[5] != 0, resetafter: v[6] != 0, command: text}
		r.fields = append([]*ripField{f}, r.fields...)
	case 'B':
		if n < 14 {
			return
		}
		if r.version != 1 && (v[2] < 0 || v[2] > 4) {
			return
		}
		k := v[3] & (1 | 128 | 256)
		if r.version != 1 && k&(k-1) != 0 {
			return
		}
		for _, i := range []int{5, 6, 7, 8, 9, 12, 13} {
			if v[i] > 255 {
				return
			}
		}
		if r.version != 1 && v[10] > 255 {
			return
		}
		b := &r.bstyle
		b.width, b.height, b.orient, b.bevelSize = v[0], v[1], v[2], v[4]
		switch {
		case v[3]&1 != 0:
			b.kind = btnClipboard
		case v[3]&128 != 0:
			b.kind = btnIcon
		case v[3]&256 != 0:
			b.kind = btnPlain
		}
		b.cfore, b.cdshadow, b.chigh, b.cshadow, b.csurf = v[5], v[6], v[7], v[8], v[9]
		b.group, b.culine, b.ccorner = v[10], v[12], v[13]
		f1, f2 := v[3], v[11]
		b.invertable, b.resetafter = f1&2 != 0, f1&4 != 0
		b.chisel, b.recessed, b.dropshadow = f1&8 != 0, f1&16 != 0, f1&32 != 0
		b.autostamp, b.bevel, b.mouse = f1&64 != 0, f1&512 != 0, f1&1024 != 0
		b.underlinehk, b.hot, b.vadjust = f1&2048 != 0, f1&4096 != 0, f1&8192 != 0
		b.radiogroup, b.sunken = f1&16384 != 0, f1&32768 != 0
		b.cbgroup, b.highlight, b.explode = f2&1 != 0, f2&2 != 0, f2&4 != 0
		b.leftJustify, b.rightJustify = f2&8 != 0, f2&16 != 0
	case 'U':
		if n < 7 {
			return
		}
		r.addButton(p, v[0], v[1], v[2], v[3], v[4], v[5], text)
	case 'C':
		if n < 5 {
			return
		}
		x0, y0, x1, y1 := v[0], v[1], v[2], v[3]
		if x0 > x1 {
			x0, x1 = x1, x0
		}
		if y0 > y1 {
			y0, y1 = y1, y0
		}
		w, h := x1-x0+1, y1-y0+1
		if ((w+7)/8)*4*h+6 > 65535 {
			return // BGI "image too large"
		}
		r.clip = r.getImage(x0+r.vp.sx, y0+r.vp.sy, x1+r.vp.sx, y1+r.vp.sy)
	case 'P':
		if n < 4 || v[2] > 4 || r.clip == nil {
			return
		}
		ax, ay := v[0]+r.vp.sx, v[1]+r.vp.sy
		if ax < 0 || ay < 0 || ax+r.clip.w-1 > r.vp.ex {
			return
		}
		r.stamp(r.clip, ax, ay, v[2])
	case 'G':
		if n >= 6 {
			r.copyRegion(v)
		}
	}
}

func (r *ripState) getImage(x0, y0, x1, y1 int) *ripImage {
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	if x1 >= ripW {
		x1 = ripW - 1
	}
	if y1 >= ripH {
		y1 = ripH - 1
	}
	if x1 < x0 || y1 < y0 {
		return nil
	}
	im := &ripImage{w: x1 - x0 + 1, h: y1 - y0 + 1}
	im.pix = make([]uint8, im.w*im.h)
	for y := 0; y < im.h; y++ {
		copy(im.pix[y*im.w:(y+1)*im.w], r.px[(y0+y)*ripW+x0:])
	}
	return im
}

// stamp puts an image on the canvas: 0 COPY, 1 XOR, 2 OR, 3 AND, 4 NOT.
func (r *ripState) stamp(im *ripImage, ax, ay, mode int) {
	for y := 0; y < im.h; y++ {
		for x := 0; x < im.w; x++ {
			s := im.pix[y*im.w+x]
			d := r.getRaw(ax+x, ay+y)
			switch mode {
			case 1:
				s ^= d
			case 2:
				s |= d
			case 3:
				s &= d
			case 4:
				s = ^s & 15
			}
			r.setRaw(ax+x, ay+y, s)
		}
	}
}

func (r *ripState) copyRegion(p []int) {
	left, top, right, bottom, dest := p[0], p[1], p[2], p[3], p[5]
	if left > right {
		left, right = right, left
	}
	if top > bottom {
		top, bottom = bottom, top
	}
	origDY := bottom - top
	if r.version == 1 {
		if origDY == 0 {
			return
		}
		left -= left % 8
		if right%8 != 0 {
			left += 8 - right%8
		}
		left -= p[4] % 8
	}
	clamp := func(v, hi int) int {
		if v < 0 {
			return 0
		}
		if v >= hi {
			return hi - 1
		}
		return v
	}
	left, right = clamp(left, ripW), clamp(right, ripW)
	top, bottom, dest = clamp(top, ripH), clamp(bottom, ripH), clamp(dest, ripH)
	height := bottom - top + 1
	var width int
	if r.version == 1 {
		if dest+origDY-1 >= ripH {
			return
		}
		if dest > top && left > right {
			left, right = right, left
		}
		if left > right {
			return
		}
		width = (right - left + 1) / 8 * 8
		left = left / 8 * 8
		if height > ripH-dest {
			height = ripH - dest
		}
	} else {
		if height > ripH-dest {
			return
		}
		left = left / 8 * 8
		right = (right + 7) / 8 * 8
		if right >= ripW {
			right = ripW
		}
		width = right - left
	}
	if width <= 0 || height <= 0 || dest == top {
		return
	}
	im := r.getImage(left, top, left+width-1, top+height-1)
	if im != nil {
		r.stamp(im, left, dest, 0)
	}
}

// ---- buttons ----

func (r *ripState) absPixel(ax, ay int, c uint8) {
	if ax < r.vp.sx || ax > r.vp.ex || ay < r.vp.sy || ay > r.vp.ey {
		return
	}
	r.setRaw(ax, ay, c)
}

func (r *ripState) absLine(x1, y1, x2, y2 int, c uint8) {
	r.setLine(x1-r.vp.sx, y1-r.vp.sy, x2-r.vp.sx, y2-r.vp.sy, c, 0xffff, 1)
}

func chiselInset(h int) (int, int) {
	switch {
	case h < 12:
		return 1, 1
	case h < 25:
		return 3, 2
	case h < 40:
		return 4, 3
	case h < 75:
		return 6, 5
	case h < 150:
		return 7, 5
	case h < 200:
		return 8, 6
	case h < 250:
		return 10, 7
	case h < 300:
		return 11, 8
	}
	return 13, 9
}

func (r *ripState) invertRect(x1, y1, x2, y2 int) {
	for y := y1; y <= y2; y++ {
		for x := x1; x <= x2; x++ {
			r.setRaw(x, y, r.getRaw(x, y)^15)
		}
	}
}

func (r *ripState) addButton(p *Parser, x1, y1, x2, y2, hotkey, flags int, text string) {
	if r.bstyle.mouse && !r.fieldCapacity() {
		return
	}
	b := r.bstyle
	b.box.sx, b.box.sy = x1+r.vp.sx, y1+r.vp.sy
	if b.kind == btnPlain && r.bstyle.width > 0 && r.bstyle.height > 0 {
		b.box.ex, b.box.ey = b.box.sx+r.bstyle.width, b.box.sy+r.bstyle.height
	} else {
		b.box.ex, b.box.ey = x2+r.vp.sx, y2+r.vp.sy
	}
	if r.version == 1 && b.kind == btnPlain {
		if b.box.sx > b.box.ex {
			b.box.sx, b.box.ex = b.box.ex, b.box.sx
		}
		if b.box.sy > b.box.ey {
			b.box.sy, b.box.ey = b.box.ey, b.box.sy
		}
	}
	b.icon, b.label, b.command = "", "", ""
	if i := strings.Index(text, "<>"); i < 0 {
		b.icon = text
	} else {
		b.icon = text[:i]
		rest := text[i+2:]
		if j := strings.Index(rest, "<>"); j < 0 {
			b.label = rest
		} else {
			b.label, b.command = rest[:j], rest[j+2:]
		}
	}
	b.selected = flags&1 != 0
	b.hotkey = byte(hotkey)
	b.highlightHK = r.version != 1 || signedWord(hotkey) > 0
	b.fontNum, b.fontSize, b.fontVert = r.fontNum, r.fontSize, r.fontVert
	bp := &b
	if b.mouse {
		r.fields = append([]*ripField{{b: bp}}, r.fields...)
	}
	r.drawButton(bp, bp.selected)
	if bp.selected && bp.command != "" {
		r.hostCommand(p, bp.command)
	}
}

func (r *ripState) col(c int, inverted bool) uint8 {
	if inverted {
		return uint8(15 ^ (c & 15))
	}
	return uint8(c & 15)
}

func (r *ripState) drawButton(b *ripButton, inverted bool) {
	ch, cs := r.col(b.chigh, inverted), r.col(b.cshadow, inverted)
	su, ul, cc := r.col(b.csurf, inverted), r.col(b.culine, inverted), r.col(b.ccorner, inverted)
	bx1, by1, bx2, by2 := b.box.sx, b.box.sy, b.box.ex, b.box.ey
	if bx2 == bx1 {
		bx1--
		bx2++
	}
	if by2 == by1 {
		by1--
		by2++
	}
	bevelSize, bevelStart := b.bevelSize, 1
	if b.bevel && b.bevelSize == 0 {
		bevelSize, bevelStart = 1, 0
	}
	switch b.kind {
	case btnClipboard:
		if r.clip != nil {
			mode := 0
			if inverted {
				mode = 4
			}
			r.stamp(r.clip, b.box.sx, b.box.sy, mode)
			bx1, by1 = b.box.sx, b.box.sy
			bx2, by2 = bx1+r.clip.w, by1+r.clip.h
			b.box.ex, b.box.ey = bx2, by2
		}
	case btnIcon:
		// icons (.ICN files) are not loaded yet; the label is still drawn
	default:
		for y := by1; y < by2; y++ {
			for x := bx1; x < bx2; x++ {
				r.absPixel(x, y, su)
			}
		}
	}
	if b.chisel {
		xi, yi := chiselInset(by2 - by1)
		r.absLine(bx1+xi+1, by1+yi+1, bx2-xi-1, by1+yi+1, ch)
		r.absLine(bx2-xi-1, by1+yi+1, bx2-xi-1, by2-yi-1, ch)
		r.absLine(bx2-xi-1, by2-yi-1, bx1+xi+1, by2-yi-1, ch)
		r.absLine(bx1+xi+1, by2-yi-1, bx1+xi+1, by1+yi+1, ch)
		r.absLine(bx1+xi, by1+yi, bx2-xi-1, by1+yi, cs)
		r.absLine(bx1+xi, by1+yi, bx1+xi, by2-yi-1, cs)
		iiy, iix := by2-2-yi, bx2-xi-2
		if iiy > by1+yi+1 && iiy < by2-yi-1 {
			r.absLine(bx1+xi+2, iiy, bx2-xi-2, iiy, cs)
			r.absLine(iix, iiy, iix, by1+yi+2, cs)
		} else if iiy <= by1 {
			r.absLine(iix, iiy, bx1+xi, iiy, cs)
			r.absLine(iix, iiy, iix, by1+yi, cs)
		}
	}
	if b.sunken {
		sx, sy := 0, 0
		if b.box.ex-b.box.sx < 2 {
			sx = 1
		}
		if b.box.ey-b.box.sy < 2 {
			sy = 1
		}
		r.absLine(b.box.sx+sx, b.box.sy, b.box.ex-1-sx, b.box.sy, cs)
		r.absLine(b.box.sx, b.box.sy+sy, b.box.sx, b.box.ey-1-sy, cs)
		r.absLine(b.box.ex-1, b.box.ey-1-sy, b.box.ex-1, b.box.sy+sy, ch)
		r.absLine(b.box.ex-1-sx, b.box.ey-1, b.box.sx+sx, b.box.ey-1, ch)
		if b.box.ex-b.box.sx >= 3 && b.box.ey-b.box.sy >= 3 {
			r.absPixel(b.box.sx, b.box.sy, cc)
			r.absPixel(b.box.ex-1, b.box.sy, cc)
			r.absPixel(b.box.ex-1, b.box.ey-1, cc)
			r.absPixel(b.box.sx, b.box.ey-1, cc)
		}
	}
	if b.bevel {
		for i := bevelStart; i <= bevelSize; i++ {
			r.absLine(b.box.sx-i, b.box.sy-i, b.box.ex-1+i, b.box.sy-i, ch)
			r.absLine(b.box.sx-i, b.box.sy-i, b.box.sx-i, b.box.ey-1+i, ch)
			r.absLine(b.box.ex-1+i, b.box.ey-1+i, b.box.ex-1+i, b.box.sy-i, cs)
			r.absLine(b.box.ex-1+i, b.box.ey-1+i, b.box.sx-i, b.box.ey-1+i, cs)
			r.absPixel(b.box.sx-i, b.box.sy-i, cc)
			r.absPixel(b.box.ex-1+i, b.box.sy-i, cc)
			r.absPixel(b.box.sx-i, b.box.ey-1+i, cc)
			r.absPixel(b.box.ex-1+i, b.box.ey-1+i, cc)
		}
	}
	if b.recessed {
		rcs, rch, rcc := uint8(b.cshadow&15), uint8(b.chigh&15), uint8(b.ccorner&15)
		rx, ry := b.box.sx, b.box.sy
		rw, rh := b.box.ex-b.box.sx, b.box.ey-b.box.sy
		if b.bevel {
			rw += 2 * bevelSize
			rh += 2 * bevelSize
			rx -= bevelSize
			ry -= bevelSize
		}
		rw += 4
		rh += 4
		rx -= 2
		ry -= 2
		r.absLine(rx, ry, rx+rw-1, ry, rcs)
		r.absLine(rx, ry, rx, ry+rh-1, rcs)
		r.absLine(rx+rw-1, ry, rx+rw-1, ry+rh-1, rch)
		r.absLine(rx, ry+rh-1, rx+rw-1, ry+rh-1, rch)
		r.absPixel(rx, ry, rcc)
		r.absPixel(rx+rw-1, ry, rcc)
		r.absPixel(rx, ry+rh-1, rcc)
		r.absPixel(rx+rw-1, ry+rh-1, rcc)
		r.absLine(rx+1, ry+1, rx+rw-2, ry+1, 0)
		r.absLine(rx+1, ry+1, rx+1, ry+rh-2, 0)
		r.absLine(rx+rw-2, ry+1, rx+rw-2, ry+rh-2, 0)
		r.absLine(rx+1, ry+rh-2, rx+rw-2, ry+rh-2, 0)
	}
	if b.autostamp {
		r.clip = r.getImage(bx1-bevelSize, by1-bevelSize, bx2+bevelSize, by2+bevelSize)
		r.bstyle.kind = btnClipboard
		r.bstyle.chisel, r.bstyle.bevel, r.bstyle.autostamp, r.bstyle.sunken = false, false, false, false
	}
	if b.label != "" && b.orient <= 4 {
		r.drawButtonLabel(b, inverted, ul)
	}
	r.dirty = true
}

func (r *ripState) fontMetric(num, size int) [4]int {
	i := num*10 + size - 1
	if num < 0 || num > 10 || size < 1 || size > 10 || i >= len(ripFontMetrics) {
		return [4]int{}
	}
	return ripFontMetrics[i]
}

func (r *ripState) strWidth(s string) int {
	tw := 0
	for i := 0; i < len(s); i++ {
		if r.fontNum == 0 {
			tw += 8 * r.fontSize
		} else {
			tw += r.charWidthRaw(s[i])
		}
	}
	if r.fontNum != 0 {
		tw = tw * ripStrokeMults[r.fontSize] / ripStrokeDivs[r.fontSize]
	}
	return tw
}

func (r *ripState) buttonHCenter(b *ripButton, rawX0, rawW, extX0, extW, tw int) int {
	d := rawW - tw
	if b.leftJustify && b.bevel {
		if b.chisel {
			return extX0 + 20
		}
		return extX0 + 10
	}
	if b.rightJustify && b.bevel {
		if b.chisel {
			return extX0 + extW - 20 - tw
		}
		return extX0 + extW - 10 - tw
	}
	if b.leftJustify {
		return b.box.sx
	}
	if b.rightJustify {
		return b.box.ex - tw
	}
	neg := 0
	if d < 0 {
		neg = -1
	}
	return rawX0 + ((d - neg) >> 1)
}

func (r *ripState) drawButtonLabel(b *ripButton, inverted bool, ul uint8) {
	sFont, sSize, sVert := r.fontNum, r.fontSize, r.fontVert
	oc, ox, oy := r.color, r.x, r.y
	defer func() {
		r.fontNum, r.fontSize, r.fontVert = sFont, sSize, sVert
		r.color, r.x, r.y = oc, ox, oy
	}()
	r.fontNum, r.fontSize, r.fontVert = b.fontNum, b.fontSize, b.fontVert
	width := r.strWidth(b.label)
	m := r.fontMetric(r.fontNum, r.fontSize)
	top, bow, base, drop := m[0], m[1], m[2], m[3]
	_ = bow
	height := base - top + 1
	hasDesc := false
	for i := 0; i < len(b.label); i++ {
		if ripLowChar[b.label[i]] != 0 {
			hasDesc = true
			break
		}
	}
	descDelta := drop - base
	if hasDesc && b.vadjust {
		height += descDelta
	}
	bev, rec := 0, 0
	if b.bevel {
		bev = b.bevelSize
	}
	if b.recessed {
		rec = 2
	}
	rawW, rawX0 := b.box.ex-b.box.sx, b.box.sx
	tot := rec + bev
	extX0, extY0 := b.box.sx-tot, b.box.sy-tot
	extX1, extY1 := b.box.ex-1+tot, b.box.ey-1+tot
	extW := rawW + 2*bev
	extH := (b.box.ey - b.box.sy) + 2*bev
	ydiff := extH - height
	half := func(v int) int {
		neg := 0
		if v < 0 {
			neg = -1
		}
		return (v - neg) >> 1
	}
	var x, si int
	switch b.orient {
	case 0:
		x = r.buttonHCenter(b, rawX0, rawW, extX0, extW, width)
		si = extY0 - 5 - height
		if hasDesc && b.vadjust {
			si -= descDelta
		}
	case 1:
		x = extX0 - width - 8
		si = extY0 + half(ydiff) + 2
		if b.underlinehk {
			si--
		}
		if hasDesc {
			si += half(descDelta)
		}
	case 2:
		x = r.buttonHCenter(b, rawX0, rawW, extX0, extW, width)
		si = extY0 + half(ydiff) + 1
	case 3:
		x = extX1 + 8
		si = extY0 + half(ydiff) + 2
		if b.underlinehk {
			si--
		}
		if hasDesc {
			si += half(descDelta)
		}
	case 4:
		x = r.buttonHCenter(b, rawX0, rawW, extX0, extW, width)
		si = extY1 + 3
	}
	if b.recessed {
		si += 2
	}
	if b.kind == btnClipboard {
		if !hasDesc {
			si--
		}
	} else if b.kind == btnPlain || b.kind == btnIcon {
		si--
	}
	y := si - top
	// labels are drawn in absolute canvas coordinates
	vp := r.vp
	r.vp = ripRect{0, 0, ripW - 1, ripH - 1}
	defer func() { r.vp = vp }()
	inv := func(c int) int {
		if inverted {
			return 15 ^ (c & 15)
		}
		return c & 15
	}
	if b.dropshadow {
		r.x, r.y = x+1, y+1
		r.color = inv(b.cdshadow)
		for i := 0; i < len(b.label); i++ {
			r.writeChar(b.label[i])
		}
	}
	r.x, r.y = x, y
	r.color = inv(b.cfore)
	hk := -1
	if b.highlightHK && (b.highlight || b.underlinehk) {
		for i := 0; i < len(b.label); i++ {
			if upper(b.label[i]) == upper(b.hotkey) {
				hk = i
				break
			}
		}
	}
	if hk >= 0 && b.highlight {
		pw := r.strWidth(b.label[:hk])
		hw := r.strWidth(b.label[hk : hk+1])
		r.x, r.y = x, y
		for i := 0; i < hk; i++ {
			r.writeChar(b.label[i])
		}
		r.x = x + pw
		r.color = inv(b.culine)
		r.writeChar(b.label[hk])
		r.x = x + pw + hw
		r.color = inv(b.cfore)
		for i := hk + 1; i < len(b.label); i++ {
			r.writeChar(b.label[i])
		}
	} else {
		r.writeText(b.label)
	}
	if hk >= 0 && b.underlinehk {
		pw := r.strWidth(b.label[:hk])
		hw := r.strWidth(b.label[hk : hk+1])
		bottom := base
		if ripLowChar[b.label[hk]] != 0 {
			bottom = drop
		}
		uly := (si - top) + bottom + 3
		if b.dropshadow {
			uly++
		}
		r.setLine(x+pw, uly, x+pw+hw-2, uly, ul, 0xffff, 1)
	}
}

// ---- host commands ----

// hostCommand sends a button / region command to the host, expanding ^X
// control characters as RIPterm does.
func (r *ripState) hostCommand(p *Parser, cmd string) {
	var out []byte
	for i := 0; i < len(cmd); i++ {
		c := cmd[i]
		switch {
		case c == '^' || c == '`':
			if i+1 < len(cmd) && cmd[i+1] == c {
				out = append(out, c)
				i++
			} else if i+1 < len(cmd) {
				u := upper(cmd[i+1])
				if u >= '@' && u <= '_' {
					out = append(out, u-'@')
					i++
				}
			}
		case c == '$':
			if j := strings.IndexByte(cmd[i+1:], '$'); j >= 0 {
				i += j + 1 // text variables are not expanded yet
			}
		default:
			out = append(out, c)
		}
	}
	if len(out) > 0 {
		p.reply(string(out))
	}
}

func (r *ripState) pressButton(p *Parser, b *ripButton) {
	r.hostCommand(p, b.command)
	if len(r.fields) > 0 && b.resetafter {
		r.reset()
	}
}

// Mouse handles a left button press or release at canvas coordinates.
// It reports whether RIP used the event.
func (r *ripState) Mouse(p *Parser, down bool, cx, cy int) bool {
	if down {
		var hit *ripField
		for _, f := range r.fields {
			if f.contains(cx, cy) {
				hit = f
				break
			}
		}
		r.pressed = hit
		if hit == nil {
			return false
		}
		if hit.hot {
			if hit.invertable {
				r.invertRect(hit.x1, hit.y1, hit.x2, hit.y2)
			}
			return true
		}
		b := hit.b
		switch {
		case b.radiogroup:
			for _, f := range r.fields {
				if f.hot || f.b == b || !f.b.radiogroup || f.b.group != b.group || !f.b.selected {
					continue
				}
				f.b.selected = false
				r.drawButton(f.b, false)
			}
			if !b.selected {
				b.selected = true
				r.drawButton(b, true)
			}
		case b.cbgroup:
			b.selected = !b.selected
			r.drawButton(b, b.selected)
		case b.invertable:
			r.drawButton(b, !b.selected)
		}
		return true
	}
	f := r.pressed
	r.pressed = nil
	if f == nil {
		return false
	}
	if f.hot {
		if f.invertable {
			r.invertRect(f.x1, f.y1, f.x2, f.y2)
		}
		r.hostCommand(p, f.command)
		if len(r.fields) > 0 && f.resetafter {
			r.reset()
		}
		return true
	}
	b := f.b
	if b.invertable && !b.radiogroup && !b.cbgroup {
		r.drawButton(b, b.selected)
	}
	r.pressButton(p, b)
	return true
}

// Key checks a typed character against button hot keys.
func (r *ripState) Key(p *Parser, ch rune) bool {
	if !r.hotkeys || ch > 255 {
		return false
	}
	for _, f := range r.fields {
		if !f.hot && upper(f.b.hotkey) == upper(byte(ch)) && f.b.hotkey != 0 {
			r.pressButton(p, f.b)
			return true
		}
	}
	return false
}

// RIPMouse lets RIPscrip use a left click; px,py are pixels in the terminal area.
func (p *Parser) RIPMouse(down bool, px, py int) bool {
	if p.rip == nil || !p.rip.active {
		return false
	}
	w, h := p.S.Cols*p.S.CW, p.S.Rows*p.S.CH
	if w <= 0 || h <= 0 || px < 0 || py < 0 || px >= w || py >= h {
		return false
	}
	used := p.rip.Mouse(p, down, px*ripW/w, py*ripH/h)
	if used {
		p.rip.blit(p.S)
	}
	return used
}

// RIPKey lets RIPscrip use a typed character as a button hot key.
func (p *Parser) RIPKey(ch rune) bool {
	if p.rip == nil || !p.rip.active {
		return false
	}
	used := p.rip.Key(p, ch)
	if used {
		p.rip.blit(p.S)
	}
	return used
}
