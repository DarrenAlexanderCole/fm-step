package main

// 0.18.5 BFRG's VOICE picture: the bullfrog's pond, seen low across the water. Seven lily pads float
// on it, one for each piece (the folder's letter on it); the piece's pad is lit. Each hit drops a
// stone by that pad: a splash, then rings that spread over the water (as far as the hit lasts:
// DECAY, the piece's length; their spacing from PITCH, tighter as it goes up). REVERSE draws the
// rings back in to the stone, LOOP sends a new ring train each pass; the pads the rings pass bob.
// The DJ filter muddies (LP) or sharpens (HP) the water, RESONANCE doubles each ring, DRIVE makes
// them jagged. Silent, the water is still and the rings stand where the knobs put them.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

func init() { instVoiceDraw[22] = drawBfrgSig }

// where the pads float (fractions of the pond), A..G
var bfrgPads = [7][2]float64{{0.07, 0.58}, {0.22, 0.22}, {0.35, 0.78}, {0.52, 0.36}, {0.66, 0.80}, {0.80, 0.26}, {0.93, 0.62}}

// the picture's own state: the last level (a jump is a hit), when the stone fell, the water's drift
var bfrgVis struct{ prevLv, hitT, lastT, drift float64 }

const bfrgAsp = 0.4 // the water seen low: circles are flat ellipses

// bfrgRing: an ellipse (radius r, flattened), jagged by jag, clipped to the box (split where it leaves)
func bfrgRing(c *gfx.Canvas, cx, cy, r, jag, ph, lw float64, col uint32, al float64, bx0, by0, bx1, by1 float64) {
	if r < 0.5 || al < 0.01 {
		return
	}
	N := max(16, min(56, int(r*0.7))) // fewer points on the small rings
	xs, ys := make([]float64, 0, N+1), make([]float64, 0, N+1)
	flush := func() {
		if len(xs) > 1 {
			c.Polyline(xs, ys, lw, col, al)
		}
		xs, ys = xs[:0], ys[:0]
	}
	for i := 0; i <= N; i++ {
		a := 2 * math.Pi * float64(i) / float64(N)
		rr := r + jag*math.Sin(11*a+ph)
		x, y := cx+rr*math.Cos(a), cy+rr*bfrgAsp*math.Sin(a)
		if x < bx0 || x > bx1 || y < by0 || y > by1 {
			flush()
			continue
		}
		xs = append(xs, x)
		ys = append(ys, y)
	}
	flush()
}

// bfrgPad: a lily pad (a flat ellipse with its notch), at scale s
func bfrgPad(c *gfx.Canvas, cx, cy, s float64, col uint32, fill, line float64) {
	const N = 22
	rx, ry := 10*s, 10*s*0.5
	xs, ys := []float64{cx}, []float64{cy}
	for i := 0; i <= N; i++ {
		a := -1.15 + (2*math.Pi-0.7)*float64(i)/N // the notch faces up-right
		xs = append(xs, cx+rx*math.Cos(a))
		ys = append(ys, cy+ry*math.Sin(a))
	}
	if fill > 0 { // the ellipse filled a pixel at a time (cheaper than Poly), the notch left out
		for py := int(cy - ry - 1); py <= int(cy+ry+1); py++ {
			for px := int(cx - rx - 1); px <= int(cx+rx+1); px++ {
				dx, dy := float64(px)+0.5-cx, float64(py)+0.5-cy
				q := math.Hypot(dx/rx, dy/ry)
				cov := math.Max(0, math.Min(1, (1-q)*ry+0.5))
				if cov <= 0 {
					continue
				}
				if a := math.Atan2(dy/ry, dx/rx); a > -1.15+(2*math.Pi-0.7)-2*math.Pi && a < -1.15 && q > 0.12 {
					continue
				}
				c.Blend(px, py, col, fill*cov)
			}
		}
	}
	if line > 0 {
		c.Polyline(append(xs, cx), append(ys, cy), 1, col, line)
	}
}

