package main

// 0.17.0 HEXD (kind 12, engine 36), after the Erica Synths x Hexinverter HexDrums
// (Instruments/HEX DRUMS.pdf). Like DRUM: the sound (INSTRUMENT K2) is the piece, x33 holds it
// (piece / 9) and picks the model in dsp/inst_hexd.h; each piece names its own knobs.
// The CRASH and RIDE are samples on the HexDrums: here they are synthesised.

import (
	"fmt"
	"math"
	"math/cmplx"
	"math/rand"

	"fmstep/internal/gfx"
)

var hexdPieceNames = []string{"BD1", "BD2", "MACHINE", "SNARE", "CLAP", "RIM", "CL HAT", "OP HAT", "CRASH", "RIDE"}

const hexdCol = 0x7FA8D0

func hexdPiece(x33 float64) int { return max(0, min(9, int(math.Round(x33*9)))) }

func hexdHz(key, label string, lo, ratio float64) param {
	return param{key: key, label: label, max: 1, show: func(v float64) string { return hzShow(lo * math.Pow(ratio, v)) }}
}

func hexdTuneSemis(x, rng float64) float64 { // TuneSemis in dsp/instruments.h
	st := (x - 0.5) * 2 * rng
	r := math.Round(st)
	f := st - r
	return r + 4*f*f*f
}

func hexdBi(key, label string) param { // an attenuverter: centre 0
	return param{key: key, label: label, max: 1, show: func(v float64) string {
		d := int(math.Round((v - 0.5) * 200))
		if d == 0 {
			return "0"
		}
		return fmt.Sprintf("%+d", d)
	}}
}

