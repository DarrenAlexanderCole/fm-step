package main

// 0.9.40: tracks 1-8 are eight instruments (engines 24-31, dsp/instruments.h).
// Page 1 INSTRUMENT picks one; page 2 is that instrument's own VOICE page and
// page 3 its OSCILLATOR page (their knobs and pictures change with it); page 4
// is the LFO. A CLASSIC sound (a Plaits engine, the sounds before 0.9.40)
// shows its old SOUND knobs on page 2 and its MODEL on page 3.

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"time"

	"fmstep/internal/gfx"
	"fmstep/internal/seq"
	"fmstep/internal/sound"
)

// 0.9.41: an instrument's OSCILLATOR page has one layer per oscillator /
// operator / part. The middle screen button steps through them; K1-K3 (and
// one SHIFT knob) shape the layer showing.
type oscLayer struct {
	name string
	p    [3]param
	alt  *param // on SHIFT + K(altK)
	altK int
}

type instDef struct {
	name, style string
	col         uint32
	v           [4]param // VOICE: K1-K3, and v[3] on SHIFT + K(vAlt)
	vAlt        int
	osc         []oscLayer
	vHint       string
	oHint       string
}

func stepParam(key, label string, n int, names []string) param {
	return param{key: key, label: label, max: 1, steps: n, show: func(v float64) string {
		i := int(math.Round(v * float64(n-1)))
		if i < 0 {
			i = 0
		}
		if i >= len(names) {
			i = len(names) - 1
		}
		return names[i]
	}}
}

func msParam(key, label string, lo, hi float64) param {
	return param{key: key, label: label, max: 1, show: func(v float64) string {
		ms := lo * math.Pow(hi/lo, v) * 1000
		if ms >= 1000 {
			return fmt.Sprintf("%.1f S", ms/1000)
		}
		return fmt.Sprintf("%d MS", int(ms+0.5))
	}}
}

func centsParam(key, label string, max float64) param {
	return param{key: key, label: label, max: 1, show: func(v float64) string { return fmt.Sprintf("%d C", int(v*max+0.5)) }}
}

// ---- 0.9.41 smooth oscillator knobs (they match dsp/instruments.h)

var shapeNames = []string{"SINE", "TRI", "SAW", "SQUARE", "PULSE"}

// shapeName: where SHAPE is: a wave's name, or the two it is between.
func shapeName(v float64) string {
	s := math.Max(0, math.Min(1, v)) * 4
	i := int(s)
	if i >= 4 {
		return "PULSE 8%"
	}
	f := s - float64(i)
	switch {
	case i == 3 && f > 0.04:
		return fmt.Sprintf("PULSE %d%%", int(50-42*f+0.5))
	case f < 0.06:
		return shapeNames[i]
	case f > 0.94:
		return shapeNames[i+1]
	}
	return shapeNames[i] + ">" + shapeNames[i+1]
}

// shapeAt: the SHAPE knob's wave at phase ph (0..1), as the engine plays it.
func shapeAt(v, ph float64) float64 {
	ph -= math.Floor(ph)
	sine := func() float64 { return math.Sin(2 * math.Pi * ph) }
	tri := func() float64 { q := math.Mod(ph+0.25, 1); return 1 - 4*math.Abs(q-0.5) }
	saw := func() float64 { return 2*math.Mod(ph+0.5, 1) - 1 }
	pulse := func(pw float64) float64 {
		if ph < pw {
			return 1 - (2*pw - 1)
		}
		return -1 - (2*pw - 1)
	}
	s := math.Max(0, math.Min(1, v)) * 4
	switch {
	case s < 1:
		return sine() + (tri()-sine())*s
	case s < 2:
		return tri() + (saw()-tri())*(s-1)
	case s < 3:
		return saw() + (pulse(0.5)-saw())*(s-2)
	}
	return pulse(0.5 - 0.42*(s-3))
}

func tuneSemis(x, rng float64) float64 {
	st := (x - 0.5) * 2 * rng
	r := math.Round(st)
	f := st - r
	return r + 4*f*f*f
}

func shapeP(key string) param { return param{key: key, label: "SHAPE", max: 1, show: shapeName} }
func tuneP(key string) param {
	return param{key: key, label: "TUNE", max: 1, show: func(v float64) string {
		st := tuneSemis(v, 24)
		if math.Abs(st-math.Round(st)) < 0.02 {
			if math.Round(st) == 0 {
				return "0 ST"
			}
			return fmt.Sprintf("%+d ST", int(math.Round(st)))
		}
		return fmt.Sprintf("%+.2f", st)
	}}
}
func fineP(key string, cents float64) param {
	return param{key: key, label: "FINE", max: 1, show: func(v float64) string { return fmt.Sprintf("%+d C", int(math.Round((v-0.5)*2*cents))) }}
}

func fmRatio(x float64) float64 {
	r := 0.5 * math.Pow(2, math.Max(0, math.Min(1, x))*5)
	h := math.Round(r*2) / 2
	f := (r - h) / 0.5
	return math.Max(0.25, h+0.5*4*f*f*f)
}

func ratioP(key string) param {
	return param{key: key, label: "RATIO", max: 1, show: func(v float64) string {
		r := fmRatio(v)
		if math.Abs(r-math.Round(r*2)/2) < 0.005 {
			return fmt.Sprintf("%g", math.Round(r*2)/2)
		}
		return fmt.Sprintf("%.2f", r)
	}}
}

func opDecayP(key string) param {
	return param{key: key, label: "DECAY", max: 1, show: func(v float64) string {
		if v > 0.97 {
			return "HELD"
		}
		return msParam("", "", 0.03, 3).show(v)
	}}
}

var granWaveNames = []string{"SINE", "TRI", "SAW", "SQUARE", "PULSE", "VOWEL", "ORGAN", "GLASS"}

func granSourceP(key string) param {
	return param{key: key, label: "SHAPE", max: 1, show: func(v float64) string {
		s := math.Max(0, math.Min(1, v)) * 7
		i := min(6, int(s))
		f := s - float64(i)
		switch {
		case f < 0.08:
			return granWaveNames[i]
		case f > 0.92:
			return granWaveNames[i+1]
		}
		return granWaveNames[i] + ">" + granWaveNames[i+1]
	}}
}

func oscs3(names ...string) []oscLayer {
	var ls []oscLayer
	for i, n := range names {
		k := func(j int) string { return sound.LayerKey(i, j) }
		ls = append(ls, oscLayer{n, [3]param{shapeP(k(0)), tuneP(k(1)), cont(k(2), "LEVEL")}, ptr(fineP(k(3), 30)), 2})
	}
	return ls
}

// ---- 0.14.0 MOD26's knobs (they match dsp/instruments.h)

func mod26CutoffHz(v float64) float64 { return 10 * math.Pow(1000, v) }

func mod26CutoffP(key string) param {
	return param{key: key, label: "CUTOFF", max: 1, show: func(v float64) string {
		if hz := mod26CutoffHz(v); hz < 1000 {
			return fmt.Sprintf("%d HZ", int(hz+0.5))
		} else {
			return fmt.Sprintf("%.1f KHZ", hz/1000)
		}
	}}
}

// ---- 0.14.0 THUD's knobs (they match dsp/instruments.h)

func thudWaveP(key, label string) param {
	return param{key: key, label: label, max: 1, show: func(v float64) string {
		switch {
		case v < 0.04:
			return "SAW"
		case v > 0.96:
			return "SQUARE"
		}
		return fmt.Sprintf("SAW>SQ %d%%", int(v*100+0.5))
	}}
}

// thudWaveAt: WAVE at phase p, as the engine plays it (a falling saw, so it sums with the square)
func thudWaveAt(w, p float64) float64 {
	p -= math.Floor(p)
	sq := 1.0
	if p >= 0.5 {
		sq = -1
	}
	return (1 - 2*p) + (sq-(1-2*p))*w
}

func thudCutoffHz(v float64) float64 { return 20 * math.Pow(1000, v) }

func thudCutoffP(key string) param {
	return param{key: key, label: "CUTOFF", max: 1, show: func(v float64) string {
		if hz := thudCutoffHz(v); hz < 1000 {
			return fmt.Sprintf("%d HZ", int(hz+0.5))
		} else {
			return fmt.Sprintf("%.1f KHZ", hz/1000)
		}
	}}
}

// thudEgOct: EG AMOUNT in octaves, +/- 8 (fine near the middle)
func thudEgOct(v float64) float64 { b := (v - 0.5) * 2; return b * math.Abs(b) * 8 }

func thudEgP(key string) param {
	return param{key: key, label: "EG AMOUNT", max: 1, show: func(v float64) string {
		o := thudEgOct(v)
		if math.Abs(o) < 0.05 {
			return "OFF"
		}
		return fmt.Sprintf("%+.1f OCT", o)
	}}
}

func thudFreqP(key string) param {
	return param{key: key, label: "VCO 2 FREQ", max: 1, show: func(v float64) string {
		st := tuneSemis(v, 12)
		if math.Abs(st-math.Round(st)) < 0.02 {
			switch r := int(math.Round(st)); r {
			case 0:
				return "UNISON"
			case -12, 12:
				return fmt.Sprintf("%+d OCT", r/12)
			default:
				return fmt.Sprintf("%+d ST", r)
			}
		}
		return fmt.Sprintf("%+.2f", st)
	}}
}

func thudGlideP(key string) param {
	return param{key: key, label: "GLIDE", max: 1, show: func(v float64) string {
		if v < 0.01 {
			return "OFF"
		}
		return msParam("", "", 0.005, 2).show(v) // per octave (a constant rate)
	}}
}

// ---- 0.14.2 FBOX, after the Analogue Solutions Fusebox (Instruments/fusebox-manual.pdf).
// Its knobs match dsp/instruments.h.

func fboxFreqP(key string) param {
	p := thudCutoffP(key)
	p.label = "FREQ"
	return p
}

var fboxModeNames = []string{"LP", "NOTCH", "HP", "BP"}

func fboxModeP(key string) param {
	return param{key: key, label: "MODE", max: 1, show: func(v float64) string {
		m := math.Max(0, math.Min(1, v)) * 3
		i := min(2, int(m))
		switch f := m - float64(i); {
		case f < 0.06:
			return fboxModeNames[i]
		case f > 0.94:
			return fboxModeNames[i+1]
		}
		return fboxModeNames[i] + ">" + fboxModeNames[i+1]
	}}
}

// fboxPW: the pulse width WAVE gives past its middle (square .. 10 %)
func fboxPW(w float64) float64 {
	if w < 0.5 {
		return 0.5
	}
	return 0.5 - 0.8*(w-0.5)
}

func fboxWaveP(key string) param {
	return param{key: key, label: "WAVE", max: 1, show: func(v float64) string {
		switch {
		case v < 0.03:
			return "SAW"
		case v < 0.47:
			return fmt.Sprintf("SAW>SQ %d%%", int(v*200+0.5))
		case v < 0.53:
			return "SQUARE"
		}
		return fmt.Sprintf("PULSE %d%%", int(fboxPW(v)*100+0.5))
	}}
}

// fboxWaveAt: WAVE at phase p (saw > square > narrow pulse), as the engine plays it
func fboxWaveAt(w, p float64) float64 {
	p -= math.Floor(p)
	pw := fboxPW(w)
	sw := 2*p - 1
	pu := -1.0
	if p < pw {
		pu = 1
	}
	pu -= 2*pw - 1
	if w < 0.5 {
		return sw + (pu-sw)*w*2
	}
	return pu
}

// fboxTuneP: WIDE TUNE, +/- 5 octaves, resting on the semitones (VCO 2 and 3)
func fboxTuneP(key string) param {
	return param{key: key, label: "TUNE", max: 1, show: func(v float64) string {
		st := tuneSemis(v, 60)
		if math.Abs(st-math.Round(st)) > 0.02 {
			return fmt.Sprintf("%+.2f", st)
		}
		switch r := int(math.Round(st)); {
		case r == 0:
			return "UNISON"
		case r%12 == 0:
			return fmt.Sprintf("%+d OCT", r/12)
		default:
			return fmt.Sprintf("%+d ST", r)
		}
	}}
}

func octsP(key, label string, f func(v float64) float64) param {
	return param{key: key, label: label, max: 1, show: func(v float64) string {
		if o := f(v); o >= 0.05 {
			return fmt.Sprintf("%.1f OCT", o)
		}
		return "OFF"
	}}
}

// ---- 0.14.4 NERD, after the Nord Electro 7's organs (Instruments/Nord Electro_7_User_Manual.pdf).
// Its knobs match dsp/instruments.h.

var (
	nerdModelNames = []string{"B3", "VOX", "FARF", "PIPE"}
	nerdRotNames   = []string{"OFF", "SLOW", "FAST"}
	nerdVibNames   = []string{"OFF", "V1", "C1", "V2", "C2", "V3", "C3"}
	nerdFeet       = [9]string{"16'", "5 1/3'", "8'", "4'", "2 2/3'", "2'", "1 3/5'", "1 1/3'", "1'"}
	nerdRatio      = [9]float64{0.5, 1.5, 1, 2, 3, 4, 5, 6, 8}
)

// nerdBar: a drawbar's position, 0..8
func nerdBar(v float64) int { return int(math.Round(math.Max(0, math.Min(1, v)) * 8)) }

func nerdBarP(key string, i int) param {
	return param{key: key, label: nerdFeet[i], max: 1, steps: 9, show: func(v float64) string { return fmt.Sprint(nerdBar(v)) }}
}

// nerdBars: the nine drawbars (BARS 1-3, 4-6, 7-9: K1-K3 of the first three layers)
func nerdBars(X [6][4]float64) (b [9]int) {
	for i := range b {
		b[i] = nerdBar(X[i/3][i%3])
	}
	return
}

// nerdReg: the registration as organists write it, "888 000 000"
func nerdReg(b [9]int) string {
	s := ""
	for i, n := range b {
		if i == 3 || i == 6 {
			s += " "
		}
		s += fmt.Sprint(n)
	}
	return s
}

func nerdPercDecayP(key string) param {
	return param{key: key, label: "DECAY", max: 1, show: func(v float64) string {
		switch {
		case v < 0.08:
			return "FAST"
		case v > 0.92:
			return "SLOW"
		}
		return fmt.Sprintf("%d MS", int(6.9*0.05*math.Pow(8, v)*1000/2+0.5)) // (to about -30 dB)
	}}
}

// nerdTone: one cycle of the organ at phase p, as the engine adds the drawbars up for the model
func nerdTone(model int, b [9]int, tone, p float64) float64 {
	s := 0.0
	for k, n := range b {
		if n == 0 {
			continue
		}
		a := math.Pow(10, -float64(8-n)*3/20)
		q := p * nerdRatio[k]
		var w float64
		switch model {
		case 1: // VOX: flute .. reed
			tr := 1 - 4*math.Abs(math.Mod(q+0.25, 1)-0.5)
			sq := math.Copysign(1, math.Sin(2*math.Pi*q))
			w = tr + (sq-tr)*tone*0.8
		case 2: // FARF: buzz
			sw := 2*math.Mod(q+0.5, 1) - 1
			pu := -0.5
			if math.Mod(q, 1) < 0.25 {
				pu = 1.5
			}
			w = (sw + (pu-sw)*tone) * 0.6
		case 3: // PIPE
			w = math.Sin(2*math.Pi*q) + tone*(0.35*math.Sin(4*math.Pi*q)+0.14*math.Sin(6*math.Pi*q))
		default:
			w = math.Sin(2 * math.Pi * q)
		}
		s += a * w
	}
	return s
}