// bfrgFrog: the bullfrog on the lit pad, two eyes and its throat: it hops on a hit and the throat
// swells with the level (the croak); still, it sits
func bfrgFrog(c *gfx.Canvas, x, y, lv, age float64, col uint32) {
	hop := 0.0
	if lv > 0.01 && age >= 0 {
		hop = 6 * math.Min(1, lv*1.3) * math.Exp(-age*6) * math.Abs(math.Sin(math.Min(age*9, math.Pi)))
	}
	y -= hop
	c.Circle(x, y+1.5, 2.2+3.2*lv, uText, 0.35+0.45*lv) // the throat
	c.Circle(x, y, 4.2, col, 1)                         // the head
	c.Circle(x, y, 4.2, uBG, 0.25)
	for _, d := range []float64{-3, 3} {
		c.Circle(x+d, y-3, 2.1, uText, 1)
		c.Circle(x+d, y-3.2, 1, uBG, 1)
	}
}

func drawBfrgSig(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	piece := bfrgPiece(X[3][3])
	L, B := X[0], X[1]
	lv, T := voiceLive.Level, voiceLive.T
	bx0, by0, bx1, by1 := gx0, gy0+16, gx1, gy1-4

	// a jump in the level is a hit: the stone falls now
	st := &bfrgVis
	if lv > 0.01 && (lv > st.prevLv+0.05 || st.prevLv <= 0.01) {
		st.hitT = T
	}
	st.prevLv = lv
	if lv > 0.01 { // the water drifts only while it sounds
		st.drift += math.Max(0, math.Min(0.2, T-st.lastT)) * (0.4 + lv)
	}
	st.lastT = T
	age := T - st.hitT

	speed := bfrgSpeed(v)
	life := math.Max(0.25, math.Min(3, bfrgHitS(v, X)))
	loop, rev := B[2] >= 0.5, B[3] >= 0.5
	rmax := 22 + 78*math.Min(1, math.Sqrt(life/2.5))       // as far as the hit lasts
	spc := math.Max(2.5, math.Min(16, 7/math.Sqrt(speed))) // PITCH: tighter up
	mode, _ := bfrgCut(v[2])
	lw, wa := 1.2, 1.0
	switch mode {
	case -1: // low-pass: murky
		lw, wa = 2, 0.6
	case 1: // high-pass: thin and bright
		lw, wa = 1, 1.25
	}
	res := v[3]
	jag := 2.2 * L[3] // DRIVE
	pw, ph := bx1-bx0-20, by1-by0-12
	padAt := func(i int) (float64, float64) { return bx0 + 10 + pw*bfrgPads[i][0], by0 + 6 + ph*bfrgPads[i][1] }
	cx, cy := padAt(piece)
	sx, sy := cx-6, cy+1.5 // the stone falls just by the pad

	// the water: three faint swells
	for k := 0; k < 3; k++ {
		y0 := by0 + 10 + float64(k)*20
		var xs, ys []float64
		for x := bx0 + 2; x <= bx1-2; x += 6 {
			xs = append(xs, x)
			ys = append(ys, y0+1.2*math.Sin(x*0.06+float64(k)*1.7+st.drift*2.2))
		}
		c.Polyline(xs, ys, 1, uFaint, 0.45)
	}

	// the rings: the wavefronts (radius, alpha) of this hit
	type front struct{ r, a float64 }
	var fronts []front
	if lv > 0.01 && age >= 0 && age < life*1.2+0.5 {
		ease := func(u float64) float64 { return (1 - math.Exp(-3*math.Min(u, 1.2))) / (1 - math.Exp(-3)) } // out fast, then slower
		ages := []float64{age}
		if loop { // a new train each pass of the loop
			T0 := bfrgLen(piece, L)
			lp := (1 - bfrgClamp(B[1])) * (T0 - bfrgClamp(B[0])*bfrgClamp(B[0])*0.9*T0)
			per := math.Max(0.08, (lp+0.004)/speed)
			ages = ages[:0]
			for a := math.Mod(age, per); a <= age && len(ages) < 4; a += per {
				ages = append(ages, a)
			}
		}
		fade := math.Max(0, 1-age/(life*1.2+0.5))
		for _, a := range ages {
			u := a / life
			r0 := rmax * ease(u)
			if rev { // drawn back in, faster as it nears the stone (the swell)
				r0 = rmax * (1 - u*u)
			}
			for k := 0; k < 5; k++ {
				r := r0 - float64(k)*spc
				if rev {
					r = r0 + float64(k)*spc
				}
				if r <= 0 || r > rmax*1.05 {
					continue
				}
				al := math.Min(1, wa*(0.25+0.85*lv)*fade*(1-0.2*float64(k))*(1-0.6*r/rmax))
				fronts = append(fronts, front{r, al})
			}
		}
	} else { // still water: the rings stand where the knobs put them
		for r := 6.0; r <= rmax; r += spc * 1.6 {
			fronts = append(fronts, front{r, 0.3 * wa * (1 - 0.7*r/rmax)})
		}
	}
	jph := st.drift * 3
	for _, f := range fronts {
		bfrgRing(c, sx, sy, f.r, jag, jph, lw, col, f.a, bx0, by0, bx1, by1)
		if res > 0.02 { // RESONANCE: each ring rings twice
			bfrgRing(c, sx, sy, f.r+1.8+res*1.5, jag, jph+1, 1, uText, f.a*res*0.6, bx0, by0, bx1, by1)
		}
	}
	// the outer reach (DECAY), a dotted rim when still
	if lv <= 0.01 {
		for i := 0; i < 40; i += 2 {
			a := 2 * math.Pi * float64(i) / 40
			x, y := sx+rmax*math.Cos(a), sy+rmax*bfrgAsp*math.Sin(a)
			if x > bx0+1 && x < bx1-1 && y > by0+1 && y < by1-1 {
				c.Circle(x, y, 0.8, col, 0.5)
			}
		}
	}

	// the splash: drops thrown up as the stone goes in
	if lv > 0.01 && age >= 0 && age < 0.35 {
		for i := 0; i < 6; i++ {
			a := float64(i)/5*2.4 - 1.2
			vx, vy := 38*math.Sin(a), 70+20*math.Cos(3*a)
			x, y := sx+vx*age, sy-(vy*age-200*age*age)
			if x > bx0+1 && x < bx1-1 && y > by0+1 && y < by1-1 {
				c.Circle(x, y, 1.3, uText, math.Min(1, lv*1.5)*(1-age/0.35))
			}
		}
	}

	// the pads: bob as a front passes them; the piece's lit, a bounce on the hit
	for i := range bfrgPads {
		px, py := padAt(i)
		if i != piece && lv > 0.01 {
			dx, dy := px-sx, (py-sy)/bfrgAsp
			dn := math.Hypot(dx, dy)
			for _, f := range fronts {
				d := (dn - f.r) / 4
				py -= 1.6 * f.a * math.Exp(-d*d)
			}
		}
		if i == piece {
			s := 1.0
			if lv > 0.01 && age >= 0 {
				s += 0.25 * lv * math.Exp(-age*7) * math.Cos(age*30)
			}
			bfrgPad(c, px, py, s*1.15, col, 0.7+0.3*lv, 1)
			bfrgFrog(c, px+2, py-1, lv, age, col)
			continue
		}
		bfrgPad(c, px, py, 0.85, col, 0.12, 0.45)
		c.Text(px+1, py+0.5, string(bfrgFolders[i]), gfx.Small, uDim, gfx.Center|gfx.Mid)
	}
	// the stone, sinking
	if lv > 0.01 && age >= 0 && age < 0.15 {
		c.Circle(sx, sy-(0.15-age)*60, 2, uText, 1)
	}

	// readouts: the piece; its pitch, length and playback in the colour; START, DECAY below
	c.Text(gx0+4, gy0+6, bfrgTag(piece), gfx.Small, uText, gfx.Left|gfx.Mid)
	right := bfrgSemisP("", "").show(v[0]) + "  ·  " + bfrgSecs(math.Min(life, bfrgHitS(v, X)))
	if loop {
		right += "  ·  LOOP"
	}
	if rev {
		right += "  ·  REV"
	}
	c.Text(gx1-4, gy0+6, right, gfx.Small, col, gfx.Right|gfx.Mid)
	dec := "DECAY OFF"
	if !bfrgDecayOff(v[1]) {
		dec = "DECAY " + bfrgSecs(bfrgDecayS(v[1]))
	}
	c.Text(bx0+3, by1-4, fmt.Sprintf("START %s  ·  %s", pct(B[0]), dec), gfx.Small, uDim, gfx.Left|gfx.Mid)
	tail := bfrgCutShow(v[2])
	if L[3] >= 0.01 {
		tail += "  ·  DRIVE " + pct(L[3])
	}
	c.Text(bx1-3, by1-4, tail, gfx.Small, uDim, gfx.Right|gfx.Mid)
}
