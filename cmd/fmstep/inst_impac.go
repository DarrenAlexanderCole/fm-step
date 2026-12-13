package main

// 0.17.0 IMPAC (kind 10, engine 34), after the Arturia DrumBrute Impact
// (Instruments/drumbrute-impact_Manual_1_0_EN.pdf), the DSP in dsp/inst_impac.h. A drum machine
// like DRUM: the sound (INSTRUMENT K2) is the piece, x33 holds it (piece / 9) and the def follows
// it (instPiece). VOICE: the piece's two panel knobs, COLOR (OFF / ON: the Impact's Color, p34),
// SHIFT + K3 DIST (the output distortion). OSCILLATOR: the piece's insides, SHIFT + K3 ACCENT.

import (
	"fmt"
	"math"
	"math/rand"

	"fmstep/internal/gfx"
)

var impacPieceNames = []string{"KICK", "SNARE 1", "SNARE 2", "TOM HI", "TOM LO", "CYMBAL", "COWBELL", "CL HAT", "OP HAT", "FM DRUM"}

// the Color of each piece, as the Impact's chart names it (p34); the cowbell has none
var impacColorNames = []string{"DRIVE", "BODY", "CLAP", "DECAY", "DECAY", "CYM TONE", "", "CH DECAY", "HARMONICS", "PITCH ENV"}

func impacPiece(x33 float64) int { return max(0, min(9, int(math.Round(x33*9)))) }

func impacHz(key, label string, f func(v float64) float64) param {
	return param{key: key, label: label, max: 1, show: func(v float64) string {
		hz := f(v)
		if hz >= 1000 {
			return fmt.Sprintf("%.1f KHZ", hz/1000)
		}
		return fmt.Sprintf("%d HZ", int(hz+0.5))
	}}
}

func impacSemis(key, label string) param {
	return param{key: key, label: label, max: 1, show: func(v float64) string { return fmt.Sprintf("%+d ST", int(math.Round((v-0.5)*24))) }}
}

// impacDecay: each piece's DECAY range, seconds (as dsp/inst_impac.h)
var impacDecay = [10][2]float64{{0.08, 1.28}, {0.06, 0.48}, {0.05, 0.6}, {0.12, 0.6}, {0.156, 0.78}, {0.3, 3}, {0.08, 0.64}, {0.025, 0.1}, {0.15, 1.8}, {0.04, 1.6}}

