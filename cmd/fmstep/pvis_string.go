package main

// STRING: a plucked string (Karplus-Strong, with stiffness). HARMONICS is the string's stiffness
// (a nylon string to the left, a stiff piano-like wire, then a metal bar's clang), TIMBRE the
// pluck's brightness (and how much dust excites it between notes), MORPH how long it rings. The
// picture: the string between its two bridges, plucked into a shape (sharp for a bright pluck,
// round for a soft one), then ringing; stiffness makes its waves run ahead of each other. Under
// it, how long it rings.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

func init() {
	plModels[19] = &plModel{tag: "A PLUCKED STRING", leg: plStrLeg, draw: drawPlStr}
}

var plStrVis struct {
	hit plHit
	t   float64
}

func plStrMat(H float64) string {
	return []string{"NYLON", "GUT", "STEEL", "PIANO WIRE", "STIFF WIRE", "METAL BAR"}[min(5, int(H*6))]
}

func plStrLeg(H, T, M float64) [3]string {
	return [3]string{plStrMat(H), fmt.Sprintf("PLUCK BRIGHT %d", plPct(T)), fmt.Sprintf("RING %.1f S", 0.2+6*M*M)}
}

func drawPlStr(c *gfx.Canvas, p *plV) {
	st := &plStrVis
	age := st.hit.age(p)
	if p.live > 0 {
		st.t += p.dt
	}
	x0, x1 := gx0+26, gx1-14
	y := (p.top+p.bot)/2 - 6
	ring := 0.2 + 6*p.M*p.M
	b := p.H * p.H * 0.08 // stiffness: the partials stretch
	pluck := 0.3          // where it's plucked
	sharp := 1 + 7*p.T*p.T
	// the pluck shape as partial amplitudes, the brighter the more partials
	n := 10
	amp := func(k int) float64 {
		fk := float64(k)
		return math.Sin(fk*math.Pi*pluck) / (fk * fk) * math.Exp(-fk/sharp) * 2.2
	}
	var xs, ys []float64
	for i := 0; i <= 120; i++ {
		u := float64(i) / 120
		v := 0.0
		for k := 1; k <= n; k++ {
			fk := float64(k)
			f := fk * math.Sqrt(1+b*fk*fk)
			env := 1.0
			ph := 0.0
			if p.live > 0 {
				env = math.Exp(-age / ring * (1 + 0.25*fk*fk/sharp))
				ph = 2 * math.Pi * f * age * 3
			}
			v += amp(k) * math.Sin(fk*math.Pi*u) * math.Cos(ph) * env
		}
		xs = append(xs, x0+u*(x1-x0))
		ys = append(ys, y-14*v)
	}
	// the bridges
	for _, x := range []float64{x0, x1} {
		c.Line(x-4, y+8, x, y, 1.5, uDim, 1)
		c.Line(x+4, y+8, x, y, 1.5, uDim, 1)
	}
	w := 1 + 1.5*p.H
	c.Polyline(xs, ys, w+2, p.col, 0.3)
	c.Polyline(xs, ys, w, gfx.Mix(p.col, uText, 0.4), 1)
	px := x0 + pluck*(x1-x0)
	c.Line(px, y-18, px, y-14, 1, knobCols[1], 0.5+0.5*p.hi(1))
	plTag(c, p, px+8, p.top+3, 1)
	plTag(c, p, gx0+8, p.top+3, 0)

	// how long it rings: the decay under the string, the note's place on it
	dy := p.bot - 4
	dx0, dx1 := x0, x1
	var ex, ey []float64
	for i := 0; i <= 40; i++ {
		u := float64(i) / 40
		ex = append(ex, dx0+u*(dx1-dx0))
		ey = append(ey, dy-8*math.Exp(-u*6.5/ring))
	}
	c.Polyline(ex, ey, 1.2, p.col, 0.7)
	if p.live > 0 {
		u := math.Min(1, age/6.5)
		c.Circle(dx0+u*(dx1-dx0), dy-8*math.Exp(-u*6.5/ring), 2, uText, 1)
	}
	plTag(c, p, gx0+8, dy-4, 2)
}
