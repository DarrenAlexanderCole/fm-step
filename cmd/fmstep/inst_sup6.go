package main

// SUP6 (kind 19): after the UDO Super 6 (Instruments/66e4297ca75f0eb7e730884b_UDO_Super6_Manual.pdf), one voice
// of it: two DDS oscillators with exponential cross mod, sync (which turns the cross mod round), X-FADE, a
// sub, the super oscillator (DDS 1 and six sisters), LFO 1 on PW / SWM, a 12 dB HPF into the 4-pole
// low-pass with its three DRIVE settings, ENV 1 with LOOP (the AMP page is ENV 2). The engine:
// dsp/inst_sup6.h. Its binaural stereo is left out: FM-STEP's voices are mono.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

var (
	sup6Wave1Names = []string{"SINE", "SAW", "SQUARE", "TRI", "NOISE", "ALT"}
	sup6Wave2Names = []string{"SINE", "SAW", "SQUARE", "TRI", "NOISE", "PULSE"}
	sup6Range1     = []string{"64'", "32'", "16'", "8'", "4'", "2'"}
	sup6Range2     = []string{"SUB", "32'", "16'", "8'", "4'", "2'"}
	sup6SuperNames = []string{"OFF", "1/2", "ON"}
	sup6AltNames   = []string{"VOX A", "VOX O", "RESO", "ORGAN", "GLASS", "SYNC", "DIGI 1", "DIGI 2"}
	sup6ModeNames  = []string{"NORM", "SYNC", "X-FADE"}
	sup6LfoNames   = []string{"TRI", "SQUARE", "RANDOM", "SAW", "HF", "HF TRK"}
	sup6HpfNames   = []string{"OFF", "FIX 150", "FIX 300", "FIX 500", "TRK"}
	sup6TrkNames   = []string{"OFF", "1/2", "ON"}
	sup6DrvNames   = []string{"OFF", "1", "2"}
	sup6EnvNames   = []string{"NORM", "INV", "LOOP"}
	// the ALT waves: places in WAVY's tables (as kSup6Alt in the engine)
	sup6Alt = [8][2]int{{2, 0}, {2, 24}, {1, 16}, {3, 31}, {4, 20}, {5, 20}, {7, 5}, {7, 26}}
)

func sup6Step(v float64, n int) int {
	return max(0, min(n-1, int(math.Round(math.Max(0, math.Min(1, v))*float64(n-1)))))
}

func sup6CutoffHz(v float64) float64 { return 20 * math.Pow(1000, v) }
func sup6EnvOct(v float64) float64   { return 9 * v * math.Sqrt(v) }
func sup6K(v float64) float64        { return 4.25 * v }
func sup6Comp(v [4]float64) float64  { return []float64{0, 0.75, 0.4}[sup6Step(v[3], 3)] }
func sup6PW(v float64) float64       { return 0.5 - 0.45*math.Max(0, math.Min(1, v)) }

func sup6HzStr(hz float64) string {
	if hz < 1000 {
		return fmt.Sprintf("%d HZ", int(hz+0.5))
	}
	return fmt.Sprintf("%.1f KHZ", hz/1000)
}

func sup6Pct(key, label string) param {
	return param{key: key, label: label, max: 1, show: func(v float64) string { return fmt.Sprintf("%d%%", int(v*100+0.5)) }}
}

// sup6LfoStr: LFO 1's rate as the engine sets it (HF TRK: semitones from the key)
func sup6LfoStr(rate float64, wave int) string {
	switch {
	case wave < 4:
		return fmt.Sprintf("%.2f HZ", 0.05*math.Pow(400, rate))
	case wave == 4:
		return sup6HzStr(20 * math.Pow(1000, rate))
	}
	st := tuneSemis(rate, 36)
	if math.Abs(st-math.Round(st)) < 0.03 {
		return fmt.Sprintf("KEY %+d ST", int(math.Round(st)))
	}
	return fmt.Sprintf("KEY %+.1f ST", st)
}