func impacPieceDef(piece int) instDef {
	const style = "DRUMBRUTE IMPACT · KICK, SNARES, TOMS, CYMBAL, COWBELL, HATS, FM DRUM"
	dr := impacDecay[piece]
	decay := msParam("v2", "DECAY", dr[0], dr[1])
	color := stepParam("v3", "COLOR", 2, []string{"OFF", impacColorNames[piece]})
	dist := param{key: "v4", label: "DIST", max: 1, show: func(v float64) string {
		if v < 0.01 {
			return "OFF"
		}
		return pct(v)
	}}
	accent := ptr(cont("o4", "ACCENT"))
	d := instDef{name: "IMPAC", style: style, col: 0xC8C8C0, vAlt: 2,
		vHint: "THE SOUND (INSTRUMENT K2) IS THE PIECE  ·  K3 COLOR  ·  SHIFT + K3  DIST",
		oHint: "SHIFT + K3  ACCENT (A HIT OVER VELOCITY 108: LONGER, BRIGHTER)"}
	name := impacPieceNames[piece]
	layer := func(a, b, c param) []oscLayer { return []oscLayer{{name, [3]param{a, b, c}, accent, 2}} }
	switch piece {
	case 0: // KICK
		d.v = [4]param{impacHz("v1", "PITCH", func(v float64) float64 { return 38 * math.Pow(3, v) }), decay, color, dist}
		d.osc = layer(cont("o1", "SWEEP"), cont("o2", "CLICK"), cont("o3", "DRIVE"))
		d.oHint = "SWEEP: THE PITCH DROP  ·  DRIVE: HOW HARD THE COLOR DRIVES  ·  SHIFT + K3  ACCENT"
	case 1: // SNARE 1
		d.v = [4]param{cont("v1", "TONE/SNAP"), decay, color, dist}
		d.osc = layer(impacHz("o1", "TUNE", func(v float64) float64 { return 140 * math.Pow(2, 1.4*v) }), cont("o2", "SNAPPY"), cont("o3", "BODY"))
		d.vHint = "TONE/SNAP: THE DRUM AGAINST THE WIRES  ·  DECAY: THE SNAP  ·  SHIFT + K3  DIST"
		d.oHint = "BODY: HOW FAR THE COLOR LOWERS AND LENGTHENS IT  ·  SHIFT + K3  ACCENT"
	case 2: // SNARE 2
		d.v = [4]param{impacHz("v1", "TONE", func(v float64) float64 { return 500 * math.Pow(14, v) }), decay, color, dist}
		d.osc = layer(cont("o1", "RESONANCE"), cont("o2", "SWEEP"), cont("o3", "CLAP"))
		d.vHint = "TONE SWEEPS THE FILTER  ·  COLOR: CLAP  ·  SHIFT + K3  DIST"
		d.oHint = "CLAP: THE CLAPS' SPACING (7-15 MS)  ·  SHIFT + K3  ACCENT"
	case 3, 4: // TOM HI / LO
		k := 1.0
		if piece == 4 {
			k = 0.64
		}
		d.v = [4]param{impacHz("v1", "PITCH", func(v float64) float64 { return 90 * math.Pow(3.2, v) * k }), decay, color, dist}
		d.osc = layer(cont("o1", "SWEEP"), cont("o2", "SKIN"), cont("o3", "LONG"))
		d.oHint = "LONG: HOW MUCH LONGER THE COLOR MAKES IT  ·  SHIFT + K3  ACCENT"
	case 5: // CYMBAL
		d.v = [4]param{impacSemis("v1", "PITCH"), msParam("v2", "CYM DECAY", dr[0], dr[1]), color, dist}
		d.osc = layer(cont("o1", "METAL"), impacHz("o2", "BRIGHT", func(v float64) float64 { return 2000 * math.Pow(4.5, v) }), cont("o3", "TONE"))
		d.oHint = "METAL: NOISE > SIX SQUARES  ·  TONE: HOW FAR THE COLOR RINGS THEM  ·  SHIFT + K3  ACCENT"
	case 6: // COWBELL: no Color (p31)
		d.v = [4]param{impacHz("v1", "PITCH", func(v float64) float64 { return 540 * math.Pow(2, (v-0.5)*2) }), decay,
			impacHz("v3", "TONE", func(v float64) float64 { return 1000 * math.Pow(4, v) }), dist}
		d.osc = layer(param{key: "o1", label: "DETUNE", max: 1, show: func(v float64) string { return fmt.Sprintf("X%.2f", 1.2+0.6*v) }},
			cont("o2", "RESONANCE"), cont("o3", "RING"))
		d.vHint = "NO COLOR ON THE COWBELL  ·  TONE: ITS BAND  ·  SHIFT + K3  DIST"
		d.oHint = "DETUNE: THE TWO SQUARES (X1.48 THE CLASSIC)  ·  SHIFT + K3  ACCENT"
	case 7, 8: // CL HAT, OP HAT
		lbl, third := "DECAY", cont("o3", "LONG")
		if piece == 8 {
			lbl, third = "OH DECAY", cont("o3", "HARMONICS")
		}
		d.v = [4]param{impacHz("v1", "HATS TONE", func(v float64) float64 { return 3500 * math.Pow(3.5, v) }), msParam("v2", lbl, dr[0], dr[1]), color, dist}
		d.osc = layer(cont("o1", "METAL"), cont("o2", "RESONANCE"), third)
		d.oHint = "METAL: NOISE > SIX SQUARES  ·  SHIFT + K3  ACCENT"
	default: // FM DRUM
		d.v = [4]param{impacHz("v1", "CARRIER", func(v float64) float64 { return 30 * math.Pow(2, 6.5*v) }), decay, color, dist}
		d.osc = layer(impacHz("o1", "MOD PITCH", func(v float64) float64 { return 20 * math.Pow(2, 8*v) }), cont("o2", "FM AMOUNT"), cont("o3", "ENV DEPTH"))
		d.oHint = "ENV DEPTH: THE COLOR'S DOWNWARD SWEEP  ·  SHIFT + K3  ACCENT"
	}
	return d
}

var impacParts = func() (ps [10]instDef) {
	for i := range ps {
		ps[i] = impacPieceDef(i)
	}
	return
}()

// impacDef: IMPAC's slot in instDefs (its def follows the piece: instPiece)
var impacDef = impacParts[0]

