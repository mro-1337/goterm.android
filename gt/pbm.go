package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
)

// Picture masks for SyncTERM's DrawJXL/DrawPPM (MFILE=, MASK=): a 1 bit
// means "draw this picture pixel", a 0 bit leaves the screen pixel alone.

// pbmMask is a parsed P4 PBM. A nil *pbmMask draws every pixel.
type pbmMask struct {
	W, H int
	bits []byte // packed rows of (W+7)/8 bytes, most significant bit first
}

// Draws reports whether the picture pixel at x, y (picture coordinates) should be drawn.
func (m *pbmMask) Draws(x, y int) bool {
	if m == nil {
		return true
	}
	if x < 0 || y < 0 || x >= m.W || y >= m.H {
		return false
	}
	rb := (m.W + 7) / 8
	return m.bits[y*rb+x/8]&(0x80>>uint(x%8)) != 0
}

// parsePBM reads a binary PBM: "P4", width, height (whitespace-separated, # comments
// allowed), one whitespace byte, then the packed bits.
func parsePBM(b []byte) (*pbmMask, error) {
	r := bufio.NewReader(bytes.NewReader(b))
	var fields []int
	magic, err := pbmToken(r)
	if err != nil || magic != "P4" {
		return nil, errors.New("pbmmask: not a binary PBM (P4)")
	}
	for len(fields) < 2 {
		t, err := pbmToken(r)
		if err != nil {
			return nil, fmt.Errorf("pbmmask: bad header: %v", err)
		}
		var n int
		if _, err := fmt.Sscan(t, &n); err != nil || n <= 0 || n > 16384 {
			return nil, fmt.Errorf("pbmmask: bad size %q", t)
		}
		fields = append(fields, n)
	}
	// token stopped at the single whitespace byte after the height: consume it
	if _, err := r.ReadByte(); err != nil {
		return nil, errors.New("pbmmask: no pixel data")
	}
	w, h := fields[0], fields[1]
	bits := make([]byte, (w+7)/8*h)
	if _, err := io.ReadFull(r, bits); err != nil {
		return nil, errors.New("pbmmask: pixel data too short")
	}
	return &pbmMask{W: w, H: h, bits: bits}, nil
}

// pbmToken reads the next header word, skipping whitespace and # comments. It leaves the
// whitespace byte that ends the word unread.
func pbmToken(r *bufio.Reader) (string, error) {
	var out []byte
	for {
		c, err := r.ReadByte()
		if err != nil {
			if len(out) > 0 {
				return string(out), nil
			}
			return "", err
		}
		switch {
		case c == '#' && len(out) == 0:
			for c != '\n' {
				if c, err = r.ReadByte(); err != nil {
					return "", err
				}
			}
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			if len(out) > 0 {
				r.UnreadByte()
				return string(out), nil
			}
		default:
			out = append(out, c)
		}
	}
}

// maskFromBits builds a mask from tightly packed rows (no per-row padding),
// the format of the MASK= option.
func maskFromBits(b []byte, w, h int) *pbmMask {
	if w <= 0 || h <= 0 || w > 16384 || h > 16384 || len(b)*8 < w*h {
		return nil
	}
	rb := (w + 7) / 8
	bits := make([]byte, rb*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*w + x
			if b[i/8]&(0x80>>uint(i%8)) != 0 {
				bits[y*rb+x/8] |= 0x80 >> uint(x%8)
			}
		}
	}
	return &pbmMask{W: w, H: h, bits: bits}
}