// sup6Wave1: DDS 1's wave at phase p (the ALT waves from WAVY's tables)
func sup6Wave1(w, alt int, p float64) float64 {
	p -= math.Floor(p)
	switch w {
	case 0:
		return shapeAt(0, p)
	case 1:
		return shapeAt(0.5, p)
	case 2:
		return shapeAt(0.75, p)
	case 3:
		return shapeAt(0.25, p)
	case 4:
		return math.Sin(p*7919.3)*0.6 + math.Sin(p*104.729*31)*0.4 // noise, drawn
	}
	a := sup6Alt[alt]
	return wavyAt(a[0], float64(a[1])/31, p)
}

// sup6Wave2: DDS 2's wave at phase p (PULSE at width pw)
func sup6Wave2(w int, p, pw float64) float64 {
	p -= math.Floor(p)
	if w == 5 {
		if p < pw {
			return 1 - (2*pw - 1)
		}
		return -1 - (2*pw - 1)
	}
	return sup6Wave1(w, 0, p)
}

var (
	sup6Freq = param{key: "v1", label: "FREQ", max: 1, show: func(v float64) string { return sup6HzStr(sup6CutoffHz(v)) }}
	sup6Env  = param{key: "v3", label: "ENV", max: 1, show: func(v float64) string {
		if v < 0.005 {
			return "0"
		}
		return fmt.Sprintf("%.1f OCT", sup6EnvOct(v))
	}}
	sup6Tune = param{key: "x12", label: "TUNE", max: 1, show: func(v float64) string {
		st := tuneSemis(v, 10)
		if math.Abs(st-math.Round(st)) < 0.02 {
			if math.Round(st) == 0 {
				return "0 ST"
			}
			return fmt.Sprintf("%+d ST", int(math.Round(st)))
		}
		return fmt.Sprintf("%+.2f", st)
	}}
	sup6Mix = param{key: "x20", label: "MIX", max: 1, show: func(v float64) string {
		switch {
		case v < 0.01:
			return "DDS 1"
		case v > 0.99:
			return "DDS 2"
		case math.Abs(v-0.5) < 0.01:
			return "50/50"
		}
		return fmt.Sprintf("%d/%d", int((1-v)*100+0.5), int(v*100+0.5))
	}}
	sup6Xmod = param{key: "x21", label: "CROSS MOD", max: 1, show: func(v float64) string {
		if v < 0.005 {
			return "OFF"
		}
		return fmt.Sprintf("%.1f OCT", 4*v*v)
	}}
	sup6PitchEnv = param{key: "x22", label: "PITCH ENV", max: 1, show: func(v float64) string {
		if v < 0.005 {
			return "OFF"
		}
		return fmt.Sprintf("%.1f ST", 48*v*v)
	}}
	sup6PwP = param{key: "x30", label: "PW/DETUNE", max: 1, show: func(v float64) string {
		return fmt.Sprintf("%d%%", int(sup6PW(v)*100+0.5))
	}}
	sup6Rate   = param{key: "x32", label: "LFO RATE", max: 1, show: func(v float64) string { return sup6LfoStr(v, 0) }} // (HF: the picture says)
	sup6Dds2Fm = param{key: "x42", label: "DDS 2", max: 1, show: func(v float64) string {
		if v < 0.005 {
			return "OFF"
		}
		return fmt.Sprintf("%.1f OCT", 4*v*v)
	}}
)

