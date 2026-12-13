package main

// SB37 (kind 9): after the Moog Subsequent 37 (Instruments/Subsequent_37_Manual_0.pdf), one voice of it:
// two continuously variable oscillators, sub, pink noise, mixer feedback, the ladder at 6-24 dB with
// MultiDrive, a filter EG (the AMP page is its amp EG), glide. The engine: dsp/inst_sb37.h.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

var (
	sb37OctNames   = []string{"16'", "8'", "4'", "2'"}
	sb37SlopeNames = []string{"6 DB", "12 DB", "18 DB", "24 DB"}
	sb37GlideNames = []string{"LCR", "LCT", "EXP", "LCR LEGATO", "LCT LEGATO", "EXP LEGATO"}
	sb37WaveNames  = []string{"TRI", "SAW", "SQUARE", "PULSE"}
)

func sb37Step(v float64, n int) int {
	return max(0, min(n-1, int(math.Round(math.Max(0, math.Min(1, v))*float64(n-1)))))
}

// sb37Ten: a knob as the panel numbers it, 0-10
func sb37Ten(key, label string) param {
	return param{key: key, label: label, max: 1, show: func(v float64) string { return fmt.Sprintf("%.1f", v*10) }}
}

func sb37CutoffHz(v float64) float64 { return 20 * math.Pow(1000, v) }

func sb37HzStr(hz float64) string {
	if hz < 1000 {
		return fmt.Sprintf("%d HZ", int(hz+0.5))
	}
	return fmt.Sprintf("%.1f KHZ", hz/1000)
}

// sb37EgOct: EG AMOUNT in octaves (the engine's: +/- 8, finer near the middle)
func sb37EgOct(v float64) float64 { e := (v - 0.5) * 2; return 8 * e * math.Sqrt(math.Abs(e)) }

// sb37K: RESONANCE as the ladder's feedback (7 on the knob: 4, where it sings)
func sb37K(v float64) float64 { return math.Min(5.2, 4*v/0.7) }

// sb37WaveName: where WAVE is: TRI, SAW, SQUARE, a pulse's width, or the two it's between
func sb37WaveName(v float64) string {
	s := math.Max(0, math.Min(1, v)) * 3
	i := int(s)
	if i >= 3 {
		return "PULSE 8%"
	}
	f := s - float64(i)
	switch {
	case i == 2 && f > 0.05:
		return fmt.Sprintf("PULSE %d%%", int(50-42*f+0.5))
	case f < 0.06:
		return sb37WaveNames[i]
	case f > 0.94:
		return sb37WaveNames[i+1]
	}
	return sb37WaveNames[i] + ">" + sb37WaveNames[i+1]
}

// sb37WaveAt: the wave at phase p, as the engine shapes it (OscShape's last three quarters)
func sb37WaveAt(v, p float64) float64 { return shapeAt(0.25+0.75*math.Max(0, math.Min(1, v)), p) }

func sb37GlideT(v float64) float64 { return 0.002 * math.Pow(2500, v) }

var (
	sb37Cutoff = param{key: "v1", label: "CUTOFF", max: 1, show: func(v float64) string { return sb37HzStr(sb37CutoffHz(v)) }}
	sb37Eg     = param{key: "v3", label: "EG AMOUNT", max: 1, show: func(v float64) string {
		o := sb37EgOct(v)
		if math.Abs(o) < 0.05 {
			return "0"
		}
		return fmt.Sprintf("%+.1f OCT", o)
	}}
	sb37Freq = param{key: "x20", label: "FREQUENCY", max: 1, show: func(v float64) string {
		st := (v - 0.5) * 14
		if math.Abs(st-math.Round(st)) < 0.04 {
			if math.Round(st) == 0 {
				return "0 ST"
			}
			return fmt.Sprintf("%+d ST", int(math.Round(st)))
		}
		return fmt.Sprintf("%+.2f", st)
	}}
	sb37Beat = param{key: "x21", label: "BEAT FREQ", max: 1, show: func(v float64) string {
		hz := (v - 0.5) * 7
		if math.Abs(hz) < 0.05 {
			return "0 HZ"
		}
		return fmt.Sprintf("%+.1f HZ", hz)
	}}
	sb37Glide = param{key: "x22", label: "GLIDE", max: 1, show: func(v float64) string {
		if v <= 0.01 {
			return "OFF"
		}
		return msParam("", "", 0.002, 5).show(v)
	}}
	sb37Track = param{key: "x41", label: "KB TRACK", max: 1, show: func(v float64) string { return fmt.Sprintf("%.1f:1", v*2) }}
	sb37Vel   = param{key: "x42", label: "VEL AMT", max: 1, show: func(v float64) string { return fmt.Sprintf("%d%%", int(v*100+0.5)) }}
	sb37OnOff = []string{"OFF", "ON"}
)