// ---- 0.14.4 99OB, after the Oberheim OB-X8 (Instruments/OB-X8-Users-Guide-1.0.pdf).
// Its knobs match dsp/instruments.h.

var (
	obTypeNames = []string{"X 2-POLE", "XA 2-POLE", "XA 4-POLE", "HP", "BP", "NOTCH"}
	obWaveNames = []string{"TRI", "SAW", "PULSE", "SAW+PULSE"}
)

func obWave(v float64) int   { return max(0, min(3, int(math.Round(v*3)))) }
func obType(v float64) int   { return max(0, min(5, int(math.Round(v*5)))) }
func obPW(v float64) float64 { return 0.5 + 0.47*math.Max(0, math.Min(1, v)) }

// obWaveAt: OSC 1 / 2's wave at phase p (the switches: TRI, SAW, PULSE, SAW+PULSE)
func obWaveAt(w int, p, pw float64) float64 {
	p -= math.Floor(p)
	sw := 2*p - 1
	pu := -1.0
	if p < pw {
		pu = 1
	}
	pu -= 2*pw - 1
	switch w {
	case 0:
		return 1 - 4*math.Abs(math.Mod(p+0.25, 1)-0.5)
	case 1:
		return sw
	case 2:
		return pu
	}
	return 0.65 * (sw + pu)
}

// obResponse: the TYPE's response at fc and RES (as the engine has it), 20 Hz .. 20 kHz
// across the graph, +18 .. -42 dB from top to bot.
func obResponse(fc float64, typ int, res, top, bot float64) (xs, ys []float64) {
	if typ == 2 {
		return ladderCurve(fc, res*3.7, 0.55, top, bot)
	}
	kq := 2 - 1.8*math.Pow(res, 0.8)
	if typ == 1 {
		kq = 2 - 1.86*math.Pow(res, 0.7)
	}
	W := gx1 - gx0 - 8
	for x := 0.0; x <= W; x++ {
		w := 20 * math.Pow(1000, x/W) / fc
		var nr, ni float64 // numerator; the denominator is (jw)^2 + kq jw + 1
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
		db := 20 * math.Log10(math.Hypot(nr, ni)/math.Hypot(1-w*w, kq*w)+1e-9)
		db = math.Max(-42, math.Min(18, db))
		xs = append(xs, gx0+4+x)
		ys = append(ys, top+(bot-top)*(18-db)/60)
	}
	return
}

// ---- 0.14.5 FM, after the Yamaha DX7 (Instruments/Yamaha DX7 Operating Manual.pdf): its 32
// algorithms as in dsp/instruments.h. dxMod[alg][op]: the operators (bits) op modulates.

var (
	dxMod = [32][6]int{
		{0, 1, 0, 4, 8, 16}, {0, 1, 0, 4, 8, 16}, {0, 1, 2, 0, 8, 16}, {0, 1, 2, 0, 8, 16},
		{0, 1, 0, 4, 0, 16}, {0, 1, 0, 4, 0, 16}, {0, 1, 0, 4, 4, 16}, {0, 1, 0, 4, 4, 16},
		{0, 1, 0, 4, 4, 16}, {0, 1, 2, 0, 8, 8}, {0, 1, 2, 0, 8, 8}, {0, 1, 0, 4, 4, 4},
		{0, 1, 0, 4, 4, 4}, {0, 1, 0, 4, 8, 8}, {0, 1, 0, 4, 8, 8}, {0, 1, 1, 4, 1, 16},
		{0, 1, 1, 4, 1, 16}, {0, 1, 1, 1, 8, 16}, {0, 1, 2, 0, 0, 24}, {0, 0, 3, 0, 8, 8},
		{0, 0, 3, 0, 0, 24}, {0, 1, 0, 0, 0, 28}, {0, 0, 2, 0, 0, 24}, {0, 0, 0, 0, 0, 28},
		{0, 0, 0, 0, 0, 24}, {0, 0, 2, 0, 8, 8}, {0, 0, 2, 0, 8, 8}, {0, 1, 0, 4, 8, 0},
		{0, 0, 0, 4, 0, 16}, {0, 0, 0, 4, 8, 0}, {0, 0, 0, 0, 0, 16}, {0, 0, 0, 0, 0, 0}}
	dxCar = [32]int{5, 5, 9, 9, 21, 21, 5, 5, 5, 9, 9, 5, 5, 5, 5, 1, 1, 1, 25, 11, 27, 29, 27, 31, 31, 11, 11, 37, 23, 39, 31, 63}
	dxFb  = [32][2]int{{5, 5}, {1, 1}, {5, 5}, {3, 5}, {5, 5}, {4, 5}, {5, 5}, {3, 3}, {1, 1}, {2, 2}, {5, 5}, {1, 1},
		{5, 5}, {5, 5}, {1, 1}, {5, 5}, {1, 1}, {2, 2}, {5, 5}, {2, 2}, {2, 2}, {5, 5}, {5, 5}, {5, 5},
		{5, 5}, {5, 5}, {2, 2}, {4, 4}, {5, 5}, {4, 4}, {5, 5}, {5, 5}}
	dxAlgNames = func() (s []string) {
		for i := 1; i <= 32; i++ {
			s = append(s, fmt.Sprint(i))
		}
		return
	}()
)

func dxAlg(v float64) int { return max(0, min(31, int(math.Round(v*31)))) }

// dxRatio: RATIO rests on the DX's coarse ratios (0.50, 1, 2 .. 31) and glides between them
func dxRatio(x float64) float64 {
	s := math.Max(0, math.Min(1, x)) * 31
	r := math.Round(s)
	f := s - r
	st := r + 4*f*f*f
	i := max(0, min(30, int(math.Floor(st))))
	a, b := float64(i), float64(i+1)
	if i == 0 {
		a = 0.5
	}
	return a + (b-a)*(st-float64(i))
}

func dxRatioP(key string) param {
	return param{key: key, label: "RATIO", max: 1, show: func(v float64) string { return fmt.Sprintf("%.2f", dxRatio(v)) }}
}

func dxLevel(v float64) int { return int(math.Round(math.Max(0, math.Min(1, v)) * 99)) }

// ---- 0.14.5 WAVY, after the Groove Synthesis 3rd Wave (Instruments/3rd-Wave_24K_Keyboard_User-Manual_v1_9.pdf).
// Its tables are written as harmonics, the same as WyHarm in dsp/instruments.h.

var (
	wavyTableNames = []string{"ANALOG", "RESO", "VOCAL", "ORGAN", "GLASS", "SYNC", "PWM", "DIGITAL"}
	wavyModeNames  = []string{"SWEEP", "LOOP", "PING-PONG", "STEPS"}
	wavyTypeNames  = []string{"LP 24", "LP 12", "BP", "HP"}
)

func wavyHash(x uint32) uint32 {
	x ^= 0x9E3779B9
	for i := 0; i < 2; i++ {
		x ^= x << 13
		x ^= x >> 17
		x ^= x << 5
	}
	return x
}

// wavyHarm: harmonic k (1..) of wave x (0..1) of table tb, a cos + b sin
func wavyHarm(tb int, x float64, k int) (a, b float64) {
	kf := float64(k)
	switch tb {
	case 0: // ANALOG: sine > triangle > saw > square > pulse 10 %
		sh := func(s int) (ca, cb float64) {
			switch s {
			case 0:
				if k == 1 {
					cb = 1
				}
			case 1:
				if k&1 == 1 {
					cb = 8 / (math.Pi * math.Pi * kf * kf)
					if ((k-1)/2)&1 == 1 {
						cb = -cb
					}
				}
			case 2:
				cb = 2 / (math.Pi * kf)
				if k&1 == 0 {
					cb = -cb
				}
			default:
				w := 0.5
				if s == 4 {
					w = 0.1
				}
				ca = math.Sin(2*math.Pi*kf*w) / (math.Pi * kf) * 2
				cb = (1 - math.Cos(2*math.Pi*kf*w)) / (math.Pi * kf) * 2
			}
			return
		}
		s := x * 4
		i := min(3, int(s))
		f := s - float64(i)
		a0, b0 := sh(i)
		a1, b1 := sh(i + 1)
		return a0 + (a1-a0)*f, b0 + (b1-b0)*f
	case 1: // RESO
		hc := 1 + 46*x
		w := 1 + 0.12*hc
		return 0, (1 / kf) * (0.35 + 5*math.Exp(-(kf-hc)*(kf-hc)/(w*w)))
	case 2: // VOCAL
		F := [5][2]float64{{7, 11}, {4, 19}, {3, 23}, {4.5, 8}, {3, 6}}
		s := x * 4
		i := min(3, int(s))
		f := s - float64(i)
		f1, f2 := F[i][0]+(F[i+1][0]-F[i][0])*f, F[i][1]+(F[i+1][1]-F[i][1])*f
		b = math.Exp(-(kf-f1)*(kf-f1)/3) + 0.6*math.Exp(-(kf-f2)*(kf-f2)/6) + 0.12/kf
		if k&1 == 0 {
			b = -b
		}
		return 0, b
	case 3: // ORGAN
		H := []int{1, 2, 3, 4, 5, 6, 8}
		for j, h := range H {
			if k == h {
				b = math.Max(0, math.Min(1, x*7.5-float64(j)+1))
				if j > 0 {
					b *= 0.8
				}
			}
		}
		return 0, b
	case 4: // GLASS
		if k == 1 {
			return 0, 0.6
		}
		if (k-1)%4 == 0 {
			c := 5 + 60*x
			return 0, math.Exp(-(kf-c)*(kf-c)/120) / math.Sqrt(kf*0.2)
		}
		return 0, 0
	case 5: // SYNC
		r := 1 + 7*x
		const N = 512
		for i := 0; i < N; i++ {
			t := (float64(i) + 0.5) / N
			q := r * t
			q -= math.Floor(q)
			y := 2*q - 1
			a += y * math.Cos(2*math.Pi*kf*t)
			b += y * math.Sin(2*math.Pi*kf*t)
		}
		return a * 2 / N, b * 2 / N
	case 6: // PWM
		w := 0.5 - 0.48*x
		return math.Sin(2*math.Pi*kf*w) / (math.Pi * kf) * 2, (1 - math.Cos(2*math.Pi*kf*w)) / (math.Pi * kf) * 2
	}
	// DIGITAL
	s := x * 7
	i := min(6, int(s))
	f := s - float64(i)
	amp := func(j int) float64 {
		h := wavyHash(uint32(j*7919 + k*104729))
		u := float64(h>>8) / 16777216
		v := u * u * u / math.Sqrt(kf)
		if k > 48 {
			v *= 0.2
		}
		if h&1 == 0 {
			v = -v
		}
		return v
	}
	return 0, amp(i) + (amp(i+1)-amp(i))*f
}

// wavyWaves: the 32 waves of each table, 128 points, normalised (the first 48 harmonics: enough to see)
var wavyWaves [8][32][]float64

func wavyWave(tb, w int) []float64 {
	if wv := wavyWaves[tb][w]; wv != nil {
		return wv
	}
	x := float64(w) / 31
	var A, B [49]float64
	for k := 1; k <= 48; k++ {
		A[k], B[k] = wavyHarm(tb, x, k)
	}
	wv := make([]float64, 128)
	pk := 1e-9
	for i := range wv {
		p := float64(i) / 128
		s := 0.0
		for k := 1; k <= 48; k++ {
			s += A[k]*math.Cos(2*math.Pi*float64(k)*p) + B[k]*math.Sin(2*math.Pi*float64(k)*p)
		}
		wv[i] = s
		pk = math.Max(pk, math.Abs(s))
	}
	for i := range wv {
		wv[i] /= pk
	}
	wavyWaves[tb][w] = wv
	return wv
}

// wavyAt: table tb at place pos (0..1), phase p, as the engine glides between the waves
func wavyAt(tb int, pos, p float64) float64 {
	fp := math.Max(0, math.Min(1, pos)) * 31
	w := min(30, int(fp))
	fw := fp - float64(w)
	p -= math.Floor(p)
	x := p * 128
	i := int(x) & 127
	f := x - math.Floor(x)
	rd := func(t []float64) float64 { return t[i] + (t[(i+1)&127]-t[i])*f }
	a, b := rd(wavyWave(tb, w)), rd(wavyWave(tb, w+1))
	return a + (b-a)*fw
}

func wavyTable(v float64) int { return max(0, min(7, int(math.Round(v*7)))) }

// wavyEnv: the wave envelope of oscillator o at t seconds (as the engine)
func wavyEnv(W [4]float64, o int, t float64) float64 {
	T := 0.05 * math.Pow(200, W[1])
	mode := max(0, min(3, int(math.Round(W[2]*3))))
	Ti := T * (1 + W[3]*float64(o)*0.6)
	u := t / Ti
	if mode > 0 {
		u += W[3] * float64(o) * 0.33
	}
	q := u - math.Floor(u)
	switch mode {
	case 0:
		e := math.Min(1, u)
		return 1 - (1-e)*(1-e)
	case 1:
		return q
	case 2:
		return 1 - math.Abs(2*q-1)
	}
	return math.Floor(q*6) / 5
}

// svfResponse: a 12 dB filter's response (0 LP, 1 BP, 2 HP) with damping kq, 20 Hz .. 20 kHz
// across the graph, +18 .. -42 dB from top to bot.
func svfResponse(fc float64, mode int, kq, bpg, top, bot float64) (xs, ys []float64) {
	W := gx1 - gx0 - 8
	for x := 0.0; x <= W; x++ {
		w := 20 * math.Pow(1000, x/W) / fc
		var nr, ni float64
		switch mode {
		case 1:
			ni = w * bpg
		case 2:
			nr = -w * w
		default:
			nr = 1
		}
		db := 20 * math.Log10(math.Hypot(nr, ni)/math.Hypot(1-w*w, kq*w)+1e-9)
		db = math.Max(-42, math.Min(18, db))
		xs = append(xs, gx0+4+x)
		ys = append(ys, top+(bot-top)*(18-db)/60)
	}
	return
}

// ---- 0.14.0 DRUM, after the Pulsar-23 (Instruments/PULSAR-manual-ENG.pdf). The sound
// (INSTRUMENT K2) is the piece: KICK, SNARE, HAT, TOM, SHAKER, CYMBAL; x33 holds it and picks
// the model (dsp/instruments.h). Each piece names its own knobs; the keys are the same.

var drumPieceNames = []string{"KICK", "SNARE", "HAT", "TOM", "SHAKER", "CYMBAL"}

func drumPiece(x33 float64) int { return max(0, min(5, int(math.Round(x33*5)))) }