var sup6Def = instDef{name: "SUP6", style: "SUPER 6 · 2 DDS, CROSS MOD, SUPER OSC, HPF + LPF", col: 0x60D0FF, // after the UDO Super 6 (Instruments/)
	v:    [4]param{sup6Freq, sup6Pct("v2", "RES"), sup6Env, stepParam("v4", "DRIVE", 3, sup6DrvNames)},
	vAlt: 2,
	osc: []oscLayer{
		{"DDS 1", [3]param{stepParam("o1", "WAVE", 6, sup6Wave1Names), stepParam("o2", "RANGE", 6, sup6Range1), stepParam("o3", "SUPER", 3, sup6SuperNames)}, ptr(stepParam("o4", "ALT WAVE", 8, sup6AltNames)), 2},
		{"DDS 2", [3]param{stepParam("x10", "WAVE", 6, sup6Wave2Names), stepParam("x11", "RANGE", 6, sup6Range2), sup6Tune}, ptr(stepParam("x13", "MODE", 3, sup6ModeNames)), 2},
		{"X-MOD", [3]param{sup6Mix, sup6Xmod, sup6PitchEnv}, ptr(sup6Pct("x23", "DRIFT")), 2},
		{"PW/SWM", [3]param{sup6PwP, sup6Pct("x31", "PWM/SWM"), sup6Rate}, ptr(stepParam("x33", "LFO WAVE", 6, sup6LfoNames)), 2},
		{"VCF", [3]param{stepParam("x40", "HPF", 5, sup6HpfNames), stepParam("x41", "KEYTRACK", 3, sup6TrkNames), sup6Dds2Fm}, ptr(stepParam("x43", "DYNAMICS", 3, sup6TrkNames)), 2},
		{"ENV 1", [3]param{msParam("x50", "ATTACK", 0.001, 10), msParam("x51", "DECAY", 0.001, 10), sup6Pct("x52", "SUSTAIN")}, ptr(stepParam("x53", "MODE", 3, sup6EnvNames)), 2},
	},
	vHint: "SHIFT + K3  DRIVE  ·  RES AT THE TOP SINGS",
	oHint: "SHIFT + K3  ALT / MODE / DRIFT / LFO / DYN / ENV",
}

// sup6Curve: the HPF (12 dB: OFF, a fixed corner, or an octave under; hpf as the switch) into the 4-pole
// at fc (feedback k, comp of the input round it), 20 Hz .. 20 kHz across, +18 .. -42 dB top to bot
func sup6Curve(fc, k, comp float64, hpf int, top, bot float64) (xs, ys []float64) {
	W := gx1 - gx0 - 8
	hp := []float64{0, 150, 300, 500, fc * 0.5}[hpf]
	for x := 0.0; x <= W; x++ {
		f := 20 * math.Pow(1000, x/W)
		w := f / fc
		re, im := 1.0, 0.0
		for i := 0; i < 4; i++ {
			re, im = re-im*w, im+re*w
		}
		re += k
		db := 20 * math.Log10((1+comp*k)/math.Hypot(re, im))
		if hp > 0 {
			r := f / hp // a 2-pole Butterworth high-pass
			db += 20 * math.Log10(r*r/math.Sqrt(math.Pow(1-r*r, 2)+2*r*r))
		}
		db = math.Max(-42, math.Min(18, db))
		xs = append(xs, gx0+4+x)
		ys = append(ys, top+(bot-top)*(18-db)/60)
	}
	return
}

// drawSUP6Live: the HPF into the low-pass where FREQ sits (solid), where ENV 1 takes it (faint)
func drawSUP6Live(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	top, bot := gy0+16, gy1-4
	k, comp := sup6K(v[1]), sup6Comp(v)
	hpf := sup6Step(X[4][0], 5)
	fc := sup6CutoffHz(v[0])
	if eo := sup6EnvOct(v[2]); eo > 0.05 {
		if sup6Step(X[5][3], 3) == 1 {
			eo = -eo
		}
		xs, ys := sup6Curve(fc*math.Pow(2, eo), k, comp, hpf, top, bot)
		c.Polyline(xs, ys, 1, col, 0.3)
	}
	xs, ys := sup6Curve(fc, k, comp, hpf, top, bot)
	c.Polyline(xs, ys, 2, col, 1)
	c.Line(gx0+4, top+(bot-top)*18/60, gx1-4, top+(bot-top)*18/60, 1, uFaint, 0.5) // 0 dB
	c.Text(gx0+4, gy0+6, sup6HzStr(fc)+"  ·  RES "+sup6Pct("", "").show(v[1]), gfx.Small, uText, gfx.Left|gfx.Mid)
	s := "DRIVE " + sup6DrvNames[sup6Step(v[3], 3)]
	if hpf > 0 {
		s = "HPF " + sup6HpfNames[hpf] + "  ·  " + s
	}
	c.Text(gx1-4, gy0+6, s, gfx.Small, col, gfx.Right|gfx.Mid)
}

