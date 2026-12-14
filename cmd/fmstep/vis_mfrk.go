package main

// MFRK's VOICE picture (0.18.1): OSC 1's Type as a big icon, OSC 2's as a small one, and the Cycling
// Envelope as a loop (RUN / LOOP: a closed curve, a dot going round it while the track plays; ENV: open).

import (
	"math"

	"fmstep/internal/gfx"
)

func init() { instVoiceDraw[15] = drawMfrkSig }

// mfrkPen: draws in a box centred at cx, cy, half-size s; u, v in -1..1 (v up)
type mfrkPen struct {
	c          *gfx.Canvas
	cx, cy, s  float64
	lw, al     float64
	col        uint32
	xs, ys     []float64
	live, t, k float64 // live: the track's level; t: the clock; k: the icon's scale (1 big, <1 small)
}

func (p *mfrkPen) at(u, v float64) (float64, float64) { return p.cx + u*p.s, p.cy - v*p.s }

func (p *mfrkPen) curve(n int, f func(i float64) (u, v float64), lw float64, col uint32, al float64) {
	p.xs, p.ys = p.xs[:0], p.ys[:0]
	for i := 0; i <= n; i++ {
		u, v := f(float64(i) / float64(n))
		x, y := p.at(u, v)
		p.xs = append(p.xs, x)
		p.ys = append(p.ys, y)
	}
	p.c.Polyline(p.xs, p.ys, lw, col, al)
}

func (p *mfrkPen) line(u0, v0, u1, v1, lw float64, col uint32, al float64) {
	x0, y0 := p.at(u0, v0)
	x1, y1 := p.at(u1, v1)
	p.c.Line(x0, y0, x1, y1, lw, col, al)
}