func drumPieceDef(piece int) instDef {
	const style = "PULSAR-23 · KICK, SNARE, HAT, TOM, SHAKER, CYMBAL"
	tune, decay := cont("v1", "TUNE"), msParam("v3", "DECAY", 0.01, 3)
	attack := msParam("v4", "ATTACK", 0.0005, 0.2)
	d := instDef{name: "SM23", style: style, col: 0xF2C14E, vAlt: 2,
		vHint: "THE SOUND (INSTRUMENT K2) IS THE PIECE  ·  SHIFT + K3  ATTACK"}
	switch piece {
	case 0, 3: // BD: KICK, TOM
		noise := cont("o2", "NOISE > PITCH")
		if piece == 3 {
			noise = cont("o2", "SKIN")
		}
		d.v = [4]param{tune, cont("v2", "PITCH"), decay, attack}
		d.osc = []oscLayer{{drumPieceNames[piece], [3]param{{key: "o1", label: "DRIVE", max: 1, show: func(v float64) string {
			switch {
			case v < 0.08:
				return "TRIANGLE"
			case v > 0.42 && v < 0.58:
				return "SINE"
			case v > 0.95:
				return "SQUARE"
			}
			return pct(v)
		}}, noise, cont("o3", "CLICK")}, ptr(cont("o4", "DROP")), 2}}
		d.oHint = "DRIVE: TRIANGLE > SINE > SQUARE  ·  SHIFT + K3  DROP (THE SLOW FALL)"
	case 1: // SD: SNARE (and clap)
		d.v = [4]param{tune, cont("v2", "BODY"), decay, attack}
		d.osc = []oscLayer{{"SNARE", [3]param{cont("o1", "MIX"), cont("o2", "CLAP"), {key: "o3", label: "BAND", max: 1, show: func(v float64) string {
			return fmt.Sprintf("%d HZ", int(120*math.Pow(60, v)+0.5))
		}}}, ptr(cont("o4", "WIRES")), 2}}
		d.oHint = "MIX: PINK > SPECTRAL NOISE  ·  BODY (VOICE K2) RINGS THE BAND  ·  SHIFT + K3  WIRES"
	default: // HHT: HAT, SHAKER, CYMBAL
		d.v = [4]param{tune, cont("v2", "WARP"), decay, attack}
		d.osc = []oscLayer{{drumPieceNames[piece], [3]param{{key: "o1", label: "HIGH-PASS", max: 1, show: func(v float64) string {
			return fmt.Sprintf("%.1f KHZ", 0.8*math.Pow(18, v))
		}}, cont("o2", "RESONANCE"), cont("o3", "METAL")}, nil, 0}}
		d.oHint = "METAL: SIX SQUARES (CYMBAL)  ·  WARP PAST 60% + A SOFT ATTACK: A SHAKER"
	}
	return d
}

var drumParts = func() (ps [6]instDef) {
	for i := range ps {
		ps[i] = drumPieceDef(i)
	}
	return
}()

// 0.17.0: hooks for the instruments in their own files (inst_*.go), keyed by kind
var (
	instPiece     = map[int]func(x33 float64) *instDef{}                                                                 // a drum machine's def follows the piece on the track (x33), as DRUM's
	instVoiceDraw = map[int]func(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64){}                             // the VOICE picture
	instOscDraw   = map[int]func(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64, sel int, info func(string)){} // the OSCILLATOR picture, under the layer tabs
	instLayer     = map[int]string{}                                                                                     // what the middle button steps through
)

// idef: the instrument k's def as it stands (DRUM: the piece on this track)
func (a *app) idef(k int) *instDef {
	if k == 4 {
		return &drumParts[drumPiece(a.val("x33"))]
	}
	if f, ok := instPiece[k]; ok {
		return f(a.val("x33"))
	}
	return &instDefs[k]
}

var instDefs = []instDef{
	{"NERD", "NORD ELECTRO · DRAWBAR ORGANS", 0xE8402E, // 0.14.4, after the Nord Electro 7's organs (Instruments/)
		[4]param{stepParam("v1", "MODEL", 4, nerdModelNames), cont("v2", "DRIVE"), stepParam("v3", "ROTARY", 3, nerdRotNames), stepParam("v4", "VIB/CHORUS", 7, nerdVibNames)}, 2,
		[]oscLayer{
			{"BARS 1-3", [3]param{nerdBarP("o1", 0), nerdBarP("o2", 1), nerdBarP("o3", 2)}, ptr(cont("o4", "CLICK")), 2},
			{"BARS 4-6", [3]param{nerdBarP("x10", 3), nerdBarP("x11", 4), nerdBarP("x12", 5)}, ptr(cont("x13", "TONE")), 2},
			{"BARS 7-9", [3]param{nerdBarP("x20", 6), nerdBarP("x21", 7), nerdBarP("x22", 8)}, ptr(cont("x23", "SWELL")), 2},
			{"PERC", [3]param{{key: "x30", label: "LEVEL", max: 1, show: func(v float64) string {
				if v < 0.01 {
					return "OFF"
				}
				return pct(v)
			}}, nerdPercDecayP("x31"), stepParam("x32", "HARMONIC", 2, []string{"2ND", "3RD"})}, ptr(stepParam("x33", "POLY", 2, []string{"OFF", "ON"})), 2},
		},
		"ROTARY: OFF, SLOW, FAST (THE ROTORS TAKE THEIR TIME)  ·  SHIFT + K3  VIB/CHORUS", "SHIFT + K3  CLICK / TONE / SWELL / POLY  ·  PERC: B3 ONLY, IT TAKES THE 1' BAR"},
	{"99OB", "OB-X8 · 2 OSC, X-MOD, SYNC, OB FILTERS", 0x4F8CFF, // 0.14.4, after the Oberheim OB-X8 (Instruments/)
		[4]param{func() param { p := thudCutoffP("v1"); p.label = "FREQ"; return p }(), cont("v2", "RES"), octsP("v3", "MOD", func(v float64) float64 { return v * v * 7 }), stepParam("v4", "TYPE", 6, obTypeNames)}, 2,
		[]oscLayer{
			{"OSC 1", [3]param{stepParam("o1", "WAVE", 4, obWaveNames), {key: "o2", label: "PULSE WIDTH", max: 1, show: func(v float64) string { return fmt.Sprintf("%d%%", int(obPW(v)*100+0.5)) }}, cont("o3", "LEVEL")},
				ptr(param{key: "o4", label: "X-MOD", max: 1, show: func(v float64) string {
					if v < 0.01 {
						return "OFF"
					}
					return pct(v)
				}}), 2},
			{"OSC 2", [3]param{func() param { p := tuneP("x10"); p.label = "PITCH"; return p }(), stepParam("x11", "WAVE", 4, obWaveNames), cont("x12", "LEVEL")}, ptr(stepParam("x13", "SYNC", 2, []string{"OFF", "ON"})), 2},
			{"CONTROL", [3]param{func() param { p := fineP("x20", 25); p.label = "DETUNE"; return p }(), cont("x21", "VINTAGE"), cont("x22", "NOISE")}, ptr(stepParam("x23", "F-ENV > OSC 2", 2, []string{"OFF", "ON"})), 2},
			{"FILTER EG", [3]param{msParam("x30", "ATTACK", 0.0005, 4), msParam("x31", "DECAY", 0.005, 6), cont("x32", "SUSTAIN")}, ptr(msParam("x33", "RELEASE", 0.005, 6)), 2},
		},
		"TYPE: X 2-POLE, XA 2-POLE, XA 4-POLE, HP, BP, NOTCH  ·  SHIFT + K3  TYPE", "SHIFT + K3  X-MOD / SYNC / F-ENV > OSC 2 / RELEASE  ·  PULSE WIDTH: BOTH OSCS"},
	{"THUD", "FAT MOOG BASS · 2 VCO + LADDER", 0xFF3F6A, // 0.14.0, after the Minitaur (Instruments/)
		[4]param{thudCutoffP("v1"), thudEgP("v2"), cont("v3", "RESONANCE"), {key: "v4", label: "KEY TRACK", max: 1, show: func(v float64) string { return fmt.Sprintf("%d%%", int(v*200+0.5)) }}}, 2,
		[]oscLayer{
			{"VCO 1 + 2", [3]param{thudWaveP("o1", "WAVE 1"), thudWaveP("o2", "WAVE 2"), thudFreqP("o3")}, ptr(fineP("o4", 50)), 2},
			{"MIX", [3]param{cont("x10", "VCO 1"), cont("x11", "VCO 2"), thudGlideP("x12")}, ptr(stepParam("x13", "NOTE SYNC", 2, []string{"OFF", "ON"})), 2},
			{"FILTER EG", [3]param{msParam("x20", "ATTACK", 0.0005, 4), msParam("x21", "DECAY", 0.005, 6), cont("x22", "SUSTAIN")}, ptr(cont("x23", "VELOCITY")), 2},
		},
		"SHIFT + K3  KEY TRACK  ·  EG AMOUNT: LEFT CLOSES, RIGHT OPENS", "SHIFT + K3  BEAT / NOTE SYNC / VELOCITY  ·  VCO LEVELS PAST 2/3 OVERLOAD THE FILTER"},
	{"FBOX", "FUSEBOX · 3 VCO, XMOD, SYNC, 12 DB", 0x9BE84A, // 0.14.2, after the Fusebox (Instruments/)
		[4]param{fboxFreqP("v1"), cont("v2", "RES"), fboxModeP("v3"), octsP("v4", "VEL > FREQ", func(v float64) float64 { return v * 4 })}, 2,
		[]oscLayer{
			{"VCO 1", [3]param{fboxWaveP("o1"), cont("o2", "XMOD"), cont("o3", "LEVEL")}, ptr(stepParam("o4", "OCT", 2, []string{"OFF", "UP"})), 2},
			{"VCO 2", [3]param{fboxTuneP("x10"), fboxWaveP("x11"), cont("x12", "LEVEL")}, ptr(stepParam("x13", "SYNC", 2, []string{"OFF", "ON"})), 2},
			{"VCO 3", [3]param{fboxTuneP("x20"), cont("x21", "SUB"), cont("x22", "NOISE")}, ptr(octsP("x23", "VCO 3 > FREQ", func(v float64) float64 { return v * v * 5 })), 2},
			{"EG 1", [3]param{msParam("x30", "ATTACK", 0.0005, 4), msParam("x31", "DECAY", 0.005, 6), func() param { p := thudEgP("x32"); p.label = "AMOUNT"; return p }()}, ptr(cont("x33", "SUSTAIN")), 2},
		},
		"MODE: LP > NOTCH > HP > BP  ·  SHIFT + K3  VEL > FREQ", "SHIFT + K3  OCT / SYNC / VCO 3 > FREQ / SUSTAIN  ·  XMOD: VCO 2 BENDS VCO 1"},
	drumParts[0], // DRUM (0.14.0): its def follows the piece (drumParts, a.idef)
	{"MOD26", "ARP 2600 · 3 VCO, RING, S&H", 0xFF8A1E, // 0.14.0, after the 2600's prewired voice (Instruments/)
		[4]param{mod26CutoffP("v1"), cont("v2", "RESONANCE"), cont("v3", "S&H"), cont("v4", "ENV > FILTER")}, 2,
		[]oscLayer{
			{"VCO 1", [3]param{tuneP("o1"), cont("o2", "CROSS-MOD"), cont("o3", "LEVEL")}, ptr(msParam("o4", "GLIDE", 0.00005, 0.5)), 2},
			{"VCO 2", [3]param{tuneP("x10"), {key: "x11", label: "PULSE WIDTH", max: 1, show: func(v float64) string { return fmt.Sprintf("%d%%", int(50-45*v+0.5)) }}, cont("x12", "LEVEL")}, ptr(cont("x13", "NOISE > PWM")), 2},
			{"VCO 3", [3]param{tuneP("x20"), {key: "x21", label: "SHAPE", max: 1, show: func(v float64) string {
				if v < 0.04 {
					return "SAW"
				}
				return fmt.Sprintf("PULSE %d%%", int(50-42*v+0.5))
			}}, cont("x22", "LEVEL")}, ptr(fineP("x23", 30)), 2},
			{"MOD", [3]param{cont("x30", "RING MOD"), cont("x31", "NOISE"), {key: "x32", label: "COLOUR", max: 1, show: func(v float64) string {
				switch {
				case v > 0.96:
					return "WHITE"
				case v < 0.04:
					return "RUMBLE"
				}
				return pct(v)
			}}}, ptr(param{key: "x33", label: "CLOCK RATE", max: 1, show: func(v float64) string { return fmt.Sprintf("%.1f HZ", 0.3*math.Pow(100, v)) }}), 2},
		},
		"S&H: THE CLOCK'S RANDOM STEPS  ·  SHIFT + K3  ENV > FILTER", "SHIFT + K3  GLIDE / NOISE > PWM / FINE / CLOCK RATE"},
	{"FM", "DX7 · 6 OPERATORS, 32 ALGORITHMS", 0x20E8E0, // 0.14.5, after the Yamaha DX7 (Instruments/)
		[4]param{stepParam("v1", "ALGORITHM", 32, dxAlgNames), stepParam("v2", "FEEDBACK", 8, []string{"0", "1", "2", "3", "4", "5", "6", "7"}), cont("v3", "VEL > BRIGHT"), cont("v4", "RATE SCALING")}, 2,
		func() []oscLayer {
			var ls []oscLayer
			for i := 0; i < 6; i++ {
				k := func(j int) string { return sound.LayerKey(i, j) }
				ls = append(ls, oscLayer{fmt.Sprintf("OP %d", i+1), [3]param{dxRatioP(k(0)), {key: k(1), label: "LEVEL", max: 1, show: func(v float64) string { return fmt.Sprint(dxLevel(v)) }}, opDecayP(k(2))},
					ptr(param{key: k(3), label: "DETUNE", max: 1, show: func(v float64) string { return fmt.Sprintf("%+d", int(math.Round((v-0.5)*14))) }}), 2})
			}
			return ls
		}(),
		"SHIFT + K3  RATE SCALING  ·  THE FILLED BOXES ARE HEARD, THE OTHERS MODULATE", "SHIFT + K3  DETUNE  ·  RATIO RESTS ON THE DX'S COARSE RATIOS"},
	{"WAVY", "3RD WAVE · 3 WAVETABLES LAYERED", 0xFF3FA4, // 0.14.5, after the Groove Synthesis 3rd Wave (Instruments/)
		[4]param{thudCutoffP("v1"), cont("v2", "RESONANCE"), thudEgP("v3"), stepParam("v4", "TYPE", 4, wavyTypeNames)}, 2,
		func() []oscLayer {
			var ls []oscLayer
			for i := 0; i < 3; i++ {
				k := func(j int) string { return sound.LayerKey(i, j) }
				ls = append(ls, oscLayer{fmt.Sprintf("OSC %d", i+1), [3]param{stepParam(k(0), "TABLE", 8, wavyTableNames),
					{key: k(1), label: "WAVE", max: 1, show: func(v float64) string { return fmt.Sprint(int(math.Round(v * 63))) }}, cont(k(2), "LEVEL")},
					ptr(func() param { p := tuneP(k(3)); p.label = "PITCH"; return p }()), 2})
			}
			return append(ls,
				oscLayer{"WAVE ENV", [3]param{{key: "x30", label: "DEPTH", max: 1, show: func(v float64) string { return fmt.Sprintf("%+d", int(math.Round((v-0.5)*2*63))) }},
					msParam("x31", "TIME", 0.05, 10), stepParam("x32", "MODE", 4, wavyModeNames)}, ptr(cont("x33", "SPREAD")), 2},
				oscLayer{"MOD", [3]param{cont("x40", "FM"), {key: "x41", label: "DETUNE", max: 1, show: func(v float64) string { return fmt.Sprintf("%d C", int(v*25+0.5)) }}, cont("x42", "SATURATION")},
					ptr(stepParam("x43", "SYNC", 2, []string{"OFF", "ON"})), 2},
				oscLayer{"FILT EG", [3]param{msParam("x50", "ATTACK", 0.0005, 4), msParam("x51", "DECAY", 0.005, 6), cont("x52", "SUSTAIN")}, ptr(msParam("x53", "RELEASE", 0.005, 6)), 2})
		}(),
		"SHIFT + K3  TYPE: LP 24, LP 12, BP, HP", "SHIFT + K3  PITCH / SPREAD / SYNC / RELEASE  ·  SPREAD: THE THREE WAVES DRIFT APART"},
	{"JUNE", "JUNO-60 · DCO, 24 DB VCF, CHORUS I / II", 0x3FD9A0, // 0.16.8, after the Roland Juno-60 (Instruments/)
		[4]param{juneFreqP("v1"), june10("v2", "RES"), june10("v3", "ENV"), stepParam("v4", "CHORUS", 3, juneChorusNames)}, 2,
		[]oscLayer{
			{"DCO", [3]param{stepParam("o1", "WAVE", 4, juneWaveNames), june10("o2", "SUB"), june10("o3", "NOISE")}, ptr(stepParam("o4", "OCTAVE", 3, []string{"DOWN", "NORMAL", "UP"})), 2},
			{"PWM", [3]param{june10("x10", "PWM"), stepParam("x11", "MODE", 3, []string{"LFO", "MAN", "ENV"}), june10("x12", "LFO")}, nil, 2},
			{"LFO", [3]param{juneRateP("x20"), juneDelayP("x21"), june10("x22", "VCF LFO")}, nil, 2},
			{"VCF + VCA", [3]param{stepParam("x30", "HPF", 4, []string{"0", "1", "2", "3"}), {key: "x31", label: "KYBD", max: 1, show: pct}, stepParam("x32", "POLARITY", 2, []string{"NORMAL", "INVERT"})},
				ptr(stepParam("x33", "VCA", 2, []string{"ENV", "GATE"})), 2},
		},
		"SHIFT + K3  CHORUS I / II  ·  THE AMP PAGE IS ITS ONE ENV: VCF AND VCA", "SHIFT + K3  OCTAVE / VCA ENV-GATE  ·  RES 10 SINGS ON ITS OWN"},
	// WIRE:defs (generated: wire.py)
	sb37Def,
	impacDef,
	x999Def,
	hexdDef,
	farmDef,
	opx8Def,
	mfrkDef,
	bs2Def,
	nymfDef,
	rev2Def,
	sup6Def,
	wpstDef,
	opsxDef,
	bfrgDef,
	strxDef,
	jp08Def,
	lyraDef,
	// WIRE:defs end
}