// sup6XmodAt: DDS 1 cross-modulated by DDS 2 (or, with SYNC, DDS 2 restarted by DDS 1 and modulated by it),
// cyc cycles of DDS 1, n points: the engine's phase sums, with its pitch kept on the key
func sup6XmodAt(X [6][4]float64, cyc float64, n int) []float64 {
	w1, alt := sup6Step(X[0][0], 6), sup6Step(X[0][3], 8)
	w2, r2, mode := sup6Step(X[1][0], 6), sup6Step(X[1][1], 6), sup6Step(X[1][3], 3)
	dep := 4 * X[2][1] * X[2][1]
	pw := sup6PW(X[3][0])
	oct := func(r int) float64 { return float64(r-3) * 12 }
	ratio := math.Pow(2, (oct(r2)+tuneSemis(X[1][2], 10)-oct(sup6Step(X[0][1], 6)))/12)
	sub := r2 == 0
	if sub {
		ratio = 0.5
	}
	if w2 == 4 {
		w2 = 0
	}
	mod := func(p float64) float64 {
		if sub {
			if math.Mod(p, 1) < 0.5 {
				return 1
			}
			return -1
		}
		return sup6Wave2(w2, p, pw)
	}
	out := make([]float64, n)
	dt := cyc / float64(n)
	if mode == 1 && !sub { // SYNC
		p1, p2 := 0.0, 0.0
		for i := range out {
			y1 := sup6Wave1(w1, alt, p1)
			out[i] = sup6Wave2(w2, p2, pw)
			p1 += dt
			p2 += dt * ratio * math.Pow(2, dep*y1)
			if p1 >= 1 {
				p1 -= 1
				p2 = 0
			}
		}
		return out
	}
	mean := 0.0 // the mean of 2^(d y) over DDS 2's wave
	for i := 0; i < 256; i++ {
		mean += math.Pow(2, dep*mod(float64(i)/256))
	}
	mean /= 256
	p1, p2 := 0.0, 0.0
	for i := range out {
		out[i] = sup6Wave1(w1, alt, p1)
		p1 += dt * math.Pow(2, dep*mod(p2)) / mean
		p2 += dt * ratio
	}
	return out
}

