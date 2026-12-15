package main

// 0.18.5 BFRG (kind 22, engine 46), after the Erica Synths x Richie Hawtin Bullfrog Drums
// (Instruments/DRUMS_MANUAL_web_May26.pdf), the DSP in dsp/inst_bfrg.h. A drum machine like DRUM:
// the sound (INSTRUMENT K2) is the piece, x33 holds it (piece / 6) and the def follows it
// (instPiece). The Bullfrog's voices play samples from folders A-G (kick, snare, toms, claps,
// various, hats, cymbals); FM-STEP has no samples, so each piece is a synthesised stand-in for its
// folder, played the Bullfrog's way: PITCH as the speed, DECAY, the DJ filter, START, LOOP,
// REVERSE, DRIVE. VOICE: PITCH, DECAY, CUTOFF, SHIFT + K3 RESONANCE. OSCILLATOR: the stand-in's
// own three knobs, SHIFT + K3 DRIVE; PLAYBACK: START, LOOP POINT, LOOP, SHIFT + K3 DIRECTION.

import (
	"fmt"
	"math"
	"math/rand"

	"fmstep/internal/gfx"
)

var bfrgPieceNames = []string{"KICK", "SNARE", "TOM", "CLAP", "METAL", "HIHAT", "CYMBAL"}

const bfrgFolders = "ABCDEFG" // the Bullfrog's factory folders the pieces stand in for

const bfrgCol = 0x7DCB3C

func bfrgPiece(x33 float64) int { return max(0, min(6, int(math.Round(x33*6)))) }

func bfrgTag(piece int) string { return string(bfrgFolders[piece]) + " · " + bfrgPieceNames[piece] }

func bfrgClamp(v float64) float64 { return math.Max(0, math.Min(1, v)) }

// the knobs' ranges, as dsp/inst_bfrg.h
func bfrgSemis(v float64) float64    { return (bfrgClamp(v) - 0.5) * 48 }
func bfrgDecayOff(v float64) bool    { return v >= 0.97 }
func bfrgDecayS(v float64) float64   { return 0.02 * math.Pow(300, bfrgClamp(v)/0.97) }
func bfrgKickT(L [4]float64) float64 { return 0.18 * math.Pow(8, bfrgClamp(L[0])) }
func bfrgSnareT(L [4]float64) float64 {
	return 0.08 * math.Pow(5, bfrgClamp(L[1]))
}
func bfrgTomT(L [4]float64) float64   { return 0.15 * math.Pow(8, bfrgClamp(L[1])) }
func bfrgClapSp(L [4]float64) float64 { return 0.0045 + 0.011*bfrgClamp(L[0]) }
func bfrgClapT(L [4]float64) float64  { return 0.12 * math.Pow(8, bfrgClamp(L[1])) }
func bfrgMetalT(L [4]float64) float64 { return 0.08 * math.Pow(16, bfrgClamp(L[2])) }
func bfrgHatT(L [4]float64) float64   { return 0.035 * math.Pow(25, bfrgClamp(L[0])) }
func bfrgCymT(L [4]float64) float64   { return 0.6 * math.Pow(8, bfrgClamp(L[1])) }

var bfrgClapAt = [4]float64{0, 1, 2.15, 3.3}

// bfrgLen: the length of the piece's "sample", seconds (BfrgLen)
func bfrgLen(piece int, L [4]float64) float64 {
	switch piece {
	case 0:
		return bfrgKickT(L) + 0.02
	case 1:
		return math.Max(bfrgSnareT(L), 0.17) + 0.02
	case 2:
		return bfrgTomT(L) + 0.02
	case 3:
		return bfrgClapSp(L)*bfrgClapAt[3] + bfrgClapT(L)
	case 4:
		return bfrgMetalT(L)
	case 5:
		return bfrgHatT(L) + 0.01
	}
	return bfrgCymT(L)
}

// bfrgSpeed: the playback speed at C4 (PITCH)
func bfrgSpeed(v [4]float64) float64 { return math.Pow(2, bfrgSemis(v[0])/12) }

// bfrgHitS: how long a hit lasts in real time (the sample at its speed, DECAY, a loop)
func bfrgHitS(v [4]float64, X [6][4]float64) float64 {
	piece := bfrgPiece(X[3][3])
	T := bfrgLen(piece, X[0]) * (1 - 0.9*bfrgClamp(X[1][0])*bfrgClamp(X[1][0])) / bfrgSpeed(v)
	loop := X[1][2] >= 0.5
	switch {
	case !bfrgDecayOff(v[1]):
		T = math.Min(T, bfrgDecayS(v[1]))
		if loop {
			T = bfrgDecayS(v[1])
		}
	case loop:
		T = 6
	}
	return T
}

