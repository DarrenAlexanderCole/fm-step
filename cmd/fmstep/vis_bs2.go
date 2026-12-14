package main

// BS2's VOICE picture (0.18.1): an acid squelch scope. The oscillator (OSC 1 with the sub) run through the
// filter in its TYPE, so the resonance rings after each edge (Acid: four stages, rubbery and sharper),
// OVERDRIVE before it and DISTORTION after flattening the tops; while the track plays the Mod Env squelches
// the cutoff on each beat.

import (
	"math"
	"strings"

	"fmstep/internal/gfx"
)

func init() { instVoiceDraw[16] = drawBS2Sig }

// bs2Scope: the scope's samples, n across two cycles (the filter warmed up a cycle first); ratio: the
// cutoff in harmonics of the note
func bs2Scope(X [6][4]float64, ratio, res, od float64, typ, n int, dry, wet []float64) {
	w1, w2 := bs2Step(X[0][1], 4), bs2Step(X[1][2], 4)
	pw := bs2PW(X[0][2])
	l1, l2, ls := X[2][0], X[2][1], X[2][2]
	sw := bs2Step(X[2][3], 6)
	if l1+l2+ls < 0.05 {
		l1 = 1
	}
	src := func(p float64) float64 {
		y := l1 * bs2WaveAt(w1, p, pw)
		if l2 > 0.02 {
			y += l2 * bs2WaveAt(w2, p, pw) // (drawn in tune: its pitch would smear the scope)
		}
		if ls > 0.02 {
			q := p / 2
			if sw >= 3 {
				q = p / 4
			}
			q -= math.Floor(q)
			switch sw % 3 {
			case 0:
				y += ls * math.Sin(2*math.Pi*q)
			case 1:
				y += ls * bs2WaveAt(3, q, 0.25)
			default:
				y += ls * bs2WaveAt(3, q, 0.5)
			}
		}
		return y / math.Max(1, l1+l2+ls)
	}
	os := 4
	if typ == 6 {
		os = 6
	}
	per := n / 2 // samples a cycle on the scope
	f := ratio / float64(per*os)
	f = math.Min(f, 0.23)
	drv := 1 + 2.2*od
	var s1, s2, t1, t2 float64 // the Classic: two SVFs
	var y [4]float64           // the Acid: four stages
	g := math.Tan(math.Pi * f)
	R := math.Max(0.02, 1-0.98*math.Pow(res, 0.6))
	if typ&1 == 1 && typ < 6 {
		R = math.Max(0.02, 0.6*(1-math.Pow(res, 0.6)))
	}
	ga := 1 - math.Exp(-2*math.Pi*f*1.6)
	k := 6 * math.Pow(res, 0.8)
	total := per + n
	for i := 0; i < total*os; i++ {
		p := float64(i) / float64(per*os)
		x := src(p)
		x = math.Tanh(drv*x) / math.Tanh(drv)
		var out float64
		if typ == 6 {
			u := math.Tanh(1.4 * (x - k*y[3]))
			y[0] += ga * (u - y[0] + 0.3*(y[1]-y[0]))
			y[1] += ga * (y[0] - y[1] + 0.3*(y[2]-y[1]))
			y[2] += ga * (y[1] - y[2] + 0.3*(y[3]-y[2]))
			y[3] += ga * (y[2] - y[3])
			out = y[3] * (1 + 0.6*k)
		} else {
			// TPT state-variable (Zavalishin)
			hp := (x - (2*R+g)*s1 - s2) / (1 + 2*R*g + g*g)
			bp := g*hp + s1
			lp := g*bp + s2
			s1, s2 = g*hp+bp, g*bp+lp
			out = []float64{lp, bp, hp}[(typ>>1)%3]
			if typ&1 == 1 { // the 24 dB's fixed second half
				h2 := (out - (2*0.924+g)*t1 - t2) / (1 + 2*0.924*g + g*g)
				b2 := g*h2 + t1
				l2 := g*b2 + t2
				t1, t2 = g*h2+b2, g*b2+l2
				out = []float64{l2, b2 * 1.85, h2}[(typ>>1)%3]
			}
		}
		if i%os == 0 && i/os >= per {
			j := i/os - per
			if j < n {
				dry[j], wet[j] = x, out
			}
		}
	}
}

