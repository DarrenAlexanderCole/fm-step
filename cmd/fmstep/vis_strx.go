package main

// STRX's VOICE picture: the SYNTRX II's three faces. Left, the pin matrix: eight sources (rows: OSC 1, 2, 3,
// S&H, NOISE, RING, TRAPEZOID, FILTER) by six destinations (columns: the filter's input, the trapezoid's VCA
// (ENVELOPE SIGNAL), CH 1 out, OSC 1 and OSC 2 pitch, the filter's frequency). Every hole is drawn; the
// routes the knobs make are lit pins, as big and bright as their depth, their row and column traced. While
// notes play, signal pulses run along each lit route, from the source into its pin and down to the
// destination, each at its source's pace (OSC 3 at its RATE, the trapezoid at its cycle). Middle, the
// SCOPE: OSC 1 against OSC 2 as a Lissajous figure (OSC 2's TUNE and OCTAVE set its knots, OSC 1's SHAPE
// and OSC 2's spread its corners, the cross-mod frays it); while notes play it turns, faster with DRIFT,
// a beam riding it. Right, the trapezoid: ATTACK, ON, DECAY, OFF, looping (or ONE SHOT, once and down),
// its lamp travelling along it in time while notes play and glowing with the track's level.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

func init() { instVoiceDraw[23] = drawStrxSig }

// strxPins: the routes the knobs make, as matrix pins (row, column, gain 0..1)
func strxPins(v [4]float64, X [6][4]float64) [][3]float64 {
	var ps [][3]float64
	add := func(r, c int, g float64) {
		if g > 0.005 {
			ps = append(ps, [3]float64{float64(r), float64(c), math.Min(1, g)})
		}
	}
	add(0, 0, math.Max(X[0][1], X[0][2])) // OSC 1 > FILTER IN
	add(1, 0, math.Max(X[1][1], X[1][2])) // OSC 2 > FILTER IN
	add(1, 3, X[4][1])                    // OSC 2 > OSC 1
	add(2, 3, X[4][0])                    // OSC 3 > PITCH (both)
	add(2, 4, X[4][0])
	add(2, 5, X[5][1]) // OSC 3 > FILTER
	add(3, 3, X[4][2]) // S&H > PITCH (both)
	add(3, 4, X[4][2])
	add(4, 0, X[2][2]) // NOISE > FILTER IN
	add(5, 0, X[5][2]) // RING > FILTER IN
	add(6, 3, X[4][3]) // TRAP > PITCH (both)
	add(6, 4, X[4][3])
	add(6, 5, X[5][0])        // TRAP > FILTER
	add(7, 1, X[5][3])        // FILTER > ENVELOPE SIGNAL (the trapezoid's VCA)
	add(7, 2, 1-0.85*X[5][3]) // FILTER > CH 1 (the rest, straight out)
	return ps
}

