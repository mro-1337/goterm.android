package main

// RIPscrip drawing primitives. Ported from SyncTERM's ripper.c
// (GPL-2.0-or-later, Copyright Stephen Hurd and contributors), which in turn
// follows the behaviour of Borland's BGI as used by RIPterm. The drawing is
// done on a 640x350 canvas of EGA palette indices.

import "math"

const (
	ripW = 640
	ripH = 350
)

var ripLinePatterns = [4]uint16{0xffff, 0xCCCC, 0xFC78, 0xF8F8}

var ripFillPatterns = [12][8]uint8{
	{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
	{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff},
	{0xff, 0xff, 0x00, 0x00, 0xff, 0xff, 0x00, 0x00},
	{0x01, 0x02, 0x04, 0x08, 0x10, 0x20, 0x40, 0x80},
	{0xe0, 0xc1, 0x83, 0x07, 0x0e, 0x1c, 0x38, 0x70},
	{0xf0, 0x78, 0x3c, 0x1e, 0x0f, 0x87, 0xc3, 0xe1},
	{0xa5, 0xd2, 0x69, 0xb4, 0x5a, 0x2d, 0x96, 0x4b},
	{0xff, 0x88, 0x88, 0x88, 0xff, 0x88, 0x88, 0x88},
	{0x81, 0x42, 0x24, 0x18, 0x18, 0x24, 0x42, 0x81},
	{0xcc, 0x33, 0xcc, 0x33, 0xcc, 0x33, 0xcc, 0x33},
	{0x80, 0x00, 0x08, 0x00, 0x80, 0x00, 0x08, 0x00},
	{0x88, 0x00, 0x22, 0x00, 0x88, 0x00, 0x22, 0x00},
}

var ripStrokeMults = [11]int{1, 3, 2, 3, 1, 4, 5, 2, 5, 3, 4}
var ripStrokeDivs = [11]int{1, 5, 3, 4, 1, 3, 3, 1, 2, 1, 1}

func (r *ripState) noViewport() bool {
	return r.vp.sx == 0 && r.vp.sy == 0 && r.vp.ex == 0 && r.vp.ey == 0
}

func (r *ripState) setRaw(ax, ay int, c uint8) {
	if ax < 0 || ay < 0 || ax >= ripW || ay >= ripH {
		return
	}
	r.px[ay*ripW+ax] = c & 15
	r.dirty = true
}

func (r *ripState) getRaw(ax, ay int) uint8 {
	if ax < 0 || ay < 0 || ax >= ripW || ay >= ripH {
		return 0
	}
	return r.px[ay*ripW+ax]
}

// drawPixel plots in the current color (XOR aware); x,y are viewport relative.
func (r *ripState) drawPixel(x, y int) {
	if x < 0 || x > r.vp.ex-r.vp.sx || y < 0 || y > r.vp.ey-r.vp.sy {
		return
	}
	ax, ay := r.vp.sx+x, r.vp.sy+y
	if r.xor {
		r.setRaw(ax, ay, r.getRaw(ax, ay)^uint8(r.color))
	} else {
		r.setRaw(ax, ay, uint8(r.color))
	}
}

func (r *ripState) setPixel(x, y int, c uint8) {
	if x < 0 || x > r.vp.ex-r.vp.sx || y < 0 || y > r.vp.ey-r.vp.sy {
		return
	}
	r.setRaw(r.vp.sx+x, r.vp.sy+y, c)
}

func (r *ripState) nativeFillPixel(ax, ay int) {
	if r.fillPat[ay&7]&(0x80>>uint(ax&7)) != 0 {
		r.setRaw(ax, ay, uint8(r.fillColor))
	} else {
		r.setRaw(ax, ay, 0)
	}
}

func (r *ripState) fillPixel(x, y int) {
	x += r.vp.sx
	y += r.vp.sy
	if x < r.vp.sx || y < r.vp.sy || x > r.vp.ex || y > r.vp.ey {
		return
	}
	r.nativeFillPixel(x, y)
}

func (r *ripState) fillSpan(x1, x2, y int) {
	if y < 0 || y > r.vp.ey-r.vp.sy {
		return
	}
	if x1 < 0 {
		x1 = 0
	}
	if x2 > r.vp.ex-r.vp.sx {
		x2 = r.vp.ex - r.vp.sx
	}
	for x := x1; x <= x2; x++ {
		r.fillPixel(x, y)
	}
}

func iabs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

// csClipLine is BGI's iterative Cohen-Sutherland clip against the viewport.
func (r *ripState) csClipLine(x1p, y1p, x2p, y2p *int) bool {
	x1, y1, x2, y2 := *x1p, *y1p, *x2p, *y2p
	sx, sy, ex, ey := r.vp.sx, r.vp.sy, r.vp.ex, r.vp.ey
	for iter := 0; iter < 64; iter++ {
		oc1, oc2 := 0, 0
		if x1 < sx {
			oc1 |= 1
		} else if x1 > ex {
			oc1 |= 2
		}
		if y1 < sy {
			oc1 |= 4
		} else if y1 > ey {
			oc1 |= 8
		}
		if x2 < sx {
			oc2 |= 1
		} else if x2 > ex {
			oc2 |= 2
		}
		if y2 < sy {
			oc2 |= 4
		} else if y2 > ey {
			oc2 |= 8
		}
		if oc1|oc2 == 0 {
			*x1p, *y1p, *x2p, *y2p = x1, y1, x2, y2
			return true
		}
		if oc1&oc2 != 0 {
			return false
		}
		swapped := false
		if oc1 == 0 {
			x1, x2 = x2, x1
			y1, y2 = y2, y1
			oc1, oc2 = oc2, oc1
			swapped = true
		}
		dx, dy := x2-x1, y2-y1
		switch {
		case oc1&1 != 0:
			if dx == 0 {
				return false
			}
			y1 += (sx - x1) * dy / dx
			x1 = sx
		case oc1&2 != 0:
			if dx == 0 {
				return false
			}
			y1 += (ex - x1) * dy / dx
			x1 = ex
		case oc1&4 != 0:
			if dy == 0 {
				return false
			}
			x1 += (sy - y1) * dx / dy
			y1 = sy
		case oc1&8 != 0:
			if dy == 0 {
				return false
			}
			x1 += (ey - y1) * dx / dy
			y1 = ey
		}
		if swapped {
			x1, x2 = x2, x1
			y1, y2 = y2, y1
		}
	}
	return false
}

// drawLine draws between two points, leaving the current position alone.
func (r *ripState) drawLine(x1, y1, x2, y2 int) {
	sx, sy := r.x, r.y
	r.x, r.y = x2, y2
	pp := 0
	r.drawLineTo(x1, y1, &pp)
	r.x, r.y = sx, sy
}

// drawLineTo draws from the current position to the target, updating it.
func (r *ripState) drawLineTo(tx, ty int, ppos *int) {
	x1, y1 := tx, ty
	x2, y2 := r.x, r.y
	ox1, oy1, ox2, oy2 := x1, y1, x2, y2
	ldx, ldy := x2-x1, y2-y1
	r.x, r.y = tx, ty
	if r.noViewport() {
		return
	}
	if r.csClipLine(&x1, &y1, &x2, &y2) {
		dx, dy := iabs(x2-x1), iabs(y2-y1)
		if y2 < y1 {
			x1, x2 = x2, x1
			y1, y2 = y2, y1
		}
		xoff, yoff := 1, 1
		if x2 < x1 {
			xoff = -1
		}
		if y2 < y1 {
			yoff = -1
		}
		var minS, minO, minD, maxS, maxE, maxO, maxD int
		horiz := dx >= dy
		if horiz {
			minS, minO, minD = y1, yoff, dy
			maxS, maxE, maxO, maxD = x1, x2, xoff, dx
		} else {
			minS, minO, minD = x1, xoff, dx
			maxS, maxE, maxO, maxD = y1, y2, yoff, dy
		}
		de := 2*minD - maxD
		pp := *ppos
		minC := minS
		for maxC := maxS; ; maxC += maxO {
			if maxS < maxE {
				if maxC > maxE {
					break
				}
			} else if maxC < maxE {
				break
			}
			if r.linePat&(1<<uint(pp)) != 0 {
				if horiz {
					r.drawPixel(maxC, minC)
				} else {
					r.drawPixel(minC, maxC)
				}
			}
			if de >= 0 {
				minC += minO
				de -= 2 * maxD
			}
			de += 2 * minD
			pp = (pp + 1) & 15
			if maxS == maxE {
				break
			}
		}
		*ppos = pp
	}
	if r.lineWidth == 3 {
		r.lineWidth = 1
		adx, ady := iabs(ldx), iabs(ldy)
		sx, sy := r.x, r.y
		for side := -1; side <= 1; side += 2 {
			var a1, b1, a2, b2 int
			if adx >= ady {
				a1, b1, a2, b2 = ox1, oy1+side, ox2, oy2+side
			} else {
				a1, b1, a2, b2 = ox1+side, oy1, ox2+side, oy2
			}
			pp := 0
			r.x, r.y = a2, b2
			r.drawLineTo(a1, b1, &pp)
		}
		r.x, r.y = sx, sy
		r.lineWidth = 3
	}
}

// setLine draws with an explicit color, pattern and width.
func (r *ripState) setLine(x1, y1, x2, y2 int, c uint8, pat uint16, width int) {
	ox1, oy1, ox2, oy2 := x1, y1, x2, y2
	ldx, ldy := x2-x1, y2-y1
	if r.noViewport() {
		return
	}
	if r.csClipLine(&x1, &y1, &x2, &y2) {
		dx, dy := iabs(x2-x1), iabs(y2-y1)
		if y2 < y1 {
			x1, x2 = x2, x1
			y1, y2 = y2, y1
		}
		xoff, yoff := 1, 1
		if x2 < x1 {
			xoff = -1
		}
		horiz := dx >= dy
		var minS, minO, minD, maxS, maxE, maxO, maxD int
		if horiz {
			minS, minO, minD = y1, yoff, dy
			maxS, maxE, maxO, maxD = x1, x2, xoff, dx
		} else {
			minS, minO, minD = x1, xoff, dx
			maxS, maxE, maxO, maxD = y1, y2, yoff, dy
		}
		de := 2*minD - maxD
		pp := 0
		minC := minS
		for maxC := maxS; ; maxC += maxO {
			if maxS < maxE {
				if maxC > maxE {
					break
				}
			} else if maxC < maxE {
				break
			}
			if pat&(1<<uint(pp)) != 0 {
				if horiz {
					r.setPixel(maxC, minC, c)
				} else {
					r.setPixel(minC, maxC, c)
				}
			}
			if de >= 0 {
				minC += minO
				de -= 2 * maxD
			}
			de += 2 * minD
			pp++
			if pp == 16 {
				pp = 0
			}
			if maxS == maxE {
				break
			}
		}
	}
	if width == 3 {
		adx, ady := iabs(ldx), iabs(ldy)
		for side := -1; side <= 1; side += 2 {
			if adx >= ady {
				r.setLine(ox1, oy1+side, ox2, oy2+side, c, pat, 1)
			} else {
				r.setLine(ox1+side, oy1, ox2+side, oy2, c, pat, 1)
			}
		}
	}
}

// ---- BGI trig ----

func bgiMetric(ax, bx int) int {
	bx = -bx
	if ax >= 0 {
		if bx >= 0 {
			return bx - ax
		}
		return ax + 6000 + bx
	}
	if bx >= 0 {
		return (-ax) + 2000 - bx
	}
	return ax + 4000 - bx
}

func bgiSin32(deg int) int32 {
	neg := false
	deg %= 360
	if deg < 0 {
		deg += 360
	}
	if deg > 180 {
		deg -= 180
		neg = true
	}
	if deg > 90 {
		deg = 180 - deg
	}
	v := int32(uint16(ripSinTable[deg])) << 1
	if neg {
		return -v
	}
	return v
}

func bgiCos32(deg int) int32 { return bgiSin32(deg + 90) }

func signedWord(w int) int {
	w &= 0xffff
	if w < 0x8000 {
		return w
	}
	return w - 0x10000
}

func bgiTrigMul(trig int32, radius uint16) int {
	lo := uint16(trig & 0xFFFF)
	hi := uint16((trig >> 16) & 0xFFFF)
	r1 := uint32(hi) * uint32(radius)
	r2 := uint32(lo) * uint32(radius)
	return signedWord(int((r1 & 0xFFFF) + (r2 >> 16)))
}

func bgiArcLimit(a, b, deg int) int {
	sx := bgiTrigMul(bgiCos32(deg), uint16(a))
	sy := signedWord(int(uint16(-bgiTrigMul(bgiSin32(deg), uint16(b)))))
	return bgiMetric(sx, sy)
}

func bgiArcInRange(m, start, end int, inv bool) bool {
	if !inv {
		return m >= start && m <= end
	}
	return m >= start || m <= end
}

// circleYRadius applies the 640x350 pixel aspect correction.
func circleYRadius(radius int) int { return radius * 7750 / 10000 }

type ripPt struct{ x, y int }

const polySepX = math.MinInt32

func (p ripPt) sep() bool { return p.x == polySepX }

func (r *ripState) arcAdd(x, y int) {
	if r.arcOn {
		r.arc = append(r.arc, ripPt{x, y})
	}
}

func (r *ripState) ellipsePlot(xc, yc, x, y int, startL, endL int, fill, inv bool, c uint8, pass int) {
	if pass == 0 {
		if fill {
			r.fillSpan(xc-x, xc+x, yc+y)
			if y != 0 {
				r.fillSpan(xc-x, xc+x, yc-y)
			}
		}
		return
	}
	if r.arcOn {
		if bgiArcInRange(y-x, startL, endL, inv) {
			r.arcAdd(xc+x, yc-y)
		}
		if bgiArcInRange(x-y+2000, startL, endL, inv) {
			r.arcAdd(xc-x, yc-y)
		}
		if bgiArcInRange(y-x+4000, startL, endL, inv) {
			r.arcAdd(xc-x, yc+y)
		}
		if bgiArcInRange(x-y+6000, startL, endL, inv) {
			r.arcAdd(xc+x, yc+y)
		}
	}
	if r.borders && r.lineWidth != 3 {
		if bgiArcInRange(y-x, startL, endL, inv) {
			r.setPixel(xc+x, yc-y, c)
		}
		if bgiArcInRange(x-y+2000, startL, endL, inv) {
			r.setPixel(xc-x, yc-y, c)
		}
		if bgiArcInRange(y-x+4000, startL, endL, inv) {
			r.setPixel(xc-x, yc+y, c)
		}
		if bgiArcInRange(x-y+6000, startL, endL, inv) {
			r.setPixel(xc+x, yc+y, c)
		}
	}
}

func (r *ripState) fullEllipse(xc, yc, sa, ea, a, b int, fill bool, c uint8) {
	thickSweep := r.lineWidth == 3 && r.borders && !fill
	if sa%360 == ea%360 && !(sa == 0 && ea == 360) && !thickSweep {
		return
	}
	origA, origB := a, b
	if a == 0 {
		a = 1
	}
	if b == 0 {
		b = 1
	}
	startL := bgiArcLimit(a, b, sa)
	endL := bgiArcLimit(a, b, ea)
	inv := endL <= startL
	bigger := int64(a)
	if int64(b) > bigger {
		bigger = int64(b)
	}
	a2 := bigger * bigger * 100
	step := a2 / int64(a) / int64(a)
	stepConst := a2 / int64(b) / int64(b)
	temp := stepConst * int64(b)
	for pass := 0; pass < 2; pass++ {
		if pass == 0 && !fill {
			continue
		}
		if pass == 1 && thickSweep {
			continue
		}
		x, y := 0, b
		errv := temp*int64(b) - a2
		delta := 2 * temp
		var incr, incrAccum, threshold int64
		plot4 := func() { r.ellipsePlot(xc, yc, x, y, startL, endL, fill, inv, c, pass) }
		updateIncr := func() { incr = incrAccum + step; threshold = delta - stepConst }
		doIncX := func() { x++; errv += incr; incrAccum = incr + step }
		doDecY := func() { y--; errv -= threshold; delta = threshold - stepConst }
		plot4()
		updateIncr()
		if 2*errv+2*incr >= threshold {
			doDecY()
		}
		doIncX()
		for incrAccum < delta {
			plot4()
			updateIncr()
			if 2*errv+2*incr >= threshold {
				doDecY()
			}
			doIncX()
		}
		for y >= 0 {
			plot4()
			updateIncr()
			if incr/2+errv <= threshold {
				doIncX()
			}
			doDecY()
		}
	}
	if r.lineWidth == 3 && r.borders {
		sweepEA := ea
		if sa >= ea {
			sweepEA = ea + 360
		}
		savedPat := r.linePat
		r.linePat = 0xFFFF
		px := xc + bgiTrigMul(bgiCos32(sa), uint16(origA))
		py := yc - bgiTrigMul(bgiSin32(sa), uint16(origB))
		normalDrawn, dupDrawn := false, false
		for deg := sa + 1; deg <= sweepEA; deg++ {
			cx := xc + bgiTrigMul(bgiCos32(deg), uint16(origA))
			cy := yc - bgiTrigMul(bgiSin32(deg), uint16(origB))
			if cx != px || cy != py {
				r.drawLine(px, py, cx, cy)
				px, py = cx, cy
				normalDrawn, dupDrawn = true, false
			} else if normalDrawn && !dupDrawn {
				r.drawLine(cx, cy, cx, cy)
				dupDrawn = true
			}
		}
		r.linePat = savedPat
		if r.version == 1 && r.lineStyle == 4 {
			r.linePat = 0x8000
		}
	}
}

// collectVertices applies BGI's sub-polygon rules.
func collectVertices(raw []ripPt, closePoly bool) []ripPt {
	var buf []ripPt
	vcnt, first := 0, 0
	for i := range raw {
		match := raw[i] == raw[first]
		switch {
		case vcnt == 0:
			buf = append(buf, raw[i])
			vcnt = 1
			first = i
		case match && vcnt == 1:
		case match:
			buf = append(buf, raw[i], ripPt{polySepX, 0})
			vcnt = 0
		default:
			buf = append(buf, raw[i])
			vcnt++
		}
	}
	if closePoly {
		buf = append(buf, raw[0])
	}
	buf = append(buf, ripPt{polySepX, 0})
	return buf
}

func (r *ripState) polyOutline(buf []ripPt) {
	for i := 0; i+1 < len(buf); i++ {
		if buf[i].sep() || buf[i+1].sep() {
			continue
		}
		r.drawLine(buf[i].x, buf[i].y, buf[i+1].x, buf[i+1].y)
	}
}

func (r *ripState) scanlinePolyFill(pts []ripPt) {
	if r.fillStyle == 0 || len(pts) < 2 {
		return
	}
	minY, maxY := math.MaxInt32, math.MinInt32
	for _, p := range pts {
		if p.sep() {
			continue
		}
		if p.y < minY {
			minY = p.y
		}
		if p.y > maxY {
			maxY = p.y
		}
	}
	if minY > maxY {
		return
	}
	if minY < 0 {
		minY = 0
	}
	if maxY > r.vp.ey-r.vp.sy {
		maxY = r.vp.ey - r.vp.sy
	}
	is := make([]int, 0, len(pts))
	for y := minY; y <= maxY; y++ {
		is = is[:0]
		for i := 0; i+1 < len(pts); i++ {
			if pts[i].sep() || pts[i+1].sep() {
				continue
			}
			y0, y1, x0, x1 := pts[i].y, pts[i+1].y, pts[i].x, pts[i+1].x
			if y1 < y0 {
				y0, y1 = y1, y0
				x0, x1 = x1, x0
			}
			if y0 == y1 || y < y0 || y >= y1 {
				continue
			}
			ix := x0 + (y-y0)*(x1-x0)/(y1-y0)
			j := len(is)
			is = append(is, 0)
			for j > 0 && is[j-1] > ix {
				is[j] = is[j-1]
				j--
			}
			is[j] = ix
		}
		for k := 0; k+1 < len(is); k += 2 {
			r.fillSpan(is[k], is[k+1], y)
		}
	}
}

func (r *ripState) pieFill(cx, cy int) {
	if len(r.arc) == 0 {
		return
	}
	pts := append([]ripPt(nil), r.arc...)
	pts = append(pts, ripPt{cx, cy}, r.arc[0])
	r.scanlinePolyFill(pts)
}

// pieSlice implements !|I and !|i.
func (r *ripState) pieSlice(x, y, sa, ea, rx, ry int) {
	if sa > ea {
		sa, ea = ea, sa
	}
	c := uint8(r.color)
	for sub := sa; sub < ea; {
		next := ((sub / 90) + 1) * 90
		subEA := ea
		if next < ea {
			subEA = next
		}
		if subEA-sub >= 2 {
			r.arc = r.arc[:0]
			r.arcOn = true
			sb := r.borders
			r.borders = false
			r.fullEllipse(x, y, sub, subEA, rx, ry, false, c)
			r.borders = sb
			r.pieFill(x, y)
			if r.borders {
				for i := 1; i < len(r.arc); i++ {
					r.drawLine(r.arc[i-1].x, r.arc[i-1].y, r.arc[i].x, r.arc[i].y)
				}
			}
			r.arc = r.arc[:0]
			r.arcOn = false
		}
		sub = subEA
	}
	if r.borders {
		ex := x + bgiTrigMul(bgiCos32(sa), uint16(rx))
		ey := y - bgiTrigMul(bgiSin32(sa), uint16(ry))
		r.drawLine(x, y, ex, ey)
		ex = x + bgiTrigMul(bgiCos32(ea), uint16(rx))
		ey = y - bgiTrigMul(bgiSin32(ea), uint16(ry))
		r.drawLine(x, y, ex, ey)
	}
}

func (r *ripState) bezier(x1, y1, x2, y2, x3, y3, x4, y4, cnt int) {
	if cnt <= 0 {
		return
	}
	targets := []int{x1, y1}
	stepSize := 1.0 / float64(cnt)
	for t := stepSize; t <= 1.0; t += stepSize {
		tsq := t * t
		tcu := t * tsq
		rr := 1.0 - t
		rsq := rr * rr
		rcu := rsq * rr
		c1 := 3.0 * t * rsq
		c2 := 3.0 * tsq * rr
		targets = append(targets,
			int(rcu*float64(x1)+c1*float64(x2)+c2*float64(x3)+tcu*float64(x4)),
			int(rcu*float64(y1)+c1*float64(y2)+c2*float64(y3)+tcu*float64(y4)))
	}
	targets = append(targets, x4, y4)
	r.x, r.y = x1, y1
	for j := 0; j+1 < len(targets); j += 2 {
		pp := 0
		r.drawLineTo(targets[j], targets[j+1], &pp)
	}
}

// ---- flood fill (bug compatible with RIPterm) ----

type bffSeed struct{ x, y, dir int }

type bffState struct {
	pix                  []uint8
	w, h                 int
	stack                []bffSeed
	count                int
	prevY, prevL, prevR  int
	foundAdj             bool
	edge, fillfg, fillbg uint8
}

const bffMaxSeeds = 492

func (b *bffState) push(x, y, dir int) bool {
	if b.count >= bffMaxSeeds {
		return false
	}
	b.stack = append(b.stack, bffSeed{x, y, dir})
	b.count++
	return dir != 0
}

func (r *ripState) bffScanAdjacent(b *bffState, left, right, ay, scanDir int) bool {
	avy := (r.vp.sy + ay) & 7
	patRow := r.fillPat[avy]
	inSpan := false
	foundDir := false
	scanLeft, scanRight := left, right
	if left == 0 {
		scanLeft = 1
	}
	if right == b.w-1 {
		scanRight = b.w - 2
	}
	x := scanLeft
	for {
		off := ay*b.w + x
		switch {
		case b.pix[off] == b.edge:
			inSpan = false
		case inSpan:
		case patRow == 0 || b.fillfg == b.fillbg:
			inSpan = true
			if b.push(x, ay, scanDir) {
				foundDir = true
			}
		default:
			vx := (r.vp.sx + x) & 7
			want := b.fillbg
			if patRow&(0x80>>uint(vx)) != 0 {
				want = b.fillfg
			}
			if b.pix[off] != want {
				inSpan = true
				b.push(x, ay, 0)
			}
		}
		if x >= scanRight {
			break
		}
		x++
	}
	return foundDir
}

func (r *ripState) brokenFloodFill(b *bffState, seedX, seedY, direction int, nested bool) {
	if seedX < 0 || seedY < 0 || seedX >= b.w || seedY >= b.h {
		return
	}
	off := seedY*b.w + seedX
	if b.pix[off] == b.edge {
		return
	}
	vy := (r.vp.sy + seedY) & 7
	x := seedX
	off = seedY*b.w + x
	vx := (r.vp.sx + x) & 7
	put := func(o, vx int) {
		if r.fillPat[vy]&(0x80>>uint(vx)) != 0 {
			b.pix[o] = b.fillfg
		} else {
			b.pix[o] = b.fillbg
		}
	}
	for x < b.w {
		if b.pix[off] == b.edge {
			break
		}
		put(off, vx)
		x++
		off++
		vx = (vx + 1) & 7
	}
	right := x - 1
	x = seedX - 1
	if x >= 0 {
		off = seedY*b.w + x
		vx = (r.vp.sx + x) & 7
		for x >= 0 {
			if b.pix[off] == b.edge {
				break
			}
			put(off, vx)
			x--
			off--
			vx = (vx - 1) & 7
		}
	}
	left := x + 1
	pushUp, pushDown := true, true
	if direction != 0 {
		if direction > 0 {
			pushUp = false
		} else {
			pushDown = false
		}
	} else if !b.foundAdj {
		if left >= b.prevL && right <= b.prevR {
			if b.prevY+1 == seedY {
				pushUp = false
			} else if b.prevY-1 == seedY {
				pushDown = false
			}
		}
	}
	if pushUp && seedY > 0 {
		if r.bffScanAdjacent(b, left, right, seedY-1, -1) {
			b.foundAdj = true
		}
	}
	if pushDown && seedY < b.h-1 {
		if r.bffScanAdjacent(b, left, right, seedY+1, 1) {
			b.foundAdj = true
		}
	}
	if !nested {
		for len(b.stack) > 0 {
			n := len(b.stack) - 1
			s := b.stack[n]
			b.stack = b.stack[:n]
			b.prevY, b.prevL, b.prevR = seedY, left, right
			b.count--
			r.brokenFloodFill(b, s.x, s.y, s.dir, true)
			seedY, left, right = b.prevY, b.prevL, b.prevR
		}
	} else {
		b.prevY, b.prevL, b.prevR = seedY, left, right
	}
}

// floodFill implements !|F x y border.
func (r *ripState) floodFill(x, y, border int) {
	if x < 0 || y < 0 || x > r.vp.ex-r.vp.sx || y > r.vp.ey-r.vp.sy {
		return
	}
	if border > 255 {
		return
	}
	ey := r.vp.ey
	if ey >= ripH {
		ey = ripH - 1
	}
	w := r.vp.ex - r.vp.sx + 1
	h := ey - r.vp.sy + 1
	if w <= 0 || h <= 0 {
		return
	}
	b := &bffState{w: w, h: h, pix: make([]uint8, w*h),
		edge: uint8(border & 15), fillfg: uint8(r.fillColor & 15), fillbg: 0}
	for yy := 0; yy < h; yy++ {
		copy(b.pix[yy*w:(yy+1)*w], r.px[(r.vp.sy+yy)*ripW+r.vp.sx:(r.vp.sy+yy)*ripW+r.vp.sx+w])
	}
	b.prevY, b.prevL, b.prevR = y, 0, w-1
	if x < w && y < h {
		r.brokenFloodFill(b, x, y, 0, false)
	}
	for yy := 0; yy < h; yy++ {
		copy(r.px[(r.vp.sy+yy)*ripW+r.vp.sx:], b.pix[yy*w:(yy+1)*w])
	}
	r.dirty = true
}
