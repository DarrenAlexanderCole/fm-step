package main

// LYRA's VOICE picture: the lyre. Eight strings in four pairs, fanned between a yoke and a bridge
// between two horned arms, each string a standing wave that SHARP squares off (flat-topped at full);
// the two of a pair drift in and out of step by BEAT. MOD glows as threads from pair to pair (PAIR:
// 12 > 34 > 56 > 78, a LOOP also back over the top), from a node on the yoke that pulses with the
// HYPER LFO (LFO), or up from the bridge (TOTAL FB). DRIVE is crackle on the strings, NOISE a haze;
// the eight sensors under the bridge glow with the level, never below HOLD. While the track plays the
// strings swing (a faint blur behind them) and sparks run the threads; silent, they rest with a small
// frozen bow so SHARP's shape still shows.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

func init() { instVoiceDraw[25] = drawLyraSig }

// lyraHash: a repeatable 0..1 from an int
func lyraHash(i int) float64 {
	h := uint32(i)*2654435761 ^ 0x5bd1e995
	h ^= h >> 15
	h *= 0x27d4eb2d
	h ^= h >> 13
	return float64(h&0xFFFFFF) / 16777216
}

func drawLyraSig(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	top, bot := gy0+16, gy1-4
	lv, t := voiceLive.Level, voiceLive.T
	live := lv > 0.01
	if !live {
		lv = 0
	}
	P, M, S, L, O := X[0], X[1], X[2], X[3], X[4]
	cx := (gx0 + gx1) / 2
	y0, y1 := top+7, bot-9 // the yoke, the bridge
	src := lyraStep(M[0], 4)
	loop := src == 1 && M[2] >= 0.5
	mod := lyraClamp(v[1])
	drive := lyraClamp(v[2]) * lyraClamp(math.Max(v[3], 0.15))
	hold := lyraClamp(S[1])
	clampX := func(x float64) float64 { return math.Max(gx0+2, math.Min(gx1-2, x)) }
	clampY := func(y float64) float64 { return math.Max(top, math.Min(bot, y)) }

	// the noise: a haze over everything
	if nz := lyraClamp(O[2]); nz > 0.01 {
		seed := 0
		if live {
			seed = int(t * 12)
		}
		for i := 0; i < int(70*nz); i++ {
			x := gx0 + 2 + lyraHash(i*3+seed*977)*(gx1-gx0-4)
			y := top + lyraHash(i*3+1+seed*977)*(bot-top)
			c.Circle(x, y, 0.7, uFaint, 0.9)
		}
	}

	// the arms: two horns from the bridge out and up, curling at the yoke's ends
	arm := func(side float64) {
		const n = 28
		xs, ys := make([]float64, n+1), make([]float64, n+1)
		for i := 0; i <= n; i++ {
			u := float64(i) / n
			x := cx + side*(52+30*math.Sin(math.Pi*u*0.9)-6*u)
			y := y1 + 4 - (y1+4-y0+1)*u
			if u > 0.85 { // the curl
				w := (u - 0.85) / 0.15
				x += side * 9 * math.Sin(w*math.Pi*0.9)
				y += 3 * w * w
			}
			xs[i], ys[i] = clampX(x), clampY(y)
		}
		c.Polyline(xs, ys, 2, col, 0.35)
	}
	arm(-1)
	arm(1)
	c.Line(cx-76, y0, cx+76, y0, 2, uDim, 0.55) // the yoke
	c.Line(cx-40, y1+1, cx+40, y1+1, 2, uDim, 0.55)

	// the strings: where each sits at the bridge (b) and the yoke (u)
	type str struct{ bx, ux float64 }
	var ss [8]str
	for i := 0; i < 8; i++ {
		k, s := float64(i/2), float64(i%2)
		ss[i] = str{cx + (k-1.5)*21 + (s-0.5)*6, cx + (k-1.5)*31 + (s-0.5)*9}
	}
	g := math.Min(14, lyraGain(lyraClamp(v[0])))
	gn := 1 / lyraSat(math.Min(g, 1.5))
	bt := lyraBeat(P[1])
	vib := O[0] * O[0]
	// disp: string i's sideways bow at s (0 bridge .. 1 yoke) at time tt
	disp := func(i int, s, tt float64) float64 {
		k := i / 2
		m := 1.0
		if k == 3 {
			m = 2 // 78: twice as high
		}
		f := 1.3 + 0.3*float64(k)
		if i%2 == 1 {
			f += 0.12 + 0.05*bt // B: off by the BEAT
		}
		a := 1.6 + 0.8*hold
		if live {
			a += 6.5 * lv * (0.75 + 0.25*math.Sin(t*0.7+float64(k)))
		}
		ph := 2*math.Pi*f*tt + float64(i)*0.9 + vib*1.5*math.Sin(5.3*tt+float64(i))
		return a * lyraSat(g*math.Sin(math.Pi*m*s)) * gn * math.Sin(ph)
	}
	tt := 0.37 // silent: a frozen bow
	if live {
		tt = t
	}
	point := func(i int, s, tt float64) (float64, float64) {
		x := ss[i].bx + (ss[i].ux-ss[i].bx)*s + disp(i, s, tt)
		return clampX(x), clampY(y1 - (y1-y0)*s)
	}
	const sn = 22
	xs, ys := make([]float64, sn+1), make([]float64, sn+1)
	drawStr := func(i int, tt, w float64, cl uint32, al float64) {
		for j := 0; j <= sn; j++ {
			xs[j], ys[j] = point(i, float64(j)/sn, tt)
		}
		c.Polyline(xs, ys, w, cl, al)
	}
	if live { // the blur behind each string
		for i := 0; i < 8; i++ {
			drawStr(i, tt-0.09, 1, col, 0.22)
		}
	}

	// MOD: threads between the pairs, sparks running them while it plays
	thread := func(x0, y0, x1, y1, cxp, cyp float64, seed float64) {
		al := 0.3 + 0.7*mod
		const n = 16
		txs, tys := make([]float64, n+1), make([]float64, n+1)
		for j := 0; j <= n; j++ {
			u := float64(j) / n
			a, b, d := (1-u)*(1-u), 2*u*(1-u), u*u
			txs[j], tys[j] = clampX(a*x0+b*cxp+d*x1), clampY(a*y0+b*cyp+d*y1)
		}
		c.Polyline(txs, tys, 1+0.6*mod, col, al*0.8)
		if live && mod > 0.02 {
			u := math.Mod(t*(0.6+mod)+seed, 1)
			a, b, d := (1-u)*(1-u), 2*u*(1-u), u*u
			c.Glow(clampX(a*x0+b*cxp+d*x1), clampY(a*y0+b*cyp+d*y1), 3+3*mod, col, 0.5+0.5*lv)
		}
	}
	lfoOut, _, _ := lyraLfo(L, tt)
	switch src {
	case 1: // PAIR: each pair moved by the next; LOOP: closed back over the top
		for k := 0; k < 3; k++ {
			ax, ay := point(2*k+1, 0.45, tt)
			bx, by := point(2*k+2, 0.45, tt)
			thread(ax, ay, bx, by, (ax+bx)/2, ay+12, float64(k)*0.3)
		}
		if loop {
			ax, ay := point(7, 0.82, tt)
			bx, by := point(0, 0.82, tt)
			thread(ax, ay, bx, by, cx, top-6, 0.5)
		}
	case 2: // the HYPER LFO: a node on the yoke, pulsing
		nx, ny := cx, y0
		br := 0.35 + 0.65*(0.5+0.5*lfoOut)
		c.Glow(nx, ny, 6+4*mod, col, br)
		for k := 0; k < 4; k++ {
			px, py := point(2*k, 0.65, tt)
			thread(nx, ny, px, py, (nx+px)/2, ny+4, float64(k)*0.25)
		}
	case 3: // TOTAL FB: up from the bridge (the output) into every pair
		nx, ny := cx, y1+4
		c.Glow(nx, ny, 5+3*mod, col, 0.4+0.5*lv)
		for k := 0; k < 4; k++ {
			px, py := point(2*k+1, 0.3, tt)
			thread(nx, ny, px, py, px*0.6+nx*0.4, ny-2, float64(k)*0.25)
		}
	}

	// the strings
	for i := 0; i < 8; i++ {
		al := 0.85
		if i%2 == 1 {
			al = 0.6 + 0.4*lyraClamp(P[3]) // B as BLEND brings it in
		}
		drawStr(i, tt, 1.5, col, al)
	}

	// DRIVE: crackle on the strings
	if drive > 0.01 {
		seed := 1
		if live {
			seed = int(t*24) + 2
		}
		n := int(55 * drive * (0.35 + lv))
		for j := 0; j < n; j++ {
			i := int(lyraHash(j*5+seed*131) * 8)
			s := 0.05 + 0.9*lyraHash(j*5+1+seed*131)
			x, y := point(i, s, tt)
			x += (lyraHash(j*5+2+seed*131) - 0.5) * 7 * drive
			c.Circle(clampX(x), y, 0.9, uText, 0.35+0.4*drive)
		}
	}

	// the sensors under the bridge: lit by the level, never below HOLD
	for i := 0; i < 8; i++ {
		x := ss[i].bx
		b := hold * 0.6
		if live {
			b = math.Max(b, lv*(0.6+0.4*math.Sin(t*2.1+float64(i)*1.3)))
		}
		c.Circle(x, bot-3, 2, uFaint, 1)
		if b > 0.02 {
			c.Glow(x, bot-3, 4.5, col, b)
		}
	}

	// readouts
	sm := func(x, y float64, s string, anchor int) { c.Text(x, y, s, gfx.Small, uDim, anchor|gfx.Mid) }
	sm(gx0+4, top+6, fmt.Sprintf("B %+.2f", lyraTuneB(P[0])), gfx.Left)
	sm(gx0+4, top+17, "BEAT "+lyraHz(bt), gfx.Left)
	sm(gx0+4, top+28, lyraRanges[lyraStep(P[2], 3)], gfx.Left)
	sm(gx1-4, top+6, "NEXT "+lyraNextP.show(M[1]), gfx.Right)
	sm(gx1-4, top+17, "HOLD "+lyraHoldP.show(S[1]), gfx.Right)
	sm(gx1-4, top+28, "VIB "+lyraVibP.show(O[0]), gfx.Right)
	if live {
		sm(gx1-4, top+39, fmt.Sprintf("%d%%", int(lv*100+0.5)), gfx.Right)
	}

	tag := "ORGAN"
	switch src {
	case 1:
		tag = "PAIR · " + lyraStructs[lyraStep(M[2], 2)]
	case 2:
		tag = "HYPER LFO · " + lyraLogic[lyraStep(L[2], 2)]
	case 3:
		tag = "TOTAL FB"
	}
	c.Text(gx0+4, gy0+6, fmt.Sprintf("SHARP %s  ·  MOD %s  ·  DRIVE %s", lyraSharpName(v[0]), pct(v[1]), lyraDriveP.show(v[2])), gfx.Small, uText, gfx.Left|gfx.Mid)
	c.Text(gx1-4, gy0+6, tag, gfx.Small, col, gfx.Right|gfx.Mid)
}
