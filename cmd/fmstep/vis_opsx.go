package main

// OPSX's VOICE picture: the ORRERY. The output is a sun; the six operators orbit it on tilted rings,
// the carriers on the inner ring and each modulator a ring further out per step from the sun, near
// what it feeds. Each body is drawn by its MODE: FM a ring (SAW3 with three spokes, LOFI a square;
// FB a loop on top), RING two linked rings (DEPTH pulls them together), FILTER a lens (CUTOFF widens
// it; LP filled, HP open, BP with a seam, NOISE full of grains), FLT FM a lens that breathes, FOLD a
// zigzag (more folds with GAIN). Bodies grow with LEVEL, spin with RATIO; the algorithm's paths link
// them, ALG FB a loop; DECAY a tail behind each modulator; EDGE the sun's rays. While the track
// plays the system turns (faster and brighter with the level) and pulses run down the paths into
// the sun; silent, it holds still.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

func init() { instVoiceDraw[21] = drawOpsxSig }

var opsxSpin, opsxLastT float64 // the orrery's turn (advanced only while the track sounds), the clock last seen

func drawOpsxSig(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	opsxNoteModes(X)
	live, T := voiceLive.Level, voiceLive.T
	if dt := T - opsxLastT; live > 0.01 && dt > 0 && dt < 0.5 {
		opsxSpin += dt * (0.3 + 1.1*live)
	}
	opsxLastT = T
	if live < 0.01 {
		live = 0
	}
	spin := opsxSpin
	top, bot := gy0+16, gy1-4
	cx, cy := (gx0+gx1)/2, (top+bot)/2
	alg := opsxAlg(v[0])
	mod, car := opsxMod[alg], opsxCar[alg]
	edge := math.Max(0, math.Min(1, v[2]))
	afb := math.Max(0, math.Min(1, v[3]))
	// depth: steps from the sun (carriers 0)
	var depth [6]int
	maxd := 0
	for op := 0; op < 6; op++ {
		if car&(1<<op) != 0 {
			continue
		}
		for t := 0; t < op; t++ {
			if mod[op]&(1<<t) != 0 {
				depth[op] = max(depth[op], depth[t]+1)
			}
		}
		maxd = max(maxd, depth[op])
	}
	const rx0, rxMax = 60.0, 133.0
	ryOf := func(rx float64) float64 { return 5 + rx*0.11 } // tilted rings: the inner ones rounder
	rxOf := func(d int) float64 {
		if maxd == 0 {
			return 70
		}
		return rx0 + float64(d)*(rxMax-rx0)/float64(maxd)
	}
	// where each sits on its ring (radians): carriers spread evenly, a modulator by its targets
	var a0 [6]float64
	ncar, ic := 0, 0
	for op := 0; op < 6; op++ {
		if car&(1<<op) != 0 {
			ncar++
		}
	}
	for op := 0; op < 6; op++ {
		if car&(1<<op) != 0 {
			a0[op] = 2*math.Pi*float64(ic)/float64(ncar) + 0.5
			ic++
		}
	}
	for d := 1; d <= maxd; d++ {
		used := map[int]int{}
		for op := 0; op < 6; op++ {
			if depth[op] != d || car&(1<<op) != 0 {
				continue
			}
			sx, sy := 0.0, 0.0
			for t := 0; t < op; t++ {
				if mod[op]&(1<<t) != 0 {
					sx += math.Cos(a0[t])
					sy += math.Sin(a0[t])
				}
			}
			a := math.Atan2(sy, sx)
			key := int(math.Round(a * 10))
			a += 0.42 * float64(used[key]) * float64(1-2*(used[key]&1)) // siblings: either side
			used[key]++
			a0[op] = a
		}
	}
	lvlK := func(op int) float64 { return math.Max(0, math.Min(1, X[op][1])) }
	var px, py, pr, pz [6]float64 // place, body radius, depth cue (-1 back .. 1 front)
	for op := 0; op < 6; op++ {
		rx := rxOf(depth[op])
		if car&(1<<op) != 0 {
			rx = rxOf(0)
		}
		a := a0[op] + spin + 0.18*math.Sin(spin*0.9+float64(op)*1.7)
		ry := ryOf(rx)
		px[op] = cx + rx*math.Cos(a)
		py[op] = cy + ry*math.Sin(a)
		pz[op] = math.Sin(a)
		pr[op] = (3.5 + 6*lvlK(op)) * (0.82 + 0.18*pz[op])
	}
	// the rings
	for d := 0; d <= maxd; d++ {
		rx := rxOf(d)
		var xs, ys []float64
		for j := 0; j <= 72; j++ {
			a := 2 * math.Pi * float64(j) / 72
			xs = append(xs, cx+rx*math.Cos(a))
			ys = append(ys, cy+ryOf(rx)*math.Sin(a))
		}
		c.Polyline(xs, ys, 1, uFaint, 0.35+0.25*live)
	}
	// DECAY: a tail behind each modulator, along its ring
	tail := 0.25 + 1.6*math.Max(0, math.Min(1, v[1]))
	for op := 0; op < 6; op++ {
		if car&(1<<op) != 0 || lvlK(op) < 0.005 {
			continue
		}
		rx := rxOf(depth[op])
		a := a0[op] + spin + 0.18*math.Sin(spin*0.9+float64(op)*1.7)
		var xs, ys []float64
		for j := 0; j <= 16; j++ {
			b := a - tail*float64(j)/16
			xs = append(xs, cx+rx*math.Cos(b))
			ys = append(ys, cy+ryOf(rx)*math.Sin(b))
		}
		c.Polyline(xs, ys, 1.6, col, 0.12+0.2*lvlK(op))
	}
	// the sun: the output, its rays EDGE
	sunR := 5.5 + 2*live
	nr := 6 + int(edge*10)
	for j := 0; j < nr; j++ {
		a := 2*math.Pi*float64(j)/float64(nr) - spin*0.5
		l := sunR + 3 + 9*edge*(0.6+0.4*math.Sin(float64(j)*2.3+spin*3))
		c.Line(cx+sunR*math.Cos(a), cy+sunR*math.Sin(a)*0.8, cx+l*math.Cos(a), cy+l*math.Sin(a)*0.8, 1, col, 0.3+0.4*edge)
	}
	if live > 0 {
		c.Glow(cx, cy, sunR*3.2, col, 0.25+0.5*live)
	}
	c.Circle(cx, cy, sunR, col, 0.9)
	c.Ring(cx, cy, sunR+1.5, 1, uBG, 0.8)
	// the paths: a modulator into what it feeds, the carriers into the sun; pulses while it plays
	pulse := func(x0, y0, x1, y1, ph, al float64) {
		if live <= 0 {
			return
		}
		f := ph - math.Floor(ph)
		c.Circle(x0+(x1-x0)*f, y0+(y1-y0)*f, 1.3, uText, al*live)
	}
	for op := 0; op < 6; op++ {
		lv := lvlK(op)
		if car&(1<<op) != 0 {
			c.Line(px[op], py[op], cx, cy, 0.6+lv, col, 0.15+0.25*lv)
			pulse(px[op], py[op], cx, cy, spin*1.3+float64(op)*0.29, 0.9*lv)
			continue
		}
		for t := 0; t < op; t++ {
			if mod[op]&(1<<t) == 0 {
				continue
			}
			c.Line(px[op], py[op], px[t], py[t], 0.6+1.4*lv, uText, 0.18+0.45*lv)
			pulse(px[op], py[op], px[t], py[t], spin*1.7+float64(op*6+t)*0.23, lv)
		}
	}
	// ALG FB: the loop the algorithm draws (into itself: a ring round the body; else a bow outward)
	if afb > 0.01 {
		s, d := opsxFb[alg][0], opsxFb[alg][1]
		al := 0.3 + 0.6*afb
		if s == d {
			c.Arc(px[s], math.Max(top+5, py[s]-pr[s]-3), 3, 0.8+1.4*afb, 150, 390, col, al)
		} else {
			mx, my := (px[s]+px[d])/2, math.Max(top+2, math.Min(py[s], py[d])-10)
			var xs, ys []float64
			for j := 0; j <= 20; j++ {
				u := float64(j) / 20
				xs = append(xs, (1-u)*(1-u)*px[s]+2*u*(1-u)*mx+u*u*px[d])
				ys = append(ys, (1-u)*(1-u)*py[s]+2*u*(1-u)*my+u*u*py[d])
			}
			c.Polyline(xs, ys, 0.8+1.4*afb, col, al)
		}
	}
	// the bodies, back to front
	order := []int{0, 1, 2, 3, 4, 5}
	for i := 1; i < 6; i++ {
		for j := i; j > 0 && pz[order[j]] < pz[order[j-1]]; j-- {
			order[j], order[j-1] = order[j-1], order[j]
		}
	}
	for _, op := range order {
		opsxBody(c, col, op, px[op], py[op], pr[op], pz[op], X[op], car&(1<<op) != 0, spin, live)
	}
	// the readouts
	c.Text(gx0+4, gy0+6, fmt.Sprintf("ALGORITHM %d", alg+1), gfx.Small, uText, gfx.Left|gfx.Mid)
	var cnt [11]int
	for op := 0; op < 6; op++ {
		if lvlK(op) >= 0.005 {
			cnt[opsxMode(X[op][3])]++
		}
	}
	tag := ""
	addTag := func(n int, t string) {
		if n == 0 {
			return
		}
		if tag != "" {
			tag += "  ·  "
		}
		if n > 1 {
			t = fmt.Sprintf("%dx %s", n, t)
		}
		tag += t
	}
	addTag(cnt[opsxMRing], "RING")
	addTag(cnt[opsxMFltLP]+cnt[opsxMFltBP]+cnt[opsxMFltHP]+cnt[opsxMNoise], "FILTER")
	addTag(cnt[opsxMFfmLP]+cnt[opsxMFfmBP], "FLT FM")
	addTag(cnt[opsxMFold], "FOLD")
	if tag == "" {
		tag = "PURE FM"
	}
	if afb > 0.01 {
		tag += fmt.Sprintf("  ·  ALG FB %d", int(afb*99+0.5))
	}
	c.Text(gx1-4, gy0+6, tag, gfx.Small, col, gfx.Right|gfx.Mid)
	dim := gfx.Mix(uText, uBG, 0.45)
	c.Text(gx0+4, bot-3, "DECAY "+opsxDecayStr(v[1]), gfx.Small, dim, gfx.Left|gfx.Mid)
	c.Text(gx1-4, bot-3, fmt.Sprintf("%s %d", opsxEdgeName(X), int(edge*99+0.5)), gfx.Small, dim, gfx.Right|gfx.Mid)
}

