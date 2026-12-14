package main

// The three drums. Each draws the drum itself and what a hit does to it, moving on each note.
//
// BASS DRUM: a bridged-T kick. HARMONICS is its punch, the attack's pitch drop and then drive;
// TIMBRE its tone, MORPH its decay. Picture: the kick seen from the front, its head swelling and
// ringing with each hit, beside the waveform: the pitch dropping, the decay, the drive's flat tops.
//
// SNARE: drum modes plus noise from the wires. HARMONICS is the balance of body and snares,
// TIMBRE the body's mix of modes, MORPH the decay. Picture: the head from above, its vibration
// patterns (the modes) lighting up as TIMBRE mixes them, and the wires underneath, buzzing as much
// as HARMONICS lets them.
//
// HI-HAT: six square oscillators ring-modulated (the metal) and noise. HARMONICS is metal against
// noise, TIMBRE the high-pass, MORPH the decay: short is a closed hat, long is open. Picture: the
// two cymbals from the side, apart as far as MORPH opens them, shimmering on each hit: metal glints
// or a mist of noise.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

func init() {
	plModels[21] = &plModel{tag: "AN ANALOG KICK", leg: plBDLeg, draw: drawPlBD}
	plModels[22] = &plModel{tag: "AN ANALOG SNARE", leg: plSDLeg, draw: drawPlSD}
	plModels[23] = &plModel{tag: "METAL + NOISE HAT", leg: plHHLeg, draw: drawPlHH}
}

var plBDVis, plSDVis, plHHVis plHit

func plDecayMS(M float64) int { return int(40 + 1400*M*M) }

func plBDLeg(H, T, M float64) [3]string {
	h := fmt.Sprintf("PUNCH %d", plPct(math.Min(H*2, 1)))
	if H > 0.5 {
		h = fmt.Sprintf("PUNCH + DRIVE %d", plPct(H*2-1))
	}
	return [3]string{h, fmt.Sprintf("TONE %d", plPct(T)), fmt.Sprintf("DECAY %d MS", plDecayMS(M))}
}

func drawPlBD(c *gfx.Canvas, p *plV) {
	age := plBDVis.age(p)
	dec := float64(plDecayMS(p.M)) / 1000
	e := 0.0
	if age < 10 {
		e = math.Exp(-age / dec * 2)
	}
	// the drum from the front: rings swelling on the hit
	cx, cy := gx0+44, (p.top+p.bot)/2
	R := (p.bot - p.top) / 2
	c.Circle(cx, cy, R, uPanel, 1)
	c.Ring(cx, cy, R, 2, uDim, 1)
	for k := 1; k <= 4; k++ {
		r := R * float64(k) / 5 * (1 + 0.12*e*math.Sin(age*60/float64(k)))
		c.Ring(cx, cy, r, 1, p.col, 0.2+0.6*e)
	}
	c.Glow(cx, cy, R*0.6, p.col, 0.5*e)
	c.Circle(cx, cy, 3+3*e, gfx.Mix(p.col, uText, e), 1)
	plTag(c, p, cx-R, p.top+3, 1)

	// the kick's wave: the pitch drops (punch), decays, flattens (drive)
	x0, x1 := cx+R+14, gx1-6
	mid := cy
	punch := math.Min(p.H*4, 1)
	drive := math.Max(p.H*2-1, 0)
	var xs, ys []float64
	ph := 0.0
	const n = 220
	span := math.Max(0.25, math.Min(1.5, dec*1.6)) // seconds shown
	for i := 0; i <= n; i++ {
		t := float64(i) / n * span
		f := 50 * (1 + 0.8*p.T) * (1 + 4*punch*math.Exp(-t/0.012))
		ph += f * span / n
		v := math.Sin(2*math.Pi*ph) * math.Exp(-t/dec*2.2)
		v = math.Tanh(v*(1+6*drive)) / math.Tanh(1+6*drive)
		xs = append(xs, x0+float64(i)/n*(x1-x0))
		ys = append(ys, mid-((p.bot-p.top)/2-3)*v)
	}
	c.Polyline(xs, ys, 1.4, p.col, 1)
	if age < span {
		x := x0 + age/span*(x1-x0)
		c.Line(x, p.top, x, p.bot, 1, uText, 0.6)
	}
	c.Text(x1, p.top+2, fmt.Sprintf("%d MS", int(span*1000)), gfx.Small, uFaint, gfx.Right|gfx.Mid)
	plTag(c, p, x0+4, p.top+3, 0)
	plTag(c, p, x1-4, p.bot-4, 2)
}

func plSDLeg(H, T, M float64) [3]string {
	return [3]string{fmt.Sprintf("BODY %d · WIRES %d", 99-plPct(H), plPct(H)), fmt.Sprintf("MODES %d", plPct(T)), fmt.Sprintf("DECAY %d MS", plDecayMS(M)/2)}
}

