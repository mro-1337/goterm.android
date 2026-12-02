package main

import (
	"os"
	"strings"
	"testing"
)

func mega(v, w int) string {
	const d = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	b := make([]byte, w)
	for i := w - 1; i >= 0; i-- {
		b[i] = d[v%36]
		v /= 36
	}
	return string(b)
}

func ripCmd(cmd string, args ...int) string {
	// args: pairs of (value,width)
	var sb strings.Builder
	sb.WriteString("|" + cmd)
	for i := 0; i+1 < len(args); i += 2 {
		sb.WriteString(mega(args[i], args[i+1]))
	}
	return sb.String()
}

func ripTestParser() *Parser {
	s := NewScreen(80, 25, 9, 16)
	p := NewParser(s)
	p.RIPVer = 1
	return p
}

func TestRipDraw(t *testing.T) {
	p := ripTestParser()
	var sb strings.Builder
	sb.WriteString("!")
	sb.WriteString("|*")
	sb.WriteString("|c" + mega(15, 2))
	sb.WriteString(ripCmd("L", 10, 2, 10, 2, 300, 2, 100, 2))
	sb.WriteString(ripCmd("R", 20, 2, 20, 2, 120, 2, 80, 2))
	sb.WriteString(ripCmd("S", 3, 2, 12, 2))
	sb.WriteString(ripCmd("B", 200, 2, 120, 2, 320, 2, 220, 2))
	sb.WriteString(ripCmd("c", 14, 2))
	sb.WriteString(ripCmd("C", 450, 2, 150, 2, 60, 2))
	sb.WriteString(ripCmd("S", 1, 2, 9, 2))
	sb.WriteString(ripCmd("o", 450, 2, 280, 2, 80, 2, 30, 2))
	sb.WriteString(ripCmd("c", 10, 2))
	sb.WriteString(ripCmd("I", 100, 2, 280, 2, 20, 2, 130, 2, 50, 2))
	sb.WriteString(ripCmd("c", 12, 2))
	sb.WriteString("|=" + mega(0, 2) + mega(0, 4) + mega(3, 2))
	sb.WriteString(ripCmd("Z", 20, 2, 330, 2, 100, 2, 250, 2, 200, 2, 340, 2, 300, 2, 260, 2, 100, 2))
	sb.WriteString(ripCmd("c", 15, 2))
	sb.WriteString(ripCmd("Y", 1, 2, 0, 2, 4, 2, 0, 1, 0, 1))
	sb.WriteString("|@" + mega(200, 2) + mega(30, 2) + "Hello RIP!")
	sb.WriteString(ripCmd("Y", 0, 2, 0, 2, 2, 2, 0, 1, 0, 1))
	sb.WriteString("|@" + mega(200, 2) + mega(60, 2) + "bitmap font")
	sb.WriteString(ripCmd("c", 11, 2))
	sb.WriteString(ripCmd("p", 4, 2, 520, 2, 200, 2, 600, 2, 250, 2, 560, 2, 330, 2, 500, 2, 300, 2))
	sb.WriteString("\r\nnormal text line\r\n")
	p.Feed([]byte(sb.String()))
	r := p.rip
	if r == nil || !r.active {
		t.Fatal("RIP not active")
	}
	if r.getRaw(10, 10) != 15 {
		t.Fatalf("line pixel = %d", r.getRaw(10, 10))
	}
	// dump a PNG for eyeballing
	if os.Getenv("RIPPNG") != "" {
		fb := make([]uint32, ripW*ripH)
		for i, v := range r.px {
			fb[i] = r.rgb(v) & 0xffffff
		}
		if err := savePNG(os.Getenv("RIPPNG"), fb, ripW, ripH); err != nil {
			t.Fatal(err)
		}
	}
}

