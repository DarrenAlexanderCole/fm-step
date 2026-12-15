package main

// NOISE: clocked noise (a random voltage held for each tick of a clock, so slow clocks sound
// grainy, fast ones hiss) through a resonant filter. TIMBRE is the clock, HARMONICS sweeps the
// filter from low-pass through band-pass to high-pass (and moves its frequency up), MORPH is the
// resonance. The picture: the held noise as steps across the top, its tick marks the clock;
// under it the filter's curve, the noise's spread dotted beneath it.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

func init() {
	plModels[17] = &plModel{tag: "CLOCKED NOISE, FILTERED", leg: plNoiseLeg, draw: drawPlNoise}
}

var plNoiseVis struct{ scroll float64 }

func plNoiseClock(T float64) float64 { return 440 * math.Pow(2, (T*152-24-69)/12) }

func plHz(f float64) string {
	switch {
	case f >= 1000:
		return fmt.Sprintf("%.1f KHZ", f/1000)
	case f >= 10:
		return fmt.Sprintf("%d HZ", int(f+0.5))
	}
	return fmt.Sprintf("%.1f HZ", f)
}

func plNoiseMode(H float64) string {
	switch {
	case H < 0.1:
		return "LOW PASS"
	case H < 0.4:
		return "LOW > BAND"
	case H < 0.6:
		return "BAND PASS"
	case H < 0.9:
		return "BAND > HIGH"
	}
	return "HIGH PASS"
}

func plNoiseLeg(H, T, M float64) [3]string {
	return [3]string{plNoiseMode(H), "CLOCK " + plHz(plNoiseClock(T)), fmt.Sprintf("RESONANCE %d", plPct(M))}
}

// plHash: a steady random number for step i
func plHash(i int) float64 {
	x := uint32(i)*2654435761 + 0x9E3779B9
	x ^= x >> 15
	x *= 2246822519
	x ^= x >> 13
	return float64(x&0xFFFF)/32767.5 - 1
}

func drawPlNoise(c *gfx.Canvas, p *plV) {
	st := &plNoiseVis
	clk := plNoiseClock(p.T)
	// steps across: from 40 px (slow clock) to 1 px (fast)
	sw := clampf(40-38*(math.Log2(clk/2.3)/math.Log2(13000/2.3)), 1, 40)
	if p.live > 0 {
		st.scroll += p.dt * (30 + 4*math.Sqrt(clk)) * (0.5 + p.live)
	}
	x0, x1 := gx0+18, gx1-6
	ty, ta := p.top+12, 10.0
	n := int((x1-x0)/sw) + 2
	if n > 300 {
		n = 300
	}
	off := math.Mod(st.scroll, sw)
	base := int(st.scroll / sw)
	var xs, ys []float64
	for i := 0; i < n; i++ {
		v := plHash(base + i)
		xa := math.Max(x0, x0+float64(i)*sw-off)
		xb := math.Min(x1, xa+sw)
		if i > 0 {
			xa = math.Max(x0, x0+float64(i)*sw-off)
		}
		if xa >= x1 {
			break
		}
		y := ty - ta*v
		xs = append(xs, xa, xb)
		ys = append(ys, y, y)
		if sw >= 4 {
			c.Line(xa, ty+ta+2, xa, ty+ta+4, 1, knobCols[1], 0.5+0.5*p.hi(1))
		}
	}
	c.Polyline(xs, ys, 1.2, gfx.Mix(p.col, uText, 0.4), 0.9)
	plTag(c, p, gx0+8, ty, 1)

	// the filter: LP > BP > HP, its frequency moving up with HARMONICS, resonance from MORPH
	fy0, fy1 := ty+ta+7, p.bot
	q := 0.5 * math.Pow(2, p.M*10)
	fc := math.Pow(2, (p.H*48-24)/12)                                        // vs the note
	X := func(w float64) float64 { return x0 + (math.Log2(w)+6)/12*(x1-x0) } // 1/64 .. 64 of the note
	resp := func(w float64) float64 {
		r := w / fc
		d := math.Hypot(1-r*r, r/math.Min(q, 60))
		lp, bp, hp := 1/d, (r/math.Min(q, 60))/d, r*r/d
		h := p.H * 2
		if h < 1 {
			return lp*(1-h) + bp*h*math.Min(q, 60)/4
		}
		h--
		return bp*(1-h)*math.Min(q, 60)/4 + hp*h
	}
	Y := func(m float64) float64 {
		db := 20 * math.Log10(math.Max(m, 1e-4))
		return fy1 - clampf((db+36)/54, 0, 1)*(fy1-fy0)
	}
	var cx, cy []float64
	for i := 0; i <= 80; i++ {
		w := math.Pow(2, float64(i)/80*12-6)
		cx = append(cx, X(w))
		cy = append(cy, Y(resp(w)))
	}
	// the noise's spread under the curve: the clock's tone sets where it thins out
	nclk := clk / 261.6
	for i := 0; i < 48; i++ {
		u := (float64(i) + 0.5) / 48
		w := math.Pow(2, u*12-6)
		lvl := 1 / (1 + math.Pow(w/math.Max(nclk, 1.0/64), 2))
		y := Y(resp(w) * lvl)
		for k := 0.0; k < 3; k++ {
			yy := y + (fy1-y)*fr(plHash(i*7+int(k)+int(st.scroll/9))*0.5+0.5)
			c.Circle(X(w), yy, 0.8, p.col, 0.35+0.4*p.live)
		}
	}
	c.FillUnder(cx, cy, fy1, p.col, 0.12+0.15*p.live)
	c.Polyline(cx, cy, 1.5, p.col, 0.95)
	pk := clampf(X(fc), x0, x1)
	c.Line(pk, fy0, pk, fy1, 1, knobCols[0], 0.3+0.6*p.hi(0))
	plTag(c, p, gx0+8, fy1-6, 0)
	if q > 1.5 {
		plTag(c, p, clampf(pk+10, x0+6, x1-6), fy0+3, 2)
	} else {
		plTag(c, p, x1-6, fy0+3, 2)
	}
}
