package main

// 0.18.1 X999's VOICE picture, in the 909's colours. The KICK: its wave large, the first 12 ms
// stretched (left of the dashed line) so the ATTACK gate shows as a shaded band with the click in
// it, HARMONICS bending the sine toward the parabola, and a TONE panel: the harmonics through the
// EQ's low-pass and the EQ's eight steps. The other pieces: a front-panel strip, the piece's four
// knobs as dials and its hit, over the 909's sixteen step buttons with the piece's classic
// pattern lit and a running light while it plays.

import (
	"fmt"
	"math"
	"math/rand"
	"strings"

	"fmstep/internal/gfx"
)

func init() { instVoiceDraw[11] = drawX999Sig }

// the 909's step-button colours, four groups of four, toward the instrument's colour
func x999GroupCol(col uint32, g int) uint32 {
	return gfx.Mix([]uint32{0xE0402A, 0xF08A2C, 0xF0D060, 0xE8E4DA}[g&3], col, 0.25)
}

// a classic pattern for each piece (x: lit), 16 steps
var x999Patterns = []string{
	"x...x...x...x...", // KICK
	"....x.......x..x", // SNARE
	"..........x..x..", // LOW TOM
	"......x..x......", // HIGH TOM
	"x.x.x.x.x.x.x.x.", // CL HAT
	"..x...x...x...x.", // OP HAT
	"....x.......x...", // CLAP
	"...x..x....x..x.", // RIM
	"x...............", // CRASH
	"x.xxx.xxx.xxx.xx", // RIDE
}

// x999Shape: sine > parabolic (HARMONICS), as drawX999Osc
func x999Shape(p, h float64) float64 {
	s := math.Sin(2 * math.Pi * p)
	q := p + 0.25
	q -= math.Floor(q)
	tri := 1 - 4*math.Abs(q-0.5)
	return s + h*(tri*math.Abs(tri)*1.25-s)
}

func drawX999Sig(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	piece := x999Piece(X[3][3])
	if piece == 0 {
		x999DrawKick(c, col, v, X)
		return
	}
	x999DrawPanel(c, col, v, X, piece)
}

func x999DrawKick(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	lv := voiceLive.Level
	top, bot := gy0+16, gy1-4
	mid, amp := (top+bot)/2, (bot-top)/2*0.92
	x0, x1 := gx0+4, gx1-84.0 // the wave; the TONE panel right of it
	xz := x0 + (x1-x0)*0.24   // the first Tz seconds left of xz
	const Tz = 0.012

	f0 := x999KickHz(v[1])
	if X[1][3] >= 0.5 {
		f0 = 20 * math.Pow(2, math.Round(v[1]*60)/12)
	}
	t60 := 0.06 * math.Pow(100, v[2])
	cmp := X[1][2]
	q := 1 / (1 + 9*cmp)
	G := x999GateMs(X[0][2]) / 1000
	ch := 1 - math.Exp(-G/0.0012)
	tune := math.Pow(v[0], 1.3)
	T := math.Min(3, math.Max(0.15, t60*0.7))
	h := X[1][0]
	tOf := func(x float64) float64 {
		if x < xz {
			return (x - x0) / (xz - x0) * Tz
		}
		return Tz + (x-xz)/(x1-xz)*(T-Tz)
	}
	xOf := func(t float64) float64 {
		if t < Tz {
			return x0 + t/Tz*(xz-x0)
		}
		return xz + (t-Tz)/(T-Tz)*(x1-xz)
	}

	// the ATTACK gate, shaded, as strong as the ATTACK
	gx := xOf(G)
	c.Rect(x0, top, gx-x0, bot-top, col, 0.12+0.3*v[3]+0.25*lv)
	c.Line(gx, top, gx, bot, 1, col, 0.6)
	c.Text(gx+3, bot-5, "ATK", gfx.Small, uDim, gfx.Left|gfx.Mid)
	for y := top; y < bot; y += 4 { // the stretch's edge, dashed
		c.Line(xz, y, xz, y+2, 1, uFaint, 0.9)
	}

	r := rand.New(rand.NewSource(11))
	n := int((x1 - x0) * 2)
	xs, ys, ey := make([]float64, 0, n+1), make([]float64, 0, n+1), make([]float64, 0, n+1)
	ph, last := 0.0, 0.0
	for i := 0; i <= n; i++ {
		x := x0 + float64(i)/2
		t := tOf(x)
		e0 := math.Exp(-6.9 * (1 + 3*cmp) * t / t60)
		e := e0 / (e0 + q*(1-e0))
		pe := 0.0
		if t > G {
			pe = ch * (5*math.Exp(-(t-G)/0.0025) + 2*math.Exp(-(t-G)/0.03))
		}
		ph += f0 * (1 + tune*pe) * (t - last)
		last = t
		s := x999Shape(ph, h)
		if t < G+0.0005 {
			s += v[3] * (X[0][0] + X[0][1]*(r.Float64()*2-1)) * 0.8
		}
		s = math.Max(-1.15, math.Min(1.15, s))
		xs = append(xs, x)
		ys = append(ys, mid-amp*e*s)
		ey = append(ey, mid-amp*e)
	}
	c.Polyline(xs, ys, 1.5, col, 0.75+0.25*lv)
	c.Polyline(xs, ey, 1, uText, 0.45)
	if lv > 0.01 { // the level riding the envelope
		for i := range ey {
			if e := (mid - ey[i]) / amp; i > 0 && e <= lv {
				c.Circle(xs[i], ey[i], 2.5, uText, 1)
				break
			}
		}
	}

	// TONE: the harmonics (sine > parabolic: odd ones, 1/n^3) through the EQ's low-pass, in dB
	px0, px1 := x1+10, gx1-4
	eq := x999Step(X[1][1], 8)
	fc := 0.0
	if eq > 0 {
		fc = 9000 * math.Pow(0.62, float64(eq-1))
	}
	c.Text(px0, top+5, "TONE", gfx.Small, uDim, gfx.Left|gfx.Mid)
	c.Text(px1, top+5, fmt.Sprintf("H %s", pct(h)), gfx.Small, uDim, gfx.Right|gfx.Mid)
	bw := (px1 - px0) / 8
	by0, by1 := top+12, bot-12
	for k := 1; k <= 8; k++ {
		a := 0.0
		if k == 1 {
			a = 1
		} else if k%2 == 1 {
			a = h * 1.25 * 32 / (math.Pi * math.Pi * math.Pi * float64(k*k*k)) // the parabola's
		}
		a += 0.25 * cmp / float64(k*k) // COMPRESS adds a little of everything
		if fc > 0 {
			a /= math.Hypot(1, float64(k)*f0*4/fc) // (the harmonics as heard a little up the drop)
		}
		db := math.Max(0, 1+20*math.Log10(a+1e-9)/54)
		x := px0 + float64(k-1)*bw
		c.Rect(x+1, by0, bw-2, by1-by0, uFaint, 0.25)
		if db > 0 {
			c.Rect(x+1, by1-(by1-by0)*db, bw-2, (by1-by0)*db, col, 0.85)
		}
	}
	for k := 0; k < 8; k++ { // the EQ's eight steps
		x := px0 + float64(k)*bw + bw/2
		al, cl := 0.8, uint32(uFaint)
		if k <= eq && eq > 0 {
			cl, al = x999GroupCol(col, k/2), 1
		}
		c.Circle(x, bot-4, 2, cl, al)
	}

	c.Text(gx0+4, gy0+6, "KICK", gfx.Small, uText, gfx.Left|gfx.Mid)
	sc := ""
	if X[1][3] >= 0.5 {
		sc = " SEM"
	}
	c.Text(gx1-4, gy0+6, fmt.Sprintf("%s%s  ·  GATE %.1f MS  ·  EQ %d", x999HzText(f0), sc, G*1000, eq), gfx.Small, col, gfx.Right|gfx.Mid)
}

