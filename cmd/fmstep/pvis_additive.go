package main

// ADDITIVE: 24 sine harmonics, their levels shaped as one bump or many. TIMBRE moves the bump
// along the harmonics (which one is loudest), MORPH narrows it (wide and soft at the left, one
// harmonic at the right), HARMONICS breaks it into ripples (more bumps). The picture: the 24
// harmonics as a row of organ pipes, as loud as Plaits makes them (its own formula), the peak
// marked; on the right the wave they add up to.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

func init() {
	plModels[12] = &plModel{tag: "24 SINE HARMONICS", leg: plAddLeg, draw: drawPlAdd}
}

var plAddVis struct{ ph float64 }

// plAddAmps: Plaits' AdditiveEngine::UpdateAmplitudes (without its smoothing), normalised
func plAddAmps(H, T, M float64) (a [24]float64) {
	rs := (1 - 0.6*H) * M
	slope := 0.01 + 1.99*rs*rs*rs
	bumps := 16 * H * H
	n := 23.0
	margin := (1/slope - 1) / (1 + bumps)
	center := T*(n+margin) - 0.5*margin
	sum := 0.001
	for i := range a {
		order := math.Abs(float64(i)-center) * slope
		g := 1 - order
		g += math.Abs(g)
		g *= g
		g *= 1 + plSine(0.25+order*bumps)
		g *= g
		g *= g
		a[i] = g
		sum += g
	}
	for i := range a {
		a[i] /= sum
	}
	return
}

func plAddLeg(H, T, M float64) [3]string {
	a := plAddAmps(H, T, M)
	pk := 0
	for i := range a {
		if a[i] > a[pk] {
			pk = i
		}
	}
	nb := 1 + int(16*H*H/2)
	b := "ONE BUMP"
	if nb > 1 {
		b = fmt.Sprintf("%d BUMPS", nb)
	}
	return [3]string{b, fmt.Sprintf("PEAK HARMONIC %d", pk+1), fmt.Sprintf("NARROW %d", plPct(M))}
}

func drawPlAdd(c *gfx.Canvas, p *plV) {
	st := &plAddVis
	if p.live > 0 {
		st.ph += p.dt * 0.3
	}
	a := plAddAmps(p.H, p.T, p.M)
	mx := 0.0
	for _, v := range a {
		mx = math.Max(mx, v)
	}
	bx0, bx1 := gx0+18, gx0+178
	bw := (bx1 - bx0) / 24
	base := p.bot - 7
	hmax := base - p.top - 4
	pk := 0
	for i, v := range a {
		if v > a[pk] {
			pk = i
		}
		h := hmax * v / math.Max(mx, 1e-6)
		h *= 0.92 + 0.08*math.Sin(p.t*9+float64(i))*p.live // shimmer while it sounds
		x := bx0 + float64(i)*bw
		c.Rect(x+0.5, p.top+4, bw-1.5, hmax, uFaint, 0.25)
		c.Rect(x+0.5, base-h, bw-1.5, h, gfx.Mix(p.col, uText, 0.2*v/math.Max(mx, 1e-6)), 0.35+0.65*v/math.Max(mx, 1e-6))
		if i%4 == 0 {
			c.Text(x+bw/2, p.bot-2, fmt.Sprint(i+1), gfx.Small, uFaint, gfx.Center|gfx.Mid)
		}
	}
	px := bx0 + (float64(pk)+0.5)*bw
	c.Glow(px, base-hmax, 6, knobCols[1], 0.4+0.5*p.hi(1))
	plTag(c, p, px, p.top+3, 1)
	plTag(c, p, bx0-8, p.top+3, 0)
	plTag(c, p, bx0-8, base-6, 2)

	// the wave: the harmonics added up
	x0, x1 := bx1+12, gx1-6
	mid := (p.top + p.bot) / 2
	wx, wy := plWave(c, func(ph float64) float64 {
		s := 0.0
		for i, v := range a {
			if v > mx*0.01 {
				s += v * math.Sin(2*math.Pi*float64(i+1)*ph)
			}
		}
		return s / math.Max(mx, 1e-6) * 0.55
	}, x0, x1, mid, (p.bot-p.top)/2-3, 2, st.ph, 120, 1.5+0.4*p.live, p.col, 1)
	c.FillUnder(wx, wy, mid, p.col, 0.12+0.2*p.live)
}