// bfrgEnv: the sample's envelope at ts (roughly, all its parts)
func bfrgEnv(piece int, L [4]float64, ts float64) float64 {
	x := func(sec, t float64) float64 { return math.Exp(-6.9 * t / sec) }
	switch piece {
	case 0:
		e := x(bfrgKickT(L), ts)
		return math.Max(e*(2-e), bfrgClamp(L[2])*math.Exp(-ts/0.0012))
	case 1:
		tone := bfrgClamp(L[0])
		return math.Min(1, (0.25+0.9*tone)*x(0.17, ts)*0.8+(1-0.55*tone)*x(bfrgSnareT(L), ts)*0.6)
	case 2:
		e := x(bfrgTomT(L), ts)
		return e * (2 - e)
	case 3:
		sp := bfrgClapSp(L)
		b := 0.0
		for k := 3; k >= 0; k-- {
			if t0 := bfrgClapAt[k] * sp; ts >= t0 {
				b = math.Exp(-(ts-t0)/0.0026) * (1 - 0.08*float64(k))
				break
			}
		}
		if t3 := bfrgClapAt[3] * sp; ts >= t3 {
			b = math.Max(b, 0.6*x(bfrgClapT(L), ts-t3))
		}
		return b
	case 4:
		return x(bfrgMetalT(L), ts)
	case 5:
		return math.Min(1, 0.8*x(bfrgHatT(L), ts)+0.25*math.Exp(-ts/0.004))
	}
	return math.Min(1, x(bfrgCymT(L), ts)*(0.7+0.3*math.Exp(-ts/0.05))+0.3*bfrgClamp(L[0])*x(0.7*bfrgCymT(L), ts))
}

// bfrgTonal: the pieces drawn as a wave (the others as their envelope filled)
func bfrgTonal(piece int) bool { return piece == 0 || piece == 2 }

// bfrgWaveAt: the kick's / tom's wave at ts (their phase from the falling pitch, as the engine)
func bfrgWaveAt(piece int, L [4]float64, ts float64) float64 {
	sweep := func(f0, K, tau float64) float64 { return f0 * (ts + K*tau*(1-math.Exp(-ts/tau))) }
	if piece == 0 {
		K, tau := 1.5+9*bfrgClamp(L[1]), 0.014+0.01*bfrgClamp(L[1])
		return math.Tanh(2.2*math.Sin(2*math.Pi*sweep(46, K, tau))) / math.Tanh(2.2)
	}
	return math.Sin(2 * math.Pi * sweep(100, 1.6*bfrgClamp(L[0]), 0.07))
}

func bfrgSemisP(key, label string) param {
	return param{key: key, label: label, max: 1, show: func(v float64) string {
		s := bfrgSemis(v)
		if math.Abs(s) < 0.05 {
			return "0 ST"
		}
		return fmt.Sprintf("%+.1f ST", s)
	}}
}

func bfrgSecs(s float64) string {
	if s >= 1 {
		return fmt.Sprintf("%.2f S", s)
	}
	return fmt.Sprintf("%d MS", int(s*1000+0.5))
}

// bfrgCut: the DJ filter's mode and frequency (0 open, -1 low-pass, +1 high-pass)
func bfrgCut(v float64) (int, float64) {
	switch {
	case v < 0.47:
		return -1, 20000 * math.Pow(70.0/20000, (0.47-v)/0.47)
	case v > 0.53:
		return 1, 25 * math.Pow(320, (v-0.53)/0.47)
	}
	return 0, 0
}

func bfrgCutShow(v float64) string {
	m, hz := bfrgCut(v)
	switch m {
	case -1:
		return "LP " + hzShow(hz)
	case 1:
		return "HP " + hzShow(hz)
	}
	return "OPEN"
}

func bfrgHz(key, label string, f func(v float64) float64) param {
	return param{key: key, label: label, max: 1, show: func(v float64) string { return hzShow(f(v)) }}
}

