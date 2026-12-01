package main

import (
	"encoding/binary"
	"testing"
)

func TestModemSound(t *testing.T) {
	if newDefaultConfig().ModemSound {
		t.Fatal("Cozmo's Modem sound must be off by default")
	}
	peak := func(w []byte) int {
		m := 0
		for i := 44; i+1 < len(w); i += 2 {
			v := int(int16(binary.LittleEndian.Uint16(w[i:])))
			if v < 0 {
				v = -v
			}
			if v > m {
				m = v
			}
		}
		return m
	}
	w100, w50, w25 := modemWAV("100%"), modemWAV("50%"), modemWAV("25%")
	if len(w100) < 44+44100*2*5 || string(w100[:4]) != "RIFF" {
		t.Fatalf("modem wav %d bytes", len(w100))
	}
	p100, p50, p25 := peak(w100), peak(w50), peak(w25)
	if p100 < 1000 || p50 < p100*45/100 || p50 > p100*55/100 || p25 < p100*20/100 || p25 > p100*30/100 {
		t.Fatalf("peaks %d %d %d", p100, p50, p25)
	}
}

func TestModemPlaysOnConnectOnlyWhenOn(t *testing.T) {
	n := 0
	old := plat.PlayWAV
	plat.PlayWAV = func([]byte) { n++ }
	defer func() { plat.PlayWAV = old }()
	a := &App{cfg: newDefaultConfig()}
	a.playModem(&DialEntry{})
	if n != 0 {
		t.Fatal("played while off")
	}
	a.cfg.ModemSound = true
	a.playModem(&DialEntry{})
	a.playModem(&DialEntry{NoSound: true})
	if n != 1 {
		t.Fatalf("played %d times", n)
	}
}