var instWaveNames = granWaveNames

var (
	// pInstr: K1 on INSTRUMENT, the engines of the track's family (syncPages sets the choices)
	pInstr = param{key: "engine", label: "INSTRUMENT", choices: sound.FamEngines(sound.FamRedux), show: engineNo}
	// pFamily (0.16.7): SHIFT + K1 on INSTRUMENT
	pFamily = param{key: "_family", label: "FAMILY", choices: []float64{sound.FamPlaits, sound.FamRedux, sound.FamOGFM},
		show: func(v float64) string { return sound.FamNames[int(math.Round(v))] }}
	pComing  = param{key: "_none", label: "INSTRUMENT", show: func(float64) string { return "COMING" }}
	pNoSound = param{key: "_none", label: "SOUND", show: func(float64) string { return "-" }}
	pISound  = param{key: "_isound", label: "SOUND", max: 2, steps: 3, show: func(v float64) string { return fmt.Sprint(int(v) + 1) }}
	// 0.9.40 LFO page (was WOBBLE); 0.9.41: SHAPE is smooth
	pLfoShape = param{key: "lfo_shape", label: "SHAPE", max: 1, show: lfoShapeName}
	// 0.14.9: each note as 1-4 voices, detuned up to +-30 cents at full SPREAD
	pUnison    = param{key: "unison", label: "UNISON", min: 1, max: 4, steps: 4, show: func(v float64) string { return fmt.Sprintf("%d", int(v)) }}
	pUniSpread = param{key: "uni_spread", label: "SPREAD", max: 1, show: func(v float64) string { return fmt.Sprintf("%.0f CENTS", v*30) }}
	pLfoTarget = param{key: "lfo_target", label: "TARGET", max: 4, steps: 5, show: func(v float64) string { return lfoTargets[int(v)] }}
	lfoShapes  = []string{"SINE", "TRI", "SAW", "SQUARE", "S&H"}
	lfoTargets = []string{"CUTOFF", "PITCH", "VOICE K1", "LEVEL", "PAN"}
	// 0.9.41 GAIN + COMP: the start of a track's chain
	pGain = param{key: "gain", label: "GAIN", max: 1, show: func(v float64) string { return fmt.Sprintf("+%.1f DB", 24*v) }}
	pComp = param{key: "comp", label: "COMP", max: 1, show: func(v float64) string {
		if v < 0.001 {
			return "OFF"
		}
		return pct(v)
	}}
	pCompAtk = msParam("comp_attack", "ATTACK", 0.0005, 0.03)
	pCompRel = msParam("comp_release", "RELEASE", 0.03, 0.6)
)

func lfoShapeName(v float64) string {
	s := math.Max(0, math.Min(1, v)) * 4
	i := min(3, int(s))
	f := s - float64(i)
	switch {
	case f < 0.06:
		return lfoShapes[i]
	case f > 0.94:
		return lfoShapes[i+1]
	}
	return lfoShapes[i] + ">" + lfoShapes[i+1]
}

// engineNo: an engine's place in its family, from 1
func engineNo(v float64) string {
	fe := sound.FamEngines(sound.Family(v))
	for i, e := range fe {
		if e == math.Round(v) {
			return fmt.Sprint(i + 1)
		}
	}
	return "-"
}

// instFam: the family the INSTRUMENT page shows for the current track
func (a *app) instFam() int {
	if f := a.famView[a.proj.Track]; f > 0 {
		return f - 1
	}
	return sound.Family(a.val("engine"))
}

// pickFamily (0.16.7): SHIFT + K1 on INSTRUMENT. A family with engines puts
// its first one on the track (an instrument with its first sound; PLAITS:
// a fresh Plaits sound on ANALOG); OGFM before its first engine only shows.
func (a *app) pickFamily(f int) {
	t := a.proj.Track
	if f == sound.Family(a.preset.P["engine"]) {
		if a.famView[t] != 0 {
			a.famView[t], a.dirty = 0, true
		}
		return
	}
	fe := sound.FamEngines(f)
	if len(fe) == 0 {
		if a.famView[t] != f+1 {
			a.famView[t], a.dirty = f+1, true
			a.say(sound.FamNames[f] + "  ·  NOTHING HERE YET  ·  SHIFT + K1: BACK")
		}
		return
	}
	a.famView[t] = 0
	if f != sound.FamPlaits {
		a.instLoad(int(fe[0])-sound.InstBase, 0)
		return
	}
	p := sound.Complete(sound.Preset{Name: "PLAITS"})
	for _, k := range instKeep {
		if v, ok := a.preset.P[k]; ok {
			p.P[k] = v
		}
	}
	a.allNotesOff()
	a.load(p)
	a.proj.Tracks[t].Slot = 0
	a.modified = false
	name := engineNames[int(p.P["engine"])]
	a.say(fmt.Sprintf("T%d  PLAITS  ·  %s", t+1, name))
	a.log("INSTRUMENT track=%d kind=PLAITS sound=%q", t+1, name)
}

// the current track's instrument (0..), or -1 for a Plaits sound
func (a *app) instKind() int {
	e := a.preset.P["engine"]
	if !sound.IsInst(e) {
		return -1
	}
	return int(math.Round(e)) - sound.InstBase
}

func (a *app) instCol() uint32 {
	if k := a.instKind(); k >= 0 {
		return instDefs[k].col
	}
	return tcol(a.proj.Track)
}

// oscSel: the OSCILLATOR layer showing on this track (0.9.41)
func (a *app) oscSel() int {
	k := a.instKind()
	if k < 0 {
		return 0
	}
	n := len(a.idef(k).osc)
	t := a.proj.Track
	if a.oscLayerSel[t] >= n {
		a.oscLayerSel[t] = 0
	}
	return a.oscLayerSel[t]
}

// oscNext: the middle screen button on the OSCILLATOR page. false: the
// instrument has a single layer (the button does its usual thing).
func (a *app) oscNext() bool {
	k := a.instKind()
	if k < 0 || len(a.idef(k).osc) < 2 {
		return false
	}
	t := a.proj.Track
	a.oscLayerSel[t] = (a.oscSel() + 1) % len(a.idef(k).osc)
	a.accum = [3]float64{}
	a.syncPages()
	a.say(fmt.Sprintf("%s  ·  %d / %d", a.idef(k).osc[a.oscLayerSel[t]].name, a.oscLayerSel[t]+1, len(a.idef(k).osc)))
	a.dirty = true
	return true
}

// syncPages points the INSTRUMENT, VOICE and OSCILLATOR pages at the current instrument.
func (a *app) syncPages() {
	if a.preset == nil {
		return
	}
	if li := pageIndex("LFO"); pages[li].name == "LFO" { // 0.9.43: the middle button's filter side
		if a.lfoFilter {
			pages[li].title = "LFO > CUTOFF"
			pages[li].p = [3]param{cont("cutoff", "CUTOFF"), cont("resonance", "RESONANCE"), cont("wobble_depth", "DEPTH")}
		} else {
			pages[li].title = ""
			pages[li].p = [3]param{pLfoShape, pWobDiv, cont("wobble_depth", "DEPTH")}
		}
	}
	vi, oi, ii := pageIndex("VOICE"), pageIndex("OSCILLATOR"), pageIndex("INSTRUMENT")
	if pages[vi].name != "VOICE" || pages[oi].name != "OSCILLATOR" {
		return
	}
	k := a.instKind()
	if pages[ii].name == "INSTRUMENT" { // 0.16.7: K1 runs through the family's engines
		if fe := sound.FamEngines(a.instFam()); len(fe) == 0 {
			pages[ii].p[0] = pComing
		} else {
			pages[ii].p[0] = pInstr
			pages[ii].p[0].choices = fe
			if a.instFam() == sound.FamPlaits {
				pages[ii].p[0].label = "MODEL"
			}
		}
		if k < 0 || a.famView[a.proj.Track] != 0 {
			pages[ii].p[1] = pNoSound
		}
	}
	if k < 0 { // PLAITS: the old SOUND and MODEL knobs
		pages[vi].title = "SOUND"
		pages[vi].p = [3]param{cont("harmonics", "HARMONICS"), cont("timbre", "TIMBRE"), cont("morph", "MORPH")}
		pages[vi].alt = [3]*param{}
		pages[oi].title = "MODEL"
		pages[oi].p = [3]param{pClassicEngine, cont("decay", "LPG DECAY"), cont("lpg_colour", "LPG COLOUR")}
		pages[oi].alt = [3]*param{}
		return
	}
	d := a.idef(k)
	if pages[ii].name == "INSTRUMENT" && a.famView[a.proj.Track] == 0 {
		n := len(sound.InstSounds[k])
		pages[ii].p[1] = param{key: "_isound", label: "SOUND", max: float64(n - 1), steps: n, show: func(v float64) string { return fmt.Sprint(int(v) + 1) }}
	}
	pages[vi].title = d.name
	pages[vi].p = [3]param{d.v[0], d.v[1], d.v[2]}
	pages[vi].alt = [3]*param{}
	pages[vi].alt[d.vAlt] = &d.v[3]
	l := a.oscSel()
	ly := &d.osc[l]
	pages[oi].title = ly.name
	if len(d.osc) == 1 {
		pages[oi].title = "OSCILLATOR"
	}
	pages[oi].p = ly.p
	pages[oi].alt = [3]*param{}
	if ly.alt != nil {
		pages[oi].alt[ly.altK] = ly.alt
	}
}

// pClassicEngine: OSCILLATOR on a CLASSIC sound picks any of the 24 models.
var pClassicEngine = param{key: "engine", label: "MODEL", max: 23, steps: 24, show: func(v float64) string { return engineNames[int(v)] }}

func (a *app) pageHint(pg *page) string {
	k := a.instKind()
	switch pg.name {
	case "VOICE":
		if k >= 0 {
			return a.idef(k).vHint
		}
		return "A PLAITS SOUND  ·  INSTRUMENT: SHIFT + K1 PICKS THE FAMILY"
	case "OSCILLATOR":
		if k >= 0 {
			if len(a.idef(k).osc) > 1 {
				return "MIDDLE BUTTON  NEXT " + layerWord(k) + "  ·  " + a.idef(k).oHint
			}
			return a.idef(k).oHint
		}
		return "K1  ANY OF THE 24 PLAITS MODELS"
	case "INSTRUMENT":
		return "K1  ENGINE  ·  SHIFT + K1  PLAITS / REDUX / OGFM  ·  K2  SOUND  ·  K3  VOICES"
	case "LFO":
		return "MIDDLE: CUTOFF  ·  SHIFT + K3  TARGET  ·  " + lfoTargets[int(a.val("lfo_target"))]
	case "GAIN + COMP":
		return "SHIFT + K3  RELEASE  ·  COMP BRINGS ITS OWN MAKE-UP"
	}
	return pageHints[pg.name]
}

func layerWord(k int) string {
	if w, ok := instLayer[k]; ok {
		return w
	}
	switch k {
	case 6:
		return "OPERATOR"
	case 8:
		return "SECTION"
	case 0, 2, 3, 4:
		return "LAYER"
	}
	return "OSC"
}

// instLoad puts an instrument's factory sound on the current track, keeping
// the track's mixer settings (level, pan, sends, EQ).
func (a *app) instLoad(kind, idx int) {
	if kind < 0 || kind >= len(instDefs) || kind >= len(sound.InstSounds) {
		return
	}
	a.famView[a.proj.Track] = 0
	ps := sound.InstSounds[kind]
	idx = (idx%len(ps) + len(ps)) % len(ps)
	p := sound.Complete(ps[idx])
	for _, k := range instKeep {
		if v, ok := a.preset.P[k]; ok {
			p.P[k] = v
		}
	}
	a.allNotesOff()
	a.load(p)
	a.isound[a.proj.Track] = idx
	a.proj.Tracks[a.proj.Track].Slot = 0
	a.modified = false
	a.say(fmt.Sprintf("T%d  %s  ·  %s", a.proj.Track+1, instDefs[kind].name, p.Name))
	a.log("INSTRUMENT track=%d kind=%s sound=%q", a.proj.Track+1, instDefs[kind].name, p.Name)
}

var instKeep = []string{"level", "pan", "eq_low", "eq_mid", "eq_high", "eq_mid_freq", "eq_low_freq", "eq_high_freq"}