var sb37Def = instDef{name: "SB37", style: "SUBSEQUENT 37 · 2 OSC + SUB, LADDER, FEEDBACK", col: 0xB48CFF, // after the Moog Subsequent 37 (Instruments/)
	v:    [4]param{sb37Cutoff, sb37Ten("v2", "RESONANCE"), sb37Eg, sb37Ten("v4", "MULTIDRIVE")},
	vAlt: 2,
	osc: []oscLayer{
		{"OSC 1", [3]param{stepParam("o1", "OCTAVE", 4, sb37OctNames), {key: "o2", label: "WAVE", max: 1, show: sb37WaveName}, sb37Ten("o3", "LEVEL")}, ptr(stepParam("o4", "KB RESET", 2, sb37OnOff)), 2},
		{"OSC 2", [3]param{stepParam("x10", "OCTAVE", 4, sb37OctNames), {key: "x11", label: "WAVE", max: 1, show: sb37WaveName}, sb37Ten("x12", "LEVEL")}, ptr(stepParam("x13", "HARD SYNC", 2, sb37OnOff)), 2},
		{"TUNE", [3]param{sb37Freq, sb37Beat, sb37Glide}, ptr(stepParam("x23", "GLIDE TYPE", 6, sb37GlideNames)), 2},
		{"MIXER", [3]param{sb37Ten("x30", "SUB OSC"), sb37Ten("x31", "NOISE"), sb37Ten("x32", "FDBK")}, nil, 2},
		{"FILTER", [3]param{stepParam("x40", "SLOPE", 4, sb37SlopeNames), sb37Track, sb37Vel}, nil, 2},
		{"FILT EG", [3]param{msParam("x50", "ATTACK", 0.001, 10), msParam("x51", "DECAY", 0.001, 10), sb37Ten("x52", "SUSTAIN")}, ptr(msParam("x53", "RELEASE", 0.001, 10)), 2},
	},
	vHint: "SHIFT + K3  MULTIDRIVE  ·  RES PAST 7 SINGS",
	oHint: "SHIFT + K3  KB RESET / SYNC / GLIDE TYPE / RELEASE",
}

// sb37Curve: the ladder's response tapped after poles stages (feedback from the fourth), 20 Hz .. 20 kHz
// across the graph, +18 .. -42 dB from top to bot.
func sb37Curve(fc, k float64, poles int, top, bot float64) (xs, ys []float64) {
	W := gx1 - gx0 - 8
	for x := 0.0; x <= W; x++ {
		w := 20 * math.Pow(1000, x/W) / fc
		re, im := 1.0, 0.0 // (1 + jw)^4 + k
		pr, pi := 1.0, 0.0 // (1 + jw)^(4 - poles): what the tap hasn't been through
		for i := 0; i < 4; i++ {
			re, im = re-im*w, im+re*w
			if i < 4-poles {
				pr, pi = pr-pi*w, pi+pr*w
			}
		}
		re += k
		tg := 1.0
		if poles < 4 {
			tg = 1 + 0.12*k
		}
		db := 20 * math.Log10((1+0.5*k)*tg*math.Hypot(pr, pi)/math.Hypot(re, im))
		db = math.Max(-42, math.Min(18, db))
		xs = append(xs, gx0+4+x)
		ys = append(ys, top+(bot-top)*(18-db)/60)
	}
	return
}