func drawPlSD(c *gfx.Canvas, p *plV) {
	age := plSDVis.age(p)
	dec := float64(plDecayMS(p.M)) / 2000
	e := 0.0
	if age < 10 {
		e = math.Exp(-age / dec * 2)
	}
	cx, cy := gx0+70, (p.top+p.bot)/2
	R := (p.bot - p.top) / 2
	// the head, its modes: (0,1) the whole head, (1,1) a line across, (2,1) a cross; TIMBRE mixes
	m := [3]float64{1 - p.T, 1 - math.Abs(p.T-0.5)*2, p.T}
	body := 1 - p.H
	c.Circle(cx, cy, R, uPanel, 1)
	c.Ring(cx, cy, R, 2, uDim, 1)
	c.Glow(cx, cy, R*0.9, p.col, 0.4*e*m[0]*body)
	a := age * 40
	l1 := R * 0.95
	c.Line(cx-l1*math.Cos(a*0.1), cy-l1*math.Sin(a*0.1)*0.3, cx+l1*math.Cos(a*0.1), cy+l1*math.Sin(a*0.1)*0.3, 1.5, p.col, (0.2+0.8*e)*m[1]*body+0.08)
	c.Line(cx-l1*0.7, cy-l1*0.7, cx+l1*0.7, cy+l1*0.7, 1.5, gfx.Mix(p.col, uText, 0.4), (0.2+0.8*e)*m[2]*body+0.08)
	c.Line(cx-l1*0.7, cy+l1*0.7, cx+l1*0.7, cy-l1*0.7, 1.5, gfx.Mix(p.col, uText, 0.4), (0.2+0.8*e)*m[2]*body+0.08)
	c.Ring(cx, cy, R*0.55*(1+0.1*e*math.Sin(a)), 1.2, p.col, (0.2+0.8*e)*m[0]*body+0.08)
	plTag(c, p, cx+R+4, p.top+3, 1)

	// the wires: underneath, buzzing as much as the snares are in
	wx0, wx1 := cx+R+20, gx1-6
	for k := 0; k < 8; k++ {
		y := p.top + 6 + float64(k)*((p.bot-p.top-12)/7)
		var xs, ys []float64
		for i := 0; i <= 30; i++ {
			u := float64(i) / 30
			j := e * p.H * 2.5 * plHash(i*31+k*7+int(age*300))
			xs = append(xs, wx0+u*(wx1-wx0))
			ys = append(ys, y+j)
		}
		c.Polyline(xs, ys, 1, gfx.Mix(uDim, uText, e*p.H), 0.4+0.6*p.H)
	}
	plTag(c, p, wx0-8, p.top+3, 0)
	plTag(c, p, wx0-8, p.bot-4, 2)
}

func plHHLeg(H, T, M float64) [3]string {
	oc := "CLOSED"
	if M > 0.6 {
		oc = "OPEN"
	} else if M > 0.3 {
		oc = "HALF OPEN"
	}
	return [3]string{fmt.Sprintf("METAL %d · NOISE %d", 99-plPct(H), plPct(H)), fmt.Sprintf("HIGH PASS %d", plPct(T)), fmt.Sprintf("%s · %d MS", oc, plDecayMS(M)/3)}
}

func drawPlHH(c *gfx.Canvas, p *plV) {
	age := plHHVis.age(p)
	dec := float64(plDecayMS(p.M)) / 3000
	e := 0.0
	if age < 10 {
		e = math.Exp(-age / dec * 2)
	}
	cx := gx0 + 90
	mid := (p.top + p.bot) / 2
	gap := 2 + 16*p.M // open as far as it rings
	wob := e * 2 * math.Sin(age*70)
	cym := func(y, dir float64) {
		var xs, ys []float64
		for i := 0; i <= 40; i++ {
			u := -1 + 2*float64(i)/40
			xs = append(xs, cx+70*u)
			ys = append(ys, y+dir*(5*(1-u*u)-2)+wob*u)
		}
		c.Polyline(xs, ys, 2.4, gfx.Mix(p.col, uText, 0.3*e), 1)
		c.Circle(cx, y+dir*3, 2.5, uDim, 1)
	}
	c.Line(cx, mid-gap/2-12, cx, p.bot, 1.2, uFaint, 1) // the stand
	cym(mid-gap/2-4, -1)
	cym(mid+gap/2+4, 1)
	// the shimmer: metal glints (HARMONICS left) or a mist of noise (right)
	metal, noise := 1-p.H, p.H
	for i := 0; i < 24; i++ {
		x := cx + 72*plHash(i*13+int(age*25))
		y := mid + (gap/2+10)*plHash(i*7+3+int(age*25))
		al := e * (0.4 + 0.6*fr(plHash(i)*9))
		if al < 0.03 {
			continue
		}
		if i%2 == 0 {
			c.Line(x-2, y, x+2, y, 1, uText, al*metal)
			c.Line(x, y-2, x, y+2, 1, uText, al*metal)
		} else {
			c.Circle(x, y, 0.8, p.col, al*noise)
		}
	}
	plTag(c, p, cx-78, p.top+3, 0)
	plTag(c, p, cx-78, p.bot-4, 2)
	// the high-pass: what's left of the spectrum
	sx0, sx1 := gx1-62, gx1-4
	c.RoundRectLine(sx0, p.top, sx1-sx0, p.bot-p.top, 3, 1, uFaint, 1)
	var xs, ys []float64
	for i := 0; i <= 30; i++ {
		u := float64(i) / 30
		r := u / (0.1 + 0.85*p.T)
		g := r * r / math.Sqrt(1+r*r*r*r)
		xs = append(xs, sx0+3+u*(sx1-sx0-6))
		ys = append(ys, p.bot-3-g*(p.bot-p.top-8))
	}
	c.FillUnder(xs, ys, p.bot-3, p.col, 0.2+0.3*e)
	c.Polyline(xs, ys, 1.4, p.col, 1)
	plTag(c, p, sx0+8, p.top+6, 1)
}
