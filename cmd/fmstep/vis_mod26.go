package main

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

// 0.18.1: MOD26's VOICE picture, a little 2600 patch: NOISE into the S&H, the S&H into the VCO's
// pitch and the VCF's cutoff, on drooping patch cables (brighter with S&H). Under it the S&H's
// staircase: the noise (faint) sampled at each tick of the CLOCK RATE and held, as tall as S&H.
// While the track sounds the staircase steps along at the clock and the VCF's meter follows it.

func init() { instVoiceDraw[5] = drawMod26Sig }

// mod26SigRnd: a repeatable random -1..1 for step i
func mod26SigRnd(i int) float64 {
	x := uint32(i)*2654435761 ^ 0x9E3779B9
	x ^= x >> 15
	x *= 0x85EBCA6B
	x ^= x >> 13
	x *= 0xC2B2AE35
	x ^= x >> 16
	return float64(x&0xFFFF)/32767.5 - 1
}

// mod26SigCable: a patch cable drooping from (x0, y0) to (x1, y1), jacks at both ends
func mod26SigCable(c *gfx.Canvas, x0, y0, x1, y1, sag float64, col uint32, al float64) {
	const n = 20
	var xs, ys [n + 1]float64
	mx, my := (x0+x1)/2, math.Max(y0, y1)+sag
	for i := 0; i <= n; i++ {
		t := float64(i) / n
		u := 1 - t
		xs[i] = u*u*x0 + 2*u*t*mx + t*t*x1
		ys[i] = u*u*y0 + 2*u*t*my + t*t*y1
	}
	c.Polyline(xs[:], ys[:], 2, col, al)
	for _, p := range [][2]float64{{x0, y0}, {x1, y1}} {
		c.Circle(p[0], p[1], 2.6, uBG, 1)
		c.Ring(p[0], p[1], 2.2, 1.2, col, math.Max(al, 0.6))
	}
}

func drawMod26Sig(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	top, bot := gy0+16, gy1-4
	lv, T := voiceLive.Level, voiceLive.T
	live := lv > 0.01
	if !live {
		lv, T = 0, 0
	}
	sh := v[2]
	rate := 0.3 * math.Pow(100, X[3][3])

	// the staircase, below the modules
	st0, st1 := top+31, bot-1
	smid := (st0 + st1) / 2
	h := (st1 - st0) / 2 * (0.4 + 0.6*sh)
	n := math.Max(3, math.Min(40, rate*2)) // two seconds of clock
	W := gx1 - gx0 - 8
	sw := W / n
	off := T * rate
	i0 := int(math.Floor(off))
	fr := off - float64(i0)
	const sub = 6
	var nx, ny, sx, sy []float64
	cur := 0.0
	for i := 0; i <= int(n)+1; i++ {
		x := gx0 + 4 + (float64(i)-fr)*sw
		for s := 0; s < sub; s++ { // the noise it samples, faint
			xx := x + sw*float64(s)/sub
			if xx >= gx0+4 && xx <= gx1-4 {
				nx = append(nx, xx)
				ny = append(ny, smid-h*mod26SigRnd((i0+i)*sub+s+7919)*0.9)
			}
		}
		val := mod26SigRnd((i0+i)*sub + 7919) // held: the noise at the tick
		xa, xb := math.Max(gx0+4, x), math.Min(gx1-4, x+sw)
		if xb <= xa {
			continue
		}
		y := smid - h*val*0.9
		sx = append(sx, xa, xb)
		sy = append(sy, y, y)
		if x >= gx0+4 {
			c.Circle(x, y, 1.6, uText, 0.4+0.5*sh)
		}
		if xb >= gx1-4 {
			cur = val
		}
	}
	c.Line(gx0+4, smid, gx1-4, smid, 1, uFaint, 0.4)
	c.Polyline(nx, ny, 1, uDim, 0.35)
	c.FillBetween(sx, sy, smid, col, 0.12+0.1*sh)
	c.Polyline(sx, sy, 2.5, col, 0.75+0.25*sh)

	// the modules and their cables
	by, bh := top+1, 14.0
	type box struct {
		x, w float64
		name string
	}
	bx := []box{{gx0 + 4, 40, "NOISE"}, {gx0 + 92, 34, "S&H"}, {gx0 + 182, 34, "VCO"}, {gx1 - 46, 42, "VCF"}}
	ca := 0.3 + 0.7*sh
	jy := by + bh/2
	mod26SigCable(c, bx[0].x+bx[0].w, jy, bx[1].x, jy, 7, uDim, 0.8)
	mod26SigCable(c, bx[1].x+bx[1].w, jy, bx[2].x, jy, 7, col, ca)
	mod26SigCable(c, bx[1].x+bx[1].w-6, by+bh, bx[3].x+8, by+bh, 13, gfx.Mix(col, uText, 0.5), ca)
	for _, b := range bx {
		c.RoundRect(b.x, by, b.w, bh, 3, uBG, 1)
		c.RoundRectLine(b.x, by, b.w, bh, 3, 1, uDim, 0.9)
		c.Text(b.x+b.w/2, by+bh/2, b.name, gfx.Small, uText, gfx.Center|gfx.Mid)
	}
	// the S&H's clock blinks with each step; the VCF's meter: CUTOFF moved by the held step
	if live && fr < 0.3 {
		c.Circle(bx[1].x+bx[1].w-4, by+3, 1.5, col, 1)
	}
	cut := math.Max(0, math.Min(1, v[0]+cur*sh*sh*0.3*lv))
	mx := bx[3].x + 3
	c.Line(mx, by+bh+4, mx+(bx[3].w-6), by+bh+4, 2, uFaint, 0.8)
	c.Line(mx, by+bh+4, mx+(bx[3].w-6)*cut, by+bh+4, 2, col, 1)

	c.Text(gx0+4, gy0+6, mod26CutoffP("").show(v[0]), gfx.Small, uText, gfx.Left|gfx.Mid)
	c.Text(gx1-4, gy0+6, fmt.Sprintf("S&H %s  ·  %.1f HZ", pct(sh), rate), gfx.Small, col, gfx.Right|gfx.Mid)
}