// drawBS2Sig: the VOICE picture
func drawBS2Sig(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	top, bot := gy0+16, gy1-4
	typ := bs2Step(X[4][0], 7)
	fc, res := bs2CutoffHz(v[0]), math.Max(0, math.Min(1, v[1]))
	live, t := voiceLive.Level, voiceLive.T
	sq := 0.0
	if live > 0.01 { // the Mod Env on each beat
		ph := math.Mod(t, 0.42)
		sq = live * math.Exp(-ph*9) * math.Min(1, ph*60)
	}
	eo := bs2Lin(v[2]) * sq * 0.6
	ratio := math.Max(0.7, math.Min(70, fc*math.Pow(2, eo)/70)) // a low note
	const n = 290
	var dry, wet [n]float64
	bs2Scope(X, ratio, res, X[4][1], typ, n, dry[:], wet[:])
	pk := 1e-6
	for _, y := range wet {
		pk = math.Max(pk, math.Abs(y))
	}
	d := 1 + 3.5*v[3]
	td := math.Tanh(d)
	mid, amp := (top+bot)/2+1, (bot-top)/2-3
	xs, ys, yd := make([]float64, n), make([]float64, n), make([]float64, n)
	scroll := 0
	if live > 0.01 {
		scroll = int(t*40) % (n / 2) // a free-running scope drifts
	}
	for i := 0; i < n; i++ {
		j := (i + scroll) % n
		y := 0.92 * wet[j] / pk
		if v[3] > 0.005 {
			y = math.Tanh(d*y) / td
		}
		xs[i] = gx0 + 2 + float64(i)
		ys[i] = mid - amp*y
		yd[i] = mid - amp*0.55*dry[j]
	}
	// the seam the scroll makes: start the lines where it is, so no jump is drawn across
	cut := (n - scroll) % n
	line := func(yy []float64, w float64, cl uint32, al float64) {
		if cut <= 1 || cut >= n-1 {
			c.Polyline(xs, yy, w, cl, al)
			return
		}
		c.Polyline(xs[:cut], yy[:cut], w, cl, al)
		c.Polyline(xs[cut:], yy[cut:], w, cl, al)
	}
	c.Line(gx0+2, mid, gx1-2, mid, 1, uFaint, 0.5)
	if v[3] > 0.005 { // where DISTORTION flattens it
		for _, s := range []float64{-1, 1} {
			c.Line(gx0+2, mid-s*amp, gx1-2, mid-s*amp, 1, uFaint, 0.35+0.4*v[3])
		}
	}
	line(yd, 1, uDim, 0.3)
	line(ys, 2, col, 1)
	// the TYPE tag, bottom right
	tag := bs2TypeNames[typ]
	if typ == 6 {
		tag = "ACID"
	}
	tw := gfx.Small.Width(tag) + 8
	c.RoundRect(gx1-2-tw, bot-11, tw, 11, 3, uBG, 0.85)
	if typ == 6 {
		c.RoundRect(gx1-2-tw, bot-11, tw, 11, 3, col, 0.9)
		c.Text(gx1-2-tw/2, bot-5.5, tag, gfx.Small, uBG, gfx.Center|gfx.Mid)
	} else {
		c.RoundRectLine(gx1-2-tw, bot-11, tw, 11, 3, 1, col, 0.8)
		c.Text(gx1-2-tw/2, bot-5.5, tag, gfx.Small, col, gfx.Center|gfx.Mid)
	}
	c.Text(gx0+4, gy0+6, bs2HzStr(fc)+"  ·  RES "+bs2Pct(res), gfx.Small, uText, gfx.Left|gfx.Mid)
	s := bs2WaveNames[bs2Step(X[0][1], 4)]
	if X[2][0] < 0.02 {
		s = ""
	}
	if X[2][1] > 0.02 {
		if s != "" {
			s += " + "
		}
		s += bs2WaveNames[bs2Step(X[1][2], 4)]
	}
	if X[2][2] > 0.02 {
		s = strings.TrimPrefix(s+" + SUB", " + ")
	}
	if X[4][1] > 0.005 {
		s += "  ·  DRIVE " + bs2Pct(X[4][1])
	}
	if v[3] > 0.005 {
		s += "  ·  DIST " + bs2Pct(v[3])
	}
	c.Text(gx1-4, gy0+6, s, gfx.Small, col, gfx.Right|gfx.Mid)
}