func hexdPieceDef(piece int) instDef {
	const style = "HEXDRUMS · BD1, BD2, MACHINE, SNARE, CLAP, RIM, HATS, CYMBALS"
	drive := cont("v4", "DRIVE")
	d := instDef{name: "HEXD", style: style, col: hexdCol, vAlt: 2,
		vHint: "THE SOUND (INSTRUMENT K2) IS THE PIECE  ·  SHIFT + K3  DRIVE"}
	switch piece {
	case 0: // BD1, the BD9
		d.v = [4]param{hexdHz("v1", "PITCH", 25, 16), msParam("v2", "PITCH DECAY", 0.004, 0.4), msParam("v3", "DECAY", 0.04, 4), drive}
		d.osc = []oscLayer{{"BD9", [3]param{{key: "o1", label: "AMOUNT", max: 1, show: func(v float64) string {
			return fmt.Sprintf("+%d ST", int(v*48+0.5))
		}}, cont("o2", "CLICK"), cont("o3", "SUB")}, ptr(stepParam("o4", "WAVE", 2, []string{"SINE", "SQUARE"})), 2}}
		d.oHint = "AMOUNT: HOW FAR THE PITCH DECAY SWEEPS  ·  SUB: A SQUARE AN OCTAVE DOWN  ·  SHIFT + K3  WAVE"
	case 1: // BD2, the twin-T
		d.v = [4]param{hexdHz("v1", "PITCH", 20, 12.5), hexdHz("v2", "TONE", 60, 250), msParam("v3", "DECAY", 0.04, 3), drive}
		d.osc = []oscLayer{{"TWIN-T", [3]param{cont("o1", "ACCENT"), {key: "o2", label: "BEND", max: 1, show: func(v float64) string {
			return fmt.Sprintf("+%.1f ST", 12*math.Log2(1+v))
		}}, msParam("o3", "BEND TIME", 0.004, 0.1)}, nil, 0}}
		d.oHint = "ACCENT: THE TRIGGER'S SPIKE, PUSHING THE TWIN-T  ·  BEND: THE START'S PITCH FALL"
	case 2: // MACHINE
		d.v = [4]param{hexdHz("v1", "PITCH", 40, 25), {key: "v2", label: "DETUNE", max: 1, show: func(v float64) string {
			return fmt.Sprintf("%+.1f ST", hexdTuneSemis(v, 36))
		}}, msParam("v3", "DECAY", 0.02, 4), drive}
		d.osc = []oscLayer{
			{"MEMBRANE", [3]param{cont("o1", "MEMB 1"), cont("o2", "MEMB 2"), {key: "o3", label: "AMOUNT", max: 1, show: func(v float64) string {
				return fmt.Sprintf("+%d ST", int(v*36+0.5))
			}}}, ptr(msParam("o4", "PITCH DECAY", 0.005, 1)), 2},
			{"SNAPPY", [3]param{hexdHz("x10", "NOISE PITCH", 300, 160), {key: "x11", label: "NOISE DECAY", max: 1, show: func(v float64) string {
				if v >= 0.97 {
					return "DRONE"
				}
				return msParam("", "", 0.005, 3).show(v / 0.97)
			}}, cont("x12", "NOISE LEVEL")}, ptr(cont("x13", "CLICK")), 2},
		}
		d.oHint = "MEMBRANE: TWO TRIANGLE VCOS  ·  SNAPPY: NOISE  ·  NOISE DECAY FULL: DRONES WHILE HELD"
	case 3: // SNARE
		d.v = [4]param{hexdHz("v1", "SHELL PITCH", 75, 4), {key: "v2", label: "SNAPPY", max: 1, show: func(v float64) string {
			switch {
			case v < 0.01:
				return "SHELL"
			case v > 0.99:
				return "SNAPPY"
			}
			return pct(v)
		}}, msParam("v3", "DECAY", 0.003, 10), {key: "v4", label: "TONE", max: 1, show: func(v float64) string {
			return fmt.Sprintf("%d%% 330", int(v*100+0.5))
		}}}
		d.vHint = "THE SOUND (INSTRUMENT K2) IS THE PIECE  ·  SHIFT + K3  TONE (THE FIXED SINE)"
		d.osc = []oscLayer{{"SNAPPY", [3]param{hexdHz("o1", "CUTOFF", 300, 40), stepParam("o2", "FILTER", 2, []string{"HP", "BP"}),
			stepParam("o3", "RESONANCE", 3, []string{"MILD", "MEDIUM", "SELF-OSC"})}, ptr(cont("o4", "DRIVE")), 2}}
		d.oHint = "THE SNAPPY NOISE'S 12 DB FILTER  ·  SHIFT + K3  DRIVE"
	case 4: // CLAP
		d.v = [4]param{{key: "v1", label: "PITCH", max: 1, show: func(v float64) string {
			if v > 0.99 {
				return "WHITE"
			}
			return hzShow(400 * math.Pow(120, v))
		}}, {key: "v2", label: "SUSTAIN", max: 1, show: func(v float64) string {
			switch {
			case v < 0.01:
				return "SILENT"
			case v > 0.99:
				return "HOLD"
			}
			return pct(v)
		}}, msParam("v3", "REVERB DECAY", 0.05, 2), drive}
		d.osc = []oscLayer{{"CLAP", [3]param{hexdHz("o1", "CUTOFF", 300, 27), stepParam("o2", "FILTER", 2, []string{"OFF", "ON"}),
			stepParam("o3", "REVERB", 3, []string{"OFF", "INT", "EXT"})}, ptr(msParam("o4", "SPREAD", 0.006, 0.018)), 2}}
		d.oHint = "REVERB INT: BEFORE THE FILTER, EXT: AFTER IT  ·  SHIFT + K3  SPREAD (OURS)"
	case 5: // RIM
		d.v = [4]param{cont("v1", "PITCH"), hexdHz("v2", "CUTOFF", 100, 120), msParam("v3", "MOD DECAY", 0.005, 1.5), cont("v4", "RESONANCE")}
		d.vHint = "THE SOUND (INSTRUMENT K2) IS THE PIECE  ·  SHIFT + K3  RESONANCE"
		d.osc = []oscLayer{{"RIM", [3]param{stepParam("o1", "MODE", 3, []string{"HI", "LOW", "CLV"}), stepParam("o2", "FILTER", 3, []string{"LP", "BP", "HP"}),
			hexdBi("o3", "FILTER MOD")}, ptr(cont("o4", "DRIVE")), 2}}
		d.oHint = "FILTER MOD: THE MOD DECAY ENVELOPE ON THE CUTOFF, EITHER WAY  ·  SHIFT + K3  DRIVE"
	case 6, 7: // CL HAT, OP HAT
		dec := msParam("v3", "DECAY", 0.03, 4.98)
		if piece == 6 {
			dec = msParam("v3", "DECAY", 0.01, 0.4)
		}
		d.v = [4]param{{key: "v1", label: "TUNE", max: 1, show: func(v float64) string {
			return fmt.Sprintf("%+.1f ST", (v-0.5)*24)
		}}, hexdHz("v2", "CUTOFF", 2000, 7), dec, drive}
		d.osc = []oscLayer{{"HATS", [3]param{stepParam("o1", "FILTER", 2, []string{"OFF", "ON"}), cont("o2", "NOISE"), cont("o3", "RESONANCE")}, nil, 0}}
		d.oHint = "SIX SQUARES (THE 808'S) AND NOISE INTO THE BAND-PASS  ·  TUNE, NOISE, RESONANCE: OURS"
	default: // CRASH, RIDE (synthesised)
		d.v = [4]param{{key: "v1", label: "PITCH", max: 1, show: func(v float64) string {
			return fmt.Sprintf("%+.1f ST", (v-0.5)*24)
		}}, cont("v2", "COLOUR"), msParam("v3", "DECAY", 0.15, 6), drive}
		var alt *param
		if piece == 9 {
			alt = ptr(stepParam("o4", "LOOP", 2, []string{"OFF", "ON"}))
		}
		d.osc = []oscLayer{{hexdPieceNames[piece], [3]param{cont("o1", "METAL"), cont("o2", "BELL"), cont("o3", "STICK")}, alt, 2}}
		d.oHint = "SYNTHESISED (SAMPLES ON THE HEXDRUMS)  ·  METAL: RING-MODULATED SQUARES AGAINST NOISE"
		if piece == 9 {
			d.oHint = "SYNTHESISED  ·  SHIFT + K3  LOOP: THE HIT REPEATS AS THE DECAY FALLS"
		}
	}
	return d
}