func drawStrxSig(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	top, bot := gy0+16, gy1-4
	L, T := voiceLive.Level, voiceLive.T
	live := L > 0.01
	if !live {
		L, T = 0, 0
	}
	hz3 := strxRate(X[2][0])
	_, cyc := strxTrap(X[3], 0)
	one := strxOneShot(X[3][3])

	// ---- the pin matrix
	rows := []string{"O1", "O2", "O3", "SH", "NZ", "RM", "TR", "FL"}
	cols := []string{"IN", "EV", "CH", "P1", "P2", "FF"}
	x0 := gx0 + 30.0
	rx := func(cc int) float64 { return gx0 + 37 + float64(cc)*12 }
	ry := func(r int) float64 { return top + 3 + float64(r)*6.2 }
	yEnd := ry(7) + 4
	for r, nm := range rows { // the labels staggered in two columns (the rows are closer than a letter is tall)
		lx := gx0 + 1 + float64(r&1)*13
		c.Text(lx, ry(r), nm, gfx.Small, uDim, gfx.Left|gfx.Mid)
		c.Line(lx+11, ry(r), x0, ry(r), 1, uFaint, 0.5)
	}
	for cc, nm := range cols {
		c.Text(rx(cc), bot-4.5, nm, gfx.Small, uDim, gfx.Center|gfx.Mid)
	}
	pins := strxPins(v, X)
	lit := map[[2]int]float64{}
	for _, p := range pins {
		r, cc, g := int(p[0]), int(p[1]), p[2]
		lit[[2]int{r, cc}] = g
		c.Line(x0, ry(r), rx(cc), ry(r), 1, col, 0.1+0.2*g)    // the source's row, up to its pin
		c.Line(rx(cc), ry(r), rx(cc), yEnd, 1, col, 0.1+0.2*g) // and down to the destination
	}
	for r := range rows {
		for cc := range cols {
			x, y := rx(cc), ry(r)
			if g, ok := lit[[2]int{r, cc}]; ok {
				if live {
					c.Glow(x, y, 4+3*g, col, 0.25*L*g)
				}
				c.Circle(x, y, 1.3+1.2*g, col, 0.45+0.55*g)
			} else {
				c.Ring(x, y, 1.6, 0.8, uFaint, 0.9)
			}
		}
	}
	if live { // the pulses: from the source into its pin, then down to the destination
		for i, p := range pins {
			r, cc, g := int(p[0]), int(p[1]), p[2]
			sp := 0.9
			switch r {
			case 2, 3:
				sp = math.Max(0.25, math.Min(3, hz3))
			case 6:
				sp = math.Max(0.25, math.Min(3, 1/cyc))
			}
			lr, lc := rx(cc)-x0, yEnd-ry(r)
			s := math.Mod(T*sp+float64(i)*0.37, 1) * (lr + lc)
			var px, py float64
			if s < lr {
				px, py = x0+s, ry(r)
			} else {
				px, py = rx(cc), ry(r)+(s-lr)
			}
			c.Circle(px, py, 1.4, gfx.Mix(col, uText, 0.6), (0.4+0.6*g)*math.Min(1, 0.3+L))
		}
	}

	// ---- the SCOPE: OSC 1 (x) against OSC 2 (y)
	sx0, sx1 := gx0+108.0, gx0+172.0
	sy0, sy1 := top+1, bot-1
	scx, scy := (sx0+sx1)/2, (sy0+sy1)/2-2
	sr := math.Min(sx1-sx0, sy1-sy0)/2 - 6
	c.RoundRectLine(sx0, sy0, sx1-sx0, sy1-sy0, 4, 1, uFaint, 1)
	c.Line(sx0+3, scy, sx1-3, scy, 1, uFaint, 0.35)
	c.Line(scx, sy0+3, scx, sy1-3, 1, uFaint, 0.35)
	ratio := math.Pow(2, (strxTune(X[1][3])-12*float64(strxOct(X[0][3])))/12)
	fmD := 0.12 * X[4][1] * X[4][1] * 36 / 12 // the cross-mod, as a phase fray
	phi := 0.13
	if live {
		phi += T * (0.12 + 0.9*v[3])
	}
	sp2 := X[1][0]
	y2 := func(q float64) float64 { // OSC 2's saw, softened to six harmonics (a scope's view of it)
		s := 0.0
		for k := 1; k <= 6; k++ {
			s += math.Sin(2*math.Pi*float64(k)*q) / float64(k)
			if sp2 > 0.01 {
				s += 0.4 * sp2 * math.Sin(2*math.Pi*float64(k)*(q*1.002+0.3)) / float64(k)
			}
		}
		return -s * 0.55 / (1 + 0.4*sp2)
	}
	const np = 360
	span := 2.0
	var xs, ys [np + 1]float64
	for i := 0; i <= np; i++ {
		t := float64(i) / np * span
		yq := y2(t*ratio + phi)
		xv := strxSine(X[0][0], t+fmD*yq)
		xs[i] = scx + sr*0.95*xv
		ys[i] = scy - sr*0.95*math.Max(-1.1, math.Min(1.1, yq))
	}
	c.Polyline(xs[:], ys[:], 1.2, col, 0.55+0.35*math.Max(X[0][1], X[0][2]))
	if live {
		j := int(math.Mod(T*40, 1) * np)
		c.Glow(xs[j], ys[j], 5, col, 0.6*L)
		c.Circle(xs[j], ys[j], 1.6, uText, 0.9)
	}
	c.Text(sx1-4, sy1-4, fmt.Sprintf("1:%.2f", ratio), gfx.Small, uDim, gfx.Right|gfx.Mid)

	// ---- the trapezoid
	tx0, tx1 := gx0+182.0, gx1-2
	ty0, ty1 := top+6, bot-12
	tspan := cyc * 2
	if one {
		tspan = (cyc - strxOff(X[3][3])) * 1.3
	}
	tspan = math.Max(tspan, 0.05)
	var ex, ey []float64
	TW := tx1 - tx0
	for x := 0.0; x <= TW; x++ {
		e, _ := strxTrap(X[3], x/TW*tspan)
		ex = append(ex, tx0+x)
		ey = append(ey, ty1-(ty1-ty0)*e)
	}
	c.Line(tx0, ty1, tx1, ty1, 1, uFaint, 0.6)
	c.FillBetween(ex, ey, ty1, col, 0.12+0.15*X[5][3])
	c.Polyline(ex, ey, 2, col, 1)
	lampE := 0.0
	if live {
		t := math.Mod(T, tspan)
		e, _ := strxTrap(X[3], t)
		lampE = e
		lx, ly := tx0+t/tspan*TW, ty1-(ty1-ty0)*e
		c.Glow(lx, ly, 6, col, 0.7*L)
		c.Circle(lx, ly, 2, uText, 1)
	}
	// the lamp (the panel's LED): lit with the envelope
	c.Circle(tx0+4, top+1.5, 2, uFaint, 1)
	if lampE > 0.01 {
		c.Glow(tx0+4, top+1.5, 5, col, lampE*L)
		c.Circle(tx0+4, top+1.5, 2, col, 0.4+0.6*lampE)
	}
	tag := fmt.Sprintf("LOOP %s", strxTime(cyc))
	if one {
		tag = fmt.Sprintf("ONCE %s", strxTime(cyc-strxOff(X[3][3])))
	}
	c.Text(tx1-1, bot-4.5, tag, gfx.Small, uDim, gfx.Right|gfx.Mid)

	// ---- the readouts
	s := strxHz(strxLPF(v[0])) + "  ·  RES " + fmt.Sprintf("%.1f", v[1]*10)
	if v[2] > 0.002 {
		s += "  ·  HPF " + strxHz(strxHPF(v[2]))
	}
	c.Text(gx0+4, gy0+6, s, gfx.Small, uText, gfx.Left|gfx.Mid)
	np2 := 0
	for _, p := range pins {
		if !(p[0] == 7 && p[1] == 2) {
			np2++
		}
	}
	r := fmt.Sprintf("%d PINS", np2)
	if v[3] > 0.005 {
		r += fmt.Sprintf("  ·  DRIFT %d", int(v[3]*99+0.5))
	}
	c.Text(gx1-4, gy0+6, r, gfx.Small, col, gfx.Right|gfx.Mid)
}