// x999Dial: a small knob, its value as an arc
func x999Dial(c *gfx.Canvas, x, y, r, v float64, col uint32) {
	c.Arc(x, y, r, 2, 135, 405, uFaint, 0.9)
	if v > 0.005 {
		c.Arc(x, y, r, 2, 135, 135+270*v, col, 1)
	}
	a := (135 + 270*v) * math.Pi / 180
	c.Line(x, y, x+(r-1)*math.Cos(a), y+(r-1)*math.Sin(a), 1.5, uText, 0.9)
}

func x999DrawPanel(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64, piece int) {
	lv, tm := voiceLive.Level, voiceLive.T
	top, bot := gy0+16, gy1-4
	d := &x999Parts[piece]

	// the four knobs
	cw := 56.0
	for i := 0; i < 4; i++ {
		x := gx0 + 4 + float64(i)*cw
		x999Dial(c, x+9, top+11, 8, v[i], col)
		lb := d.v[i].label
		if gfx.Small.Width(lb) > cw-24 { // PEAK TIME: PEAK
			lb = strings.Fields(lb)[0]
		}
		c.Text(x+21, top+6, lb, gfx.Small, uDim, gfx.Left|gfx.Mid)
		c.Text(x+21, top+16, d.v[i].show(v[i]), gfx.Small, uText, gfx.Left|gfx.Mid)
	}

	// the hit's envelope, small, the level riding it
	hit, T := x999Hit(piece, v, X)
	ex0, ex1 := gx0+4+4*cw+4, gx1-4
	ey0, ey1 := top+1, top+24
	xs, ys := make([]float64, 0, 70), make([]float64, 0, 70)
	dotX, dotY, peak := -1.0, 0.0, false
	for i := 0; i <= 64; i++ {
		e, _ := hit(float64(i) / 64 * T)
		e = math.Min(1, e)
		x, y := ex0+(ex1-ex0)*float64(i)/64, ey1-(ey1-ey0)*e
		xs, ys = append(xs, x), append(ys, y)
		if e > 0.98 {
			peak = true
		}
		if lv > 0.01 && peak && dotX < 0 && e <= lv {
			dotX, dotY = x, y
		}
	}
	c.FillBetween(xs, ys, ey1, col, 0.2)
	c.Polyline(xs, ys, 1.5, col, 0.9)
	if dotX >= 0 {
		c.Circle(dotX, dotY, 2.5, uText, 1)
	}

	// the sixteen step buttons, the pattern lit, a running light while it plays
	pat := x999Patterns[piece]
	const sg = 2.0
	sw := (gx1 - gx0 - 8 - 15*sg) / 16
	run := -1
	if lv > 0.01 {
		run = int(tm*8) % 16
	}
	for i := 0; i < 16; i++ {
		x := gx0 + 4 + float64(i)*(sw+sg)
		bc := x999GroupCol(col, i/4)
		c.RoundRect(x, bot-12, sw, 12, 2, bc, 0.3)
		c.Rect(x+sw/2-3, bot-8, 6, 2, bc, 0.5)
		lc, la := uint32(uFaint), 0.9
		if pat[i] == 'x' {
			lc, la = col, 0.6+0.4*lv
		}
		if i == run {
			lc, la = uText, 1
		}
		c.Circle(x+sw/2, bot-18, 2, lc, la)
	}

	c.Text(gx0+4, gy0+6, x999PieceNames[piece], gfx.Small, uText, gfx.Left|gfx.Mid)
	c.Text(gx1-4, gy0+6, fmt.Sprintf("%.2f S", T), gfx.Small, col, gfx.Right|gfx.Mid)
}
