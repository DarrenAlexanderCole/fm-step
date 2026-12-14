package main

// 0.18.1 HEXD's VOICE picture: the HexDrums' ten pieces as a honeycomb. The piece's hex is
// filled and pulses with the track's level, its DECAY a ring around it; beside it a scope of the
// hit on a dot grid and the piece's fourth knob (mostly DRIVE) as a segmented meter.

import (
	"fmt"
	"math"
	"math/rand"

	"fmstep/internal/gfx"
)

var hexdHexNames = []string{"BD1", "BD2", "MCH", "SNR", "CLP", "RIM", "CH", "OH", "CR", "RD"}

func init() { instVoiceDraw[12] = drawHexdSig }

// hexdHex: a pointy-top hexagon's corners around (x, y), circumradius r (closed: 7 points)
func hexdHex(x, y, r float64) (xs, ys []float64) {
	xs, ys = make([]float64, 7), make([]float64, 7)
	for i := 0; i <= 6; i++ {
		a := (float64(i)*60 - 90) * math.Pi / 180
		xs[i], ys[i] = x+r*math.Cos(a), y+r*math.Sin(a)
	}
	return
}

func drawHexdSig(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	piece := hexdPiece(X[3][3])
	lv, tm := voiceLive.Level, voiceLive.T
	top, bot := gy0+16, gy1-4
	const r, rr = 13.0, 16.0 // the hexes; the DECAY ring, in the gaps between them
	hw := math.Sqrt(3)*r + 7
	cy0 := top + 17.5
	cx0 := gx0 + 4 + rr + 1
	at := func(i int) (float64, float64) {
		row := i / 5
		return cx0 + float64(row)*hw/2 + float64(i%5)*hw, cy0 + float64(row)*25
	}
	for i := range hexdHexNames {
		if i == piece {
			continue
		}
		x, y := at(i)
		xs, ys := hexdHex(x, y, r-1)
		c.Polyline(xs, ys, 1, uFaint, 0.9)
		c.Text(x, y, hexdHexNames[i], gfx.Small, uDim, gfx.Center|gfx.Mid)
	}
	// the piece: filled, pulsing; the DECAY as a ring
	x, y := at(piece)
	c.Ring(x, y, rr, 1, uFaint, 0.6)
	c.Arc(x, y, rr, 2, -90, -90+math.Max(4, 360*v[2]), col, 1)
	if lv > 0.01 {
		p := math.Mod(tm*2.5, 1)
		xs, ys := hexdHex(x, y, (r-1)*(1+0.2*p))
		c.Polyline(xs, ys, 1, col, lv*(1-p))
	}
	xs, ys := hexdHex(x, y, (r-1)*(1+0.1*lv))
	c.Poly(xs, ys, col, 0.3+0.6*lv)
	c.Polyline(xs, ys, 2, col, 1)
	tc := uint32(uText)
	if lv > 0.5 {
		tc = uBG
	}
	c.Text(x, y, hexdHexNames[piece], gfx.Small, tc, gfx.Center|gfx.Mid)

	// the scope: the hit on a dot grid
	sx0, sx1 := cx0+4.5*hw+rr+10, gx1-4
	sy0, sy1 := top+1, bot-12
	for gxp := sx0; gxp <= sx1+0.5; gxp += (sx1 - sx0) / 10 {
		for gyp := sy0; gyp <= sy1+0.5; gyp += (sy1 - sy0) / 4 {
			c.Blend(int(gxp), int(gyp), uDim, 0.6)
		}
	}
	mid, amp := (sy0+sy1)/2, (sy1-sy0)/2*0.95
	T0, f := hexdHit(piece, v, X)
	T := math.Min(3, math.Max(0.25, T0*0.8))
	rn := rand.New(rand.NewSource(int64(piece) + 12))
	n := int((sx1 - sx0) * 2)
	ws, ys2, es := make([]float64, 0, n+1), make([]float64, 0, n+1), make([]float64, 0, n+1)
	ph, dt := 0.0, T/float64(n)
	for i := 0; i <= n; i++ {
		s, e := f(float64(i)*dt, rn.Float64()*2-1, &ph, dt)
		ws = append(ws, sx0+float64(i)/2)
		ys2 = append(ys2, mid-amp*math.Max(-1, math.Min(1, s)))
		es = append(es, mid-amp*math.Min(1, e))
	}
	c.Polyline(ws, ys2, 1, col, 0.65+0.35*lv)
	c.Polyline(ws, es, 1, uText, 0.45)

	// the fourth knob (DRIVE, the snare's TONE, the rim's RESONANCE): a segmented meter
	d := &hexdParts[piece]
	lw := c.Text(sx0, bot-4, d.v[3].label, gfx.Small, uDim, gfx.Left|gfx.Mid)
	mx0 := sx0 + lw + 6
	segw := (sx1 - mx0) / 12
	lit := int(math.Round(v[3] * 12))
	for k := 0; k < 12; k++ {
		cl, al := uint32(uFaint), 0.7
		if k < lit {
			cl, al = col, 0.9
		}
		c.Rect(mx0+float64(k)*segw, bot-7, segw-1.5, 6, cl, al)
	}

	c.Text(gx0+4, gy0+6, hexdPieceNames[piece], gfx.Small, uText, gfx.Left|gfx.Mid)
	c.Text(gx1-4, gy0+6, fmt.Sprintf("%s %s", d.v[2].label, d.v[2].show(v[2])), gfx.Small, col, gfx.Right|gfx.Mid)
}