// impacHit: one hit of the piece as dsp/inst_impac.h shapes it (roughly): its length, its
// envelope and its wave at t seconds (ph: the running phase, for the pitched pieces).
func impacHit(piece int, v, L [4]float64) (T float64, env func(t float64) float64, wave func(t, dt float64) float64) {
	color := v[2] >= 0.5
	dr := impacDecay[piece]
	dec := dr[0] * math.Pow(dr[1]/dr[0], v[1])
	knee := func(e float64) float64 { return e * (2 - e) }
	ex := func(t, d float64) float64 { return math.Exp(-6.9 * t / d) }
	r := rand.New(rand.NewSource(int64(piece) + 10))
	noise := func(float64, float64) float64 { return r.Float64()*2 - 1 }
	ph := 0.0
	sine := func(f func(t float64) float64) func(t, dt float64) float64 {
		return func(t, dt float64) float64 { ph += f(t) * dt; return math.Sin(2 * math.Pi * ph) }
	}
	switch piece {
	case 0:
		f0, sw := 38*math.Pow(3, v[0]), L[0]*30
		env = func(t float64) float64 { return knee(ex(t, dec)) }
		g := 1.0
		if color {
			g = 2 + L[2]*16
		}
		s := sine(func(t float64) float64 { return f0 * math.Pow(2, sw*math.Exp(-t/0.018)/12) })
		wave = func(t, dt float64) float64 { return math.Tanh(s(t, dt)*g) / math.Tanh(g) }
	case 1:
		body := 0.0
		if color {
			body = L[2]
		}
		td, sd := 0.11*(1+2.2*body), dec*(1+0.6*body)
		dec = math.Max(td, sd)
		ft := 140 * math.Pow(2, 1.4*L[0]-0.35*body)
		s := sine(func(float64) float64 { return ft })
		env = func(t float64) float64 {
			return math.Max((1.15*(1-v[0])+0.1)*ex(t, td), (0.15+1.1*v[0])*ex(t, sd)) / 1.25
		}
		wave = func(t, dt float64) float64 {
			a, b := (1.15*(1-v[0])+0.1)*ex(t, td), (0.15+1.1*v[0])*ex(t, sd)
			return (s(t, dt)*a + noise(t, dt)*b) / math.Max(1e-6, a+b)
		}
	case 2:
		if color {
			spc := 0.007 + L[2]*0.008
			env = func(t float64) float64 {
				if t < 3*spc {
					return math.Exp(-math.Mod(t, spc) / 0.0025)
				}
				return 0.75 * ex(t, dec*1.2)
			}
			dec *= 1.2
		} else {
			env = func(t float64) float64 { return ex(t, dec) }
		}
		wave = noise
	case 3, 4:
		if color {
			dec *= 1 + 3*L[2]
		}
		k := 1.0
		if piece == 4 {
			k = 0.64
		}
		f0, sw := 90*math.Pow(3.2, v[0])*k, L[0]*9
		env = func(t float64) float64 { return knee(ex(t, dec)) }
		wave = sine(func(t float64) float64 { return f0 * math.Pow(2, sw*math.Exp(-t/(0.04+dec*0.15))/12) })
	case 6:
		ring := 0.15 + 0.6*L[2]
		env = func(t float64) float64 { return ex(t, 0.025)*(1-ring) + ex(t, dec)*ring }
		f1, f2 := 540*math.Pow(2, (v[0]-0.5)*2), 540*math.Pow(2, (v[0]-0.5)*2)*(1.2+0.6*L[0])
		wave = func(t, _ float64) float64 {
			return 0.5 * (math.Copysign(1, math.Sin(2*math.Pi*f1*t)) + math.Copysign(1, math.Sin(2*math.Pi*f2*t)))
		}
	case 9:
		fc, fm, idx := 30*math.Pow(2, 6.5*v[0]), 20*math.Pow(2, 8*L[0]), L[1]*L[1]*1.6
		pe := 0.0
		if color {
			pe = 6 + L[2]*30
		}
		env = func(t float64) float64 { return knee(ex(t, dec)) }
		wave = func(t, dt float64) float64 {
			ph += fc * math.Pow(2, pe*math.Exp(-t/0.035)/12) * dt
			e := ex(t, dec)
			return math.Sin(2 * math.Pi * (ph + math.Sin(2*math.Pi*fm*t)*idx*(0.35+0.65*e)))
		}
	default: // CYMBAL, hats
		if piece == 7 && color {
			dec *= 1 + 2.5*L[2]
		}
		env = func(t float64) float64 { return ex(t, dec) }
		wave = noise
	}
	return dec, env, wave
}