func TestRipButton(t *testing.T) {
	p := ripTestParser()
	var got []byte
	p.Reply = func(b []byte) { got = append(got, b...) }
	var sb strings.Builder
	sb.WriteString("!|*|1K")
	// button style: wid hgt orient flags(plain+bevel+mouse+underline+invertable) ...
	flags := 256 + 512 + 1024 + 2 + 2048
	sb.WriteString("|1B" + mega(0, 2) + mega(0, 2) + mega(2, 2) + mega(flags, 4) + mega(2, 2) +
		mega(0, 2) + mega(8, 2) + mega(15, 2) + mega(8, 2) + mega(7, 2) + mega(0, 2) + mega(2, 2) + mega(0, 2) + mega(8, 2) + "000000")
	sb.WriteString("|1U" + mega(100, 2) + mega(100, 2) + mega(260, 2) + mega(140, 2) + mega('O', 2) + "00" + "<>Open<>O^M")
	sb.WriteString("|1M" + mega(0, 2) + mega(300, 2) + mega(100, 2) + mega(400, 2) + mega(140, 2) + "00" + "0000" + "0" + "Q^M")
	sb.WriteString("\r\n")
	p.Feed([]byte(sb.String()))
	r := p.rip
	if len(r.fields) != 2 {
		t.Fatalf("fields = %d", len(r.fields))
	}
	if r.getRaw(110, 105) != 7 {
		t.Fatalf("button surface = %d", r.getRaw(110, 105))
	}
	if !p.RIPKey('o') || string(got) != "O\r" {
		t.Fatalf("hotkey reply = %q", got)
	}
	got = nil
	w, h := p.S.Cols*p.S.CW, p.S.Rows*p.S.CH
	cx, cy := 350*w/ripW, 120*h/ripH
	if !p.RIPMouse(true, cx, cy) || !p.RIPMouse(false, cx, cy) || string(got) != "Q\r" {
		t.Fatalf("click reply = %q", got)
	}
	if os.Getenv("RIPPNG") != "" {
		fb := make([]uint32, ripW*ripH)
		for i, v := range r.px {
			fb[i] = r.rgb(v) & 0xffffff
		}
		savePNG(os.Getenv("RIPPNG")+".btn.png", fb, ripW, ripH)
	}
}

func TestRipFloodAndReply(t *testing.T) {
	p := ripTestParser()
	var got []byte
	p.Reply = func(b []byte) { got = append(got, b...) }
	p.Feed([]byte("\x1b[!"))
	if string(got) != "RIPSCRIP015410" {
		t.Fatalf("version reply %q", got)
	}
	var sb strings.Builder
	sb.WriteString("!|*|c" + mega(15, 2))
	sb.WriteString(ripCmd("R", 100, 2, 100, 2, 200, 2, 150, 2))
	sb.WriteString(ripCmd("S", 1, 2, 4, 2))
	sb.WriteString(ripCmd("F", 150, 2, 120, 2, 15, 2))
	sb.WriteString("\r\n")
	p.Feed([]byte(sb.String()))
	r := p.rip
	if r.getRaw(150, 120) != 4 || r.getRaw(101, 101) != 4 || r.getRaw(99, 99) != 0 || r.getRaw(250, 120) != 0 {
		t.Fatalf("flood fill wrong: in=%d corner=%d out=%d", r.getRaw(150, 120), r.getRaw(101, 101), r.getRaw(250, 120))
	}
	// plain text before any RIP goes to the normal terminal
	q := ripTestParser()
	q.Feed([]byte("hello !not rip\r\n"))
	if q.rip != nil && q.rip.active {
		t.Fatal("RIP activated by plain text")
	}
	if q.S.Cells[0].Ch != 'h' {
		t.Fatalf("plain text not on screen: %q", q.S.Cells[0].Ch)
	}
	// escaped pipe in text
	q.Feed([]byte("\x1b[1!"))
	if q.RIPVer != 0 {
		t.Fatal("ESC[1! did not turn RIP off")
	}
}
