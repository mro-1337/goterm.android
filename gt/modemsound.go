package main

import (
	_ "embed"
	"encoding/binary"
	"sync"
)

// Cozmo's Modem sound: an old-fashioned modem handshake played while GoTerm
// connects to a system. Off by default (Settings > Cozmo's Modem sound).

//go:embed assets/modem.mp3
var modemMP3 []byte

var modemVolumes = []string{"25%", "50%", "100%"}

// modemGain maps the volume setting to a linear gain.
func modemGain(v string) float64 {
	switch v {
	case "25%":
		return 0.25
	case "100%":
		return 1
	}
	return 0.5
}

var (
	modemOnce sync.Once
	modemPCM  []int16
	modemCh   int
	modemRate int
)

// modemWAV returns the modem sound as a WAV scaled to the given volume
// setting, or nil if it cannot be decoded.
func modemWAV(vol string) []byte {
	modemOnce.Do(func() {
		pcm, ch, rate, ok := decodeMP3(modemMP3)
		if ok && ch >= 1 && rate > 0 {
			modemPCM, modemCh, modemRate = pcm, ch, rate
		}
	})
	if len(modemPCM) == 0 {
		return nil
	}
	g := modemGain(vol)
	pcm := make([]int16, len(modemPCM))
	for i, v := range modemPCM {
		pcm[i] = int16(float64(v) * g)
	}
	return pcmToWAVFmt(pcm, modemCh, modemRate)
}

// pcmToWAVFmt wraps interleaved S16 samples in a WAV header.
func pcmToWAVFmt(pcm []int16, ch, rate int) []byte {
	dataLen := len(pcm) * 2
	out := make([]byte, 44+dataLen)
	copy(out[0:], "RIFF")
	binary.LittleEndian.PutUint32(out[4:], uint32(36+dataLen))
	copy(out[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(out[16:], 16)
	binary.LittleEndian.PutUint16(out[20:], 1)
	binary.LittleEndian.PutUint16(out[22:], uint16(ch))
	binary.LittleEndian.PutUint32(out[24:], uint32(rate))
	binary.LittleEndian.PutUint32(out[28:], uint32(rate*ch*2))
	binary.LittleEndian.PutUint16(out[32:], uint16(ch*2))
	binary.LittleEndian.PutUint16(out[34:], 16)
	copy(out[36:], "data")
	binary.LittleEndian.PutUint32(out[40:], uint32(dataLen))
	for i, v := range pcm {
		binary.LittleEndian.PutUint16(out[44+i*2:], uint16(v))
	}
	return out
}

// playModem plays the modem sound if the setting is on and the entry is not muted.
func (a *App) playModem(e *DialEntry) {
	if !a.cfg.ModemSound || e.NoSound || plat.PlayWAV == nil {
		return
	}
	if w := modemWAV(a.cfg.ModemVol); w != nil {
		plat.PlayWAV(w)
	}
}
