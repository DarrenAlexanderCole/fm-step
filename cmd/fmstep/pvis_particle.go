package main

// PARTICLE: dust. Random impulses (TIMBRE: how many, a few clicks to a hiss) each ring a resonant
// filter at a random pitch (HARMONICS: how far the pitches scatter). MORPH sets what they ring
// through: to the left a reverberating all-pass network (the dust smears into a haze), to the
// right ever-sharper band-pass filters (each speck rings as a tone). The picture: a night sky,
// each particle a star at its pitch, born and fading: as a soft cloud on the haze side, as a
// ringing streak on the tone side.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

func init() {
	plModels[18] = &plModel{tag: "DUST THROUGH RESONATORS", leg: plPtLeg, draw: drawPlPt}
}

var plPtVis struct{ t float64 }

func plPtLeg(H, T, M float64) [3]string {
	m := "PLAIN"
	if M < 0.48 {
		m = fmt.Sprintf("HAZE %d", plPct((0.5-M)*2))
	} else if M > 0.52 {
		m = fmt.Sprintf("RINGING %d", plPct((M-0.5)*2))
	}
	return [3]string{fmt.Sprintf("SCATTER +/-%.0f ST", 48*H*H), fmt.Sprintf("DENSITY %d", plPct(T)), m}
}

func drawPlPt(c *gfx.Canvas, p *plV) {
	st := &plPtVis
	if p.live > 0 {
		st.t += p.dt
	}
	x0, x1 := gx0+16, gx1-6
	mid := (p.top + p.bot) / 2
	half := (p.bot-p.top)/2 - 3
	scatter := p.H * p.H     // 0..1 of +/-48 st
	n := 6 + int(50*p.T*p.T) // stars on screen
	life := 0.4 + 2.5*math.Abs(p.M-0.5)*2
	haze, ring := math.Max(0, (0.5-p.M)*2), math.Max(0, (p.M-0.5)*2)
	c.Line(x0, mid, x1, mid, 0.5, uFaint, 0.7) // the note
	for i := 0; i < n; i++ {
		born := math.Floor((st.t+float64(i)*life/float64(n))/life)*life - float64(i)*life/float64(n)
		age := (st.t - born) / life // 0..1
		seed := i*977 + int(born*13)
		x := x0 + (plHash(seed)*0.5+0.5)*(x1-x0)
		y := mid - plHash(seed+1)*half*math.Max(scatter, 0.04)
		e := math.Exp(-age * 3)
		if p.live <= 0 {
			e *= 0.35
		}
		if haze > 0.05 {
			c.Glow(x, y, 3+12*haze*age, p.col, 0.5*e)
		}
		if ring > 0.05 { // a ringing streak, as long as it rings
			l := 4 + 26*ring*age
			c.Line(x, y, x+l, y, 1, p.col, 0.6*e)
			var xs, ys []float64
			for k := 0; k <= 10; k++ {
				u := float64(k) / 10
				xs = append(xs, x+u*l)
				ys = append(ys, y+1.5*e*math.Sin(u*12+st.t*20))
			}
			c.Polyline(xs, ys, 1, uText, 0.5*e)
		}
		c.Circle(x, y, 1+0.8*e, uText, 0.4+0.6*e)
	}
	plTag(c, p, gx0+6, p.top+3, 0)
	plTag(c, p, gx0+6, mid, 1)
	plTag(c, p, gx0+6, p.bot-4, 2)
}