var hexdParts = func() (ps [10]instDef) {
	for i := range ps {
		ps[i] = hexdPieceDef(i)
	}
	return
}()

var hexdDef = hexdParts[0]

func init() {
	instPiece[12] = func(x33 float64) *instDef { return &hexdParts[hexdPiece(x33)] }
	instVoiceDraw[12] = func(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
		drawHexdLive(c, col, v, X, hexdPiece(X[3][3]))
	}
	instOscDraw[12] = drawHexdOsc
	instLayer[12] = "SECTION"
}

// hexdHit: one hit of the piece, roughly as the engine shapes it: the sample at t and its envelope
func hexdHit(piece int, v [4]float64, X [6][4]float64) (T float64, f func(t, w float64, ph *float64, dt float64) (float64, float64)) {
	L := X[0]
	k60 := func(t, sec float64) float64 { return math.Exp(-6.9 * t / sec) }
	switch piece {
	case 0:
		f0, pd, dec := 25*math.Pow(16, v[0]), 0.004*math.Pow(100, v[1]), 0.04*math.Pow(100, v[2])
		return dec, func(t, w float64, ph *float64, dt float64) (float64, float64) {
			*ph += f0 * math.Pow(2, L[0]*48*math.Exp(-t/pd)/12) * dt
			s := math.Sin(2 * math.Pi * *ph)
			if L[3] >= 0.5 {
				s = math.Copysign(0.8, s)
			}
			e := k60(t, dec)
			return s*e + L[1]*w*math.Exp(-t/0.0012), e
		}
	case 1:
		f0, dec, bt := 20*math.Pow(12.5, v[0]), 0.04*math.Pow(75, v[2]), 0.004*math.Pow(25, L[2])
		return dec, func(t, w float64, ph *float64, dt float64) (float64, float64) {
			*ph += f0 * (1 + L[1]*math.Exp(-t/bt)) * dt
			e := k60(t, dec)
			return math.Sin(2*math.Pi**ph) * e, e
		}
	case 2:
		f0, dec := 40*math.Pow(25, v[0]), 0.02*math.Pow(200, v[2])
		nd := 0.005 * math.Pow(600, X[1][1]/0.97)
		if X[1][1] >= 0.97 {
			nd = 3
		}
		return math.Max(dec, nd), func(t, w float64, ph *float64, dt float64) (float64, float64) {
			*ph += f0 * math.Pow(2, L[2]*36*math.Exp(-t/(0.005*math.Pow(200, L[3])))/12) * dt
			e, en := k60(t, dec), k60(t, nd)*X[1][2]
			return math.Sin(2*math.Pi**ph)*e*0.8 + w*en*0.8, math.Max(e, en)
		}
	case 3:
		f0, dec := 75*math.Pow(4, v[0]), 0.003*math.Pow(3333, v[2])
		return math.Max(0.45*(1-v[1]), dec*v[1]), func(t, w float64, ph *float64, dt float64) (float64, float64) {
			*ph += f0 * dt
			es, en := k60(t, 0.45)*(1-v[1]), k60(t, dec)*v[1]
			return math.Sin(2*math.Pi**ph)*es + w*en, math.Max(es, en)
		}
	case 4:
		sp := 0.006 * math.Pow(3, L[3])
		rd := 0.05 * math.Pow(40, v[2])
		rev := int(math.Round(L[2] * 2))
		b := (v[1] - 0.5) * 2
		T := 4 * sp
		if rev > 0 {
			T += rd
		}
		return T, func(t, w float64, ph *float64, dt float64) (float64, float64) {
			k := math.Min(3, math.Floor(t/sp))
			tau := sp * 0.33
			if k == 3 {
				tau = 0.012
			}
			e := math.Max(0, math.Min(1, math.Exp(-(t-k*sp)/tau)+math.Min(b, 0)+math.Max(b, 0)))
			if rev > 0 {
				e += 0.4 * math.Max(0, math.Min(1, k60(t, rd)+math.Min(b, 0)+math.Max(b, 0)))
			}
			return w * e, e
		}
	case 5:
		dec := 0.005 * math.Pow(300, v[2])
		return dec, func(t, w float64, ph *float64, dt float64) (float64, float64) {
			*ph += 450 * dt
			e := k60(t, dec)
			return math.Tanh(1.8*math.Sin(2*math.Pi**ph)) * e, e
		}
	case 6, 7:
		dec := 0.03 * math.Pow(166, v[2])
		if piece == 6 {
			dec = 0.01 * math.Pow(40, v[2])
		}
		return dec, func(t, w float64, ph *float64, dt float64) (float64, float64) { e := k60(t, dec); return w * e, e }
	}
	dec := 0.15 * math.Pow(40, v[2])
	loop := piece == 9 && L[3] >= 0.5
	return dec, func(t, w float64, ph *float64, dt float64) (float64, float64) {
		e := k60(t, dec)
		p := t
		if loop {
			p = math.Mod(t, 0.22)
		}
		inner := 0.7*math.Exp(-p/1.2) + L[2]*math.Exp(-p/0.008)
		return w * e * math.Min(1, inner), e
	}
}