// migrateInstruments (once, 0.9.40): tracks 1-8 of the session become the
// eight instruments, in order. A copy of the session is kept first; the old
// sounds also stay in the Sounds banks (CLASSIC).
func (a *app) migrateInstruments() {
	if a.char["inst_0940"] != 0 {
		return
	}
	a.char["inst_0940"] = 1
	// 0.9.41: the flag was not kept in 0.9.40 (not a character key), so this
	// ran on every start; a session that already has instruments is done.
	for t := 0; t < 8; t++ {
		if sound.IsInst(a.proj.Tracks[t].Sound.P["engine"]) {
			a.saveCharacter()
			return
		}
	}
	defer a.saveCharacter()
	a.keepSession("before_0.9.40")
	for t := 0; t < seq.Synths && t < 8; t++ {
		tr := &a.proj.Tracks[t]
		p := sound.Complete(sound.InstSounds[t][0])
		for _, k := range instKeep {
			if v, ok := tr.Sound.P[k]; ok {
				p.P[k] = v
			}
		}
		p.P["delay_send"] = tr.Sound.P["delay_send"]
		tr.Sound = p
		tr.Slot = 0
	}
	a.dsp.lines(a.proj.Commands())
	a.selectTrack(a.proj.Track)
	a.sq.projDirty = true
	a.log("INSTRUMENTS_MIGRATED tracks=1-8")
}

// migrate0941 (once): the session's sounds were already brought to the new
// knobs when it loaded (sound.Complete); the file as 0.9.40 left it is kept.
// The sends go back to dub delay (A) and reverb (B): the RACK no longer picks
// their effects. MASTER LEVEL starts at -6 dB (sampling the MIX was too hot);
// the master comp and limiter stay as they were (off unless switched on).
func init() {
	charDefaults["inst_0940"] = 0 // the migrations' flags, kept in character.json (0.9.41)
	charDefaults["inst_0941"] = 0
	charDefaults["groove_0943"] = 0
}

// migrate0943 (once): SWING and REC QUANT start off (they were 59 % / on).
func (a *app) migrate0943() {
	if a.char["groove_0943"] != 0 {
		return
	}
	a.char["groove_0943"] = 1
	for _, k := range []string{"swing", "rec_quant"} {
		a.proj.G[k] = 0
		a.dsp.set(k, 0)
	}
	a.saveCharacter()
	a.sq.projDirty = true
	a.log("MIGRATED_0943 swing=off rec_quant=off")
}

func (a *app) migrate0941() {
	if a.char["inst_0941"] != 0 {
		return
	}
	a.char["inst_0941"] = 1
	a.keepSession("before_0.9.41")
	for k, v := range map[string]float64{"rack_a": 0, "rack_b": 0.2, "bus_level": 0.6} {
		a.char[k] = v
		a.dsp.set(k, v)
	}
	a.saveCharacter()
	a.sq.projDirty = true
	a.log("MIGRATED_0941 sends=delay,reverb bus_level_db=-6 comp=%v limiter=%v", a.char["mc_on"] > 0.5, a.char["lim_on"] > 0.5)
}

// keepSession: a copy of the session file in user/<name> (once per name).
func (a *app) keepSession(name string) {
	b, err := os.ReadFile(a.projectPath())
	if err != nil {
		return
	}
	keep := filepath.Join(filepath.Dir(a.projectPath()), name)
	if _, err := os.Stat(filepath.Join(keep, filepath.Base(a.projectPath()))); err == nil {
		return
	}
	os.MkdirAll(keep, 0755)
	os.WriteFile(filepath.Join(keep, filepath.Base(a.projectPath())), b, 0644)
	a.log("SESSION_KEPT %s", keep)
}

// ------------------------------------------------------------------ pictures

// graphInstrument (0.16.7): the engine's name, the three families (the
// track's lit), and the family's engines as chips, a page at a time around
// the current one. OGFM shows COMING chips until its first engine.
func (a *app) graphInstrument(c *gfx.Canvas) {
	k, f := a.instKind(), a.instFam()
	eng := int(math.Round(a.val("engine")))
	name, style := "", ""
	switch {
	case a.famView[a.proj.Track] != 0:
		name, style = sound.FamNames[f], "FM-STEP'S ORIGINAL SYNTHS  ·  IN THE WORKS"
	case k >= 0:
		name, style = instDefs[k].name, instDefs[k].style
	default:
		name, style = engineNames[eng], "MUTABLE INSTRUMENTS"
	}
	// the families, right of the title
	tx := gx1 - 4
	for i := len(sound.FamNames) - 1; i >= 0; i-- {
		fn := sound.FamNames[i]
		w := gfx.Small.Width(fn) + 12
		tx -= w
		if i == f {
			c.RoundRect(tx, gy0+4, w, 15, 7.5, uText, 0.95)
			c.Text(tx+w/2, gy0+11.5, fn, gfx.Small, uBG, gfx.Center|gfx.Mid)
		} else {
			c.Text(tx+w/2, gy0+11.5, fn, gfx.Small, uDim, gfx.Center|gfx.Mid)
		}
		tx -= 2
	}
	c.Text(gx0+4, gy0+12, name, gfx.Big, uText, gfx.Left|gfx.Mid)
	// the style on the line under the chips' page marker, cut to fit
	room := gx1 - gx0 - 8
	for style != "" && gfx.Small.Width(style) > room {
		style = strings.TrimRight(style[:len(style)-1], " ·")
	}
	c.Text(gx0+4, gy1-4, style, gfx.Small, uDim, gfx.Left|gfx.Mid)

	type chip struct {
		name string
		col  uint32
		on   bool
	}
	var chips []chip
	for _, e := range sound.FamEngines(f) {
		ch := chip{name: engineNames[int(e)], col: tcol(a.proj.Track), on: int(e) == eng && a.famView[a.proj.Track] == 0}
		if kk := int(e) - sound.InstBase; kk >= 0 && kk < len(instDefs) {
			ch.col = instDefs[kk].col
		}
		chips = append(chips, ch)
	}
	coming := len(chips) == 0
	for len(chips) < 4 && coming {
		chips = append(chips, chip{name: "COMING", col: uFaint})
	}
	// four a row; five so a family of 9 or 10 fits on one page; fewer when a name won't fit
	cols := min(5, max(4, (len(chips)+1)/2))
	fits := func(n int) bool {
		w := (gx1 - gx0 - 8 - float64(n-1)*6) / float64(n)
		for _, ch := range chips {
			if gfx.Small.Width(ch.name)+18 > w {
				return false
			}
		}
		return true
	}
	for cols > 3 && !fits(cols) {
		cols--
	}
	w := (gx1 - gx0 - 8 - float64(cols-1)*6) / float64(cols)
	per := 2 * cols
	cur := 0
	for i, ch := range chips {
		if ch.on {
			cur = i
		}
	}
	pg, pages := cur/per, (len(chips)+per-1)/per
	for i := pg * per; i < len(chips) && i < (pg+1)*per; i++ {
		ch, j := chips[i], i-pg*per
		x := gx0 + 4 + float64(j%cols)*(w+6)
		y := gy0 + 26.0 + float64(j/cols)*23
		switch {
		case ch.on:
			c.RoundRect(x, y, w, 19, 9.5, ch.col, 0.95)
			c.Text(x+w/2, y+9.5, ch.name, gfx.Small, uBG, gfx.Center|gfx.Mid)
		case coming:
			c.RoundRectLine(x, y, w, 19, 9.5, 1, uFaint, 0.6)
			c.Text(x+w/2, y+9.5, ch.name, gfx.Small, uFaint, gfx.Center|gfx.Mid)
		default:
			c.RoundRectLine(x, y, w, 19, 9.5, 1, uFaint, 1)
			c.Circle(x+8, y+9.5, 2.5, ch.col, 0.8)
			c.Text(x+w/2+3, y+9.5, ch.name, gfx.Small, uDim, gfx.Center|gfx.Mid)
		}
	}
	if pages > 1 { // which page of the family, bottom right
		c.Text(gx1-4, gy1-4, fmt.Sprintf("%d / %d", pg+1, pages), gfx.Small, uDim, gfx.Right|gfx.Mid)
	}
}

func (a *app) layerVals() (X [6][4]float64) {
	for l := 0; l < 6; l++ {
		for j := 0; j < 4; j++ {
			X[l][j] = a.val(sound.LayerKey(l, j))
		}
	}
	return
}

func (a *app) graphVoice(c *gfx.Canvas) {
	k := a.instKind()
	if k < 0 {
		a.graphPlaits(c, tcol(a.proj.Track)) // 0.19.1: each model its own picture
		return
	}
	col := instDefs[k].col
	v := [4]float64{a.val("v1"), a.val("v2"), a.val("v3"), a.val("v4")}
	X := a.layerVals()
	voiceLive.T = time.Since(liveT0).Seconds()
	voiceLive.Level = a.voiceLevel()
	if voiceLive.Level > 0.01 { // 0.18.1: the pictures move while the track sounds
		a.animate(time.Now().Add(120 * time.Millisecond))
	}
	if f, ok := instVoiceDraw[k]; ok {
		f(c, col, v, X)
		return
	}
	switch k {
	case 0:
		drawNerdLive(c, col, v, X)
	case 1:
		drawObLive(c, col, v)
	case 2:
		drawThudLive(c, col, v)
	case 3:
		drawFboxLive(c, col, v, X)
	case 4:
		drawDrumLive(c, col, v, X[0], drumPiece(X[3][3]))
	case 5:
		drawMod26Live(c, col, v)
	case 6:
		drawFMLive(c, col, v, X)
	case 7:
		drawWavyLive(c, col, v, X)
	case 8:
		drawJuneLive(c, col, v, X)
	}
}

// drawNerdLive: the nine drawbars as they're pulled (B3 colours: brown for the subharmonics,
// black for the fifths and thirds), the registration, the model, the rotary and vibrato.
func drawNerdLive(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	b := nerdBars(X)
	top, bot := gy0+16, gy1-4
	W := (gx1 - gx0 - 8) / 9
	for i, n := range b {
		x, w := gx0+4+float64(i)*W+W*0.18, W*0.64
		c.RoundRectLine(x, top, w, bot-top, 3, 1, uFaint, 0.6)
		h := 9 + (bot-top-9)*float64(n)/8
		bc, al := uint32(uText), 0.85
		switch i {
		case 0, 1:
			bc = 0xA0643C
		case 4, 6, 7:
			bc, al = uDim, 0.7
		}
		if n == 0 {
			al *= 0.35
		}
		c.RoundRect(x, top, w, h, 3, bc, al)
		c.Text(x+w/2, top+h-5, fmt.Sprint(n), gfx.Small, uBG, gfx.Center|gfx.Mid)
	}
	c.Text(gx0+4, gy0+6, nerdModelNames[max(0, min(3, int(math.Round(v[0]*3))))]+"  "+nerdReg(b), gfx.Small, uText, gfx.Left|gfx.Mid)
	s := "ROTARY " + nerdRotNames[max(0, min(2, int(math.Round(v[2]*2))))]
	if vb := nerdVibNames[max(0, min(6, int(math.Round(v[3]*6))))]; vb != "OFF" {
		s += "  ·  " + vb
	}
	c.Text(gx1-4, gy0+6, s, gfx.Small, col, gfx.Right|gfx.Mid)
}

// drawObLive: 99OB's filter in its TYPE, where FREQ sits (solid) and where MOD takes it (faint).
func drawObLive(c *gfx.Canvas, col uint32, v [4]float64) {
	top, bot := gy0+16, gy1-4
	fc, typ := thudCutoffHz(v[0]), obType(v[3])
	if mod := v[2] * v[2] * 7; mod > 0.05 {
		xs, ys := obResponse(fc*math.Pow(2, mod), typ, v[1], top, bot)
		c.Polyline(xs, ys, 1, col, 0.3)
	}
	xs, ys := obResponse(fc, typ, v[1], top, bot)
	c.Polyline(xs, ys, 2, col, 1)
	c.Line(gx0+4, top+(bot-top)*18/60, gx1-4, top+(bot-top)*18/60, 1, uFaint, 0.5) // 0 dB
	c.Text(gx0+4, gy0+6, thudCutoffP("").show(v[0]), gfx.Small, uText, gfx.Left|gfx.Mid)
	c.Text(gx1-4, gy0+6, obTypeNames[typ], gfx.Small, col, gfx.Right|gfx.Mid)
}

// harmonics: the first n harmonic levels (0..1) of a wave, by a small DFT.
func harmonics(f func(p float64) float64, n int) []float64 {
	const N = 256
	out := make([]float64, n)
	mx := 1e-9
	for h := 1; h <= n; h++ {
		var re, im float64
		for i := 0; i < N; i++ {
			p := float64(i) / N
			x := f(p)
			re += x * math.Cos(2*math.Pi*float64(h)*p)
			im += x * math.Sin(2*math.Pi*float64(h)*p)
		}
		out[h-1] = math.Hypot(re, im)
		mx = math.Max(mx, out[h-1])
	}
	for i := range out {
		out[i] /= mx
	}
	return out
}

// ladderCurve: a 4-pole ladder's response, 20 Hz .. 20 kHz across the graph,
// +18 .. -42 dB from top to bot (comp as in BassLadder).
func ladderCurve(fc, k, comp, top, bot float64) (xs, ys []float64) {
	W := gx1 - gx0 - 8
	for x := 0.0; x <= W; x++ {
		w := 20 * math.Pow(1000, x/W) / fc
		re, im := 1.0, 0.0 // (1 + jw)^4 + k
		for i := 0; i < 4; i++ {
			re, im = re-im*w, im+re*w
		}
		re += k
		db := 20 * math.Log10((1+comp*k)/math.Hypot(re, im))
		db = math.Max(-42, math.Min(18, db))
		xs = append(xs, gx0+4+x)
		ys = append(ys, top+(bot-top)*(18-db)/60)
	}
	return
}

// drawThudLive: THUD's filter, 20 Hz .. 20 kHz: where CUTOFF sits (solid),
// where the EG takes it (faint), and the resonance peak.
func drawThudLive(c *gfx.Canvas, col uint32, v [4]float64) {
	k := v[2] * 4.15
	top, bot := gy0+16, gy1-4
	resp := func(fc float64) ([]float64, []float64) { return ladderCurve(fc, k, 0.95, top, bot) }
	fc := thudCutoffHz(v[0])
	if eg := thudEgOct(v[1]); math.Abs(eg) > 0.05 {
		xs, ys := resp(fc * math.Pow(2, eg))
		c.Polyline(xs, ys, 1, col, 0.3)
	}
	xs, ys := resp(fc)
	c.Polyline(xs, ys, 2, col, 1)
	c.Line(gx0+4, top+(bot-top)*18/60, gx1-4, top+(bot-top)*18/60, 1, uFaint, 0.5) // 0 dB
	c.Text(gx0+4, gy0+6, thudCutoffP("").show(v[0]), gfx.Small, uText, gfx.Left|gfx.Mid)
	c.Text(gx1-4, gy0+6, "EG "+thudEgP("").show(v[1]), gfx.Small, col, gfx.Right|gfx.Mid)
}

