package main

import (
	"math"

	"fmstep/internal/gfx"
)

// 0.18.1: THUD's VOICE picture: one fat, glowing bass wave, the two VCOs (WAVE 1/2, VCO 2's
// FREQ, the MIX) through the ladder: CUTOFF and EG AMOUNT make it brighter and sharper, lower
// and it rounds off; RESONANCE rings on its edges. While the track sounds it rolls along, opening
// with the EG and glowing with the level.

func init() { instVoiceDraw[2] = drawThudSig }

const thudSigH = 40 // harmonics per VCO

func drawThudSig(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	top, bot := gy0+16, gy1-4
	lv, T := voiceLive.Level, voiceLive.T
	live := lv > 0.01
	if !live {
		lv, T = 0, 0
	}
	mid := (top + bot) / 2
	k := v[2] * 4.15
	eg := thudEgOct(v[1])
	fc := thudCutoffHz(v[0]) * math.Pow(2, eg*(0.35+0.4*lv)) // the note's bright part
	const f0 = 55.0
	r2 := math.Pow(2, tuneSemis(X[0][2], 12)/12)
	w1, w2 := X[0][0], X[0][1]
	l1, l2 := X[1][0], X[1][1]
	if l1+l2 < 0.02 {
		l1 = 0.5
	}

	// each VCO's harmonics through the ladder: amplitude (cos, sin parts of the phase shift)
	var c1, s1, c2, s2 [thudSigH + 1]float64
	ladder := func(f, b float64) (float64, float64) {
		w := f / fc
		re, im := 1.0, 0.0 // (1 + jw)^4 + k
		for i := 0; i < 4; i++ {
			re, im = re-im*w, im+re*w
		}
		re += k
		g := (1 + 0.95*k) * b / (re*re + im*im) // b * (1+ck) / (re + j im)
		return g * re, -g * im
	}
	coef := func(w float64, h int) float64 { // the falling saw > square, as sine series
		b := (1 - w) * 2 / (math.Pi * float64(h))
		if h%2 == 1 {
			b += w * 4 / (math.Pi * float64(h))
		}
		return b
	}
	for h := 1; h <= thudSigH; h++ {
		if f := f0 * float64(h); f < 16000 {
			c1[h], s1[h] = ladder(f, l1*coef(w1, h))
		}
		if f := f0 * r2 * float64(h); f < 16000 {
			c2[h], s2[h] = ladder(f, l2*coef(w2, h))
		}
	}

	const N = 300
	const cyc = 2.0
	var xs, ys [N + 1]float64
	mx := 1e-9
	ph := T * 0.35
	for i := 0; i <= N; i++ {
		th := 2 * math.Pi * (ph + cyc*float64(i)/N)
		ys[i] = thudSigSum(th, &c1, &s1) + thudSigSum(th*r2, &c2, &s2)
		mx = math.Max(mx, math.Abs(ys[i]))
		xs[i] = gx0 + 4 + (gx1-gx0-8)*float64(i)/N
	}
	amp := ((bot-top)/2 - 5) * (0.88 + 0.12*lv) / mx
	for i := range ys {
		ys[i] = mid - ys[i]*amp
	}

	// bright: how far the filter stands above the note, 0 (round) .. 1 (open)
	bright := math.Max(0, math.Min(1, math.Log2(fc/f0)/8))
	c.Line(gx0+4, mid, gx1-4, mid, 1, uFaint, 0.4)
	c.FillBetween(xs[:], ys[:], mid, col, 0.07+0.08*bright+0.06*lv)
	// the glow: bands round the line (column fills: cheaper than wide strokes)
	var ya, yb [N + 1]float64
	for _, g := range [2][2]float64{{5, 0.08 + 0.06*bright + 0.08*lv}, {2.6, 0.2 + 0.15*bright}} {
		for i := range ys {
			lo, hi := ys[i], ys[i]
			if i > 0 {
				lo, hi = math.Min(lo, ys[i-1]), math.Max(hi, ys[i-1])
			}
			if i < N {
				lo, hi = math.Min(lo, ys[i+1]), math.Max(hi, ys[i+1])
			}
			ya[i], yb[i] = lo-g[0], hi+g[0]
		}
		c.FillBand(xs[:], ya[:], yb[:], col, g[1])
	}
	c.Polyline(xs[:], ys[:], 3, col, 1)
	c.Polyline(xs[:], ys[:], 1.2, gfx.Mix(col, uText, 0.75), 0.15+0.7*bright)

	c.Text(gx0+4, gy0+6, thudCutoffP("").show(v[0]), gfx.Small, uText, gfx.Left|gfx.Mid)
	s := "EG " + thudEgP("").show(v[1])
	if v[2] > 0.02 {
		s += "  ·  RES " + pct(v[2])
	}
	c.Text(gx1-4, gy0+6, s, gfx.Small, col, gfx.Right|gfx.Mid)
}

// thudSigSum: sum over h of cs[h] sin(h th) + sn[h] cos(h th), by the Chebyshev recurrence
// (one sin/cos a point)
func thudSigSum(th float64, cs, sn *[thudSigH + 1]float64) float64 {
	s1, c1 := math.Sincos(th)
	k := 2 * c1
	sp, cp := 0.0, 1.0 // h-1 = 0
	sh, ch := s1, c1   // h = 1
	sum := 0.0
	for h := 1; h <= thudSigH; h++ {
		sum += cs[h]*sh + sn[h]*ch
		sh, sp = k*sh-sp, sh
		ch, cp = k*ch-cp, ch
	}
	return sum
}