// mfrkIcon: Type ty's icon (O: its Wave, Timbre, Shape knobs)
func mfrkIcon(p *mfrkPen, ty int, O [4]float64) {
	lw, col, al := p.lw, p.col, p.al
	tp := 2 * math.Pi
	wob := p.live * math.Sin(p.t*5)
	switch ty {
	case 0: // BASICWAVES: a saw over a square, the one MORPH is nearer bold
		sq := 1 - math.Min(1, O[0]*2)
		saw := func(i float64) (float64, float64) {
			q := i * 2
			return -0.9 + 1.8*i, 0.15 + 0.7*(q-math.Floor(q))
		}
		p.curve(40, saw, lw, col, al*(0.35+0.65*(1-sq)))
		p.xs, p.ys = p.xs[:0], p.ys[:0]
		for _, pt := range [][2]float64{{-0.9, -0.2}, {-0.9, -0.85}, {-0.45, -0.85}, {-0.45, -0.2}, {0, -0.2}, {0, -0.85}, {0.45, -0.85}, {0.45, -0.2}, {0.9, -0.2}} {
			x, y := p.at(pt[0], pt[1]-0.05)
			p.xs, p.ys = append(p.xs, x), append(p.ys, y)
		}
		p.c.Polyline(p.xs, p.ys, lw, col, al*(0.35+0.65*sq))
	case 1: // SUPERWAVE: saws fanned out by DETUNE
		d := 0.3 + 0.6*O[1] + 0.08*wob
		for j := -2; j <= 2; j++ {
			k := float64(j)
			a := al * (1 - 0.28*math.Abs(k))
			w := lw
			if j != 0 {
				w = math.Max(1, lw*0.6)
			}
			p.curve(36, func(i float64) (float64, float64) {
				q := i * (2 + 0.18*k*d)
				return -0.9 + 1.8*i, -0.35 + 0.6*(q-math.Floor(q)) + k*d*0.3*i
			}, w, col, a)
		}
	case 2: // HARMO: organ bars, the harmonics CONTENT picks
		cp := O[0] * 11
		i := min(10, int(cp))
		f := cp - float64(i)
		for h := 0; h < 8; h++ {
			a := mfrkHarmo[i][h] + (mfrkHarmo[i+1][h]-mfrkHarmo[i][h])*f
			a *= 1 + 0.12*p.live*math.Sin(p.t*7+float64(h)*1.7)
			a = math.Max(0, math.Min(1, a))
			x0, _ := p.at(-0.92+float64(h)*0.235, 0)
			bw := 0.16 * p.s
			_, yb := p.at(0, -0.9)
			hgt := (0.08 + 1.72*a) * p.s
			p.c.RoundRectLine(x0, yb-1.8*p.s, bw, 1.8*p.s, 1.5, 1, uFaint, 0.5)
			p.c.RoundRect(x0, yb-hgt, bw, hgt, 1.5, col, al*(0.45+0.55*a))
		}
	case 3: // KARPLUSSTR: a string between two pegs, plucked at POSITION
		pos := -0.85 + 1.7*(0.03+0.47*O[1])
		amp := 0.55
		if p.live > 0.01 {
			amp *= math.Cos(p.t*22) * (0.4 + 0.6*p.live)
		}
		p.line(-0.85, 0, pos, -0.55, 1, uDim, 0.35) // where it rests (the other way)
		p.line(pos, -0.55, 0.85, 0, 1, uDim, 0.35)
		p.line(-0.85, 0, pos, amp, lw, col, al)
		p.line(pos, amp, 0.85, 0, lw, col, al)
		for _, u := range []float64{-0.85, 0.85} {
			x, y := p.at(u, 0)
			p.c.Circle(x, y, 2.5*p.k+0.8, col, al)
		}
		x, y := p.at(pos, amp+0.18)
		p.c.Circle(x, y, 1.5*p.k+0.5, uDim, 0.8)
	case 4: // WAVESHAPER: a sine folded back on itself by AMOUNT
		fold := 1 + 3.5*O[1] + 0.4*wob
		p.curve(48, func(i float64) (float64, float64) { return -0.9 + 1.8*i, 0.7 * math.Sin(tp*i) }, 1, uDim, 0.35)
		p.curve(64, func(i float64) (float64, float64) {
			return -0.9 + 1.8*i, 0.8 * math.Sin(math.Pi/2*fold*math.Sin(tp*i))
		}, lw, col, al)
	case 5: // TWO OP FM: two linked circles, the modulator's size by RATIO
		r := mfrkRatio(O[0])
		r1 := 0.42
		r2 := math.Max(0.14, math.Min(0.42, r1/math.Sqrt(r)))
		xa, ya := p.at(-0.4, -0.1)
		xb, yb := p.at(0.5, 0.35)
		p.c.Line(xa, ya, xb, yb, math.Max(1, lw*(0.4+O[1])), uDim, 0.4+0.5*O[1])
		p.c.Ring(xa, ya, r1*p.s, lw, col, al)
		p.c.Ring(xb, yb, r2*p.s, math.Max(1, lw*0.8), col, al*0.85)
		ang := p.t * 2 * p.live
		p.c.Circle(xa+r1*p.s*math.Cos(ang-1), ya+r1*p.s*math.Sin(ang-1), 1.5*p.k+0.8, uText, al)
		p.c.Circle(xb+r2*p.s*math.Cos(ang*r+2), yb+r2*p.s*math.Sin(ang*r+2), 1.2*p.k+0.6, uText, al)
	case 6: // FORMANT: a mouth, open as FORMANT is high
		h := 0.12 + 0.55*O[1]
		h *= 1 + 0.35*p.live*math.Abs(math.Sin(p.t*4))
		w := 0.85 - 0.25*O[1]
		p.xs, p.ys = p.xs[:0], p.ys[:0]
		for i := 0; i <= 40; i++ {
			a := tp * float64(i) / 40
			x, y := p.at(w*0.7*math.Cos(a), h*0.7*math.Sin(a))
			p.xs, p.ys = append(p.xs, x), append(p.ys, y)
		}
		p.c.Poly(p.xs, p.ys, col, al*0.22)
		p.curve(40, func(i float64) (float64, float64) { // the lips
			a := tp * i
			return w * math.Cos(a), (h + 0.12) * math.Sin(a)
		}, lw, col, al)
		vw := []string{"U", "O", "A", "E", "I"}[min(4, int(O[1]*5))]
		if p.k >= 1 {
			p.c.Text(p.cx, p.cy, vw, gfx.Label, uText, gfx.Center|gfx.Mid)
		}
	case 7: // CHORDS: the chord's notes as stacked bars
		ch := mfrkChords[mfrkStep(O[0], 11)]
		for j, st := range ch {
			v := -0.85 + float64(st)/17*1.7
			a := al * (0.6 + 0.4*p.live*math.Max(0, math.Sin(p.t*6-float64(j))))
			if p.live < 0.01 {
				a = al
			}
			x0, y0 := p.at(-0.8, v)
			p.c.RoundRect(x0, y0-0.07*p.s, 1.6*p.s, math.Max(2, 0.14*p.s), 1.5, col, a)
		}
	case 8: // NOISE: a scatter
		seed := uint32(77)
		if p.live > 0.01 {
			seed += uint32(p.t * 12)
		}
		n := 26 + int(30*p.k)
		for j := 0; j < n; j++ {
			h := wavyHash(seed*131 + uint32(j)*7919)
			u := float64(h&0xFFFF)/32768 - 1
			v := float64(h>>16)/32768 - 1
			x, y := p.at(u*0.9, v*0.85)
			p.c.Rect(x-0.8, y-0.8, 1.6+p.k*0.6, 1.6+p.k*0.6, col, al*(0.45+0.55*float64(h>>8&0xFF)/255))
		}
	case 9: // WAVETABLE: waves stacked in depth, the one WAVE is at bold
		cur := O[0] * 3
		for j := 3; j >= 0; j-- {
			k := float64(j)
			m := k / 3
			dd := math.Abs(k - cur)
			a, w, cl := al*0.3, 1.0, uint32(uDim)
			if dd < 0.5 {
				a, w, cl = al, lw, col
			}
			p.curve(36, func(i float64) (float64, float64) {
				x := tp * i
				y := math.Sin(x) + m*0.5*math.Sin(2*x+wob) + m*m*0.4*math.Sin(3*x)
				return -0.95 + 1.45*i + k*0.17, -0.55 + k*0.36 + 0.24*y
			}, w, cl, a)
		}
	case 10: // FM/RM: two rings crossed
		xa, ya := p.at(-0.3, 0)
		xb, yb := p.at(0.3, 0)
		r := 0.5 * p.s
		p.c.Ring(xa, ya, r, lw, col, al)
		p.c.Ring(xb, yb, r, lw, col, al*(0.5+0.5*O[2]))
		p.line(-0.12, -0.12, 0.12, 0.12, math.Max(1, lw*0.7), uText, al)
		p.line(-0.12, 0.12, 0.12, -0.12, math.Max(1, lw*0.7), uText, al)
	case 11: // MULTI FILTER: a little response
		res := O[1]
		fc := -0.6 + 1.2*O[0]
		p.curve(40, func(i float64) (float64, float64) {
			u := -0.9 + 1.8*i
			d := (u - fc) * 5
			v := 0.2 + res*0.6*math.Exp(-d*d)
			if u > fc {
				v -= (u - fc) * 1.6
			}
			return u, math.Max(-0.85, v)
		}, lw, col, al)
	default: // DESTROY: a sine crushed to steps
		steps := 3 + 10*(1-O[2])
		p.curve(64, func(i float64) (float64, float64) {
			y := math.Sin(tp * i * (1 + O[0]))
			y = math.Round(y*steps/2) / (steps / 2)
			return -0.9 + 1.8*i, 0.75 * y
		}, lw, col, al)
	}
}