// drawSUP6Osc: each layer's picture under the tabs
func drawSUP6Osc(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64, sel int, info func(string)) {
	top, bot := gy0+18, gy1-2
	mid, amp := (top+bot)/2, (bot-top)/2
	W := gx1 - gx0 - 8
	wave := func(f func(p float64) float64, cycles, a, w float64, cc uint32, al float64) {
		var xs, ys []float64
		for x := 0.0; x <= W; x++ {
			xs = append(xs, gx0+4+x)
			ys = append(ys, mid-amp*a*math.Max(-1.2, math.Min(1.2, f(x/W*cycles))))
		}
		c.Polyline(xs, ys, w, cc, al)
	}
	pts := func(ys []float64, a, w float64, cc uint32, al float64) {
		var xs, yy []float64
		for i, y := range ys {
			xs = append(xs, gx0+4+W*float64(i)/float64(len(ys)-1))
			yy = append(yy, mid-amp*a*math.Max(-1.2, math.Min(1.2, y)))
		}
		c.Polyline(xs, yy, w, cc, al)
	}
	w1, alt, sup := sup6Step(X[0][0], 6), sup6Step(X[0][3], 8), sup6Step(X[0][2], 3)
	w2, r2, mode := sup6Step(X[1][0], 6), sup6Step(X[1][1], 6), sup6Step(X[1][3], 3)
	pw := sup6PW(X[3][0])
	switch sel {
	case 0: // DDS 1, and with SUPER its sisters (faint), spread by DETUNE
		if sup > 0 && w1 != 4 {
			sp := X[3][0] * X[3][0] * []float64{0, 0.5, 1}[sup]
			for _, o := range []float64{-1, -0.62, -0.27, 0.25, 0.6, 1} {
				r := math.Pow(2, o*sp/12*6) // the spread, exaggerated to be seen
				wave(func(p float64) float64 { return sup6Wave1(w1, alt, p*r) }, 3, 0.7, 1, col, 0.22)
			}
		}
		wave(func(p float64) float64 { return sup6Wave1(w1, alt, p) }, 3, 0.85, 2, col, 1)
		s := sup6Range1[sup6Step(X[0][1], 6)] + "  ·  " + sup6Wave1Names[w1]
		if w1 == 5 {
			s += " " + sup6AltNames[alt]
		}
		if sup > 0 {
			s += "  ·  SUPER " + sup6SuperNames[sup]
		}
		info(s)
	case 1: // DDS 2 (or the sub an octave under DDS 1), synced to DDS 1 (faint)
		if r2 == 0 {
			wave(func(p float64) float64 { return sup6Wave1(w1, alt, p) }, 3, 0.6, 1, col, 0.25)
			wave(func(p float64) float64 { return shapeAt(0.75, p/2) }, 3, 0.85, 2, col, 1)
			info("SUB OSC  ·  A SQUARE AN OCTAVE UNDER DDS 1")
			return
		}
		ratio := math.Pow(2, (float64(r2-sup6Step(X[0][1], 6))*12+tuneSemis(X[1][2], 10))/12)
		f := func(p float64) float64 { return sup6Wave2(w2, p*ratio, pw) }
		if mode == 1 {
			wave(func(p float64) float64 { return sup6Wave1(w1, alt, p) }, 3, 0.6, 1, col, 0.25)
			f = func(p float64) float64 { return sup6Wave2(w2, (p-math.Floor(p))*ratio, pw) }
		}
		wave(f, 3, 0.85, 2, col, 1)
		info(sup6ModeNames[mode] + "  ·  " + sup6Range2[r2] + "  ·  " + sup6Wave2Names[w2] + "  ·  " + sup6Tune.show(X[1][2]))
	case 2: // X-MOD: the two together, cross-modulated; MIX as two bars
		pts(sup6XmodAt(X, 3, int(W)), 0.85, 2, col, 1)
		m := X[2][0]
		ga, gb := math.Min(1, 2*(1-m)), math.Min(1, 2*m)
		if mode == 2 {
			ga, gb = 1, 1
		}
		h := 22.0
		for i, l := range []float64{ga, gb} {
			x := gx0 + 6 + float64(i)*9
			c.Rect(x, bot-h*l, 5, h*l, col, 0.35+0.5*l)
			c.Text(x+2.5, bot-h-6, []string{"1", "2"}[i], gfx.Small, uDim, gfx.Center|gfx.Mid)
		}
		s := "XMOD " + sup6Xmod.show(X[2][1])
		if mode == 1 {
			s = "SYNC  ·  DDS 1 > DDS 2 " + sup6Xmod.show(X[2][1])
		}
		if mode == 2 {
			s += "  ·  SPLIT " + []string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}[int(24+72*m+0.5)%12] + fmt.Sprint(int(24+72*m+0.5)/12-1)
		}
		if X[2][3] > 0.005 {
			s += "  ·  DRIFT " + sup6Pct("", "").show(X[2][3])
		}
		info(s)
	case 3: // PW/SWM: DDS 2's pulse at its width, LFO 1's wave (faint), its swing on the width
		lw := sup6Step(X[3][3], 6)
		lfo := func(p float64) float64 {
			p -= math.Floor(p)
			switch lw {
			case 0:
				return shapeAt(0.25, p)
			case 1:
				if p < 0.5 {
					return 1
				}
				return 0
			case 2:
				return math.Sin(math.Floor(p*1)*12.9898+float64(int(p*4))*78.233) * 0.9
			case 3:
				return p
			}
			return math.Sin(2 * math.Pi * p)
		}
		wave(lfo, 2, 0.5, 1, col, 0.3)
		lo, hi := sup6PW(math.Min(1, X[3][0]+X[3][1])), pw
		if X[3][1] > 0.005 && lw != 1 && lw != 3 {
			lo, hi = sup6PW(math.Min(1, X[3][0]+X[3][1])), sup6PW(math.Max(0, X[3][0]-X[3][1]))
		}
		if X[3][1] > 0.005 {
			wave(func(p float64) float64 { return sup6Wave2(5, p, lo) }, 3, 0.85, 1, col, 0.35)
		}
		wave(func(p float64) float64 { return sup6Wave2(5, p, hi) }, 3, 0.85, 2, col, 1)
		s := "PW " + sup6PwP.show(X[3][0]) + "  ·  LFO " + sup6LfoNames[lw] + " " + sup6LfoStr(X[3][2], lw)
		info(s)
	case 4: // VCF: the HPF and the low-pass; an octave up the keys (KEYTRACK, faint)
		hpf, kt := sup6Step(X[4][0], 5), sup6Step(X[4][1], 3)
		k, comp, fc := sup6K(v[1]), sup6Comp(v), sup6CutoffHz(v[0])
		if kt > 0 {
			xs, ys := sup6Curve(fc*math.Pow(2, 0.5*float64(kt)), k, comp, hpf, top, bot)
			c.Polyline(xs, ys, 1, col, 0.3)
		}
		xs, ys := sup6Curve(fc, k, comp, hpf, top, bot)
		c.Polyline(xs, ys, 2, col, 1)
		s := "HPF " + sup6HpfNames[hpf] + "  ·  KEY " + sup6TrkNames[kt]
		if X[4][2] > 0.005 {
			s += "  ·  DDS 2 " + sup6Dds2Fm.show(X[4][2])
		}
		info(s)
	default: // ENV 1: an ADSR (its release the AMP page's), or LOOP: attack and decay over and over
		E := X[5]
		t := func(x float64) float64 { return 0.001 * math.Pow(10000, x) }
		em := sup6Step(E[3], 3)
		if em == 2 {
			atk, dec, sus := t(E[0]), t(E[1]), E[2]
			per := atk + dec
			T := math.Max(per*3, 0.05)
			var xs, ys []float64
			for x := 0.0; x <= W; x++ {
				tt := math.Mod(x/W*T, per)
				e := sus + (1-sus)*tt/atk
				if tt >= atk {
					e = sus + (1-sus)*math.Exp(-4.6*(tt-atk)/dec)
				}
				xs = append(xs, gx0+4+x)
				ys = append(ys, bot-(bot-top-6)*e)
			}
			c.Polyline(xs, ys, 2, col, 1)
			info(fmt.Sprintf("LOOP  ·  %.1f HZ  ·  ENV %s", 1/per, sup6Env.show(v[2])))
			return
		}
		T := drawADSR(c, col, t(E[0]), t(E[1]), E[2], 0.3, top, bot)
		info(fmt.Sprintf("%s  ·  %.2f S  ·  ENV %s", sup6EnvNames[em], T, sup6Env.show(v[2])))
	}
}

func init() {
	instVoiceDraw[19] = drawSUP6Live
	instOscDraw[19] = drawSUP6Osc
}