func bfrgPieceDef(piece int) instDef {
	const style = "BULLFROG DRUMS · KICK, SNARE, TOM, CLAP, METAL, HATS, CYMBAL"
	d := instDef{name: "BFRG", style: style, col: bfrgCol, vAlt: 2,
		vHint: "PITCH IS THE SPEED (SHORTER UP)  ·  DECAY FULL: NONE  ·  CUTOFF: LEFT LP, RIGHT HP  ·  SHIFT + K3  RESONANCE",
		oHint: "A SYNTHESISED STAND-IN FOR THE FOLDER'S SAMPLES  ·  SHIFT + K3  DRIVE"}
	d.v = [4]param{
		bfrgSemisP("v1", "PITCH"),
		{key: "v2", label: "DECAY", max: 1, show: func(v float64) string {
			if bfrgDecayOff(v) {
				return "OFF"
			}
			return bfrgSecs(bfrgDecayS(v))
		}},
		{key: "v3", label: "CUTOFF", max: 1, show: bfrgCutShow},
		cont("v4", "RESONANCE"),
	}
	drive := ptr(param{key: "o4", label: "DRIVE", max: 1, show: func(v float64) string {
		if v < 0.01 {
			return "OFF"
		}
		return pct(v)
	}})
	ms := func(key, label string, f func(v float64) float64) param {
		return param{key: key, label: label, max: 1, show: func(v float64) string { return bfrgSecs(f(v)) }}
	}
	st := func(key, label string, f func(v float64) float64) param {
		return param{key: key, label: label, max: 1, show: func(v float64) string { return fmt.Sprintf("+%d ST", int(12*math.Log2(1+f(v))+0.5)) }}
	}
	var a, b, c param
	switch piece {
	case 0:
		a = ms("o1", "BODY", func(v float64) float64 { return 0.18 * math.Pow(8, v) })
		b = st("o2", "PUNCH", func(v float64) float64 { return 1.5 + 9*v })
		c = cont("o3", "CLICK")
		d.oHint = "BODY: ITS LENGTH  ·  PUNCH: HOW HIGH THE PITCH STARTS  ·  SHIFT + K3  DRIVE"
	case 1:
		a = cont("o1", "TONE")
		b = ms("o2", "SNAP", func(v float64) float64 { return 0.08 * math.Pow(5, v) })
		c = cont("o3", "CRACK")
		d.oHint = "TONE: THE DRUM AGAINST THE WIRES  ·  CRACK: BRIGHTER  ·  SHIFT + K3  DRIVE"
	case 2:
		a = st("o1", "BEND", func(v float64) float64 { return 1.6 * v })
		b = ms("o2", "LENGTH", func(v float64) float64 { return 0.15 * math.Pow(8, v) })
		c = cont("o3", "MODES")
		d.oHint = "MODES: THE SKIN'S HIGHER RINGS  ·  SHIFT + K3  DRIVE"
	case 3:
		a = param{key: "o1", label: "SPREAD", max: 1, show: func(v float64) string { return fmt.Sprintf("%.1f MS", (0.0045+0.011*v)*1000) }}
		b = ms("o2", "TAIL", func(v float64) float64 { return 0.12 * math.Pow(8, v) })
		c = bfrgHz("o3", "TONE", func(v float64) float64 { return 800 * math.Pow(4, v) })
		d.oHint = "SPREAD: THE FOUR CLAPS' SPACING  ·  SHIFT + K3  DRIVE"
	case 4:
		a = param{key: "o1", label: "RATIO", max: 1, show: func(v float64) string { return fmt.Sprintf("X%.2f", 1.17+2.9*v) }}
		b = cont("o2", "CLANG")
		c = ms("o3", "LENGTH", func(v float64) float64 { return 0.08 * math.Pow(16, v) })
		d.oHint = "FOLDER E (VARIOUS) AS A CLANK: FM  ·  CLANG: THE STRIKE'S BITE  ·  SHIFT + K3  DRIVE"
	case 5:
		a = ms("o1", "DECAY", func(v float64) float64 { return 0.035 * math.Pow(25, v) })
		b = cont("o2", "METAL")
		c = bfrgHz("o3", "TONE", func(v float64) float64 { return 4000 * math.Pow(2.75, v) })
		d.oHint = "DECAY: CLOSED .. OPEN  ·  METAL: NOISE > SIX SQUARES  ·  SHIFT + K3  DRIVE"
	default:
		a = cont("o1", "BELL")
		b = ms("o2", "LENGTH", func(v float64) float64 { return 0.6 * math.Pow(8, v) })
		c = cont("o3", "WASH")
		d.oHint = "WASH: NOISE > SIX SQUARES  ·  BELL: PARTIALS THAT RING ON  ·  SHIFT + K3  DRIVE"
	}
	d.osc = []oscLayer{
		{bfrgPieceNames[piece], [3]param{a, b, c}, drive, 2},
		{"PLAYBACK", [3]param{cont("x10", "START"), cont("x11", "LOOP POINT"), stepParam("x12", "LOOP", 2, []string{"OFF", "ON"})},
			ptr(stepParam("x13", "DIRECTION", 2, []string{"FWD", "REV"})), 2},
	}
	return d
}