// opsxBody: one operator, drawn by its mode, at x, y, radius r; z: -1 behind the sun .. 1 in front
func opsxBody(c *gfx.Canvas, col uint32, op int, x, y, r, z float64, L [4]float64, heard bool, spin, live float64) {
	lv := math.Max(0, math.Min(1, L[1]))
	m := opsxMode(L[3])
	amt := math.Max(0, math.Min(1, L[2]))
	al := (0.55 + 0.45*lv) * (0.7 + 0.3*z)
	if lv < 0.005 { // silent: a ghost
		c.Ring(x, y, 2, 1, uFaint, 0.6)
		return
	}
	if live > 0 {
		c.Glow(x, y, math.Max(r, math.Min(r*2.6, math.Min(math.Min(y-(gy0+16), gy1-4-y), math.Min(x-gx0, gx1-x)))), col, (0.15+0.35*live)*lv)
	}
	rot := spin * (0.6 + 0.5*math.Min(8, dxRatio(L[0]))) // turns with its RATIO
	cs, sn := math.Cos(rot), math.Sin(rot)
	pt := func(u, w float64) (float64, float64) { return x + r*(u*cs-w*sn), y + r*(u*sn+w*cs) }
	w := 1.2 + 0.6*lv
	switch {
	case opsxIsFM(m):
		if heard {
			c.Circle(x, y, r, col, al*0.35)
		}
		c.Ring(x, y, r, w, col, al)
		switch m {
		case opsxMSaw3:
			for j := 0; j < 3; j++ {
				a := rot + 2*math.Pi*float64(j)/3
				c.Line(x+0.3*r*math.Cos(a), y+0.3*r*math.Sin(a), x+r*math.Cos(a), y+r*math.Sin(a), 1, col, al)
			}
		case opsxMLofi:
			x1, y1 := pt(-0.55, -0.55)
			x2, y2 := pt(0.55, -0.55)
			x3, y3 := pt(0.55, 0.55)
			x4, y4 := pt(-0.55, 0.55)
			c.Poly([]float64{x1, x2, x3, x4}, []float64{y1, y2, y3, y4}, col, al*0.8)
		}
		if amt >= 0.01 { // FB: a loop on top, bigger with it
			fr := 1 + 2.5*amt
			c.Arc(x, math.Max(gy0+17+fr, y-r-1.5), fr, 1, 160, 380, uText, 0.3+0.5*amt)
		}
	case m == opsxMRing:
		off := r * (0.95 - 0.6*amt) * 0.55
		rr := r * 0.62
		x1, y1 := pt(-off/r, 0)
		x2, y2 := pt(off/r, 0)
		c.Ring(x1, y1, rr, w, col, al)
		c.Ring(x2, y2, rr, w, uText, al*0.8)
	case opsxIsFilter(m):
		// a lens: two arcs; CUTOFF opens it (FLT FM: it breathes)
		open := 0.2 + 0.7*amt
		if m >= opsxMFfmLP {
			open *= 0.75 + 0.25*math.Sin(spin*6+float64(op))
		}
		var xs, ys []float64
		for j := 0; j <= 12; j++ {
			u := -1 + 2*float64(j)/12
			a, b := pt(u, open*(1-u*u))
			xs, ys = append(xs, a), append(ys, b)
		}
		for j := 0; j <= 12; j++ {
			u := 1 - 2*float64(j)/12
			a, b := pt(u, -open*(1-u*u))
			xs, ys = append(xs, a), append(ys, b)
		}
		switch m {
		case opsxMFltHP:
			c.Polyline(xs, ys, w, col, al)
		case opsxMNoise:
			c.Polyline(xs, ys, 1, col, al)
			for j := 0; j < 7; j++ { // grains, moving while it plays
				h := math.Sin(float64(j*97+op*31) + spin*11)
				g := math.Sin(float64(j*57+op*13) + spin*7)
				a, b := pt(0.8*h, 0.7*open*g*(1-h*h))
				c.Circle(a, b, 0.7, uText, al)
			}
		default:
			c.Poly(xs, ys, col, al*0.85)
			if m == opsxMFltBP || m == opsxMFfmBP {
				a, b := pt(-1, 0)
				e, f := pt(1, 0)
				c.Line(a, b, e, f, 1, uBG, 0.8)
			}
		}
	default: // FOLD: a zigzag, more folds with GAIN
		nz := 2 + int(opsxGain(amt)/2)
		var xs, ys []float64
		for j := 0; j <= nz; j++ {
			u := -1 + 2*float64(j)/float64(nz)
			s := 0.75
			if j%2 == 1 {
				s = -0.75
			}
			if j == 0 || j == nz {
				s = 0
			}
			a, b := pt(u, s)
			xs, ys = append(xs, a), append(ys, b)
		}
		c.Polyline(xs, ys, w+0.3, col, al)
		if heard {
			c.Ring(x, y, r, 0.8, col, al*0.4)
		}
	}
	// its number, small, beside it
	if x+r+9 < gx1 {
		c.Text(x+r+2.5, y, fmt.Sprint(op+1), gfx.Small, uText, gfx.Left|gfx.Mid)
	} else {
		c.Text(x-r-2.5, y, fmt.Sprint(op+1), gfx.Small, uText, gfx.Right|gfx.Mid)
	}
}