// drawSB37Live: the filter in its SLOPE, where CUTOFF sits (solid), where the EG takes it (faint);
// the mixer's five levels bottom left, a line at 5 (past it they drive the filter).
func drawSB37Live(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	top, bot := gy0+16, gy1-4
	poles := sb37Step(X[4][0], 4) + 1
	k := sb37K(v[1])
	fc := sb37CutoffHz(v[0])
	if eg := sb37EgOct(v[2]); math.Abs(eg) > 0.05 {
		xs, ys := sb37Curve(fc*math.Pow(2, eg), k, poles, top, bot)
		c.Polyline(xs, ys, 1, col, 0.3)
	}
	xs, ys := sb37Curve(fc, k, poles, top, bot)
	c.Polyline(xs, ys, 2, col, 1)
	c.Line(gx0+4, top+(bot-top)*18/60, gx1-4, top+(bot-top)*18/60, 1, uFaint, 0.5) // 0 dB
	// the mixer
	lv := []float64{X[0][2], X[3][0], X[1][2], X[3][1], X[3][2]}
	nm := []string{"1", "S", "2", "N", "F"}
	h := 22.0
	for i, l := range lv {
		x := gx0 + 6 + float64(i)*9
		c.Rect(x, bot-h*l, 5, h*l, col, 0.35+0.5*l)
		c.Text(x+2.5, bot-h-6, nm[i], gfx.Small, uDim, gfx.Center|gfx.Mid)
	}
	c.Line(gx0+4, bot-h*0.5, gx0+6+5*9, bot-h*0.5, 1, uFaint, 0.8)
	c.Text(gx0+4, gy0+6, sb37HzStr(fc)+"  ·  RES "+sb37Ten("", "").show(v[1]), gfx.Small, uText, gfx.Left|gfx.Mid)
	s := sb37SlopeNames[poles-1]
	if v[3] > 0.005 {
		s += "  ·  DRIVE " + sb37Ten("", "").show(v[3])
	}
	c.Text(gx1-4, gy0+6, s, gfx.Small, col, gfx.Right|gfx.Mid)
}

