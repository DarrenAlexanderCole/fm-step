package main

// 0.18.1 IMPAC's VOICE picture: the DrumBrute Impact's ten drums as its pads, 5 x 2. The piece's
// pad is lit, with its own hit inside (its envelope filled with its wave: the kick's falling
// pitch, the FM drum's, noise for the rest) and flashes with the track's level; the COLOR switch
// is a lit tag.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

var impacPadNames = []string{"KICK", "SN1", "SN2", "TOM H", "TOM L", "CYM", "COW", "CH", "OH", "FM"}

func init() { instVoiceDraw[10] = drawImpacSig }

// impacMiniHit: the piece's hit, small, in the box x0..x1 around mid
func impacMiniHit(c *gfx.Canvas, col uint32, piece int, v [4]float64, L [4]float64, x0, x1, mid, amp, al float64) {
	dec, env, wave := impacHit(piece, v, L)
	T := math.Min(3, math.Max(0.2, dec*0.85))
	W := x1 - x0
	n := int(W * 2)
	xs, ys, ey := make([]float64, 0, n+1), make([]float64, 0, n+1), make([]float64, 0, n+1)
	dist := v[3]
	for i := 0; i <= n; i++ {
		t := float64(i) / float64(n) * T
		e := env(t)
		s := wave(t, T/float64(n))
		if dist > 0.01 {
			g := 1 + 30*dist*dist
			s = math.Tanh(s*e*g) / math.Tanh(g) / math.Max(1e-6, e)
		}
		x := x0 + float64(i)/2
		xs = append(xs, x)
		ys = append(ys, mid-amp*e*math.Max(-1, math.Min(1, s)))
		ey = append(ey, mid-amp*e)
	}
	c.Polyline(xs, ys, 1, col, 0.85*al)
	c.Polyline(xs, ey, 1, uText, 0.55*al)
}

func drawImpacSig(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	piece := impacPiece(X[3][3])
	lv := voiceLive.Level
	top, bot := gy0+18, gy1-6 // 2 px inside: room for the flash
	const gap = 4.0
	pw := (gx1 - gx0 - 12 - 4*gap) / 5
	ph := (bot - top - gap) / 2
	for i := range impacPadNames {
		x := gx0 + 6 + float64(i%5)*(pw+gap)
		y := top + float64(i/5)*(ph+gap)
		if i != piece {
			c.RoundRect(x, y, pw, ph, 3, uFaint, 0.18)
			c.RoundRectLine(x, y, pw, ph, 3, 1, uFaint, 0.8)
			c.Text(x+5, y+7, impacPadNames[i], gfx.Small, uDim, gfx.Left|gfx.Mid)
			continue
		}
		if lv > 0.01 { // the pad flashes with the level
			c.RoundRectLine(x-2, y-2, pw+4, ph+4, 4, 1, col, 0.7*lv)
		}
		c.RoundRect(x, y, pw, ph, 3, col, 0.14+0.4*lv)
		c.RoundRectLine(x, y, pw, ph, 3, 1.5, col, 1)
		c.Text(x+5, y+7, impacPadNames[i], gfx.Small, uText, gfx.Left|gfx.Mid)
		if v[2] >= 0.5 && impacColorNames[piece] != "" {
			c.Circle(x+pw-6, y+7, 2, col, 1) // the Color LED
		}
		impacMiniHit(c, col, piece, v, X[0], x+4, x+pw-4, y+ph*0.68, ph*0.25, 1)
	}

	dr := impacDecay[piece]
	dec := dr[0] * math.Pow(dr[1]/dr[0], v[1])
	w := c.Text(gx0+4, gy0+6, impacPieceNames[piece], gfx.Small, uText, gfx.Left|gfx.Mid)
	s := fmt.Sprintf("%.2f S", dec)
	if v[3] > 0.01 {
		s += "  ·  DIST " + pct(v[3])
	}
	c.Text(gx0+4+w+8, gy0+6, s, gfx.Small, uDim, gfx.Left|gfx.Mid)

	// the COLOR switch, a lit tag
	tag := "COLOR OFF"
	on := v[2] >= 0.5 && impacColorNames[piece] != ""
	switch {
	case impacColorNames[piece] == "":
		tag = "NO COLOR"
	case on:
		tag = "COLOR " + impacColorNames[piece]
	}
	tw := gfx.Small.Width(tag) + 8
	tx, ty := gx1-4-tw, gy0+1.0
	if on {
		c.RoundRect(tx, ty, tw, 10, 2, col, 1)
		c.Text(tx+tw/2, gy0+6, tag, gfx.Small, uBG, gfx.Center|gfx.Mid)
	} else {
		c.RoundRectLine(tx, ty, tw, 10, 2, 1, uFaint, 1)
		c.Text(tx+tw/2, gy0+6, tag, gfx.Small, uDim, gfx.Center|gfx.Mid)
	}
}
