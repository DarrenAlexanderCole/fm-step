package main

// MODAL: a struck resonator, many modes ringing at once. HARMONICS is the material: low, its
// modes sit on the harmonic series (a string); turned up they stretch apart (tube, bar, plate,
// then a bell's crowded, clashing ones). TIMBRE is the strike's brightness (and how many tiny
// particles hit it), MORPH how long it rings. The picture: the struck bar itself, bending in
// its first modes as it rings, the mallet's hits as sparks; on the right its modes as lines,
// placed where the material puts them, as tall as the strike excites them.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

func init() {
	plModels[20] = &plModel{tag: "A STRUCK RESONATOR", leg: plModalLeg, draw: drawPlModal}
}

var plModalVis struct{ prev, hitT, ring float64 }

func plMaterial(H float64) string {
	return []string{"STRING", "TUBE", "WOOD BAR", "METAL BAR", "PLATE", "BELL"}[min(5, int(H*6))]
}

// plModeF: mode n's frequency (n = 1 the note) for material H, stretched by stiffness
func plModeF(n int, H float64) float64 {
	b := H * H * 0.12
	f := float64(n) * math.Sqrt(1+b*float64(n*n))
	if H > 0.83 { // a bell's ring: some modes pulled under, others clashing
		f *= 1 + 0.15*math.Sin(float64(n)*2.3)*(H-0.83)*6
	}
	return f
}

func plModalLeg(H, T, M float64) [3]string {
	return [3]string{plMaterial(H), fmt.Sprintf("BRIGHTNESS %d", plPct(T)), fmt.Sprintf("DECAY %d", plPct(M))}
}

func drawPlModal(c *gfx.Canvas, p *plV) {
	st := &plModalVis
	if p.live > 0.01 && (p.live > st.prev+0.05 || st.prev <= 0.01) {
		st.hitT = p.t
	}
	st.prev = p.live
	age := p.t - st.hitT
	if p.live > 0 {
		st.ring += p.dt
	}
	mid := (p.top + p.bot) / 2
	// the bar: its first modes summed; it bends as much as it sounds
	bx0, bx1 := gx0+20, gx1-110
	var xs, ys []float64
	for i := 0; i <= 90; i++ {
		u := float64(i) / 90
		y := 0.0
		for n := 1; n <= 4; n++ {
			bright := math.Exp(-float64(n-1) * (1.4 - 1.2*p.T))
			y += bright / float64(n) * math.Sin(float64(n)*math.Pi*u) * math.Cos(2*math.Pi*st.ring*plModeF(n, p.H)*2.5)
		}
		xs = append(xs, bx0+u*(bx1-bx0))
		ys = append(ys, mid-15*p.live*y)
	}
	c.Polyline(xs, ys, 4, p.col, 0.35)
	c.Polyline(xs, ys, 1.6, gfx.Mix(p.col, uText, 0.3), 1)
	// supports at the nodes of the first mode (0.224 and 0.776 of a free bar)
	for _, u := range []float64{0.224, 0.776} {
		x := bx0 + u*(bx1-bx0)
		c.Line(x, mid+4, x-3, mid+10, 1, uDim, 1)
		c.Line(x, mid+4, x+3, mid+10, 1, uDim, 1)
	}
	// the mallet: a spark where it hits, with particles (more as TIMBRE rises)
	hx := bx0 + 0.36*(bx1-bx0)
	if age < 0.6 && p.live > 0 {
		e := math.Exp(-age * 6)
		c.Glow(hx, mid-2, 6+10*e*p.T, knobCols[1], 0.7*e)
		for k := 0; k < int(2+14*p.T); k++ {
			a := plHash(k*13+int(st.hitT*10)) * math.Pi
			r := 4 + age*60*(0.5+0.5*fr(plHash(k)*7))
			c.Circle(hx+r*math.Cos(a), mid-2-r*math.Abs(math.Sin(a))*0.7, 0.9, uText, e)
		}
	}
	c.Circle(hx, mid-9+6*math.Exp(-age*14)*math.Min(1, p.live*4), 2.6, uDim, 0.9) // the mallet, falling on each hit
	plTag(c, p, bx0-8, p.top+3, 0)
	plTag(c, p, hx+10, p.top+3, 1)

	// the modes: lines at their frequencies (harmonics 1..12 of the note), tall as excited,
	// each with a tail as long as it rings
	mx0, mx1 := gx1-102, gx1-6
	c.Line(mx0, p.bot-2, mx1, p.bot-2, 0.6, uFaint, 1)
	X := func(f float64) float64 { return mx0 + 2 + math.Log2(f)/math.Log2(14)*(mx1-mx0-4) }
	decay := 0.2 + 4*p.M*p.M
	for n := 1; n <= 12; n++ {
		f := plModeF(n, p.H)
		if f > 14 {
			break
		}
		amp := math.Exp(-float64(n-1)*(1.4-1.2*p.T)*0.6) / math.Sqrt(float64(n))
		ring := 1.0
		if p.live > 0 {
			ring = 0.35 + 0.65*math.Exp(-age/decay*float64(n)*0.5)
		}
		x := X(f)
		h := (p.bot - p.top - 16) * amp * ring
		c.Line(x, p.bot-2, x, p.bot-2-h, 1.6, p.col, 0.5+0.5*ring)
		c.Circle(x, p.bot-2-h, 1.4, uText, ring)
		tl := 3 + 14*p.M // MORPH: each mode's tail
		c.Line(x, p.bot-2-h, x+tl*0.6, p.bot-2-h+tl*0.5, 1, p.col, 0.3)
	}
	c.Text(mx1, p.top+2, fmt.Sprintf("%.2f", plModeF(2, p.H)), gfx.Small, uDim, gfx.Right|gfx.Mid)
	c.Text(mx1-gfx.Small.Width(fmt.Sprintf("%.2f", plModeF(2, p.H)))-3, p.top+2, "2ND MODE", gfx.Small, uFaint, gfx.Right|gfx.Mid)
	plTag(c, p, mx0+4, p.top+3, 2)
}