// drawSB37Osc: each layer's picture under the tabs
func drawSB37Osc(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64, sel int, info func(string)) {
	top, bot := gy0+18, gy1-2
	mid, amp := (top+bot)/2, (bot-top)/2
	W := gx1 - gx0 - 8
	wave := func(f func(p float64) float64, cycles, a, w float64, cc uint32, al float64) {
		var xs, ys []float64
		for x := 0.0; x <= W; x++ {
			xs = append(xs, gx0+4+x)
			ys = append(ys, mid-amp*a*f(x/W*cycles))
		}
		c.Polyline(xs, ys, w, cc, al)
	}
	oct := func(x float64) float64 { return []float64{-12, 0, 12, 24}[sb37Step(x, 4)] }
	r2 := math.Pow(2, (oct(X[1][0])-oct(X[0][0])+(X[2][0]-0.5)*14)/12) // OSC 2 against OSC 1
	w1 := func(p float64) float64 { return sb37WaveAt(X[0][1], p) }
	w2 := func(p float64) float64 { return sb37WaveAt(X[1][1], p*r2) }
	sync := X[1][3] >= 0.5
	if sync {
		w2 = func(p float64) float64 { return sb37WaveAt(X[1][1], (p-math.Floor(p))*r2) }
	}
	lv := func(l float64) float64 { return 0.85 * math.Max(0.08, math.Min(1, l*1.6)) }
	switch sel {
	case 0: // OSC 1 and its sub (faint), at their levels
		if X[3][0] > 0.005 {
			wave(func(p float64) float64 { return shapeAt(0.75, p/2) }, 3, lv(X[3][0]), 1, col, 0.3)
		}
		wave(w1, 3, lv(X[0][2]), 2, col, 1)
		s := sb37OctNames[sb37Step(X[0][0], 4)] + "  ·  " + sb37WaveName(X[0][1])
		if X[0][3] >= 0.5 {
			s += "  ·  KB RESET"
		}
		info(s)
	case 1: // OSC 2; with HARD SYNC it starts again each time OSC 1 comes round (faint)
		if sync {
			wave(w1, 3, 0.6, 1, col, 0.25)
		}
		wave(w2, 3, lv(X[1][2]), 2, col, 1)
		s := sb37OctNames[sb37Step(X[1][0], 4)] + "  ·  " + sb37WaveName(X[1][1])
		if sync {
			s = "SYNC  ·  " + s
		}
		info(s)
	case 2: // TUNE: the two together, OSC 2 off by FREQUENCY; the glide
		wave(w1, 3, 0.7, 1, col, 0.35)
		wave(w2, 3, 0.85, 2, col, 1)
		s := sb37Freq.show(X[2][0])
		if b := sb37Beat.show(X[2][1]); b != "0 HZ" {
			s += "  ·  BEAT " + b
		}
		if X[2][2] > 0.01 {
			s += "  ·  GLIDE " + sb37Glide.show(X[2][2]) + " " + sb37GlideNames[sb37Step(X[2][3], 6)]
		}
		info(s)
	case 3: // MIXER: the five into the filter, summed and pushed (past 5 they drive it), FDBK's grit
		fb := X[3][2]
		mix := func(p float64) float64 {
			x := sb37WaveAt(X[0][1], p)*X[0][2] + shapeAt(0.75, p/2)*X[3][0] + sb37WaveAt(X[1][1], p*r2)*X[1][2]
			x += fb * 0.6 * math.Sin(2*math.Pi*p*7.3) * math.Abs(x)
			return math.Tanh(x * 1.2)
		}
		wave(mix, 2, 0.85, 2, col, 1)
		n := int(60 * X[3][1])
		for i := 0; i < n; i++ {
			fx := math.Mod(float64(i)*0.6180339887, 1)
			fy := math.Mod(float64(i)*0.7548776662, 1)
			c.Circle(gx0+4+fx*W, mid+(fy*2-1)*amp*0.8, 1, uText, 0.5)
		}
		s := "SUB " + sb37Ten("", "").show(X[3][0]) + "  ·  NOISE " + sb37Ten("", "").show(X[3][1])
		if fb > 0.005 {
			s += "  ·  FDBK " + sb37Ten("", "").show(fb)
		}
		if X[0][2] > 0.5 || X[1][2] > 0.5 || X[3][0] > 0.5 || X[3][1] > 0.5 {
			s += "  ·  DRIVEN"
		}
		info(s)
	case 4: // FILTER: the slope at CUTOFF, and an octave up the keys (KB TRACK, faint)
		poles := sb37Step(X[4][0], 4) + 1
		k, fc := sb37K(v[1]), sb37CutoffHz(v[0])
		if X[4][1] > 0.01 {
			xs, ys := sb37Curve(fc*math.Pow(2, 2*X[4][1]), k, poles, top, bot)
			c.Polyline(xs, ys, 1, col, 0.3)
		}
		xs, ys := sb37Curve(fc, k, poles, top, bot)
		c.Polyline(xs, ys, 2, col, 1)
		info(sb37SlopeNames[poles-1] + "  ·  KB " + sb37Track.show(X[4][1]) + "  ·  VEL " + sb37Vel.show(X[4][2]))
	default: // FILT EG
		E := X[5]
		t := func(x float64) float64 { return 0.001 * math.Pow(10000, x) }
		T := drawADSR(c, col, t(E[0]), t(E[1]), E[2], t(E[3]), top, bot)
		info(fmt.Sprintf("%.2f S  ·  EG %s", T, sb37Eg.show(v[2])))
	}
}

func init() {
	instVoiceDraw[9] = drawSB37Live
	instOscDraw[9] = drawSB37Osc
}
