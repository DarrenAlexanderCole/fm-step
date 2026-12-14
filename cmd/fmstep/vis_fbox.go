package main

import (
	"math"

	"fmstep/internal/gfx"
)

// 0.18.1: FBOX's VOICE picture: its three VCOs stacked, played as the engine plays them: VCO 1 in
// its WAVE (an octave up with OCT) bent by VCO 2's square (XMOD), VCO 2 at its TUNE restarting as
// VCO 1 comes round (SYNC, the ticks), VCO 3 faint under its SUB square and the NOISE. The 12 dB
// multimode's MODE is the tag in the corner. While the track sounds the three run along together.

func init() { instVoiceDraw[3] = drawFboxSig }

func drawFboxSig(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	top, bot := gy0+16, gy1-4
	lv, T := voiceLive.Level, voiceLive.T
	live := lv > 0.01
	if !live {
		lv, T = 0, 0
	}
	lh := (bot - top) / 3
	amp := lh/2 - 0.5
	if live {
		amp *= 0.9 + 0.1*lv
	}
	wx0, wx1 := gx0+16, gx1-4

	const N = 280
	const cyc = 3.0
	d := cyc / N
	d1 := d
	if X[0][3] >= 0.5 {
		d1 *= 2
	}
	d2 := math.Min(0.12, d*math.Pow(2, tuneSemis(X[1][0], 60)/12))
	d3 := math.Min(0.12, d*math.Pow(2, tuneSemis(X[2][0], 60)/12))
	xm := X[0][1] * X[0][1] * 24
	sync := X[1][3] >= 0.5
	w1, w2 := X[0][0], X[1][1]

	var xs, y1, y2, y3, ys [N + 1]float64
	var resets []float64
	m1, m2, m3 := top+lh/2, top+lh*1.5, top+lh*2.5
	p1, p2, p3, sub := T*0.6, T*0.6*d2/d, T*0.6*d3/d, 0.0
	for i := 0; i <= N; i++ {
		x := wx0 + (wx1-wx0)*float64(i)/N
		xs[i] = x
		y1[i] = m1 - amp*0.85*math.Max(-1.15, math.Min(1.15, fboxWaveAt(w1, p1)))
		y2[i] = m2 - amp*0.85*math.Max(-1.15, math.Min(1.15, fboxWaveAt(w2, p2)))
		y3[i] = m3 - amp*0.6*(2*(p3-math.Floor(p3))-1)
		sp := (p3-math.Floor(p3)+sub)*0.5 < 0.5
		ys[i] = m3 + amp*0.85
		if sp {
			ys[i] = m3 - amp*0.85
		}
		// step, as the engine: VCO 2's square bends VCO 1, SYNC restarts VCO 2
		sq2 := 1.0
		if p2-math.Floor(p2) >= 0.5 {
			sq2 = -1
		}
		f1 := d1
		if xm > 0.001 {
			f1 *= math.Pow(2, xm*sq2/12)
		}
		np1 := p1 + f1
		p2 += d2
		if sync && math.Floor(np1) != math.Floor(p1) {
			p2 = np1 - math.Floor(np1)
			resets = append(resets, x)
		}
		p1 = np1
		np3 := p3 + d3
		if math.Floor(np3) != math.Floor(p3) {
			sub = 1 - sub
		}
		p3 = np3
	}
	for l := 1; l < 3; l++ {
		y := top + lh*float64(l)
		c.Line(wx0, y, wx1, y, 1, uFaint, 0.35)
	}
	for _, x := range resets {
		c.Line(x, m2-lh/2+2, x, m2+lh/2-2, 1, col, 0.45)
	}
	lvl := func(l float64) float64 { return 0.3 + 0.7*math.Max(0, math.Min(1, l)) }
	c.Polyline(xs[:], y3[:], 1, uDim, 0.4)
	if X[2][1] > 0.01 {
		c.Polyline(xs[:], ys[:], 1.5, col, lvl(X[2][1])*0.8)
	}
	if nz := X[2][2]; nz > 0.01 { // NOISE: specks on VCO 3's row
		seed := uint32(3)
		if live {
			seed += uint32(T * 20)
		}
		for i := 0; i < int(50*nz); i++ {
			seed = seed*1664525 + 1013904223
			x := wx0 + (wx1-wx0)*float64(seed>>8&0xFFFF)/65536
			seed = seed*1664525 + 1013904223
			y := m3 + (float64(seed>>8&0xFFFF)/32768-1)*amp
			c.Circle(x, y, 0.9, uText, 0.5)
		}
	}
	c.FillBetween(xs[:], y2[:], m2, col, 0.06+0.05*lv)
	c.FillBetween(xs[:], y1[:], m1, col, 0.1+0.06*lv)
	c.Polyline(xs[:], y2[:], 1.5, gfx.Mix(col, uText, 0.4), lvl(X[1][2]))
	c.Polyline(xs[:], y1[:], 2, col, lvl(X[0][2]))
	for l, m := range []float64{m1, m2, m3} {
		c.Text(gx0+4, m, string(rune('1'+l)), gfx.Small, uDim, gfx.Left|gfx.Mid)
	}

	s := fboxFreqP("").show(v[0])
	if xm > 0.01 {
		s += "  ·  XMOD " + pct(X[0][1])
	}
	if sync {
		s += "  ·  SYNC"
	}
	c.Text(gx0+4, gy0+6, s, gfx.Small, uText, gfx.Left|gfx.Mid)
	tag := fboxModeP("").show(v[2]) + " 12 DB"
	tw := gfx.Small.Width(tag)
	c.RoundRectLine(gx1-tw-12, gy0+1, tw+10, 11, 5.5, 1, col, 0.8)
	c.Text(gx1-7, gy0+6, tag, gfx.Small, col, gfx.Right|gfx.Mid)
}
