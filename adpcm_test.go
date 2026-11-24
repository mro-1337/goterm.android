package main

import (
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestADPCMWav(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("no ffmpeg")
	}
	dir := t.TempDir()
	for _, codec := range []string{"adpcm_ima_wav", "adpcm_ms"} {
		for _, chs := range []string{"1", "2"} {
			f := filepath.Join(dir, codec+chs+".wav")
			out, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i",
				"sine=frequency=440:duration=1:sample_rate=22050", "-ac", chs, "-acodec", codec, "-y", f).CombinedOutput()
			if err != nil {
				t.Fatalf("%s: %v %s", codec, err, out)
			}
			b, _ := os.ReadFile(f)
			pcm, ch, rate, ok := decodeWAV(b)
			if !ok || ch != atoiT(chs) || rate != 22050 || len(pcm) < 20000*ch {
				t.Fatalf("%s/%s: ok=%v ch=%d rate=%d n=%d", codec, chs, ok, ch, rate, len(pcm))
			}
			// check against the sine: peak amplitude and period
			var peak float64
			for i := 0; i < len(pcm); i += ch {
				peak = math.Max(peak, math.Abs(float64(pcm[i])))
			}
			if peak < 2500 {
				t.Fatalf("%s/%s: peak %v", codec, chs, peak)
			}
			var se, sp float64
			for i := 1000; i < 20000; i++ {
				w := math.Sin(2 * math.Pi * 440 * float64(i) / 22050)
				// ffmpeg sine amplitude is 1/8 of full scale
				se += (float64(pcm[i*ch]) - w*32767/8) * (float64(pcm[i*ch]) - w*32767/8)
				sp += (w * 32767 / 8) * (w * 32767 / 8)
			}
			if se/sp > 0.15 {
				t.Fatalf("%s/%s: error ratio %v", codec, chs, se/sp)
			}
			if _, ok := decodeAudio(b); !ok {
				t.Fatalf("decodeAudio failed")
			}
		}
	}
	if !audioFormatSupported(sfWAV, sfIMAADPCM) || !audioFormatSupported(sfWAVEX, sfMSADPCM) {
		t.Fatal("format query")
	}
}

func atoiT(s string) int { return int(s[0] - '0') }