// drawImpacLive: one hit of the piece: its envelope filled with its wave (the kick's and toms'
// falling pitch, the FM drum's, noise for the rest), the length, the COLOR and DIST.
func drawImpacLive(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	piece := impacPiece(X[3][3])
	top, bot := gy0+16, gy1-4
	mid, amp := (top+bot)/2, (bot-top)/2*0.9
	dec, env, wave := impacHit(piece, v, X[0])
	T := math.Min(3, math.Max(0.2, dec*0.85))
	W := gx1 - gx0 - 8
	dist := v[3]
	var xs, ys, ex, ey []float64
	for x := 0.0; x <= W*2; x++ { // two points a pixel
		t := x / (W * 2) * T
		e := env(t)
		s := wave(t, T/(W*2))
		if dist > 0.01 {
			g := 1 + 30*dist*dist
			s = math.Tanh(s*e*g) / math.Tanh(g) / math.Max(1e-6, e)
		}
		xs = append(xs, gx0+4+x/2)
		ys = append(ys, mid-amp*e*math.Max(-1, math.Min(1, s)))
		ex = append(ex, gx0+4+x/2)
		ey = append(ey, mid-amp*e)
	}
	c.Polyline(xs, ys, 1, col, 0.8)
	c.Polyline(ex, ey, 1.5, uText, 0.5)
	s := impacPieceNames[piece]
	if v[2] >= 0.5 && impacColorNames[piece] != "" {
		s += "  ·  " + impacColorNames[piece]
	}
	if dist > 0.01 {
		s += "  ·  DIST"
	}
	c.Text(gx0+4, gy0+6, s, gfx.Small, uText, gfx.Left|gfx.Mid)
	c.Text(gx1-4, gy0+6, fmt.Sprintf("%.2f S", dec), gfx.Small, uDim, gfx.Right|gfx.Mid)
}

// drawImpacOsc: the piece's source, a few cycles (noise for the snares' wires and the hats'
// floor, six squares for the metal, the FM drum's bent sine).
func drawImpacOsc(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64, sel int, info func(string)) {
	_ = sel
	piece := impacPiece(X[3][3])
	L := X[0]
	top, bot := gy0+18, gy1-2
	mid, amp := (top+bot)/2, (bot-top)/2
	color := v[2] >= 0.5
	plot := func(f func(p float64) float64, cycles, a, w float64, al float64) {
		var xs, ys []float64
		W := gx1 - gx0 - 8
		for x := 0.0; x <= W; x++ {
			xs = append(xs, gx0+4+x)
			ys = append(ys, mid-amp*a*math.Max(-1, math.Min(1, f(x/W*cycles))))
		}
		c.Polyline(xs, ys, w, col, al)
	}
	sq := func(p float64) float64 { return math.Copysign(1, math.Sin(2*math.Pi*p)) }
	r := rand.New(rand.NewSource(int64(piece) + 3))
	noise := func(float64) float64 { return r.Float64()*2 - 1 }
	switch piece {
	case 0, 3, 4: // a sine; the kick's COLOR drives it
		g := 1.0
		if piece == 0 && color {
			g = 2 + L[2]*16
		}
		plot(func(p float64) float64 { return math.Tanh(math.Sin(2*math.Pi*p)*g) / math.Tanh(g) }, 2, 0.9, 2, 1)
	case 1: // the two tones, the snap faint behind
		plot(noise, 1, 0.5*(0.15+1.1*v[0])/1.25, 1, 0.4)
		plot(func(p float64) float64 { return (math.Sin(2*math.Pi*p) + 0.6*math.Sin(2*math.Pi*p*1.78)) / 1.4 }, 2, 0.9*(1.15*(1-v[0])+0.1)/1.25, 2, 1)
	case 2:
		plot(noise, 1, 0.8, 1, 0.9)
	case 6: // the two squares
		k := 1.2 + 0.6*L[0]
		plot(func(p float64) float64 { return 0.5 * (sq(p) + sq(p*k)) }, 3, 0.85, 2, 1)
	case 9: // the carrier bent by the modulator
		ratio := 20 * math.Pow(2, 8*L[0]) / (30 * math.Pow(2, 6.5*v[0]))
		idx := L[1] * L[1] * 1.6
		plot(func(p float64) float64 { return math.Sin(2 * math.Pi * (p + idx*math.Sin(2*math.Pi*p*ratio))) }, 2, 0.9, 2, 1)
	default: // the six squares (rung in pairs with the COLOR), noise under them (METAL)
		kR := [6]float64{1, 1.4827, 1.8003, 2.5460, 2.6303, 3.8967}
		harm := 0.0
		if color && piece != 7 {
			harm = L[2]
		}
		metal := func(p float64) float64 {
			var s [6]float64
			sum := 0.0
			for i, k := range kR {
				s[i] = sq(p * k)
				sum += s[i]
			}
			x := sum * 0.2
			rm := (s[0]*s[3] + s[1]*s[5] + s[2]*s[4]) * 0.38
			return x + (rm-x)*harm
		}
		plot(noise, 1, 0.6*(1-L[0]), 1, 0.35)
		plot(metal, 2, 0.9*math.Max(0.1, L[0]), 1.5, 1)
	}
	s := impacPieceNames[piece]
	if color && impacColorNames[piece] != "" {
		s += " · " + impacColorNames[piece]
	}
	info(s)
}

func init() {
	instPiece[10] = func(x33 float64) *instDef { return &impacParts[impacPiece(x33)] }
	instVoiceDraw[10] = drawImpacLive
	instOscDraw[10] = drawImpacOsc
}
