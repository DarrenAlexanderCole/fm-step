package main

// VA + FILTER (Plaits 1.2): a saw / square / pulse with a sub, into a two-stage filter. MORPH
// shapes the wave (saw, to square, to a narrowing pulse; the sub comes in at both ends); TIMBRE is
// the cutoff; HARMONICS the filter's character: 24 dB at the left, 12 dB at the right, resonance
// rising towards both ends. The picture runs the real filter on the wave: the raw wave faint, what
// comes out bright; on the right the filter's curve over the note's harmonics, so you see which
// pass.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

func init() {
	plModels[0] = &plModel{tag: "A CLASSIC WAVE INTO A FILTER", leg: plVAFLeg, draw: drawPlVAF}
}

var plVAFVis struct{ ph float64 }

// the wave MORPH picks: blend saw > pulse, the pulse's width, the sub's level
func plVAFWave(M float64) (blend, pw, sub float64) {
	blend = clampf((M-0.25)*4, 0, 1)
	pw = clampf((M-0.5)*2+0.5, 0.5, 0.98)
	if M > 0.75 {
		pw = clampf(2.5-M*2, 0.5, 0.98)
	}
	return blend, pw, math.Max(math.Abs(M-0.5)-0.3, 0) * 5
}

// the filter HARMONICS sets: second stage (24 dB) amount, Q
func plVAFFilter(H float64) (stage2, q, res float64) {
	stage2 = clampf(1-(H-0.4)*4, 0, 1)
	res = 2.667 * math.Max(math.Abs(H-0.5)-0.125, 0)
	return stage2, 0.5 + res*res*res*res*48, res
}

func plVAFLeg(H, T, M float64) [3]string {
	s2, _, res := plVAFFilter(H)
	slope := "24 > 12 DB"
	if s2 >= 0.99 {
		slope = "24 DB"
	} else if s2 <= 0.01 {
		slope = "12 DB"
	}
	b, pw, sub := plVAFWave(M)
	w := "SAW > SQUARE"
	switch {
	case b <= 0.01:
		w = "SAW"
	case b >= 0.99 && pw <= 0.51:
		w = "SQUARE"
	case b >= 0.99:
		w = fmt.Sprintf("PULSE %d%%", plPct(1-pw))
	}
	if sub > 0.01 {
		w += " + SUB"
	}
	return [3]string{fmt.Sprintf("%s · RES %d", slope, plPct(math.Min(res, 1))), fmt.Sprintf("CUTOFF %+.1f OCT", (T-0.2)*10), w}
}

func drawPlVAF(c *gfx.Canvas, p *plV) {
	st := &plVAFVis
	if p.live > 0 {
		st.ph += p.dt * 0.3
	}
	b, pw, sub := plVAFWave(p.M)
	s2, q, _ := plVAFFilter(p.H)
	ratio := math.Pow(2, (p.T-0.2)*10) // cutoff / the note
	const per = 64                     // samples per cycle
	raw := func(i int) float64 {
		ph := fr(float64(i)/per + st.ph)
		saw := 1 - 2*ph
		pul := -1.0
		if ph < pw {
			pul = 1
		}
		v := (1-b)*saw + b*pul
		if fr(float64(i)/per/2+st.ph/2) < 0.5 {
			v += sub
		} else {
			v -= sub
		}
		return v / (1 + sub)
	}
	// the filter as Plaits runs it: an SVF, then (towards 24 dB) a second one
	fc := math.Min(ratio/per, 0.24)
	g := math.Tan(math.Pi * fc)
	svf := func(k float64) func(x float64) float64 {
		var ic1, ic2 float64
		a1 := 1 / (1 + g*(g+k))
		a2, a3 := g*a1, g*g*a1
		return func(x float64) float64 {
			v3 := x - ic2
			v1 := a1*ic1 + a2*v3
			v2 := ic2 + a2*ic1 + a3*v3
			ic1, ic2 = 2*v1-ic1, 2*v2-ic2
			return v2
		}
	}
	f1, f2 := svf(1/q), svf(1/(0.5+0.025*q))
	const show = 2 * per
	xs, ys, rs := make([]float64, show), make([]float64, show), make([]float64, show)
	x0, x1 := gx0+18, gx1-104
	mid, amp := (p.top+p.bot)/2+2, (p.bot-p.top)/2-4
	for i := -3 * per; i < show; i++ {
		r := raw(i)
		lp := math.Tanh(f1(r))
		lp += s2 * (math.Tanh(f2(lp)) - lp)
		if i >= 0 {
			xs[i] = x0 + float64(i)/(show-1)*(x1-x0)
			rs[i] = mid - amp*0.8*r
			ys[i] = mid - amp*0.8*clampf(lp, -1.3, 1.3)
		}
	}
	c.Polyline(xs, rs, 1, uDim, 0.45)
	c.FillUnder(xs, ys, mid, p.col, 0.14+0.2*p.live)
	c.Polyline(xs, ys, 1.6+0.4*p.live, p.col, 0.9+0.1*p.hi(1))
	plTag(c, p, gx0+8, p.top+4, 2)

	// the filter's curve over the note's harmonics
	bx0, bx1, by0, by1 := gx1-96, gx1-4, p.top, p.bot
	c.RoundRectLine(bx0, by0, bx1-bx0, by1-by0, 4, 1, uFaint, 1)
	X := func(h float64) float64 { return bx0 + 4 + math.Log2(h)/6*(bx1-bx0-8) } // harmonics 1..64
	resp := func(f float64) float64 {
		w := f / ratio
		m := 1 / math.Hypot(1-w*w, w/q)
		m2 := 1 / math.Hypot(1-w*w, w/(0.5+0.025*q))
		return m * (1 - s2 + s2*m2)
	}
	Y := func(m float64) float64 {
		db := 20 * math.Log10(math.Max(m, 1e-4))
		return by1 - 3 - clampf((db+42)/60, 0, 1)*(by1-by0-6)
	}
	for h := 1; h <= 64; h++ {
		if h > 16 && h%2 == 1 {
			continue
		}
		x := X(float64(h))
		m := resp(float64(h)) / float64(h) // a saw's harmonics, 1/n
		c.Line(x, by1-3, x, math.Max(Y(m), by0+3), 1, gfx.Mix(uFaint, p.col, math.Min(1, m*3)), 0.9)
	}
	var cx, cy []float64
	for i := 0; i <= 60; i++ {
		h := math.Pow(2, float64(i)/60*6)
		cx = append(cx, X(h))
		cy = append(cy, Y(resp(h)))
	}
	c.Polyline(cx, cy, 1.4, uText, 0.85)
	if ratio >= 1 && ratio <= 64 {
		c.Line(X(ratio), by0+2, X(ratio), by1-2, 1, knobCols[1], 0.35+0.6*p.hi(1))
	}
	plTag(c, p, bx0+9, by0+7, 1)
	plTag(c, p, bx1-9, by0+7, 0)
}