// fboxResponse: the 12 dB multimode's response at fc for MODE m and RES (as the engine mixes it),
// 20 Hz .. 20 kHz across the graph, +18 .. -42 dB from top to bot.
func fboxResponse(fc, m, res, top, bot float64) (xs, ys []float64) {
	kq := math.Max(0.03, 2*math.Pow(1-res, 1.6)-0.15*math.Pow(res, 12))
	mm := math.Max(0, math.Min(1, m)) * 3
	var wl, wh, wb float64
	switch {
	case mm < 1:
		wl, wh = 1, mm
	case mm < 2:
		wl, wh = 2-mm, 1
	default:
		wh, wb = 3-mm, mm-2
	}
	W := gx1 - gx0 - 8
	for x := 0.0; x <= W; x++ {
		w := 20 * math.Pow(1000, x/W) / fc
		// H(jw) = (wl + wh*0.75*(jw)^2 + wb*b*(jw)) / ((jw)^2 + kq*jw + 1)
		nr, ni := wl-wh*0.75*w*w, wb*(1.2+0.8*kq)*w
		dr, di := 1-w*w, kq*w
		db := 20 * math.Log10(math.Hypot(nr, ni)/math.Hypot(dr, di)+1e-9)
		db = math.Max(-42, math.Min(18, db))
		xs = append(xs, gx0+4+x)
		ys = append(ys, top+(bot-top)*(18-db)/60)
	}
	return
}

// drawFboxLive: FBOX's filter in its MODE, where FREQ sits (solid) and where EG 1 takes it (faint).
func drawFboxLive(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	top, bot := gy0+16, gy1-4
	fc := thudCutoffHz(v[0])
	if eg := thudEgOct(X[3][2]); math.Abs(eg) > 0.05 {
		xs, ys := fboxResponse(fc*math.Pow(2, eg), v[2], v[1], top, bot)
		c.Polyline(xs, ys, 1, col, 0.3)
	}
	xs, ys := fboxResponse(fc, v[2], v[1], top, bot)
	c.Polyline(xs, ys, 2, col, 1)
	c.Line(gx0+4, top+(bot-top)*18/60, gx1-4, top+(bot-top)*18/60, 1, uFaint, 0.5) // 0 dB
	c.Text(gx0+4, gy0+6, fboxFreqP("").show(v[0]), gfx.Small, uText, gfx.Left|gfx.Mid)
	c.Text(gx1-4, gy0+6, fboxModeP("").show(v[2])+" 12 DB", gfx.Small, col, gfx.Right|gfx.Mid)
}

// drawDrumLive: one hit of the piece as the engine shapes it: its envelope
// (ATTACK, DECAY) filled with its wave: the kick's falling pitch, noise for the rest.
func drawDrumLive(c *gfx.Canvas, col uint32, v, L [4]float64, piece int) {
	top, bot := gy0+16, gy1-4
	mid, amp := (top+bot)/2, (bot-top)/2*0.9
	atk, dec := 0.0005*math.Pow(400, v[3]), 0.01*math.Pow(300, v[2])
	T := math.Min(3, math.Max(0.25, atk+dec*0.8))
	W := gx1 - gx0 - 8
	r := rand.New(rand.NewSource(int64(piece) + 1))
	var xs, ys, ex, ey []float64
	ph := 0.0
	for x := 0.0; x <= W*2; x++ { // two points a pixel: the kick's cycles stay smooth
		t := x / (W * 2) * T
		e := t / atk
		if t >= atk {
			e = math.Exp(-6.9 * (t - atk) / dec)
		}
		var s float64
		if piece == 0 || piece == 3 {
			f0 := 30 * math.Pow(4, v[0])
			if piece == 3 {
				f0 = 60 * math.Pow(6.6, v[0])
			}
			jump := v[1] * 40 * math.Exp(-t/(0.004+v[1]*v[1]*0.06))
			ph += f0 * math.Pow(2, jump/12) * T / (W * 2)
			s = math.Sin(2 * math.Pi * ph)
		} else {
			s = r.Float64()*2 - 1
		}
		xs = append(xs, gx0+4+x/2)
		ys = append(ys, mid-amp*e*s)
		ex = append(ex, gx0+4+x/2)
		ey = append(ey, mid-amp*e)
	}
	c.Polyline(xs, ys, 1, col, 0.8)
	c.Polyline(ex, ey, 1.5, uText, 0.5)
	c.Text(gx0+4, gy0+6, drumPieceNames[piece], gfx.Small, uText, gfx.Left|gfx.Mid)
	c.Text(gx1-4, gy0+6, fmt.Sprintf("%.2f S", T), gfx.Small, uDim, gfx.Right|gfx.Mid)
}

// drawMod26Live: the S&H's random steps (taller with S&H) over MOD26's filter,
// a plain ladder that thins out with RESONANCE, like the 2600's 4012.
func drawMod26Live(c *gfx.Canvas, col uint32, v [4]float64) {
	top, bot := gy0+16, gy1-4
	xs, ys := ladderCurve(mod26CutoffHz(v[0])*math.Pow(2, 6*v[3]*0.5), v[1]*4.3, 0, top, bot)
	c.Polyline(xs, ys, 1, col, 0.3)
	xs, ys = ladderCurve(mod26CutoffHz(v[0]), v[1]*4.3, 0, top, bot)
	c.Polyline(xs, ys, 2, col, 1)
	r := rand.New(rand.NewSource(26))
	W := gx1 - gx0 - 8
	mid, h := top+18.0, 14*v[2]
	px, py := 0.0, mid
	for i := 0; i < 16; i++ {
		x := gx0 + 4 + W*float64(i)/16
		y := mid - h*(r.Float64()*2-1)
		if i > 0 {
			c.Line(px, py, x, py, 2, uText, 0.25+0.6*v[2])
			c.Line(x, py, x, y, 1, uText, 0.25+0.6*v[2])
		}
		px, py = x, y
	}
	c.Line(px, py, gx1-4, py, 2, uText, 0.25+0.6*v[2])
	c.Text(gx0+4, gy0+6, mod26CutoffP("").show(v[0]), gfx.Small, uText, gfx.Left|gfx.Mid)
	c.Text(gx1-4, gy0+6, "S&H "+pct(v[2]), gfx.Small, col, gfx.Right|gfx.Mid)
}

// drawFMLive: the algorithm as the DX7's panel draws it: the carriers (filled, heard) on the bottom
// row, each modulator above what it modulates; the feedback loop; the ratios.
func drawFMLive(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	alg := dxAlg(v[0])
	mod, car := dxMod[alg], dxCar[alg]
	const bw, bh, gap = 24.0, 16.0, 6.0
	var depth [6]int
	for op := 0; op < 6; op++ { // targets are lower operators: done before
		for t := 0; t < op; t++ {
			if mod[op]&(1<<t) != 0 {
				depth[op] = max(depth[op], depth[t]+1)
			}
		}
	}
	var px, py [6]float64
	ncar := 0
	for op := 0; op < 6; op++ {
		if car&(1<<op) != 0 {
			px[op] = float64(ncar) * (bw + gap)
			ncar++
		}
	}
	for op := 0; op < 6; op++ {
		if car&(1<<op) != 0 {
			continue
		}
		sx, nt := 0.0, 0.0
		for t := 0; t < op; t++ {
			if mod[op]&(1<<t) != 0 {
				sx += px[t]
				nt++
			}
		}
		px[op] = sx / nt
		for o := 0; o < op; o++ { // no two boxes on one spot
			if car&(1<<o) == 0 && depth[o] == depth[op] && math.Abs(px[o]-px[op]) < bw+gap-0.5 {
				px[op] = px[o] + bw + gap
			}
		}
	}
	minx, maxx := 1e9, -1e9
	for op := 0; op < 6; op++ {
		minx, maxx = math.Min(minx, px[op]), math.Max(maxx, px[op]+bw)
	}
	ox := (gx0+gx1)/2 - (minx+maxx)/2
	for op := 0; op < 6; op++ {
		px[op] += ox
		py[op] = gy1 - 4 - bh - float64(depth[op])*(bh+8)
	}
	for op := 0; op < 6; op++ {
		for t := 0; t < op; t++ {
			if mod[op]&(1<<t) != 0 {
				lv := X[op][1]
				c.Line(px[op]+bw/2, py[op]+bh, px[t]+bw/2, py[t], 0.6+1.4*lv, uText, 0.2+0.5*lv)
			}
		}
	}
	if fb := dxFb[alg]; v[1] > 0.02 { // the feedback: a loop on the side
		s, d := fb[0], fb[1]
		x := math.Max(px[s], px[d]) + bw + 3
		al := 0.3 + 0.6*v[1]
		c.Line(px[s]+bw, py[s]+bh/2, x, py[s]+bh/2, 1, uText, al)
		c.Line(x, py[s]+bh/2, x, py[d]-3, 1, uText, al)
		c.Line(x, py[d]-3, px[d]+bw/2, py[d]-3, 1, uText, al)
		c.Line(px[d]+bw/2, py[d]-3, px[d]+bw/2, py[d], 1, uText, al)
	}
	for op := 0; op < 6; op++ {
		carrier := car&(1<<op) != 0
		al := 0.15 + 0.25*X[op][1]
		tc := uint32(uText)
		if carrier {
			al, tc = 0.45+0.5*X[op][1], uBG
		}
		c.RoundRect(px[op], py[op], bw, bh, 4, col, al)
		c.Text(px[op]+bw/2, py[op]+bh/2, fmt.Sprint(op+1), gfx.Small, tc, gfx.Center|gfx.Mid)
	}
	c.Text(gx0+4, gy0+6, fmt.Sprintf("ALGORITHM %d", alg+1), gfx.Small, uText, gfx.Left|gfx.Mid)
	if v[1] > 0.02 {
		c.Text(gx1-4, gy0+6, "FEEDBACK "+fmt.Sprint(int(math.Round(v[1]*7))), gfx.Small, col, gfx.Right|gfx.Mid)
	}
}

// drawWavyLive: WAVY's filter in its TYPE, where CUTOFF sits (solid) and where the EG takes it (faint).
func drawWavyLive(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	top, bot := gy0+16, gy1-4
	fc := thudCutoffHz(v[0])
	typ := max(0, min(3, int(math.Round(v[3]*3))))
	resp := func(fc float64) ([]float64, []float64) {
		if typ == 0 {
			return ladderCurve(fc, v[1]*4.1, 0.6, top, bot)
		}
		kq := math.Max(0.03, 2-1.97*v[1])
		return svfResponse(fc, typ-1, kq, 0.9+kq*0.6, top, bot)
	}
	if eg := thudEgOct(v[2]); math.Abs(eg) > 0.05 {
		xs, ys := resp(fc * math.Pow(2, eg))
		c.Polyline(xs, ys, 1, col, 0.3)
	}
	xs, ys := resp(fc)
	c.Polyline(xs, ys, 2, col, 1)
	c.Line(gx0+4, top+(bot-top)*18/60, gx1-4, top+(bot-top)*18/60, 1, uFaint, 0.5) // 0 dB
	c.Text(gx0+4, gy0+6, thudCutoffP("").show(v[0]), gfx.Small, uText, gfx.Left|gfx.Mid)
	s := ""
	for o := 0; o < 3; o++ {
		if X[o][2] > 0.01 {
			if s != "" {
				s += " + "
			}
			s += wavyTableNames[wavyTable(X[o][0])]
		}
	}
	c.Text(gx1-4, gy0+6, wavyTypeNames[typ]+"  ·  "+s, gfx.Small, col, gfx.Right|gfx.Mid)
}

// drawADSR: an envelope (attack, decay, sustain, a held moment, release) across the graph
func drawADSR(c *gfx.Canvas, col uint32, atk, dec, sus, rel, top, bot float64) float64 {
	hold := math.Max(0.1, (atk+dec)*0.5)
	T := atk + dec + hold + rel
	eg := func(t float64) float64 {
		switch {
		case t < atk:
			return t / atk
		case t < atk+dec+hold:
			return sus + (1-sus)*math.Exp(-6.9*(t-atk)/dec)
		}
		return (sus + (1-sus)*math.Exp(-6.9*(dec+hold)/dec)) * math.Exp(-6.9*(t-atk-dec-hold)/rel)
	}
	var xs, ys []float64
	W := gx1 - gx0 - 8
	for x := 0.0; x <= W; x++ {
		xs = append(xs, gx0+4+x)
		ys = append(ys, bot-(bot-top-6)*eg(x/W*T))
	}
	c.Polyline(xs, ys, 2, col, 1)
	return T
}