// drawHexdLive: one hit of the piece: its envelope filled with its sound (the kicks' falling
// pitch, the shell, noise for the rest), the piece's name and length.
func drawHexdLive(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64, piece int) {
	top, bot := gy0+16, gy1-4
	mid, amp := (top+bot)/2, (bot-top)/2*0.9
	T0, f := hexdHit(piece, v, X)
	T := math.Min(3, math.Max(0.25, T0*0.8))
	W := gx1 - gx0 - 8
	r := rand.New(rand.NewSource(int64(piece) + 12))
	var xs, ys, ex, ey []float64
	ph, dt := 0.0, T/(W*2)
	for x := 0.0; x <= W*2; x++ {
		t := x * dt
		s, e := f(t, r.Float64()*2-1, &ph, dt)
		xs = append(xs, gx0+4+x/2)
		ys = append(ys, mid-amp*math.Max(-1, math.Min(1, s)))
		ex = append(ex, gx0+4+x/2)
		ey = append(ey, mid-amp*math.Min(1, e))
	}
	c.Polyline(xs, ys, 1, col, 0.8)
	c.Polyline(ex, ey, 1.5, uText, 0.5)
	c.Text(gx0+4, gy0+6, hexdPieceNames[piece], gfx.Small, uText, gfx.Left|gfx.Mid)
	c.Text(gx1-4, gy0+6, fmt.Sprintf("%.2f S", T0), gfx.Small, uDim, gfx.Right|gfx.Mid)
}

// hexdSvfDb: the 12 dB state-variable filter's response (mode 0 LP, 1 BP normalised, 2 HP) at f
func hexdSvfDb(f, fc, k float64, mode int) float64 {
	s := complex(0, f/fc)
	den := 1 + complex(k, 0)*s + s*s
	var h complex128
	switch mode {
	case 0:
		h = 1 / den
	case 1:
		h = complex(k, 0) * s / den
	default:
		h = s * s / den
	}
	return 20 * math.Log10(cmplx.Abs(h)+1e-9)
}

