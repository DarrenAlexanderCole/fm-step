package main

// JP08's VOICE picture: the planet Jupiter. Its cloud bands are the two VCOs' waves (VCO-1 and VCO-2 in
// turn, the zonal jets running alternate ways while the track sounds); CROSS MOD stirs VCO-2 into VCO-1's
// bands, so they curl into each other. The Great Red Spot is the VCF: its size the CUTOFF, its glow the RES,
// and it swells with ENV MOD as notes sound. Four moons orbit at the LFO's RATE (the inner ones faster),
// brighter with more LFO MOD / VCF LFO; with SYNC on the planet wears a ring. Still when the track is quiet.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

func init() { instVoiceDraw[24] = drawJp08Sig }

// the bands' turn and the moons' orbits, moved on only while the track sounds
var jp08SigRot, jp08SigMoon, jp08SigLastT float64

func drawJp08Sig(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	top, bot := gy0+16, gy1-4
	live := voiceLive.Level
	if live < 0.01 {
		live = 0
	}
	dt := math.Max(0, math.Min(0.2, voiceLive.T-jp08SigLastT))
	jp08SigLastT = voiceLive.T
	lhz := jp08LfoHz(X[5][0])
	if live > 0 {
		jp08SigRot += dt * (0.25 + 0.35*live)
		jp08SigMoon += dt * math.Min(lhz, 3) * 0.5
	}
	cx, cy := (gx0+gx1)/2, (top+bot)/2
	R := (bot - top) / 2 * 0.95

	// the moons' orbits: flat ellipses across the card; back halves first
	orb := []float64{R * 1.6, R * 2.4, R * 3.4, R * 4.55}
	moonA := func(i int) float64 { // Kepler-ish: the inner ones faster
		return 2*math.Pi*jp08SigMoon*math.Pow(orb[0]/orb[i], 1.5) + float64(i)*1.9
	}
	const tilt = 0.17
	half := func(rx float64, front bool, cc uint32, al, w float64) {
		var xs, ys []float64
		for j := 0; j <= 32; j++ {
			a := math.Pi * float64(j) / 32
			if !front {
				a += math.Pi
			}
			xs = append(xs, cx+rx*math.Cos(a))
			ys = append(ys, cy+rx*tilt*math.Sin(a))
		}
		c.Polyline(xs, ys, w, cc, al)
	}
	for _, rx := range orb {
		half(rx, false, uFaint, 0.5, 1)
	}
	sync := X[1][3] >= 0.5 && jp08Step(X[1][0], 7) != 0
	if sync {
		half(R*1.35, false, col, 0.35, 1.5)
	}
	moonBright := 0.35 + 0.65*math.Min(1, X[2][0]+X[5][2])
	moon := func(i int, front bool) {
		a := moonA(i)
		s := math.Sin(a)
		if (s >= 0) != front {
			return
		}
		x, y := cx+orb[i]*math.Cos(a), cy+orb[i]*tilt*s
		if !front && math.Abs(x-cx) < R { // behind the planet
			return
		}
		r := 2.1 + 0.5*float64(i%2) + 0.6*s
		c.Circle(x, y, r, uText, moonBright*(0.7+0.3*s))
	}
	for i := range orb {
		moon(i, false)
	}

	// the planet: the disc, then its bands (boundaries are the VCO waves, clipped to the disc)
	c.Circle(cx, cy, R, uBG, 1)
	w1, w2 := jp08Step(X[0][1], 6), jp08Step(X[1][1], 6)
	pw := jp08Pw(X[0][3])
	xm := jp08Xm(X[0][2])
	const nb = 7 // boundaries
	const nx = 48
	xs := make([]float64, nx+1)
	bnd := make([][]float64, nb+2)
	for i := range xs {
		xs[i] = cx - R + 2*R*float64(i)/nx
	}
	clip := func(x, y float64) float64 {
		h := math.Sqrt(math.Max(0, R*R-(x-cx)*(x-cx)))
		return math.Max(cy-h, math.Min(cy+h, y))
	}
	bnd[0], bnd[nb+1] = make([]float64, nx+1), make([]float64, nx+1)
	for i, x := range xs {
		bnd[0][i], bnd[nb+1][i] = clip(x, cy-R), clip(x, cy+R)
	}
	wob := 2.0 + 1.6*live
	for k := 1; k <= nb; k++ {
		yb := cy - R + 2*R*float64(k)/(nb+1)
		dir := 1.0
		if k%2 == 0 {
			dir = -1
		}
		ys := make([]float64, nx+1)
		for i, x := range xs {
			u := (x - cx) / R // -1..1
			p := u*1.5 + dir*jp08SigRot*(0.6+0.1*float64(k))
			var y float64
			if k%2 == 1 { // VCO-1's band, stirred by VCO-2 (CROSS MOD)
				q := p + 0.18*xm*jp08WaveAt(w2, p*1.7+0.3*float64(k), pw)
				y = jp08WaveAt(w1, q, pw)
			} else {
				y = jp08WaveAt(w2, p, pw)
			}
			// foreshortened at the limb, as on a sphere
			y *= wob * math.Sqrt(math.Max(0, 1-u*u))
			ys[i] = clip(x, yb+y)
		}
		bnd[k] = ys
	}
	for k := 0; k <= nb; k++ {
		al := 0.22
		cc := uint32(uDim)
		if k%2 == 1 {
			al, cc = 0.6, col
		}
		if k == 0 || k == nb {
			al *= 0.6 // the poles, darker
		}
		c.FillBand(xs, bnd[k], bnd[k+1], cc, al)
	}
	for k := 1; k <= nb; k++ {
		c.Polyline(xs, bnd[k], 1, col, 0.35+0.25*float64(k%2))
	}

	// the night side: the right of a terminator ellipse (light from the left), darkened
	{
		const tw = 0.5
		var tx, t0, t1, b0, b1 []float64
		for i := 0; i <= 24; i++ {
			x := cx + R*float64(i)/24
			h := math.Sqrt(math.Max(0, R*R-(x-cx)*(x-cx)))
			e := 0.0
			if q := (x - cx) / tw; q < R {
				e = math.Sqrt(R*R - q*q)
			}
			tx = append(tx, x)
			t0, t1 = append(t0, cy-h), append(t1, cy-math.Min(e, h))
			b0, b1 = append(b0, cy+math.Min(e, h)), append(b1, cy+h)
		}
		c.FillBand(tx, t0, t1, uBG, 0.45)
		c.FillBand(tx, b0, b1, uBG, 0.45)
	}
	c.Glow(cx-R*0.35, cy-R*0.3, R*0.8, uText, 0.1)

	// the Great Red Spot: the VCF (CUTOFF its size, RES its glow; ENV MOD swells it while notes sound)
	eo := math.Abs(jp08EnvOct(v[2]))
	sw := 1 + 0.08*eo*live*(0.8+0.2*math.Sin(2*math.Pi*voiceLive.T*1.3))
	rx := (3.5 + 6.5*jp08C(v[0])) * sw
	ry := rx * 0.58
	sx, sy := cx+R*0.28, cy+R*2/(nb+1)*0.95 // in a southern band
	if g := jp08C(v[1]); g > 0.02 {
		c.Glow(sx, sy, rx*(1.6+1.2*g), uRed, 0.25+0.5*g)
	}
	var ex, ey []float64
	for j := 0; j < 24; j++ {
		a := 2 * math.Pi * float64(j) / 24
		ex = append(ex, sx+rx*math.Cos(a))
		ey = append(ey, sy+ry*math.Sin(a))
	}
	c.Poly(ex, ey, uRed, 0.85)
	c.Ring(cx, cy, R, 1, col, 0.55) // the limb

	// the ring (SYNC) and the moons in front
	if sync {
		half(R*1.35, true, col, 0.7, 1.5)
	}
	for _, rx := range orb {
		half(rx, true, uFaint, 0.7, 1)
	}
	for i := range orb {
		moon(i, true)
	}

	// readouts
	c.Text(gx0+4, gy0+6, "CUTOFF "+jp08Hz(jp08CutHz(v[0]))+"  ·  RES "+pct(v[1]), gfx.Small, uText, gfx.Left|gfx.Mid)
	tag := jp08Slopes[jp08Step(v[3], 2)]
	if xm > 0.0005 {
		tag += "  ·  X-MOD " + pct(X[0][2])
	}
	if sync {
		tag += "  ·  SYNC"
	}
	c.Text(gx1-4, gy0+6, tag, gfx.Small, col, gfx.Right|gfx.Mid)
	c.Text(gx0+4, bot-3, fmt.Sprintf("LFO %s %s", jp08LfoWaves[jp08Step(X[5][3], 6)], jp08Rate.show(X[5][0])), gfx.Small, uDim, gfx.Left|gfx.Mid)
	c.Text(gx1-4, bot-3, "1 "+jp08Waves[w1]+" "+jp08Range1[jp08Step(X[0][0], 6)]+"  2 "+jp08Waves[w2]+" "+jp08Range2[jp08Step(X[1][0], 7)], gfx.Small, uDim, gfx.Right|gfx.Mid)
	c.Text(gx0+4, top+4, "ENV "+jp08EnvMod.show(v[2]), gfx.Small, uDim, gfx.Left|gfx.Mid)
}
