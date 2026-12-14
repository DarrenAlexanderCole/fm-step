package main

// 0.18.1 FARM's VOICE picture: Drum Farm's sixteen models as a field of 4 x 4 plots, the model's
// plot lit; the model large beside it with its hit (its envelope, filled with its wave or noise);
// its X / Y knobs as a dot on an XY pad, which ripples on a hit; the FX type as a tag.

import (
	"fmt"
	"math"
	"math/rand"

	"fmstep/internal/gfx"
)

func init() { instVoiceDraw[13] = drawFarmSig }

// farmMiniHit: one hit as drawFarmLive draws it, in the box x0..x1 around mid
func farmMiniHit(c *gfx.Canvas, col uint32, piece int, v [4]float64, L [4]float64, x0, x1, mid, amp, al float64) {
	T := farmMap(v[1], farmDecay[piece][0], farmDecay[piece][1])
	hold := L[2] * L[2] * math.Min(0.3, 0.5*T)
	span := T*0.8 + hold
	switch piece {
	case farmShaker:
		span = T * 2
	case farmClap:
		tail, _, spread := farmClapTimes(v[1])
		span = tail*0.6 + 0.0105*spread*float64(int(math.Round(L[0]*11)))
	}
	span = math.Min(3, math.Max(0.12, span))
	r := rand.New(rand.NewSource(int64(piece) + 1))
	n := int((x1 - x0) * 2)
	xs, ys, ey, el := make([]float64, 0, n+1), make([]float64, 0, n+1), make([]float64, 0, n+1), make([]float64, 0, n+1)
	ph := 0.0
	tonal := farmTonal(piece) && farmPitchAt(piece, v, L, span*0.5)*span < 40
	for i := 0; i <= n; i++ {
		t := float64(i) / float64(n) * span
		e := farmEnv(piece, v, L, t)
		var s float64
		if tonal {
			ph += farmPitchAt(piece, v, L, t) * span / float64(n)
			s = math.Sin(2 * math.Pi * ph)
		} else {
			s = r.Float64()*2 - 1
		}
		x := x0 + float64(i)/2
		xs = append(xs, x)
		ys = append(ys, mid-amp*e*s)
		ey = append(ey, mid-amp*e)
		el = append(el, mid+amp*e)
	}
	if !tonal && farmTonal(piece) {
		c.FillBand(xs, ey, el, col, 0.35*al)
	} else {
		c.Polyline(xs, ys, 1, col, 0.8*al)
	}
	c.Polyline(xs, ey, 1, uText, 0.5*al)
}

func drawFarmSig(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	piece := farmPiece(X[3][3])
	L := X[0]
	lv, tm := voiceLive.Level, voiceLive.T
	top, bot := gy0+16, gy1-4

	// the field: sixteen plots, furrowed; the model's lit
	const tw, th, tg = 16.0, 12.0, 3.0
	fx0, fy0 := gx0+4, top+1.5
	for i := 0; i < 16; i++ {
		x, y := fx0+float64(i%4)*(tw+tg), fy0+float64(i/4)*(th+tg)
		if i == piece {
			c.RoundRect(x-1, y-1, tw+2, th+2, 2, col, 0.55+0.45*lv)
			for k := 1; k <= 3; k++ {
				c.Line(x+2, y+float64(k)*3, x+tw-2, y+float64(k)*3, 1, uBG, 0.45)
			}
			continue
		}
		c.RoundRectLine(x, y, tw, th, 2, 1, uFaint, 0.9)
		for k := 1; k <= 3; k++ {
			c.Line(x+3, y+float64(k)*3, x+tw-3, y+float64(k)*3, 1, uFaint, 0.55)
		}
	}

	// the model, large: its knobs and its hit
	d := &farmParts[piece]
	bx0, bx1 := fx0+4*(tw+tg)+6, gx1-4-60-8
	c.RoundRect(bx0, top, bx1-bx0, bot-top, 3, col, 0.05+0.12*lv)
	c.RoundRectLine(bx0, top, bx1-bx0, bot-top, 3, 1, col, 0.7)
	xp, yp := d.osc[0].p[0], d.osc[0].p[1]
	c.Text(bx0+5, top+7, xp.label+" "+xp.show(L[0]), gfx.Small, uDim, gfx.Left|gfx.Mid)
	ys := yp.label + " " + yp.show(L[1])
	mid, amp := top+(bot-top)*0.6, (bot-top)*0.33
	if gfx.Small.Width(xp.label+" "+xp.show(L[0]))+gfx.Small.Width(ys)+12 > bx1-bx0-10 { // too long for one line
		c.Text(bx0+5, top+16, ys, gfx.Small, uDim, gfx.Left|gfx.Mid)
		mid, amp = top+(bot-top)*0.68, (bot-top)*0.26
	} else {
		c.Text(bx1-5, top+7, ys, gfx.Small, uDim, gfx.Right|gfx.Mid)
	}
	farmMiniHit(c, col, piece, v, L, bx0+5, bx1-5, mid, amp, 1)

	// the XY pad
	ps := bot - top - 2
	px0, py0 := gx1-4-ps, top+1
	c.Rect(px0, py0, ps, ps, uFaint, 0.15)
	c.RoundRectLine(px0, py0, ps, ps, 2, 1, uFaint, 1)
	for k := 1; k < 4; k++ {
		g := float64(k) * ps / 4
		c.Line(px0+g, py0+1, px0+g, py0+ps-1, 1, uFaint, 0.4)
		c.Line(px0+1, py0+g, px0+ps-1, py0+g, 1, uFaint, 0.4)
	}
	dx, dy := px0+3+(ps-6)*L[0], py0+ps-3-(ps-6)*L[1]
	c.Line(dx, py0+1, dx, py0+ps-1, 1, uDim, 0.6)
	c.Line(px0+1, dy, px0+ps-1, dy, 1, uDim, 0.6)
	if lv > 0.01 {
		p := math.Mod(tm*2, 1)
		rr := math.Min(3+12*p, math.Min(math.Min(dx-px0, px0+ps-dx), math.Min(dy-py0, py0+ps-dy)))
		if rr > 3 {
			c.Ring(dx, dy, rr, 1, col, lv*(1-p))
		}
	}
	c.Circle(dx, dy, 3+lv, col, 1)
	c.Text(px0+3, py0+ps-5, "X", gfx.Small, uDim, gfx.Left|gfx.Mid)
	c.Text(px0+ps-3, py0+5, "Y", gfx.Small, uDim, gfx.Right|gfx.Mid)

	// the readout: the model, its length, the FX as a tag
	w := c.Text(gx0+4, gy0+6, farmPieceNames[piece], gfx.Small, uText, gfx.Left|gfx.Mid)
	c.Text(gx0+4+w+8, gy0+6, fmt.Sprintf("%s  ·  %s", d.v[1].show(v[1]), d.v[0].show(v[0])), gfx.Small, uDim, gfx.Left|gfx.Mid)
	fx := max(0, min(7, int(math.Round(X[1][0]*7))))
	tag := "FX " + farmFxNames[fx]
	tgw := gfx.Small.Width(tag) + 8
	tx := gx1 - 4 - tgw
	if fx > 0 {
		c.RoundRect(tx, gy0+1, tgw, 10, 2, col, 1)
		c.Text(tx+tgw/2, gy0+6, tag, gfx.Small, uBG, gfx.Center|gfx.Mid)
	} else {
		c.RoundRectLine(tx, gy0+1, tgw, 10, 2, 1, uFaint, 1)
		c.Text(tx+tgw/2, gy0+6, tag, gfx.Small, uDim, gfx.Center|gfx.Mid)
	}
}