// mfrkCycLoop: the Cycling Envelope drawn round a centre (angle: time, radius: level), its dot while playing
func mfrkCycLoop(c *gfx.Canvas, col uint32, E [4]float64, cx, cy, r0, r1 float64) {
	tm := func(x float64) float64 { return 0.001 * math.Pow(10000, x) }
	rise, fall := tm(E[0]), tm(E[1])
	mode := mfrkStep(E[3], 3)
	var eg func(t float64) float64
	var per, arc float64
	if mode == 0 { // ENV: rise, fall to SUS, hold, fall: open, three quarters round
		hold := math.Max(0.1, (rise+fall)*0.5)
		per, arc = rise+fall+hold+fall, 0.8
		eg = func(t float64) float64 {
			switch {
			case t < rise:
				return t / rise
			case t < rise+fall:
				return 1 - (1-E[2])*(t-rise)/fall
			case t < rise+fall+hold:
				return E[2]
			}
			return math.Max(0, E[2]*(1-(t-rise-fall-hold)/fall))
		}
	} else {
		hold := 0.0
		if E[2] > 0.005 {
			hold = tm(E[2])
		}
		per, arc = rise+hold+fall, 1
		eg = func(t float64) float64 {
			switch {
			case t < rise:
				return t / rise
			case t < rise+hold:
				return 1
			}
			return 1 - (t-rise-hold)/fall
		}
	}
	pt := func(f float64) (float64, float64) {
		a := -math.Pi/2 + 2*math.Pi*arc*f
		r := r0 + r1*eg(f*per)
		return cx + r*math.Cos(a), cy + r*math.Sin(a)
	}
	c.Ring(cx, cy, r0, 1, uFaint, 0.8)
	const n = 120
	xs, ys := make([]float64, 0, n+1), make([]float64, 0, n+1)
	for i := 0; i <= n; i++ {
		x, y := pt(float64(i) / n)
		xs, ys = append(xs, x), append(ys, y)
	}
	if mode != 0 {
		c.Poly(xs, ys, col, 0.12)
	}
	c.Polyline(xs, ys, 2, col, 1)
	if mode == 0 { // the open ends
		c.Circle(xs[0], ys[0], 2, col, 1)
		c.Circle(xs[n], ys[n], 2, uDim, 1)
	}
	if voiceLive.Level > 0.01 {
		vp := math.Max(per, 0.6) // a period the eye can follow
		f := math.Mod(voiceLive.T, vp) / vp
		if mode == 0 {
			f = math.Min(1, math.Mod(voiceLive.T, vp+0.4)/vp)
		}
		x, y := pt(f)
		c.Circle(x, y, 3.5, uText, math.Min(1, 0.4+voiceLive.Level))
		c.Line(cx, cy, x, y, 1, col, 0.35)
	}
	c.Circle(cx, cy, 1.5, uDim, 1)
}

