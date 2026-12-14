package main

import (
	"math"

	"fmstep/internal/gfx"
)

// 0.18.1: 99OB's VOICE picture: its two oscillators layered (OSC 1 solid, OSC 2 lighter, the
// space between them shaded), each in its WAVE and PULSE WIDTH; X-MOD bends OSC 1, SYNC restarts
// OSC 2 as OSC 1 comes round, VINTAGE lets them wander apart a little. The OB filter TYPE sits in
// a small inset on the right. While the track sounds the waves scroll and the filter opens by MOD.

func init() { instVoiceDraw[1] = drawObSig }

func drawObSig(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	top, bot := gy0+16, gy1-4
	lv, T := voiceLive.Level, voiceLive.T
	live := lv > 0.01
	if !live {
		lv, T = 0, 0
	}
	const iw = 70.0
	ix0 := gx1 - 4 - iw
	wx0, wx1 := gx0+4, ix0-10
	mid := (top + bot) / 2
	amp := (bot-top)/2 - 3
	if live {
		amp *= 0.9 + 0.1*lv
	}

	pw := obPW(X[0][1])
	r2 := math.Pow(2, (tuneSemis(X[1][0], 24)+(X[2][0]-0.5)*0.5)/12)
	ow1, ow2 := obWave(X[0][0]), obWave(X[1][1])
	sync := X[1][3] >= 0.5
	xm := X[0][3] * X[0][3] * 24
	vin := X[2][1]
	a1, a2 := amp*0.78*math.Max(0.15, X[0][2]), amp*0.78*math.Max(0.15, X[1][2])

	const N = 230
	const cyc = 2.5
	dp := cyc / N
	var xs, y1, y2 [N + 1]float64
	var resets []float64
	p1, p2 := T*0.5, T*0.5*r2
	for i := 0; i <= N; i++ {
		x := wx0 + (wx1-wx0)*float64(i)/N
		u := float64(i) / N
		// VINTAGE: the two drift apart, a slow wander (moving only while notes play)
		d1 := vin * 0.05 * math.Sin(2*math.Pi*(u*0.7)+T*1.1)
		d2 := vin * 0.12 * math.Sin(2*math.Pi*(u*0.45+0.3)-T*0.8)
		xs[i] = x
		y1[i] = mid - a1*obSigClip(obWaveAt(ow1, p1+d1, pw))
		y2[i] = mid - a2*obSigClip(obWaveAt(ow2, p2+d2, pw))*(1+vin*0.06*math.Sin(T*2.3+u*5))
		// step: OSC 2 first (it drives X-MOD), then OSC 1 bent by OSC 2's saw
		f1 := 1.0
		if xm > 0.01 {
			f1 = math.Pow(2, xm*(2*(p2-math.Floor(p2))-1)*0.5/12)
		}
		np1 := p1 + dp*f1
		p2 += dp * r2
		if sync && math.Floor(np1) != math.Floor(p1) {
			p2 = (np1 - math.Floor(np1)) * r2
			resets = append(resets, x)
		}
		p1 = np1
	}
	for _, x := range resets {
		c.Line(x, top+2, x, bot-2, 1, uFaint, 0.7)
	}
	c.Line(wx0, mid, wx1, mid, 1, uFaint, 0.4)
	c.FillBand(xs[:], y1[:], y2[:], col, 0.13+0.07*lv)
	c.Polyline(xs[:], y2[:], 1.5, gfx.Mix(col, uText, 0.55), 0.6)
	c.Polyline(xs[:], y1[:], 2, col, 1)
	c.Text(wx0+1, top+4, "1", gfx.Small, col, gfx.Left|gfx.Mid)
	c.Text(wx0+9, top+4, "2", gfx.Small, uDim, gfx.Left|gfx.Mid)

	// the inset: the filter TYPE at FREQ (solid), where MOD takes it (faint)
	typ := obType(v[3])
	fc := thudCutoffHz(v[0])
	mod := v[2] * v[2] * 7
	c.RoundRect(ix0, top, iw, bot-top, 4, uBG, 0.9)
	c.RoundRectLine(ix0, top, iw, bot-top, 4, 1, uFaint, 0.9)
	itop, ibot := top+4, bot-12
	if mod > 0.05 {
		xs, ys := obSigResp(fc*math.Pow(2, mod), typ, v[1], ix0+4, ix0+iw-4, itop, ibot)
		c.Polyline(xs, ys, 1, col, 0.3)
	}
	xs2, ys2 := obSigResp(fc*math.Pow(2, mod*lv*0.6), typ, v[1], ix0+4, ix0+iw-4, itop, ibot)
	c.Polyline(xs2, ys2, 1.5, col, 1)
	c.Text(ix0+iw/2, bot-6, thudCutoffP("").show(v[0]), gfx.Small, uDim, gfx.Center|gfx.Mid)

	s := obWaveNames[ow1] + " + " + obWaveNames[ow2]
	if xm > 0.01 {
		s += "  ·  X-MOD"
	}
	if sync {
		s += "  ·  SYNC"
	}
	c.Text(gx0+4, gy0+6, s, gfx.Small, uText, gfx.Left|gfx.Mid)
	c.Text(gx1-4, gy0+6, obTypeNames[typ], gfx.Small, col, gfx.Right|gfx.Mid)
}

// obSigResp: obResponse squeezed into a small box (x0..x1, 20 Hz .. 20 kHz; +18 .. -42 dB top..bot)
func obSigResp(fc float64, typ int, res, x0, x1, top, bot float64) (xs, ys []float64) {
	kq := 2 - 1.8*math.Pow(res, 0.8)
	if typ == 1 {
		kq = 2 - 1.86*math.Pow(res, 0.7)
	}
	k4 := res * 3.7
	W := x1 - x0
	for x := 0.0; x <= W; x++ {
		w := 20 * math.Pow(1000, x/W) / fc
		var db float64
		if typ == 2 { // the 4-pole ladder
			re, im := 1.0, 0.0
			for i := 0; i < 4; i++ {
				re, im = re-im*w, im+re*w
			}
			re += k4
			db = 20 * math.Log10((1+0.55*k4)/math.Hypot(re, im))
		} else {
			var nr, ni float64
			switch typ {
			case 3:
				nr = -w * w
			case 4:
				ni = w * (0.9 + 0.7*kq)
			case 5:
				nr = 1 - w*w
			default:
				nr = 1
			}
			db = 20 * math.Log10(math.Hypot(nr, ni)/math.Hypot(1-w*w, kq*w)+1e-9)
		}
		db = math.Max(-42, math.Min(18, db))
		xs = append(xs, x0+x)
		ys = append(ys, top+(bot-top)*(18-db)/60)
	}
	return
}

// obSigClip: keep the narrow pulses (and SAW+PULSE) inside the picture
func obSigClip(y float64) float64 { return math.Max(-1.2, math.Min(1.2, y)) }
