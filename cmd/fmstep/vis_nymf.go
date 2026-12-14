package main

// NYMF's VOICE picture (0.18.1): smoke. The oscillator's wave (WAVE: SAW > SQUARE > TRI, PW) drawn several
// times, faint, each a little higher, later and softer than the last, curling while the track plays; the
// sub a deep slow swell underneath, the noise a haze of dots; all of it softening as CUT closes.

import (
	"math"

	"fmstep/internal/gfx"
)

func init() { instVoiceDraw[17] = drawNymfSig }

const nymfSmokeN = 150 // points a copy

// nymfSmoke: the wave through a two-pole low-pass of coefficient a (a cycle warmed up first), cyc cycles
// across, the phase shifted by ph
func nymfSmoke(O [4]float64, a, cyc, ph float64, out []float64) {
	pw := nymfPW(O[3])
	n := len(out)
	per := float64(n-1) / cyc
	warm := int(per)
	var s1, s2 float64
	for i := -warm; i < n; i++ {
		x := nymfWaveAt(O[0], pw, float64(i)/per+ph)
		s1 += a * (x - s1)
		s2 += a * (s1 - s2)
		if i >= 0 {
			out[i] = s2
		}
	}
}

// drawNymfSig: the VOICE picture
func drawNymfSig(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	top, bot := gy0+16, gy1-4
	O, M := X[0], X[1]
	live, t := voiceLive.Level, voiceLive.T
	if live < 0.01 {
		live, t = 0, 0
	}
	fc := nymfCutHz(v[0])
	ratio := fc / 130 // the cutoff in harmonics of a middling note
	const cyc = 3.0
	per := float64(nymfSmokeN-1) / cyc
	a := math.Min(1, 1-math.Exp(-2*math.Pi*ratio*1.4/per))
	bright := 0.45 + 0.55*math.Min(1, math.Log2(1+ratio)/4)
	lvl := 0.35 + 0.65*math.Max(0, math.Min(1, O[1]))
	mid, amp := top+31, 15*lvl
	W := gx1 - gx0 - 8
	xs := make([]float64, nymfSmokeN)
	ys := make([]float64, nymfSmokeN)
	buf := make([]float64, nymfSmokeN)
	// the noise: a haze of dots
	if nz := M[0]; nz > 0.01 {
		seed := uint32(17)
		if live > 0 {
			seed += uint32(t * 15)
		}
		cnt := int(320 * nz)
		for j := 0; j < cnt; j++ {
			h := wavyHash(seed*977 + uint32(j)*2654435761)
			x := gx0 + 4 + float64(h&0xFFFF)/65536*W
			g := float64(h>>16&0xFF)/255 + float64(h>>24)/255 - 1 // a soft triangle round the wave
			y := mid + g*(bot-top)*0.55
			if y < top || y > bot {
				continue
			}
			al := (0.3 + 0.5*nz) * bright * (1 - 0.7*math.Abs(g))
			c.Blend(int(x), int(y), col, al)
			if h&0x100 != 0 { // some a little larger
				c.Blend(int(x)+1, int(y), col, al*0.6)
				c.Blend(int(x), int(y)+1, col, al*0.6)
			}
		}
	}
	// the sub: a deep swell along the bottom
	if sub := O[2]; sub > 0.005 {
		sx := make([]float64, 74)
		sy := make([]float64, 74)
		for i := range sx {
			f := float64(i) / 73
			sx[i] = gx0 + 4 + f*W
			sy[i] = bot - 3 - (2+6*sub)*(1+math.Sin(2*math.Pi*(f*cyc/2+0.25)-t*0.8))
		}
		c.FillUnder(sx, sy, bot, col, (0.12+0.3*sub)*bright)
		c.Polyline(sx, sy, 2.5, col, (0.2+0.45*sub)*bright)
	}
	// the smoke: copies rising off the wave, softer and fainter, curling (more while it plays)
	const copies = 6
	for j := copies - 1; j >= 0; j-- {
		k := float64(j)
		aj := a * math.Pow(0.8, k)
		drift := k * 0.03
		if live > 0 {
			drift += k * 0.02 * math.Sin(t*0.7+k)
		}
		nymfSmoke(O, aj, cyc, -drift, buf)
		pk := 1e-6
		for _, y := range buf {
			pk = math.Max(pk, math.Abs(y))
		}
		norm := 1 / math.Max(pk, 0.35+0.65*math.Min(1, ratio/3)) // closed down, it gets smaller too
		rise := k * 3.4
		curl := k * (0.9 + 0.8*live)
		for i := range buf {
			f := float64(i) / float64(nymfSmokeN-1)
			xs[i] = gx0 + 4 + f*W
			y := mid - rise - amp*(1+0.06*k)*buf[i]*norm
			y += curl * math.Sin(f*8+t*1.6+k*1.9)
			ys[i] = math.Max(top+1, math.Min(bot-1, y))
		}
		if j == 0 {
			c.Polyline(xs, ys, 2, col, bright)
		} else {
			nymfWisp(c, xs, ys, col, bright*0.62*math.Pow(0.74, k-1))
		}
	}
	// the readout
	s := nymfWaveName(O[0])
	if O[0] > 0.2 && O[0] < 0.8 {
		s += "  ·  PW " + nymfPWp.show(O[3])
	}
	c.Text(gx0+4, gy0+6, s, gfx.Small, uText, gfx.Left|gfx.Mid)
	r := "CUT " + nymfHz(fc) + "  ·  RES " + pct(v[1])
	if O[2] > 0.005 {
		r = "SUB " + pct(O[2]) + "  ·  " + r
	}
	c.Text(gx1-4, gy0+6, r, gfx.Small, col, gfx.Right|gfx.Mid)
}

// nymfWisp: a faint 1-pixel line (columns, blended), much cheaper than a Polyline: the smoke's copies
func nymfWisp(c *gfx.Canvas, xs, ys []float64, col uint32, al float64) {
	for i := 1; i < len(xs); i++ {
		x0, x1 := int(xs[i-1]), int(xs[i])
		for x := x0; x < max(x0+1, x1); x++ {
			f := 0.0
			if x1 > x0 {
				f = float64(x-x0) / float64(x1-x0)
			}
			y := ys[i-1] + (ys[i]-ys[i-1])*f
			yn := ys[i-1] + (ys[i]-ys[i-1])*(f+1/math.Max(1, float64(x1-x0)))
			lo, hi := math.Min(y, yn), math.Max(y, yn)
			if hi-lo < 1 { // flat: split between two rows
				fy := math.Floor(y)
				fr := y - fy
				c.Blend(x, int(fy)-1, col, al*0.25*(1-fr))
				c.Blend(x, int(fy), col, al*(1-0.75*fr))
				c.Blend(x, int(fy)+1, col, al*(0.25+0.75*fr))
				c.Blend(x, int(fy)+2, col, al*0.25*fr)
				continue
			}
			for yy := int(lo); yy <= int(hi); yy++ { // steep: the run
				c.Blend(x, yy, col, al*0.8)
			}
		}
	}
}