// hexdCurve: a filter's response, 50 Hz .. 20 kHz across, -36 .. +18 dB down
func hexdCurve(c *gfx.Canvas, top, bot float64, db func(f float64) float64, col uint32, w, al float64) {
	var xs, ys []float64
	W := gx1 - gx0 - 8
	for x := 0.0; x <= W; x++ {
		f := 50 * math.Pow(400, x/W)
		d := math.Max(-36, math.Min(18, db(f)))
		xs = append(xs, gx0+4+x)
		ys = append(ys, top+(bot-top)*(18-d)/54)
	}
	c.Polyline(xs, ys, w, col, al)
}

func hexdFreqLine(c *gfx.Canvas, top, bot, f, al float64, col uint32) {
	W := gx1 - gx0 - 8
	if f < 50 || f > 20000 {
		return
	}
	x := gx0 + 4 + W*math.Log(f/50)/math.Log(400)
	c.Line(x, bot, x, top+(bot-top)*0.3, 1.5, col, al)
}

// drawHexdOsc: the piece's layer: the kicks' waves, MACHINE's membranes and noise, the filters'
// responses (SNARE, CLAP, RIM, HATS), the cymbals' partials over their high-pass.
func drawHexdOsc(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64, sel int, info func(string)) {
	piece := hexdPiece(X[3][3])
	d := &hexdParts[piece]
	top, bot := gy0+18, gy1-2
	mid, amp := (top+bot)/2, (bot-top)/2
	W := gx1 - gx0 - 8
	L := X[0]
	wave := func(f func(p float64) float64, cycles, a float64) {
		var xs, ys []float64
		for x := 0.0; x <= W; x++ {
			xs = append(xs, gx0+4+x)
			ys = append(ys, mid-amp*a*f(x/W*cycles))
		}
		c.Polyline(xs, ys, 2, col, 1)
	}
	tri := func(p float64) float64 { q := p + 0.25; q -= math.Floor(q); return 1 - 4*math.Abs(q-0.5) }
	sq := func(p float64) float64 {
		if p-math.Floor(p) < 0.5 {
			return 1
		}
		return -1
	}
	switch piece {
	case 0: // the core (sine shaper or square) and the sub
		wave(func(p float64) float64 {
			core := math.Sin(math.Pi / 2 * tri(p))
			if L[3] >= 0.5 {
				core = 0.8 * sq(p)
			}
			return (core*0.85 + sq(p/2)*L[2]*0.55) / (0.85 + 0.55*L[2])
		}, 4, 0.85)
		info(d.osc[0].alt.show(L[3]) + "  " + d.osc[0].p[0].show(L[0]))
	case 1: // the damped sine with its bend
		wave(func(p float64) float64 {
			t := p / 6
			return math.Sin(2*math.Pi*p*(1+L[1]*math.Exp(-t/(0.05+L[2])))) * math.Exp(-2*t)
		}, 6, 0.85)
		info("BEND " + d.osc[0].p[1].show(L[1]))
	case 2:
		if sel == 0 { // two triangles, VCO 2 detuned
			ratio := math.Pow(2, hexdTuneSemis(v[1], 36)/12)
			n := math.Max(0.01, L[0]+L[1])
			wave(func(p float64) float64 { return (tri(p)*L[0] + tri(p*ratio)*L[1]) / n }, 3, 0.85)
			info(fmt.Sprintf("VCO 2 %+.1f ST", hexdTuneSemis(v[1], 36)))
		} else { // the snappy noise, held at its clock, decaying
			M := X[1]
			r := rand.New(rand.NewSource(7))
			step := math.Max(1, 24*(1-M[0]))
			nd := 0.25 + 3*M[1]
			var xs, ys []float64
			y := 0.0
			for x := 0.0; x <= W; x++ {
				if math.Mod(x, step) < 1 {
					y = r.Float64()*2 - 1
				}
				e := math.Exp(-x / W * 3 / nd)
				if M[1] >= 0.97 {
					e = 1
				}
				xs = append(xs, gx0+4+x)
				ys = append(ys, mid-amp*0.85*y*e*math.Max(0.1, M[2]))
			}
			c.Polyline(xs, ys, 1, col, 0.9)
			info(d.osc[1].p[1].show(M[1]))
		}
	case 3: // the snappy's HP / BP
		fc := 300 * math.Pow(40, L[0])
		k := []float64{1.4, 0.45, 0.04}[max(0, min(2, int(math.Round(L[2]*2))))]
		mode := 2
		if L[1] >= 0.5 {
			mode = 1
		}
		hexdCurve(c, top, bot, func(f float64) float64 { return hexdSvfDb(f, fc, k, mode) }, col, 2, 1)
		info(d.osc[0].p[1].show(L[1]) + " " + hzShow(fc))
	case 4: // the clap's bursts and reverb
		sp := 0.006 * math.Pow(3, L[3])
		rd := 0.05 * math.Pow(40, v[2])
		rev := int(math.Round(L[2] * 2))
		T := 4*sp + 0.15
		var xs, ys, rx, ry []float64
		for x := 0.0; x <= W; x++ {
			t := x / W * T
			k := math.Min(3, math.Floor(t/sp))
			tau := sp * 0.33
			if k == 3 {
				tau = 0.012
			}
			xs = append(xs, gx0+4+x)
			ys = append(ys, bot-(bot-top)*0.9*math.Exp(-(t-k*sp)/tau))
			rx = append(rx, gx0+4+x)
			ry = append(ry, bot-(bot-top)*0.4*math.Exp(-6.9*t/rd))
		}
		if rev > 0 {
			c.Polyline(rx, ry, 1.5, uText, 0.5)
		}
		c.Polyline(xs, ys, 2, col, 1)
		info("REVERB " + d.osc[0].p[2].show(L[2]))
	case 5: // the rim's filter, and where FILTER MOD takes it at the hit
		fc := 100 * math.Pow(120, v[1])
		k := 2 * math.Pow(0.008, v[3])
		mode := max(0, min(2, int(math.Round(L[1]*2))))
		fm := math.Max(30, math.Min(20000, fc*math.Pow(2, (L[2]-0.5)*12)))
		hexdCurve(c, top, bot, func(f float64) float64 { return hexdSvfDb(f, fm, k, mode) }, col, 1, 0.35)
		hexdCurve(c, top, bot, func(f float64) float64 { return hexdSvfDb(f, fc, k, mode) }, col, 2, 1)
		info(d.osc[0].p[0].show(L[0]) + " " + d.osc[0].p[1].show(L[1]))
	case 6, 7: // the six squares under the band-pass
		base := 205.3 * math.Pow(2, (v[0]-0.5)*2)
		for _, r := range []float64{1, 1.4827, 1.8003, 2.5461, 2.6303, 3.8968} {
			for h := 1.0; h <= 15; h += 2 { // a square's odd harmonics
				hexdFreqLine(c, top, bot, base*r*h, 0.5*(1-L[1])/h, uText)
			}
		}
		fc := 2000 * math.Pow(7, v[1])
		if L[0] >= 0.5 {
			k := 1.6 * math.Pow(0.08, L[2])
			hexdCurve(c, top, bot, func(f float64) float64 { return hexdSvfDb(f, fc, k, 1) }, col, 2, 1)
			info(hzShow(fc))
		} else {
			hexdCurve(c, top, bot, func(f float64) float64 { return 0 }, col, 2, 1)
			info("FILTER OFF")
		}
	default: // the cymbal's partials (metal and bell) over its high-pass
		pf := math.Pow(2, (v[0]-0.5)*2)
		base, bell := 330*pf, 520*pf
		R := []float64{1, 1.3826, 1.7231, 2.2617, 2.6964, 3.4385}
		if piece == 9 {
			base, bell = 470*pf, 620*pf
			R = []float64{1, 1.4142, 1.8611, 2.3125, 2.9483, 3.5791}
		}
		for i := 0; i < 6; i += 2 { // the ring-modulated pairs: sum and difference
			hexdFreqLine(c, top, bot, base*(R[i]+R[i+1]), 0.2+0.6*L[0], uText)
			hexdFreqLine(c, top, bot, base*math.Abs(R[i+1]-R[i]), 0.2+0.6*L[0], uText)
		}
		for _, b := range []float64{1, 2.08, 2.76, 3.52} {
			hexdFreqLine(c, top, bot, bell*b, 0.15+0.8*L[1], col)
		}
		fc := 1500 * math.Pow(5, v[1]) * pf
		hexdCurve(c, top, bot, func(f float64) float64 { return hexdSvfDb(f, fc, 1, 2) }, col, 2, 1)
		s := "COLOUR " + hzShow(fc)
		if piece == 9 && L[3] >= 0.5 {
			s = "LOOP  " + s
		}
		info(s)
	}
}
