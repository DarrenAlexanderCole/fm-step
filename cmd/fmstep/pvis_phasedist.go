package main

// PHASE DIST (Plaits 1.2): Casio-style phase distortion. A sine is read with a bent clock: a
// modulator (HARMONICS: its ratio, on the musical steps) pushes the reading point ahead and back,
// TIMBRE says how far, MORPH makes the push lopsided. The picture: the clock face, its 24 marks
// where the bent clock reads them (evenly spaced in time, bunched and spread by the distortion),
// a hand going round while the track sounds; then the wave the bent reading gives.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

func init() {
	plModels[1] = &plModel{tag: "CASIO-STYLE PHASE DISTORTION", leg: plPDLeg, draw: drawPlPD}
}

var plPDVis struct{ ph float64 }

func plPDAmount(T float64) float64 { return 8 * T * T }

// plPDPhase: where the bent clock reads the sine at time ph (0..1)
func plPDPhase(ph, r, T, M float64) float64 {
	pw := 0.5 + M*0.49
	m := fr(ph * r)
	tri := 1 - 2*(m-pw)/(1-pw)
	if m < pw {
		tri = -1 + 2*m/pw
	}
	return ph + plPDAmount(T)*0.045*tri
}

func plPDLeg(H, T, M float64) [3]string {
	return [3]string{fmt.Sprintf("MODULATOR X%.2f", plFMRatio(H)), fmt.Sprintf("DISTORTION %d", plPct(T)), fmt.Sprintf("LOPSIDED %d / %d", int(50+M*49+0.5), int(50-M*49+0.5))}
}

func drawPlPD(c *gfx.Canvas, p *plV) {
	r := plFMRatio(p.H)
	st := &plPDVis
	if p.live > 0 {
		st.ph += p.dt * 0.4
	}
	cx, cy := gx0+40, (p.top+p.bot)/2
	R := (p.bot - p.top) / 2
	c.Ring(cx, cy, R, 1, uFaint, 1)
	// 24 marks, evenly spaced in time, placed where the bent clock reads
	for i := 0; i < 24; i++ {
		u := float64(i) / 24
		a := 2*math.Pi*plPDPhase(u, r, p.T, p.M) - math.Pi/2
		big := i%6 == 0
		r0 := R - 4
		if big {
			r0 = R - 8
		}
		c.Line(cx+r0*math.Cos(a), cy+r0*math.Sin(a), cx+R*math.Cos(a), cy+R*math.Sin(a), 1.2, gfx.Mix(p.col, uText, 0.3), 1)
	}
	u := fr(st.ph)
	a := 2*math.Pi*plPDPhase(u, r, p.T, p.M) - math.Pi/2
	c.Line(cx, cy, cx+(R-3)*math.Cos(a), cy+(R-3)*math.Sin(a), 1.6, uText, 1)
	c.Circle(cx, cy, 2, uText, 1)
	plTag(c, p, cx-R-2, p.top+3, 1)
	plTag(c, p, cx+R+2, p.top+3, 2)

	// the bent clock (time across, reading up): straight would be the diagonal
	bx0, by0, s := gx0+86, p.top+2, p.bot-p.top-4
	c.RoundRectLine(bx0, by0, s, s, 3, 1, uFaint, 1)
	c.Line(bx0, by0+s, bx0+s, by0, 0.6, uFaint, 1)
	var xs, ys []float64
	for i := 0; i <= 60; i++ {
		u := float64(i) / 60
		xs = append(xs, bx0+u*s)
		ys = append(ys, by0+s-clampf(plPDPhase(u, r, p.T, p.M), -0.1, 1.1)*s)
	}
	c.Polyline(xs, ys, 1.4, p.col, 1)
	plTag(c, p, bx0+s-4, by0+s-4, 0)

	// the wave: the sine, read with the bent clock (two cycles)
	x0, x1 := bx0+s+10, gx1-6
	mid := cy
	plWave(c, func(ph float64) float64 { return math.Cos(2 * math.Pi * ph) }, x0, x1, mid, (p.bot-p.top)/2-3, 2, st.ph, 70, 1, uDim, 0.35)
	wx, wy := plWave(c, func(ph float64) float64 { return math.Cos(2 * math.Pi * plPDPhase(ph, r, p.T, p.M)) }, x0, x1, mid, (p.bot-p.top)/2-3, 2, st.ph, 140, 1.5+0.4*p.live, p.col, 1)
	c.FillUnder(wx, wy, mid, p.col, 0.12+0.2*p.live)
}
