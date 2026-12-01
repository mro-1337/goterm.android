package main

import "encoding/binary"

// ADPCM decoders for WAV (IMA/DVI tag 0x11, Microsoft tag 0x02), matching
// what libsndfile (and so SyncTERM) accepts.

const (
	sfIMAADPCM = 0x12
	sfMSADPCM  = 0x13
)

var imaStepTab = [89]int{
	7, 8, 9, 10, 11, 12, 13, 14, 16, 17, 19, 21, 23, 25, 28, 31, 34, 37, 41, 45,
	50, 55, 60, 66, 73, 80, 88, 97, 107, 118, 130, 143, 157, 173, 190, 209, 230,
	253, 279, 307, 337, 371, 408, 449, 494, 544, 598, 658, 724, 796, 876, 963,
	1060, 1166, 1282, 1411, 1552, 1707, 1878, 2066, 2272, 2499, 2749, 3024, 3327,
	3660, 4026, 4428, 4871, 5358, 5894, 6484, 7132, 7845, 8630, 9493, 10442,
	11487, 12635, 13899, 15289, 16818, 18500, 20350, 22385, 24623, 27086, 29794, 32767,
}
var imaIdxTab = [16]int{-1, -1, -1, -1, 2, 4, 6, 8, -1, -1, -1, -1, 2, 4, 6, 8}

func clampI16(v int) int {
	if v > 32767 {
		return 32767
	}
	if v < -32768 {
		return -32768
	}
	return v
}

func imaStep(pred, idx *int, nib int) int16 {
	step := imaStepTab[*idx]
	d := step >> 3
	if nib&4 != 0 {
		d += step
	}
	if nib&2 != 0 {
		d += step >> 1
	}
	if nib&1 != 0 {
		d += step >> 2
	}
	if nib&8 != 0 {
		*pred -= d
	} else {
		*pred += d
	}
	*pred = clampI16(*pred)
	*idx += imaIdxTab[nib]
	if *idx < 0 {
		*idx = 0
	} else if *idx > 88 {
		*idx = 88
	}
	return int16(*pred)
}

// decodeIMAWAV decodes WAV IMA ADPCM blocks to interleaved S16.
func decodeIMAWAV(d []byte, ch, blockAlign, spb int) []int16 {
	if ch < 1 || ch > 8 || blockAlign < 4*ch {
		return nil
	}
	max := (blockAlign-4*ch)*8/(4*ch) + 1
	if spb < 1 || spb > max {
		spb = max
	}
	out := make([]int16, 0, len(d)/blockAlign*spb*ch)
	for off := 0; off+4*ch <= len(d); off += blockAlign {
		blk := d[off:]
		if len(blk) > blockAlign {
			blk = blk[:blockAlign]
		}
		n := (len(blk)-4*ch)*8/(4*ch) + 1
		if n > spb {
			n = spb
		}
		pred := make([]int, ch)
		idx := make([]int, ch)
		smp := make([][]int16, ch)
		for c := 0; c < ch; c++ {
			pred[c] = int(int16(binary.LittleEndian.Uint16(blk[c*4:])))
			idx[c] = int(blk[c*4+2])
			if idx[c] > 88 {
				idx[c] = 88
			}
			smp[c] = make([]int16, 0, n)
			smp[c] = append(smp[c], int16(pred[c]))
		}
		p := 4 * ch
		for len(smp[0]) < n && p+4*ch <= len(blk) {
			for c := 0; c < ch; c++ {
				for k := 0; k < 4; k++ {
					bt := int(blk[p])
					p++
					for _, nib := range [2]int{bt & 15, bt >> 4} {
						if len(smp[c]) < n {
							smp[c] = append(smp[c], imaStep(&pred[c], &idx[c], nib))
						}
					}
				}
			}
		}
		m := len(smp[0])
		for c := 1; c < ch; c++ {
			if len(smp[c]) < m {
				m = len(smp[c])
			}
		}
		for i := 0; i < m; i++ {
			for c := 0; c < ch; c++ {
				out = append(out, smp[c][i])
			}
		}
	}
	return out
}

var msAdaptTab = [16]int{230, 230, 230, 230, 307, 409, 512, 614, 768, 614, 512, 409, 307, 230, 230, 230}
var msStdCoef = [7][2]int{{256, 0}, {512, -256}, {0, 0}, {192, 64}, {240, 0}, {460, -208}, {392, -232}}

// decodeMSWAV decodes Microsoft ADPCM; coef is the fmt-chunk coefficient
// table (nil = the standard seven pairs).
func decodeMSWAV(d []byte, ch, blockAlign int, coef [][2]int) []int16 {
	if ch < 1 || ch > 2 || blockAlign < 7*ch {
		return nil
	}
	if len(coef) == 0 {
		coef = msStdCoef[:]
	}
	var out []int16
	for off := 0; off+7*ch <= len(d); off += blockAlign {
		blk := d[off:]
		if len(blk) > blockAlign {
			blk = blk[:blockAlign]
		}
		pi := make([]int, ch)
		delta := make([]int, ch)
		s1 := make([]int, ch)
		s2 := make([]int, ch)
		p := 0
		for c := 0; c < ch; c++ {
			pi[c] = int(blk[p])
			p++
			if pi[c] >= len(coef) {
				pi[c] = len(coef) - 1
			}
		}
		for c := 0; c < ch; c++ {
			delta[c] = int(int16(binary.LittleEndian.Uint16(blk[p:])))
			p += 2
		}
		for c := 0; c < ch; c++ {
			s1[c] = int(int16(binary.LittleEndian.Uint16(blk[p:])))
			p += 2
		}
		for c := 0; c < ch; c++ {
			s2[c] = int(int16(binary.LittleEndian.Uint16(blk[p:])))
			p += 2
		}
		for c := 0; c < ch; c++ {
			out = append(out, int16(s2[c]))
		}
		for c := 0; c < ch; c++ {
			out = append(out, int16(s1[c]))
		}
		step := func(c, nib int) {
			sn := nib
			if sn >= 8 {
				sn -= 16
			}
			pr := (s1[c]*coef[pi[c]][0] + s2[c]*coef[pi[c]][1]) >> 8
			v := clampI16(pr + sn*delta[c])
			s2[c], s1[c] = s1[c], v
			delta[c] = delta[c] * msAdaptTab[nib] >> 8
			if delta[c] < 16 {
				delta[c] = 16
			}
			out = append(out, int16(v))
		}
		for ; p < len(blk); p++ {
			if ch == 2 {
				step(0, int(blk[p]>>4))
				step(1, int(blk[p]&15))
			} else {
				step(0, int(blk[p]>>4))
				step(0, int(blk[p]&15))
			}
		}
	}
	return out
}
