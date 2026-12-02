package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"
	"time"
)

func shotPNG(t *testing.T, a *App, name string) {
	fb, w, h := a.Frame()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i, p := range fb[:w*h] {
		img.Set(i%w, i/w, color.RGBA{uint8(p >> 16), uint8(p >> 8), uint8(p), 255})
	}
	f, _ := os.Create(name)
	png.Encode(f, img)
	f.Close()
}

func TestShots(t *testing.T) {
	if os.Getenv("SHOTS") == "" {
		t.Skip()
	}
	a := NewApp(newDefaultConfig())
	theApp = a
	shotPNG(t, a, "/tmp/s00.png")
	for i, n := range []string{"ZENAS PRIME", "ZENBBS", "ZENOLAB", "ZEROSHOCK BBS", "ZOMBIE ZONE", "ZOOMBRAU", "ZOT TWGS", "ALPHA", "BETA", "GAMMA", "DELTA"} {
		a.cfg.Entries = append(a.cfg.Entries, DialEntry{Name: n, Host: "bbs.example.net", Port: 2300 + i, Conn: "telnet", Mode: "80x25"})
	}
	shotPNG(t, a, "/tmp/s0.png")
	a.settings()
	shotPNG(t, a, "/tmp/s1.png")
	a.modals = []Modal{a.dir}
	a.showHelp()
	shotPNG(t, a, "/tmp/s2.png")
	a.modals = []Modal{a.dir}
	a.importURL()
	plat.Clipboard = func() string { return "https://example.com/x/syncterm.lst" }
	shotPNG(t, a, "/tmp/s3.png")
}

func TestSplashShot(t *testing.T) {
	if os.Getenv("SHOTS") == "" {
		t.Skip()
	}
	a := NewApp(newDefaultConfig())
	theApp = a
	a.StartSplash()
	a.Frame()
	a.splashStart = a.splashStart.Add(-1 * time.Second)
	shotPNG(t, a, "/tmp/sp1.png")
	a.splashStart = a.splashStart.Add(-1700 * time.Millisecond)
	shotPNG(t, a, "/tmp/sp2.png")
}

func TestUpdateShots(t *testing.T) {
	if os.Getenv("SHOTS") == "" {
		t.Skip()
	}
	a := NewApp(newDefaultConfig())
	theApp = a
	a.updateSettings()
	shotPNG(t, a, "/tmp/u1.png")
	a.modals = []Modal{a.dir}
	a.offerUpdate(&relInfo{Tag: "v1.19.0", Body: "## 1.19.0\n* **New** thing one\n* another thing", Page: "https://github.com/mro-1337/goterm/releases"})
	shotPNG(t, a, "/tmp/u2.png")
}
