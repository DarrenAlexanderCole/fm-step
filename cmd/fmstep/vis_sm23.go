package main

// 0.18.1 SM23's VOICE picture: the Pulsar-23 as an organism. The piece is a cell: a soft closed
// membrane whose lobes follow TUNE, whose wobble (kick, tom) or spikes (snare, hats, shaker,
// cymbal) follow PITCH / BODY / WARP, with echoes of itself outward as long as the DECAY. On a hit
// it breathes out and ripples; silent it sits still. A small ATTACK / DECAY envelope on the right,
// with the live level riding down it.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

func init() { instVoiceDraw[4] = drawSM23Sig }

// sm23Shape: the membrane's radius factor at angle th
func sm23Shape(th float64, lobes int, wob, spike, lv, t, seed float64) float64 {
	n := float64(lobes)
	r := 1 + wob*math.Sin(n*th+seed) + wob*0.4*math.Sin((n+2)*th-seed*1.7)
	if spike > 0 {
		s := math.Abs(math.Cos((2*n + 4) * th / 2))
		s *= s
		s *= s
		r += spike * 0.45 * s * s
	}
	if lv > 0.01 { // ripples while it sounds
		r += lv * 0.07 * math.Sin((n+1)*th+t*7)
	}
	return r
}

func drawSM23Sig(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	piece := drumPiece(X[3][3])
	lv, t := voiceLive.Level, voiceLive.T
	top, bot := gy0+16, gy1-4
	left, right := gx0+4, gx1-78.0 // the cell's room; the envelope sits right of it
	cx, cy := (left+right)/2, (top+bot)/2
	atk, dec := 0.0005*math.Pow(400, v[3]), 0.01*math.Pow(300, v[2])

	lobes := 3 + int(math.Round(v[0]*6))
	wob, spike := 0.05+0.2*v[1], 0.0
	switch piece {
	case 1: // SNARE: a few bristles
		wob, spike = 0.05+0.12*v[1], 0.15+0.35*v[1]
	case 2, 4, 5: // HAT, SHAKER, CYMBAL: spiky
		wob, spike = 0.04+0.06*v[1], 0.35+0.65*v[1]
	}
	seed := float64(piece) * 1.3
	ry := 17 * (1 + 0.25*lv)
	rx := ry * 1.75

	const N = 72
	clampXY := func(x, y float64) (float64, float64) {
		return math.Max(left, math.Min(right, x)), math.Max(top, math.Min(bot, y))
	}
	ring := func(sx, sy, ph float64, w float64, cl uint32, al float64) {
		xs, ys := make([]float64, N+1), make([]float64, N+1)
		for i := 0; i <= N; i++ {
			th := float64(i) / N * 2 * math.Pi
			r := sm23Shape(th, lobes, wob, spike, lv, t, seed+ph)
			xs[i], ys[i] = clampXY(cx+rx*sx*r*math.Cos(th), cy+ry*sy*r*math.Sin(th))
		}
		c.Polyline(xs, ys, w, cl, al)
	}

	// the echoes, as many and as far out as the DECAY; they push out on a hit
	ne := 1 + int(v[2]*3.99)
	sp := 0.16 + 0.14*v[2]
	drift := 0.0
	if lv > 0.01 {
		drift = math.Mod(t*1.6, 1) * lv
	}
	for k := ne; k >= 1; k-- {
		f := float64(k) + drift
		al := 0.5 * (1 - (f-1)/float64(ne+1)) * (0.6 + 0.5*lv)
		ring(1+sp*f, 1+sp*0.55*f, 0, 1, col, math.Max(0.05, al))
	}
	// the cytoplasm and the nucleus
	ring(0.66, 0.66, 2.1, 1, uDim, 0.35)
	ring(0.36, 0.36, 4.2, 1, uFaint, 0.6)
	ring(1, 1, 0, 2, col, 1)
	nr := 2.5 + 2*v[0] + 2*lv
	c.Circle(cx+rx*0.12*math.Cos(seed), cy+ry*0.12*math.Sin(seed), nr, col, 0.7+0.3*lv)

	// the envelope: ATTACK up, DECAY down, the level riding it
	ex0, ex1 := gx1-68, gx1-4
	ey0, ey1 := top+16, bot-2
	T := atk + dec*0.9
	xs, ys := make([]float64, 0, 66), make([]float64, 0, 66)
	dotX, dotY := -1.0, 0.0
	for i := 0; i <= 64; i++ {
		tt := float64(i) / 64 * T
		e := tt / atk
		if tt >= atk {
			e = math.Exp(-6.9 * (tt - atk) / dec)
		}
		e = math.Min(1, e)
		x, y := ex0+(ex1-ex0)*float64(i)/64, ey1-(ey1-ey0)*e
		xs, ys = append(xs, x), append(ys, y)
		if lv > 0.01 && dotX < 0 && tt > atk && e <= lv {
			dotX, dotY = x, y
		}
	}
	c.Line(ex0, ey1, ex1, ey1, 1, uFaint, 0.7)
	c.FillBetween(xs, ys, ey1, col, 0.18)
	c.Polyline(xs, ys, 1.5, col, 0.9)
	if dotX >= 0 {
		c.Circle(dotX, dotY, 2.5, uText, 1)
	}
	c.Text(ex0, top+6, "ATK", gfx.Small, uDim, gfx.Left|gfx.Mid)
	c.Text(ex1, top+6, msParam("", "", 0.0005, 0.2).show(v[3]), gfx.Small, uDim, gfx.Right|gfx.Mid)

	c.Text(gx0+4, gy0+6, drumPieceNames[piece], gfx.Small, uText, gfx.Left|gfx.Mid)
	c.Text(gx1-4, gy0+6, fmt.Sprintf("DECAY %s", msParam("", "", 0.01, 3).show(v[2])), gfx.Small, col, gfx.Right|gfx.Mid)
}