var bfrgParts = func() (ps [7]instDef) {
	for i := range ps {
		ps[i] = bfrgPieceDef(i)
	}
	return
}()

// bfrgDef: BFRG's slot in instDefs (its def follows the piece: instPiece)
var bfrgDef = bfrgParts[0]

// drawBfrgOsc: the "sample" as the Bullfrog's display would show it: its wave (the kick and tom)
// or its envelope (the rest) over its whole length, START, the loop's span, the direction.
func drawBfrgOsc(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64, sel int, info func(string)) {
	piece := bfrgPiece(X[3][3])
	L, B := X[0], X[1]
	top, bot := gy0+18, gy1-2
	mid, amp := (top+bot)/2, (bot-top)/2-1
	x0, x1 := gx0+4, gx1-4
	W := x1 - x0
	T := bfrgLen(piece, L)
	S := bfrgClamp(B[0]) * bfrgClamp(B[0]) * 0.9 * T
	loop, rev := B[2] >= 0.5, B[3] >= 0.5
	xAt := func(ts float64) float64 { return x0 + W*ts/T }

	// the loop's span, shaded
	if loop {
		lp := S + bfrgClamp(B[1])*(T-S)
		a, b := lp, T
		if rev {
			a, b = S, T-bfrgClamp(B[1])*(T-S)
		}
		al := 0.12
		if sel == 1 {
			al = 0.2
		}
		c.Rect(xAt(a), top, xAt(b)-xAt(a), bot-top, col, al)
		c.Line(xAt(a), top, xAt(a), bot, 1, col, 0.8)
	}
	// the wave / the envelope (2 points a pixel); the part before START dimmed
	n := int(W * 2)
	xs, ys, ea, eb := make([]float64, 0, n+1), make([]float64, 0, n+1), make([]float64, 0, n+1), make([]float64, 0, n+1)
	r := rand.New(rand.NewSource(int64(piece) + 22))
	for i := 0; i <= n; i++ {
		ts := float64(i) / float64(n) * T
		e := bfrgEnv(piece, L, ts)
		s := r.Float64()*2 - 1
		if bfrgTonal(piece) {
			s = bfrgWaveAt(piece, L, ts)
		}
		xs = append(xs, x0+float64(i)/2)
		ys = append(ys, mid-amp*e*s)
		ea = append(ea, mid-amp*e)
		eb = append(eb, mid+amp*e)
	}
	if bfrgTonal(piece) {
		c.Polyline(xs, ys, 1, col, 0.9)
	} else {
		c.FillBand(xs, ea, eb, col, 0.35)
		c.Polyline(xs, ys, 1, col, 0.45)
	}
	c.Polyline(xs, ea, 1, uText, 0.5)
	if S > 0 {
		c.Rect(x0, top, xAt(S)-x0, bot-top, uBG, 0.6)
	}
	// START (or, reversed, where it ends) and the direction
	sx := xAt(S)
	c.Line(sx, top, sx, bot, 1.5, uText, 0.9)
	ax, dir := sx+6, 1.0
	if rev {
		ax, dir = x1-6, -1
	}
	c.Line(ax, top+4, ax+dir*8, top+4, 1.5, uText, 0.9)
	c.Line(ax+dir*8, top+4, ax+dir*5, top+1.5, 1.5, uText, 0.9)
	c.Line(ax+dir*8, top+4, ax+dir*5, top+6.5, 1.5, uText, 0.9)

	s := bfrgTag(piece) + " · " + bfrgSecs(T)
	if loop {
		s += " · LOOP"
	}
	if rev {
		s += " · REV"
	}
	if X[0][3] >= 0.01 {
		s += " · DRIVE"
	}
	info(s)
}

func init() {
	instPiece[22] = func(x33 float64) *instDef { return &bfrgParts[bfrgPiece(x33)] }
	instOscDraw[22] = drawBfrgOsc
}
