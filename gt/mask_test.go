package main

import (
	"encoding/base64"
	"image"
	"image/png"
	"os"
	"strings"
	"testing"
)

func TestParsePBMSample(t *testing.T) {
	b, err := os.ReadFile("testdata/mask/fq_people_churchguy_h.pbm")
	if err != nil {
		t.Fatal(err)
	}
	m, err := parsePBM(b)
	if err != nil || m.W != 308 || m.H != 224 {
		t.Fatalf("%v %v", m, err)
	}
	if m.Draws(0, 0) || !m.Draws(154, 200) || m.Draws(-1, 0) || m.Draws(308, 0) {
		t.Error("mask pixels")
	}
	m2, err := parsePBM([]byte("P4\n# c\n10 2\n\xC0\x00\x00\x40"))
	if err != nil || !m2.Draws(1, 0) || m2.Draws(2, 0) || !m2.Draws(9, 1) {
		t.Error("header variant")
	}
	if _, err := parsePBM([]byte("P4\n10 2\n\xC0")); err == nil {
		t.Error("short data")
	}
}

// The Funeral Quest church screen: background, then the priest through his mask.
func TestDrawJXLMaskChurch(t *testing.T) {
	rd := func(n string) []byte {
		b, err := os.ReadFile("testdata/mask/" + n)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	s := NewScreen(80, 25, 8, 16)
	p := NewParser(s)
	var reply string
	p.Reply = func(b []byte) { reply += string(b) }
	store := func(n string) {
		p.Feed([]byte("\x1b_SyncTERM:C;S;" + n + ";" + base64.StdEncoding.EncodeToString(rd(n)) + "\x1b\\"))
	}
	store("fq_background_background_church.jxl")
	store("fq_people_churchguy_h.jxl")
	store("fq_people_churchguy_h.pbm")
	p.Feed([]byte("\x1b_SyncTERM:C;L;fq_*\x1b\\"))
	if strings.Count(reply, "\t") != 3 || !strings.Contains(reply, "fq_people_churchguy_h.pbm\t") {
		t.Fatalf("cache list %q", reply)
	}
	p.Feed([]byte("\x1b_SyncTERM:C;DrawJXL;DX=326;DY=0;fq_background_background_church.jxl\x1b\\"))
	bg := make([]uint32, 308*224)
	s.ensureGfx()
	for y := 0; y < 224; y++ {
		copy(bg[y*308:], s.gfx[y*s.gfxStride()+326:y*s.gfxStride()+326+308])
	}
	p.Feed([]byte("\x1b_SyncTERM:C;DrawJXL;DX=326;DY=0;MFILE=fq_people_churchguy_h.pbm;fq_people_churchguy_h.jxl\x1b\\"))
	mb := rd("fq_people_churchguy_h.pbm")
	m, _ := parsePBM(mb)
	// Where the mask skips, the background must be untouched; where it draws, it changed (somewhere).
	changed, kept := 0, 0
	for y := 0; y < 224; y++ {
		for x := 0; x < 308; x++ {
			now := s.gfx[y*s.gfxStride()+326+x]
			if m.Draws(x, y) {
				if now != bg[y*308+x] {
					changed++
				}
			} else {
				if now != bg[y*308+x] {
					t.Fatalf("skipped pixel (%d,%d) was overwritten", x, y)
				}
				kept++
			}
		}
	}
	if changed < 1000 || kept < 1000 {
		t.Fatalf("changed %d kept %d", changed, kept)
	}
	// Compare with the reference picture.
	f, _ := os.Open("testdata/mask/expected_church.png")
	defer f.Close()
	exp, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	got := image.NewRGBA(image.Rect(0, 0, 308, 224))
	for y := 0; y < 224; y++ {
		for x := 0; x < 308; x++ {
			v := s.gfx[y*s.gfxStride()+326+x]
			got.Pix[(y*308+x)*4], got.Pix[(y*308+x)*4+1], got.Pix[(y*308+x)*4+2], got.Pix[(y*308+x)*4+3] = byte(v>>16), byte(v>>8), byte(v), 255
		}
	}
	if q := psnr(got, exp); q < 28 { // the reference was made by another decoder; the mask logic itself is checked exactly above
		t.Errorf("church picture differs from expected_church.png: PSNR %.1f", q)
	}
	// A missing mask draws the whole picture.
	s2 := NewScreen(80, 25, 8, 16)
	p2 := NewParser(s2)
	p2.Feed([]byte("\x1b_SyncTERM:C;S;a.jxl;" + base64.StdEncoding.EncodeToString(rd("fq_people_churchguy_h.jxl")) + "\x1b\\"))
	p2.Feed([]byte("\x1b_SyncTERM:C;DrawJXL;MFILE=nope.pbm;a.jxl\x1b\\"))
	if s2.gfx[0] == 0 && s2.gfx[1] == 0 && s2.gfx[100] == 0 {
		t.Error("no mask should draw the whole picture")
	}
}
