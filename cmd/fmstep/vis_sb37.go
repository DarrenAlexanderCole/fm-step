package main

// 0.18.1 SB37's VOICE picture: the signal flow. OSC 1, OSC 2, SUB and NOISE as level meters into
// the mixer, the mixer into the ladder (its response inside, the SLOPE tagged in its corner), the
// output glowing with the MultiDrive, and the mixer FEEDBACK drawn as a loop from the output back to
// the mixer, as thick as FDBK is turned up. While notes play the meters breathe and the signal
// runs along the wires.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

func init() { instVoiceDraw[9] = drawSB37Sig }

func drawSB37Sig(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	top, bot := gy0+16, gy1-4
	L, T := voiceLive.Level, voiceLive.T
	live := L > 0.01
	ten := sb37Ten("", "")
	// the meters
	lv := []float64{X[0][2], X[1][2], X[3][0], X[3][1]}
	nm := []string{"1", "2", "SUB", "N"}
	mTop, mBot := top+4, bot-10
	mx := func(i int) float64 { return gx0 + 8 + float64(i)*17 }
	for i, l := range lv {
		l = math.Max(0, math.Min(1, l))
		x := mx(i)
		c.RoundRectLine(x, mTop, 9, mBot-mTop, 2, 1, uFaint, 1)
		h := (mBot - mTop - 2) * l
		if live {
			h *= 1 - 0.18*L*(0.5+0.5*math.Sin(T*9+float64(i)*1.9))
		}
		if h > 0.5 {
			c.RoundRect(x+1, mBot-1-h, 7, h, 1.5, col, 0.45+0.5*l)
		}
		c.Text(x+4.5, bot-3, nm[i], gfx.Small, uDim, gfx.Center|gfx.Mid)
	}
	c.Line(mx(0)-2, mBot-(mBot-mTop)*0.5, mx(3)+11, mBot-(mBot-mTop)*0.5, 1, uFaint, 0.7) // 5: past it they drive the filter
	// the mixer
	sx, sy := mx(3)+30.0, (top+bot)/2-4
	by := top + 1 // the bus over the meters, down into the mixer
	for i, l := range lv {
		c.Line(mx(i)+4.5, mTop-1, mx(i)+4.5, by, 1, uDim, 0.2+0.6*math.Min(1, l*1.6))
	}
	c.Line(mx(0)+4.5, by, sx, by, 1, uDim, 0.7)
	c.Line(sx, by, sx, sy-6, 1, uDim, 0.7)
	c.Ring(sx, sy, 6, 1.2, uText, 0.8)
	c.Line(sx-3, sy, sx+3, sy, 1, uText, 0.8)
	c.Line(sx, sy-3, sx, sy+3, 1, uText, 0.8)
	// the ladder
	fx0, fx1, fy0, fy1 := sx+22, sx+128, top+2, bot-16
	c.Line(sx+6, sy, fx0, sy, 1.5, uText, 0.7)
	c.RoundRect(fx0, fy0, fx1-fx0, fy1-fy0, 4, col, 0.08)
	c.RoundRectLine(fx0, fy0, fx1-fx0, fy1-fy0, 4, 1, col, 0.8)
	for r := 1; r <= 3; r++ { // the ladder's rungs
		y := fy0 + (fy1-fy0)*float64(r)/4
		c.Line(fx0+3, y, fx0+7, y, 1, uFaint, 1)
	}
	poles := sb37Step(X[4][0], 4) + 1
	k, fc := sb37K(v[1]), sb37CutoffHz(v[0])
	remap := func(xs, ys []float64) {
		for i := range xs {
			xs[i] = fx0 + 10 + (xs[i]-gx0-4)/(gx1-gx0-8)*(fx1-fx0-14)
		}
	}
	ct, cb := fy0+9, fy1-3
	if eg := sb37EgOct(v[2]); math.Abs(eg) > 0.05 {
		xs, ys := sb37Curve(fc*math.Pow(2, eg), k, poles, ct, cb)
		remap(xs, ys)
		c.Polyline(xs, ys, 1, col, 0.3)
	}
	xs, ys := sb37Curve(fc, k, poles, ct, cb)
	remap(xs, ys)
	c.Polyline(xs, ys, 1.6, col, 1)
	tag := sb37SlopeNames[poles-1]
	tw := gfx.Small.Width(tag) + 6
	c.RoundRect(fx1-tw-2, fy0+2, tw, 9, 2, col, 0.9)
	c.Text(fx1-2-tw/2, fy0+6.5, tag, gfx.Small, uBG, gfx.Center|gfx.Mid)
	c.Text(fx0+10, fy0+6.5, "LADDER", gfx.Small, uDim, gfx.Left|gfx.Mid)
	// the output and its drive
	ox := gx1 - 30
	c.Line(fx1, sy, ox-6, sy, 1.5, uText, 0.7)
	c.Line(ox-10, sy-3, ox-6, sy, 1.5, uText, 0.7)
	c.Line(ox-10, sy+3, ox-6, sy, 1.5, uText, 0.7)
	dr := math.Max(0, math.Min(1, v[3]))
	g := 0.25 + 0.75*dr
	if live {
		g *= 0.8 + 0.35*L
	}
	c.Glow(ox+6, sy, 9+13*dr, col, math.Min(1, 0.3+0.7*g))
	c.Circle(ox+6, sy, 3+3*dr, col, 0.6+0.4*dr)
	c.Text(ox+6, sy+19, "DRIVE", gfx.Small, uDim, gfx.Center|gfx.Mid)
	// the feedback: from after the ladder back into the mixer
	fb := math.Max(0, math.Min(1, X[3][2]))
	w, al := 0.8+3.2*fb, 0.2+0.75*fb
	fbc := uint32(uDim)
	if fb > 0.005 {
		fbc = col
	} else {
		al = 0.45
	}
	ly := bot - 2
	jx := fx1 + 10
	c.Line(jx, sy, jx, ly, w, fbc, al)
	c.Line(jx, ly, sx, ly, w, fbc, al)
	c.Line(sx, ly, sx, sy+7, w, fbc, al)
	c.Line(sx-3-w/2, sy+12+w/2, sx, sy+7, w*0.8, fbc, al) // the head, into the mixer
	c.Line(sx+3+w/2, sy+12+w/2, sx, sy+7, w*0.8, fbc, al)
	c.Text((sx+jx)/2, ly-5-w/2, "FDBK "+ten.show(fb), gfx.Small, fbc, gfx.Center|gfx.Mid)
	// the signal running along the wires while it sounds
	if live {
		path := [][4]float64{{sx + 6, sy, fx0, sy}, {fx1, sy, ox - 6, sy}}
		for j, p := range path {
			for n := 0; n < 2; n++ {
				f := math.Mod(T*1.3+float64(n)/2+float64(j)*0.25, 1)
				c.Circle(p[0]+(p[2]-p[0])*f, p[1]+(p[3]-p[1])*f, 1.5, uText, 0.5+0.5*L)
			}
		}
		if fb > 0.005 {
			f := math.Mod(T*0.9, 1)
			c.Circle(jx+(sx-jx)*f, ly, 1+w/2, col, 0.9)
		}
	}
	c.Text(gx0+4, gy0+6, sb37HzStr(fc)+"  ·  RES "+ten.show(v[1]), gfx.Small, uText, gfx.Left|gfx.Mid)
	c.Text(gx1-4, gy0+6, fmt.Sprintf("MULTIDRIVE %s", ten.show(v[3])), gfx.Small, col, gfx.Right|gfx.Mid)
}