// drawMfrkSig: the VOICE picture
func drawMfrkSig(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	top, bot := gy0+16, gy1-4
	t1, t2 := mfrkStep(X[0][3], len(mfrkTypes1)), mfrkStep(X[1][3], len(mfrkTypes2))
	live, t := voiceLive.Level, voiceLive.T
	if live < 0.01 {
		live, t = 0, 0
	}
	h := bot - top // 56
	big := &mfrkPen{c: c, cx: gx0 + 6 + h/2 + 4, cy: (top + bot) / 2, s: h/2 - 3, lw: 2.5, al: 1, col: col, live: live, t: t, k: 1}
	c.RoundRectLine(big.cx-h/2-4, top, h+8, h, 5, 1, uFaint, 0.6)
	mfrkIcon(big, t1, X[0])
	sx := big.cx + h/2 + 12 // OSC 2's box
	sm := &mfrkPen{c: c, cx: sx + 17, cy: top + 17, s: 14, lw: 1.5, al: 0.8, col: col, live: live, t: t + 0.7, k: 0.5, xs: big.xs[:0], ys: big.ys[:0]}
	c.RoundRectLine(sx, top, 34, 34, 4, 1, uFaint, 0.6)
	mfrkIcon(sm, t2, X[1])
	c.Text(sx+17, top+41, "OSC 2", gfx.Small, uDim, gfx.Center|gfx.Mid)
	n2 := []string{"BASIC", "SUPER", "HARMO", "KARPLUS", "SHAPER", "FM", "FORMANT", "CHORDS", "NOISE", "WTABLE", "FM/RM", "FILTER", "DESTROY"}[t2]
	c.Text(sx+17, top+51, n2, gfx.Small, uDim, gfx.Center|gfx.Mid)
	// the Cycling Envelope
	lx := sx + 34 + 46
	mfrkCycLoop(c, col, X[4], lx, (top+bot)/2, 9, h/2-11)
	ms := msParam("", "", 0.001, 10).show
	tx := lx + h/2 + 8
	mode := mfrkStep(X[4][3], 3)
	c.Text(tx, top+6, "CYC ENV  "+mfrkModeNames[mode], gfx.Small, col, gfx.Left|gfx.Mid)
	c.Text(tx, top+18, "RISE "+ms(X[4][0]), gfx.Small, uDim, gfx.Left|gfx.Mid)
	c.Text(tx, top+28, "FALL "+ms(X[4][1]), gfx.Small, uDim, gfx.Left|gfx.Mid)
	hl := "HOLD "
	if mode == 0 {
		hl = "SUS "
	}
	c.Text(tx, top+38, hl+mfrkHundred(X[4][2]), gfx.Small, uDim, gfx.Left|gfx.Mid)
	c.Text(tx, top+50, "CUT "+mfrkOct(X[3][2], 7), gfx.Small, uDim, gfx.Left|gfx.Mid)
	// the readout
	k := mfrkKnobs[t1]
	c.Text(gx0+4, gy0+6, mfrkTypes1[t1]+"  ·  "+k[0]+" "+mfrkVal(t1, 0, X[0][0]), gfx.Small, uText, gfx.Left|gfx.Mid)
	c.Text(gx1-4, gy0+6, mfrkFiltNames[mfrkStep(X[3][0], 3)]+" "+mfrkHz(mfrkCutoffHz(v[0]))+"  ·  RES "+mfrkHundred(v[1]), gfx.Small, col, gfx.Right|gfx.Mid)
}