func (a *app) graphOsc(c *gfx.Canvas) {
	k := a.instKind()
	if k < 0 {
		a.graphModel(c, tcol(a.proj.Track))
		return
	}
	d := a.idef(k)
	col := d.col
	X := a.layerVals()
	v := [4]float64{a.val("v1"), a.val("v2"), a.val("v3"), a.val("v4")}
	sel := a.oscSel()
	n := len(d.osc)
	if n > 1 {
		w := math.Min(70, (gx1-gx0-8)/float64(n))
		for i, ly := range d.osc {
			x := gx0 + 4 + float64(i)*(w+2)
			if i == sel {
				c.RoundRect(x, gy0, w, 13, 6.5, col, 0.95)
				c.Text(x+w/2, gy0+6.5, ly.name, gfx.Small, uBG, gfx.Center|gfx.Mid)
			} else {
				c.RoundRectLine(x, gy0, w, 13, 6.5, 1, uFaint, 1)
				c.Text(x+w/2, gy0+6.5, ly.name, gfx.Small, uDim, gfx.Center|gfx.Mid)
			}
		}
	}
	top, bot := gy0+18, gy1-2
	mid := (top + bot) / 2
	amp := (bot - top) / 2
	L := X[sel]
	wave := func(f func(p float64) float64, cycles, a, w float64, cc uint32, al float64) {
		var xs, ys []float64
		W := gx1 - gx0 - 8
		for x := 0.0; x <= W; x++ {
			xs = append(xs, gx0+4+x)
			ys = append(ys, mid-amp*a*f(x/W*cycles))
		}
		c.Polyline(xs, ys, w, cc, al)
	}
	info := func(s string) {
		y := gy0 + 6
		if n > 1 {
			y = gy0 + 22
		}
		c.Text(gx1-4, y, s, gfx.Small, uDim, gfx.Right|gfx.Mid)
	}
	_ = v
	if f, ok := instOscDraw[k]; ok {
		f(c, col, v, X, sel, info)
		return
	}
	switch k {
	case 5: // MOD26
		pw2 := 0.5 - 0.45*X[1][1]
		pulse := func(w float64) func(p float64) float64 {
			return func(p float64) float64 {
				if math.Mod(p, 1) < w {
					return 1
				}
				return -1
			}
		}
		saw := func(p float64) float64 { return 2*math.Mod(p, 1) - 1 }
		switch sel {
		case 0: // VCO 1 square, bent by VCO 2's sine (CROSS-MOD)
			cm := X[0][1] * X[0][1]
			bent := func(p float64) float64 { return pulse(0.5)(p + cm*0.25*math.Sin(2*math.Pi*p*1.5)) }
			wave(bent, 3, 0.85*math.Max(0.08, X[0][2]), 2, col, 1)
			info(tuneP("").show(X[0][0]))
		case 1:
			wave(pulse(pw2), 3, 0.85*math.Max(0.08, X[1][2]), 2, col, 1)
			info(fmt.Sprintf("PW %d%%", int(pw2*100+0.5)))
		case 2:
			w3 := X[2][1]
			f := saw
			if w3 >= 0.04 {
				f = pulse(0.5 - 0.42*w3)
			}
			wave(f, 3, 0.85*math.Max(0.08, X[2][2]), 2, col, 1)
			info(tuneP("").show(X[2][0]))
		default: // MOD: the ring modulator (VCO 1 saw x VCO 2 sine) and the noise
			ring := func(p float64) float64 { return saw(p) * math.Sin(2*math.Pi*p*2.5) }
			wave(ring, 2, 0.9*math.Max(0.06, X[3][0]), 2, col, 1)
			r := rand.New(rand.NewSource(5))
			for i := 0; i < int(60*X[3][1]); i++ {
				c.Circle(gx0+4+r.Float64()*(gx1-gx0-8), mid+(r.Float64()*2-1)*amp*0.8, 1, uText, 0.3+0.4*X[3][2])
			}
			info("CLOCK " + instDefs[5].osc[3].alt.show(X[3][3]))
		}
	case 8: // JUNE (0.16.8)
		pmode := int(math.Round(math.Max(0, math.Min(1, X[1][1])) * 2))
		pw := 0.5
		if pmode == 1 {
			pw = 0.5 - 0.45*X[1][0]
		}
		wv := int(math.Round(math.Max(0, math.Min(1, X[0][0])) * 3))
		frac := func(p float64) float64 { return p - math.Floor(p) }
		sq := func(p, w float64) float64 {
			if frac(p) < w {
				return 1 - (2*w - 1)
			}
			return -1 - (2*w - 1)
		}
		dco := func(w float64) func(p float64) float64 {
			return func(p float64) float64 {
				y := 0.0
				if wv == 1 || wv == 3 {
					y += 0.5 * sq(p, w)
				}
				if wv >= 2 {
					y += 0.5 * (2*frac(p) - 1)
				}
				return y + 0.5*X[0][1]*sq(p/2, 0.5)
			}
		}
		switch sel {
		case 0: // the DCO: the buttons' waves and the sub mixed, the noise as dots
			wave(dco(pw), 4, 0.8, 2, col, 1)
			r := rand.New(rand.NewSource(5))
			for i := 0; i < int(60*X[0][2]); i++ {
				c.Circle(gx0+4+r.Float64()*(gx1-gx0-8), mid+(r.Float64()*2-1)*amp*0.8, 1, uText, 0.5)
			}
			s := juneWaveNames[wv]
			if X[0][1] > 0.005 {
				s += " + SUB"
			}
			if o := int(math.Round(math.Max(0, math.Min(1, X[0][3])) * 2)); o != 1 {
				s += "  ·  " + []string{"OCTAVE DOWN", "", "OCTAVE UP"}[o]
			}
			info(s)
		case 1: // PWM: the pulse at its width (MAN) or the range the LFO / ENV sweeps it over
			if pmode != 1 && X[1][0] > 0.005 {
				wave(func(p float64) float64 { return sq(p, 0.5-0.45*X[1][0]) }, 3, 0.8, 1, col, 0.3)
			}
			wave(func(p float64) float64 { return sq(p, pw) }, 3, 0.8, 2, col, 1)
			s := []string{"LFO", "MAN", "ENV"}[pmode]
			if pmode == 1 {
				s += fmt.Sprintf("  ·  %d%%", int(pw*100+0.5))
			}
			if X[1][2] > 0.005 {
				s += "  ·  VIBRATO " + june10("", "").show(X[1][2])
			}
			info(s)
		case 2: // the LFO over 2.5 seconds from the key: a triangle, faded in by DELAY
			hz := 0.3 * math.Pow(20/0.3, X[2][0])
			dly := 2 * X[2][1]
			wave(func(t float64) float64 {
				g := 1.0
				if dly > 0.01 {
					g = math.Max(0, math.Min(1, (t-0.5*dly)/(0.5*dly)))
				}
				return g * (1 - 4*math.Abs(frac(t*hz)-0.5))
			}, 2.5, 0.8, 2, col, 1)
			info(juneRateP("").show(X[2][0]) + "  ·  DELAY " + juneDelayP("").show(X[2][1]))
		default: // VCF + VCA: the HPF, 20 Hz .. 20 kHz
			h := int(math.Round(math.Max(0, math.Min(1, X[3][0])) * 3))
			fc := []float64{0, 180, 450, 1100}[h]
			var xs, ys []float64
			W := gx1 - gx0 - 8
			for x := 0.0; x <= W; x++ {
				f := 20 * math.Pow(1000, x/W)
				db := 0.0
				if fc > 0 {
					db = 20 * math.Log10((f/fc)/math.Hypot(1, f/fc))
				}
				xs = append(xs, gx0+4+x)
				ys = append(ys, top+(bot-top)*(-db)/42)
			}
			c.Polyline(xs, ys, 2, col, 1)
			s := fmt.Sprintf("HPF %d", h)
			if fc > 0 {
				s += fmt.Sprintf("  ·  %d HZ", int(fc))
			}
			if X[3][2] >= 0.5 {
				s += "  ·  ENV INVERTED"
			}
			s += "  ·  VCA " + []string{"ENV", "GATE"}[int(math.Round(math.Max(0, math.Min(1, X[3][3]))))]
			info(s)
		}
	case 1: // 99OB
		pw := obPW(X[0][1])
		r2 := math.Pow(2, (tuneSemis(X[1][0], 24)+(X[2][0]-0.5)*0.5)/12)
		ow1, ow2 := obWave(X[0][0]), obWave(X[1][1])
		w1 := func(p float64) float64 { return obWaveAt(ow1, p, pw) }
		w2 := func(p float64) float64 { return obWaveAt(ow2, p*r2, pw) }
		sync := X[1][3] >= 0.5
		if sync {
			w2 = func(p float64) float64 { return obWaveAt(ow2, math.Mod(p, 1)*r2, pw) }
		}
		switch sel {
		case 0: // OSC 1, bent by OSC 2's saw (X-MOD)
			xm := X[0][3] * X[0][3] * 24
			f := w1
			if xm > 0.01 {
				f = func(p float64) float64 { return obWaveAt(ow1, p*math.Pow(2, xm*(2*math.Mod(p*r2, 1)-1)*0.5/12), pw) }
			}
			wave(f, 3, 0.85*math.Max(0.08, X[0][2]), 2, col, 1)
			s := obWaveNames[ow1]
			if ow1 >= 2 {
				s += fmt.Sprintf("  ·  %d%%", int(pw*100+0.5))
			}
			if xm > 0.01 {
				s += "  ·  X-MOD"
			}
			info(s)
		case 1: // OSC 2; with SYNC it starts again each time OSC 1 comes round
			if sync {
				wave(w1, 3, 0.6, 1, col, 0.25)
			}
			wave(w2, 3, 0.85*math.Max(0.08, X[1][2]), 2, col, 1)
			s := obWaveNames[ow2] + "  ·  " + tuneP("").show(X[1][0])
			if sync {
				s = "SYNC  ·  " + s
			}
			info(s)
		case 2: // CONTROL: the two together, OSC 2 off by DETUNE, the noise
			wave(w1, 3, 0.7, 1, col, 0.35)
			wave(w2, 3, 0.85, 2, col, 1)
			r := rand.New(rand.NewSource(5))
			for i := 0; i < int(60*X[2][2]); i++ {
				c.Circle(gx0+4+r.Float64()*(gx1-gx0-8), mid+(r.Float64()*2-1)*amp*0.8, 1, uText, 0.5)
			}
			s := "VINTAGE " + pct(X[2][1])
			if X[2][3] >= 0.5 {
				s += "  ·  F-ENV > OSC 2"
			}
			info(s)
		default: // FILTER EG
			T := drawADSR(c, col, 0.0005*math.Pow(8000, X[3][0]), 0.005*math.Pow(1200, X[3][1]), X[3][2], 0.005*math.Pow(1200, X[3][3]), top, bot)
			info(fmt.Sprintf("%.2f S", T))
		}
	case 2: // THUD
		r2 := math.Pow(2, tuneSemis(X[0][2], 12)/12)
		v1w := func(p float64) float64 { return thudWaveAt(X[0][0], p) }
		v2w := func(p float64) float64 { return thudWaveAt(X[0][1], p*r2) }
		switch sel {
		case 0: // the two VCOs
			wave(v2w, 2, 0.7, 1, col, 0.35)
			wave(v1w, 2, 0.9, 2, col, 1)
			info(thudFreqP("").show(X[0][2]))
		case 1: // the mix into the filter: past 2/3 it flattens (overload)
			l1, l2 := X[1][0], X[1][1]
			mix := func(p float64) float64 { return math.Tanh((v1w(p)*l1 + v2w(p)*l2) * 1.4) }
			wave(mix, 2, 0.9, 2, col, 1)
			if l1+l2 > 1.33 {
				info("OVERLOAD")
			} else {
				info("GLIDE " + thudGlideP("").show(X[1][2]) + " / OCT")
			}
		default: // FILTER EG
			atk, dec := 0.0005*math.Pow(8000, X[2][0]), 0.005*math.Pow(1200, X[2][1])
			sus := X[2][2]
			T := math.Max(0.3, (atk+dec)*1.6)
			eg := func(t float64) float64 {
				if t < atk {
					return t / atk
				}
				return sus + (1-sus)*math.Exp(-6.9*(t-atk)/dec)
			}
			var xs, ys []float64
			W := gx1 - gx0 - 8
			for x := 0.0; x <= W; x++ {
				xs = append(xs, gx0+4+x)
				ys = append(ys, bot-(bot-top-6)*eg(x/W*T))
			}
			c.Polyline(xs, ys, 2, col, 1)
			info(fmt.Sprintf("%.2f S", T))
		}
	case 0: // NERD
		b := nerdBars(X)
		model, tone := max(0, min(3, int(math.Round(v[0]*3)))), X[1][3]
		if sel < 3 { // the whole organ (bright) and this layer's three bars on their own (faint)
			var only [9]int
			copy(only[sel*3:sel*3+3], b[sel*3:sel*3+3])
			full := func(p float64) float64 { return nerdTone(model, b, tone, p) }
			pk := 0.01
			for i := 0; i < 400; i++ {
				pk = math.Max(pk, math.Abs(full(float64(i)/200)))
			}
			wave(func(p float64) float64 { return nerdTone(model, only, tone, p) }, 2, 0.9/pk, 1, col, 0.4)
			wave(full, 2, 0.9/pk, 2, col, 1)
			info(nerdModelNames[model] + "  " + nerdReg(b))
		} else { // PERC: its decay over the held drawbars
			lev, tau := X[3][0]*X[3][0], 0.05*math.Pow(8, X[3][1])
			T := 1.2
			W := gx1 - gx0 - 8
			c.Line(gx0+4, bot-(bot-top-6)*0.35, gx1-4, bot-(bot-top-6)*0.35, 1, uText, 0.3)
			if lev > 0.0001 {
				var xs, ys []float64
				for x := 0.0; x <= W; x++ {
					xs = append(xs, gx0+4+x)
					ys = append(ys, bot-(bot-top-6)*(0.35+0.65*math.Min(1, lev*1.1)*math.Exp(-x/W*T/tau)))
				}
				c.Polyline(xs, ys, 2, col, 1)
			}
			s := "OFF"
			if lev > 0.0001 {
				s = map[bool]string{false: "2ND", true: "3RD"}[X[3][2] >= 0.5] + map[bool]string{false: "  ·  SINGLE", true: "  ·  POLY"}[X[3][3] >= 0.5]
			}
			if model != 0 {
				s = "B3 ONLY"
			}
			info(s)
		}
	case 3: // FBOX
		switch sel {
		case 0: // VCO 1, bent by VCO 2's square (XMOD)
			xm := X[0][1] * X[0][1] * 24
			r2 := math.Pow(2, tuneSemis(X[1][0], 60)/12)
			if xm > 0.01 {
				bent := func(p float64) float64 {
					sq := 1.0
					if math.Mod(p*r2, 1) >= 0.5 {
						sq = -1
					}
					return fboxWaveAt(X[0][0], p*math.Pow(2, xm*sq*0.5/12))
				}
				wave(bent, 3, 0.85*math.Max(0.08, X[0][2]), 2, col, 1)
				info("XMOD " + pct(X[0][1]))
			} else {
				wave(func(p float64) float64 { return fboxWaveAt(X[0][0], p) }, 3, 0.85*math.Max(0.08, X[0][2]), 2, col, 1)
				info(fboxWaveP("").show(X[0][0]))
			}
		case 1: // VCO 2; with SYNC it starts again each time VCO 1 comes round
			r2 := math.Pow(2, tuneSemis(X[1][0], 60)/12)
			f := func(p float64) float64 { return fboxWaveAt(X[1][1], p*r2) }
			if X[1][3] >= 0.5 {
				f = func(p float64) float64 { return fboxWaveAt(X[1][1], math.Mod(p, 1)*r2) }
				wave(func(p float64) float64 { return fboxWaveAt(X[0][0], p) }, 3, 0.6, 1, col, 0.25)
			}
			wave(f, 3, 0.85*math.Max(0.08, X[1][2]), 2, col, 1)
			s := fboxTuneP("").show(X[1][0])
			if X[1][3] >= 0.5 {
				s = "SYNC " + s
			}
			info(s)
		case 2: // VCO 3 (faint, it is not in the mixer), its SUB an octave down, and the noise
			tri := func(p float64) float64 { return 1 - 4*math.Abs(math.Mod(p, 1)-0.5) }
			wave(tri, 4, 0.6, 1, col, 0.3)
			sub := func(p float64) float64 {
				if math.Mod(p, 1) < 0.5 {
					return 1
				}
				return -1
			}
			wave(sub, 2, 0.85*math.Max(0.08, X[2][1]), 2, col, 1)
			r := rand.New(rand.NewSource(7))
			for i := 0; i < int(60*X[2][2]); i++ {
				c.Circle(gx0+4+r.Float64()*(gx1-gx0-8), mid+(r.Float64()*2-1)*amp*0.8, 1, uText, 0.5)
			}
			info(fboxTuneP("").show(X[2][0]))
		default: // EG 1
			atk, dec := 0.0005*math.Pow(8000, X[3][0]), 0.005*math.Pow(1200, X[3][1])
			sus := X[3][3]
			T := math.Max(0.3, (atk+dec)*1.6)
			eg := func(t float64) float64 {
				if t < atk {
					return t / atk
				}
				return sus + (1-sus)*math.Exp(-6.9*(t-atk)/dec)
			}
			var xs, ys []float64
			W := gx1 - gx0 - 8
			for x := 0.0; x <= W; x++ {
				xs = append(xs, gx0+4+x)
				ys = append(ys, bot-(bot-top-6)*eg(x/W*T))
			}
			c.Polyline(xs, ys, 2, col, 1)
			info(fmt.Sprintf("%.2f S  ·  %s", T, thudEgP("").show(X[3][2])))
		}
	case 4: // DRUM: the piece's source
		piece := drumPiece(X[3][3])
		switch piece {
		case 0, 3:
			dr := X[0][0]
			f := func(p float64) float64 {
				p -= math.Floor(p)
				tri := 1 - 4*math.Abs(p-0.5)
				sine := math.Sin(math.Pi / 2 * tri)
				if dr < 0.5 {
					return tri + (sine-tri)*dr*2
				}
				g := 1 + (dr-0.5)*22
				return math.Tanh(sine*g) / math.Tanh(g)
			}
			wave(f, 2, 0.9, 2, col, 1)
		default:
			r := rand.New(rand.NewSource(int64(piece)))
			hold := 1 + int(6*(1-X[0][0]))
			if piece == 1 {
				hold = 1
			}
			nz := 0.0
			f := func(p float64) float64 {
				if int(p*140)%hold == 0 {
					nz = r.Float64()*2 - 1
				}
				return nz
			}
			wave(f, 1, 0.8, 1, col, 0.9)
		}
		info(drumPieceNames[piece])

	case 6: // FM: this operator at its ratio and level (the others faint), and its envelope
		car := dxCar[dxAlg(v[0])]
		sine := func(p float64) float64 { return math.Sin(2 * math.Pi * p) }
		for i := 0; i < 6; i++ {
			if i != sel {
				wave(sine, 2*math.Min(8, dxRatio(X[i][0])), 0.8*math.Max(0.05, X[i][1]), 1, col, 0.12)
			}
		}
		wave(sine, 2*math.Min(12, dxRatio(L[0])), 0.92*math.Max(0.05, L[1]), 2, col, 1)
		var xs, ys []float64
		W := gx1 - gx0 - 8
		dec := 0.03 * math.Pow(100, L[2])
		for x := 0.0; x <= W; x += 2 {
			e := 1.0
			if L[2] <= 0.97 {
				e = math.Exp(-(x / W * 3) / dec)
			}
			xs = append(xs, gx0+4+x)
			ys = append(ys, bot-(bot-top)*e*math.Max(0.05, L[1]))
		}
		c.Polyline(xs, ys, 1.2, uText, 0.55)
		role := "MODULATOR"
		if car&(1<<sel) != 0 {
			role = "CARRIER (HEARD)"
		}
		info(fmt.Sprintf("RATIO %.2f  ·  LEVEL %d  ·  %s", dxRatio(L[0]), dxLevel(L[1]), role))
	case 7: // WAVY
		switch {
		case sel < 3: // the table as a stack of its waves, this oscillator's place in it bright
			tb := wavyTable(L[0])
			W := gx1 - gx0 - 40
			for j := 7; j >= 0; j-- {
				pos := float64(j) / 7
				dx, dy := float64(j)*4, -float64(j)*5
				var xs, ys []float64
				for x := 0.0; x <= W; x += 2 {
					xs = append(xs, gx0+8+dx+x)
					ys = append(ys, mid+12+dy-amp*0.45*wavyAt(tb, pos, x/W))
				}
				c.Polyline(xs, ys, 1, col, 0.18)
			}
			j := L[1] * 7
			var xs, ys []float64
			for x := 0.0; x <= W; x++ {
				xs = append(xs, gx0+8+j*4+x)
				ys = append(ys, mid+12-j*5-amp*0.45*wavyAt(tb, L[1], x/W))
			}
			c.Polyline(xs, ys, 2, col, math.Max(0.25, math.Min(1, 0.3+L[2])))
			info(fmt.Sprintf("%s  ·  WAVE %d", wavyTableNames[tb], int(math.Round(L[1]*63))))
		case sel == 3: // the wave envelope: where each oscillator is in its table, over time
			Wv := [4]float64{X[3][0], X[3][1], X[3][2], X[3][3]}
			depth := (Wv[0] - 0.5) * 2
			T := math.Min(12, 0.05*math.Pow(200, Wv[1])*2.2)
			W := gx1 - gx0 - 8
			for o := 2; o >= 0; o-- {
				var xs, ys []float64
				for x := 0.0; x <= W; x++ {
					pos := math.Max(0, math.Min(1, X[o][1]+depth*wavyEnv(Wv, o, x/W*T)))
					xs = append(xs, gx0+4+x)
					ys = append(ys, bot-(bot-top-6)*pos)
				}
				c.Polyline(xs, ys, map[bool]float64{true: 2, false: 1}[o == 0], col, []float64{1, 0.55, 0.3}[o])
			}
			info(fmt.Sprintf("%s  ·  %.1f S", wavyModeNames[max(0, min(3, int(math.Round(Wv[2]*3))))], T))
		case sel == 4: // the three layered: each faint, their sum bright
			f := func(o int) func(p float64) float64 {
				r := math.Pow(2, tuneSemis(X[o][3], 24)/12)
				return func(p float64) float64 { return wavyAt(wavyTable(X[o][0]), X[o][1], p*r) * X[o][2] }
			}
			for o := 0; o < 3; o++ {
				wave(f(o), 2, 0.6, 1, col, 0.25)
			}
			sum := func(p float64) float64 { return math.Tanh((f(0)(p) + f(1)(p) + f(2)(p)) * 0.75) }
			wave(sum, 2, 0.9, 2, col, 1)
			s := fmt.Sprintf("FM %s", pct(X[4][0]))
			if X[4][3] >= 0.5 {
				s += "  ·  SYNC"
			}
			info(s)
		default:
			T := drawADSR(c, col, 0.0005*math.Pow(8000, X[5][0]), 0.005*math.Pow(1200, X[5][1]), X[5][2], 0.005*math.Pow(1200, X[5][3]), top, bot)
			info(fmt.Sprintf("%.2f S", T))
		}
	}
}

