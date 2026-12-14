package main

// GRANULAR (Plaits' grainlet formant oscillator): each cycle of the note fires a short burst, a
// grain, of a higher tone; the grains' tone is the formant you hear as a vowel-like colour. TIMBRE
// is the formant's pitch, HARMONICS a second formant's distance from it (below the middle the
// plain note bleeds in too), MORPH the grains' shape and width. The picture: the grains as they
// fire, one per cycle of the note, the two formants in two lanes; on the right the spectrum, two
// humps where the formants sit.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

func init() {
	plModels[11] = &plModel{tag: "GRAINS THAT MAKE FORMANTS", leg: plGrLeg, draw: drawPlGr}
}

var plGrVis struct{ ph float64 }

func plGrF1(T float64) float64    { return 440 * math.Pow(2, (24+84*T-69)/12) }
func plGrRatio(H float64) float64 { return math.Pow(2, (-24+48*H)/12) }
func plGrBleed(H float64) float64 {
	if H < 0.5 {
		b := 1 - 2*H
		return b * (2 - b)
	}
	return 0
}

func plGrLeg(H, T, M float64) [3]string {
	h := fmt.Sprintf("2ND FORMANT X%.2f", plGrRatio(H))
	if plGrBleed(H) > 0.05 {
		h = fmt.Sprintf("X%.2f + NOTE %d", plGrRatio(H), plPct(plGrBleed(H)))
	}
	return [3]string{h, "FORMANT " + plHz(plGrF1(T)), fmt.Sprintf("GRAIN SHAPE %d", plPct(M))}
}

func drawPlGr(c *gfx.Canvas, p *plV) {
	st := &plGrVis
	if p.live > 0 {
		st.ph += p.dt * 0.5
	}
	f0 := 261.6
	f1 := plGrF1(p.T)
	r := plGrRatio(p.H)
	bleed := plGrBleed(p.H)
	shape := 0.33 + (p.M-0.33)*0.95
	x0, x1 := gx0+20, gx1-100
	lane := func(y, f float64, k int, cl uint32) {
		cyc := 4.0 // cycles of the note shown
		var xs, ys []float64
		for i := 0; i <= 220; i++ {
			u := float64(i) / 220
			t := u*cyc + st.ph
			g := fr(t) // where in the note's cycle
			// the grain: a burst of the formant, its window from the shape
			w := math.Pow(math.Max(0, math.Sin(math.Pi*math.Min(1, g/(0.2+0.8*shape)))), 0.5+2*(1-shape))
			v := w*math.Sin(2*math.Pi*g*f/f0) + bleed*0.5*math.Sin(2*math.Pi*g)
			xs = append(xs, x0+u*(x1-x0))
			ys = append(ys, y-9*clampf(v, -1.3, 1.3))
		}
		c.Polyline(xs, ys, 1.2+0.3*p.live, cl, 1)
		plTag(c, p, gx0+8, y, k)
	}
	mid := (p.top + p.bot) / 2
	lane(mid-12, f1, 1, p.col)
	lane(mid+13, f1*r, 0, gfx.Mix(p.col, uText, 0.45))
	for t := 0.0; t < 4; t++ { // the note's cycles: where each grain fires
		x := x0 + (t+1-fr(st.ph))/4*(x1-x0)
		if x < x1 {
			c.Line(x, p.top, x, p.bot, 0.6, uFaint, 0.8)
		}
	}
	// the spectrum: two humps at the formants, the note's harmonics under them
	sx0, sx1 := gx1-92, gx1-4
	c.RoundRectLine(sx0, p.top, sx1-sx0, p.bot-p.top, 3, 1, uFaint, 1)
	X := func(f float64) float64 { return sx0 + 3 + clampf(math.Log2(f/65)/8, 0, 1)*(sx1-sx0-6) } // 65 Hz .. 16 kHz
	width := 0.15 + 0.6*(1-shape)
	hump := func(f, c0 float64) float64 { d := math.Log2(f / c0); return math.Exp(-d * d / (2 * width * width)) }
	for h := 1; h <= 60; h++ {
		f := f0 * float64(h)
		if f > 16000 {
			break
		}
		a := math.Max(hump(f, f1), 0.8*hump(f, f1*r))
		if h == 1 {
			a = math.Max(a, bleed)
		}
		x := X(f)
		c.Line(x, p.bot-3, x, p.bot-3-a*(p.bot-p.top-8), 1, gfx.Mix(uFaint, p.col, a), 0.9)
	}
	c.Line(X(f1), p.top+2, X(f1), p.bot-2, 1, knobCols[1], 0.3+0.6*p.hi(1))
	c.Line(X(f1*r), p.top+2, X(f1*r), p.bot-2, 1, knobCols[0], 0.3+0.6*p.hi(0))
	plTag(c, p, sx1-7, p.top+6, 2)
}