func (a *app) graphLFO(c *gfx.Canvas, col uint32) {
	shape := math.Max(0, math.Min(1, a.val("lfo_shape"))) * 4
	depth := a.val("wobble_depth")
	div := divNames[int(a.val("wobble_div"))]
	cycles := map[string]float64{"1/32": 16, "1/16T": 12, "1/16": 8, "1/8T": 6, "1/8": 4, "1/8D": 2.67, "1/4T": 3, "1/4": 2, "1/4D": 1.33, "1/2": 1, "1/1": 0.5}[div]
	if k := a.instKind(); k >= 0 {
		col = instDefs[k].col
	}
	r := rand.New(rand.NewSource(5))
	sh := r.Float64()*2 - 1
	last := -1
	mid := (gy0+gy1)/2 + 4
	var xs, ys []float64
	w := gx1 - gx0 - 70
	s0 := min(3, int(shape))
	sx := shape - float64(s0)
	for i := 0; i < 140; i++ {
		x := float64(i) / 139
		ph := math.Mod(x*cycles, 1)
		if nn := int(x * cycles); nn != last {
			last, sh = nn, r.Float64()*2-1
		}
		at := func(k int) float64 {
			switch k {
			case 1:
				q := math.Mod(ph+0.25, 1)
				return 1 - 4*math.Abs(q-0.5)
			case 2:
				q := math.Mod(ph+0.75, 1)
				return 1 - 2*q
			case 3:
				if ph >= 0.5 {
					return -1
				}
				return 1
			case 4:
				return sh
			}
			return math.Cos(2 * math.Pi * ph)
		}
		b := at(s0)
		if sx > 1e-4 {
			b += (at(s0+1) - b) * sx
		}
		xs = append(xs, gx0+4+x*w)
		ys = append(ys, mid-(gy1-gy0-22)/2*math.Max(0.04, depth)*b)
	}
	if a.lfoFilter { // 0.9.43: the cutoff it moves around, and how far
		cut := a.val("cutoff")
		cy := gy1 - 4 - (gy1-gy0-18)*cut
		span := (gy1 - gy0 - 22) / 2 * depth
		for i := range ys {
			ys[i] = math.Max(gy0+14, math.Min(gy1-2, cy-(mid-ys[i])/math.Max(1e-6, (gy1-gy0-22)/2*math.Max(0.04, depth))*span))
		}
		c.Line(gx0+4, cy, gx0+4+w, cy, 1, uText, 0.45)
		c.Text(gx0+8, gy1-8, fmt.Sprintf("CUTOFF %s  ·  RES %s", pct(cut), pct(a.val("resonance"))), gfx.Label, uDim, gfx.Left|gfx.Mid)
		if a.val("resonance") > 0.02 {
			c.Circle(gx0+4+w, cy, 2+5*a.val("resonance"), col, 0.3+0.6*a.val("resonance"))
		}
	}
	c.FillUnder(xs, ys, gy1, col, 0.2)
	c.Polyline(xs, ys, 1.8, col, 1)
	tgt := lfoTargets[int(a.val("lfo_target"))]
	tw := gfx.Small.Width(tgt) + 14
	c.Line(gx0+4+w, mid, gx1-tw-2, mid, 1.4, col, 1)
	c.RoundRect(gx1-tw, mid-11, tw, 22, 11, col, 0.9)
	c.Text(gx1-tw/2, mid, tgt, gfx.Small, uBG, gfx.Center|gfx.Mid)
	c.Text(gx0+4, gy0+6, lfoShapeName(a.val("lfo_shape"))+" · "+div+" · SYNCED", gfx.Small, uDim, gfx.Left|gfx.Mid)
}

// graphGainComp (0.9.41): what goes in against what comes out: the gain
// lifts the line, the compressor bends it over its threshold, the ceiling
// rounds it at the top.
func (a *app) graphGainComp(c *gfx.Canvas, col uint32) {
	if k := a.instKind(); k >= 0 {
		col = instDefs[k].col
	}
	gain, comp := a.val("gain"), a.val("comp")
	x0, x1, y0, y1 := gx0+30, gx0+150, gy0+4, gy1-4
	c.RoundRectLine(x0, y0, x1-x0, y1-y0, 4, 1, uFaint, 1)
	c.Line(x0, y1, x1, y0, 0.8, uFaint, 1) // unity
	var xs, ys []float64
	thr := -6 - 24*comp
	ratio := 1.5 + 8.5*comp
	for i := 0; i <= 60; i++ {
		in := -36 + 36*float64(i)/60 // dB
		g := in + 24*gain
		if comp > 0.001 {
			over := math.Max(0, g-thr)
			g = g - over*(1-1/ratio) + (-thr)*(1-1/ratio)
		}
		lin := math.Pow(10, g/20)
		if lin > 0.7 {
			lin = 0.7 + 0.3*math.Tanh((lin-0.7)/0.3)
		}
		out := 20 * math.Log10(math.Max(1e-4, lin))
		xs = append(xs, x0+(x1-x0)*float64(i)/60)
		ys = append(ys, y1-(y1-y0)*math.Max(0, math.Min(1, (out+36)/36)))
	}
	c.FillUnder(xs, ys, y1, col, 0.2)
	c.Polyline(xs, ys, 2, col, 1)
	if comp > 0.001 {
		tx := x0 + (x1-x0)*math.Max(0, math.Min(1, (thr-24*gain+36)/36))
		c.Line(tx, y0+2, tx, y1, 1, uText, 0.35)
		c.Text(tx, y1-6, "THRESH", gfx.Label, uDim, gfx.Center|gfx.Mid)
	}
	c.Text(x0-4, y0+6, "OUT", gfx.Label, uFaint, gfx.Right|gfx.Mid)
	c.Text(x1, y1+8, "IN", gfx.Label, uFaint, gfx.Right|gfx.Mid)
	// a bar per stage: how much each adds
	lab := func(y float64, name, val string, n float64) {
		c.Text(x1+18, y, name, gfx.Small, uDim, gfx.Left|gfx.Mid)
		c.RoundRect(x1+70, y-3, 60, 6, 3, uPanel2, 1)
		c.RoundRect(x1+70, y-3, math.Max(6, 60*n), 6, 3, col, 0.3+0.7*n)
		c.Text(gx1-4, y, val, gfx.Small, uText, gfx.Right|gfx.Mid)
	}
	lab(gy0+14, "GAIN", pGain.show(gain), gain)
	lab(gy0+34, "COMP", pComp.show(comp), comp)
	lab(gy0+54, "ATTACK", pCompAtk.show(a.val("comp_attack")), a.val("comp_attack"))
	lab(gy0+74, "RELEASE", pCompRel.show(a.val("comp_release")), a.val("comp_release"))
}

// ------------------------------------------------------------------ JUNE (0.16.8)

var (
	juneWaveNames   = []string{"OFF", "PULSE", "SAW", "BOTH"}
	juneChorusNames = []string{"OFF", "I", "II"}
)

// june10: a slider as the Juno's panel and its manual's charts number it, 0-10
func june10(key, label string) param {
	return param{key: key, label: label, max: 1, show: func(v float64) string { return fmt.Sprintf("%.1f", v*10) }}
}

// juneCutoffHz: FREQ at C4, as the engine sets it (12 Hz .. 24 kHz)
func juneCutoffHz(v float64) float64 { return 12 * math.Pow(2, 11*v) }

func juneFreqP(key string) param {
	return param{key: key, label: "FREQ", max: 1, show: func(v float64) string {
		if hz := juneCutoffHz(v); hz < 1000 {
			return fmt.Sprintf("%d HZ", int(hz+0.5))
		} else {
			return fmt.Sprintf("%.1f KHZ", hz/1000)
		}
	}}
}

func juneRateP(key string) param {
	return param{key: key, label: "RATE", max: 1, show: func(v float64) string {
		return fmt.Sprintf("%.1f HZ", 0.3*math.Pow(20/0.3, v))
	}}
}

func juneDelayP(key string) param {
	return param{key: key, label: "DELAY", max: 1, show: func(v float64) string {
		if v < 0.005 {
			return "OFF"
		}
		return fmt.Sprintf("%.1f S", 2*v)
	}}
}

// drawJuneLive: the VCF, 20 Hz .. 20 kHz: where FREQ sits at C4 (solid), where the ENV takes it
// (faint), the resonance peak; the DCO's waves and the chorus above.
func drawJuneLive(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	k := v[1] * 4.6
	top, bot := gy0+16, gy1-4
	resp := func(fc float64) ([]float64, []float64) { return ladderCurve(fc, k, 0.6, top, bot) }
	fc := juneCutoffHz(v[0])
	if env := 9 * v[2]; env > 0.05 {
		if X[3][2] >= 0.5 {
			env = -env
		}
		xs, ys := resp(fc * math.Pow(2, env))
		c.Polyline(xs, ys, 1, col, 0.3)
	}
	xs, ys := resp(fc)
	c.Polyline(xs, ys, 2, col, 1)
	c.Line(gx0+4, top+(bot-top)*18/60, gx1-4, top+(bot-top)*18/60, 1, uFaint, 0.5) // 0 dB
	c.Text(gx0+4, gy0+6, juneFreqP("").show(v[0]), gfx.Small, uText, gfx.Left|gfx.Mid)
	src := juneWaveNames[int(math.Round(math.Max(0, math.Min(1, X[0][0]))*3))]
	if X[0][1] > 0.005 {
		src += " + SUB"
	}
	if X[0][2] > 0.005 {
		src += " + NOISE"
	}
	ch := "CHORUS " + juneChorusNames[int(math.Round(math.Max(0, math.Min(1, v[3]))*2))]
	c.Text(gx1-4, gy0+6, src+"  ·  "+ch, gfx.Small, col, gfx.Right|gfx.Mid)
}

// 0.18.1: what a VOICE picture can read besides the knobs: the track's level as it sounds
// (0..1, from the mixer's meter) and a clock in seconds, for motion while notes play. The
// screen keeps redrawing while Level is up.
var voiceLive struct{ Level, T float64 }

var liveT0 = time.Now()

// voiceLevel: the current track's meter, 0..1 over -48..0 dB (0 when it's quiet or stale)
func (a *app) voiceLevel() float64 {
	d := &a.dsp.mt
	d.mu.Lock()
	b, at := d.lv[a.proj.Track], d.lvAt
	d.mu.Unlock()
	if time.Since(at) > 300*time.Millisecond || b == 0 {
		return 0
	}
	return math.Max(0, math.Min(1, (float64(b)/255*60-12)/48))
}
