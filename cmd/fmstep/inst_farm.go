package main

// FARM (kind 13, engine 37): after Knobula's Drum Farm, its drum synthesiser (Instruments/DRUMFARM.pdf,
// pp. 11-20), written from the manual (dsp/inst_farm.h). A drum machine like DRUM: the sound
// (INSTRUMENT K2) is one of its 16 models; x33 holds it (model / 15) and picks the def here.
// VOICE: PITCH, DECAY, GAIN, SHIFT + K3 ACCENT (the module's four, each model's own range).
// MODEL layer: the module's X and Y, SQUASH (CLAP: RESONANCE, SHIFT + K3 PRESENCE).
// FX layer: TYPE, FX 1, FX 2: the module's effects that work on one voice.
// The tables below are dsp/inst_farm.h's (keep them the same).

import (
	"fmt"
	"math"
	"math/rand"

	"fmstep/internal/gfx"
)

var farmPieceNames = []string{"KICK TECHNO", "KICK RUMBLE", "SNARE 909", "SNARE 808", "STUDIO SNARE", "BREAK SNARE",
	"SUPER CLAP", "RIM SHOT", "HAT 808", "SPECTRAL HAT", "SHAKER", "TOM TOM", "HAND DRUM", "SYNTH DRUM", "METAL BELL", "BLOOP"}

// the layer tab (short)
var farmTabNames = []string{"TECHNO", "RUMBLE", "909", "808", "STUDIO", "BREAK", "CLAP", "RIM", "HAT 808", "SPECTRAL",
	"SHAKER", "TOM", "HAND", "SYNTH", "BELL", "BLOOP"}

const (
	farmTechno = iota
	farmRumble
	farm909
	farm808
	farmStudio
	farmBreak
	farmClap
	farmRim
	farmHat808
	farmSpecHat
	farmShaker
	farmTom
	farmHand
	farmSynth
	farmBell
	farmBloop
)

// PITCH: Hz at note 60 (the hats: a multiplier); DECAY: seconds to -60 dB (SHAKER: between the shakes)
var farmPitch = [16][2]float64{{30, 120}, {28, 120}, {100, 400}, {90, 360}, {120, 420}, {120, 420}, {500, 3000}, {250, 1500},
	{0.5, 2}, {0.5, 2}, {1500, 12000}, {50, 500}, {60, 800}, {40, 1200}, {150, 2400}, {40, 2000}}
var farmDecay = [16][2]float64{{0.1, 3}, {0.15, 5}, {0.05, 1.5}, {0.04, 1}, {0.08, 2}, {0.06, 1.5}, {0.08, 5}, {0.03, 0.3},
	{0.015, 1.5}, {0.02, 2.5}, {0.04, 0.5}, {0.1, 4}, {0.08, 3}, {0.03, 3}, {0.08, 8}, {0.03, 3}}

var farmFxNames = []string{"OFF", "DISTORT", "FOLD", "CRUSH", "RING", "DIVE", "COMPRESS", "DJ EQ"}
var farmCymbals = []string{"HAT", "CRASH", "RIDE", "CHINA", "SPLASH"}
var farmBells = []string{"COWBELL", "AGOGO", "RIDE BELL", "TUBULAR", "TRIANGLE"}
var farmHands = []string{"CONGA", "BONGO", "DJEMBE", "TABLA", "DOUMBEK", "TIMBALE", "CAJON", "UDU", "FRAME"}

var farmSpecF = [5][12]float64{
	{3120, 3870, 4610, 5390, 6250, 7040, 7930, 8800, 9950, 11300, 12800, 14600},
	{1480, 2210, 2950, 3720, 4510, 5530, 6640, 7710, 8960, 10400, 12100, 14200},
	{820, 1360, 2470, 3110, 3890, 4630, 5410, 6420, 7560, 8870, 10300, 12000},
	{610, 960, 1340, 1790, 2280, 2900, 3580, 4430, 5350, 6480, 7800, 9300},
	{5200, 5900, 6700, 7500, 8300, 9200, 10200, 11300, 12500, 13700, 15000, 16400}}
var farmSpecG = [5][12]float64{
	{.5, .6, .7, .8, .9, 1, 1, .95, .9, .8, .7, .6},
	{.6, .7, .8, .85, .9, .95, 1, .95, .9, .8, .7, .6},
	{.9, .8, .6, .7, .7, .8, .8, .75, .7, .6, .5, .4},
	{.7, .85, 1, 1, .95, .9, .85, .8, .7, .6, .5, .4},
	{.6, .7, .8, .9, 1, 1, 1, .9, .85, .8, .7, .6}}
var farmBellR = [5][6]float64{{1, 1.482, 2.0, 2.964, 3.52, 4.45}, {1, 2.76, 5.40, 8.93, 13.34, 18.64},
	{1, 1.59, 2.14, 2.83, 3.51, 4.27}, {1, 1.653, 2.469, 3.449, 4.592, 5.898}, {1, 2.01, 3.03, 4.27, 5.36, 6.71}}
var farmBellA = [5][6]float64{{1, .85, .3, .3, .18, .12}, {1, .45, .25, .12, .06, .03}, {1, .7, .6, .5, .4, .35},
	{.6, 1, .8, .55, .35, .2}, {.5, .6, .7, .8, .7, .6}}
var farmHandR = [9][6]float64{{1, 1.52, 2.04, 2.30, 2.67, 3.18}, {1, 1.61, 2.18, 2.45, 2.96, 3.52},
	{1, 1.594, 2.136, 2.296, 2.653, 2.918}, {1, 2, 3, 4, 5, 6}, {1, 1.65, 2.26, 2.71, 3.32, 4.05},
	{1, 1.47, 1.98, 2.43, 2.97, 3.61}, {1, 1.71, 2.42, 3.63, 4.80, 6.10}, {1, 1.26, 2.03, 2.52, 3.11, 4.07},
	{1, 1.594, 2.136, 2.653, 3.156, 3.501}}
var farmHandC = [6]float64{1, .25, .15, .6, .1, .3}
var farmHandE = [6]float64{.5, .9, .8, .3, .7, .5}

func farmPiece(x33 float64) int { return max(0, min(15, int(math.Round(x33*15)))) }

func farmMap(v, lo, hi float64) float64 { return lo * math.Pow(hi/lo, math.Max(0, math.Min(1, v))) }

// farmClapTimes: CLAP's DECAY: the tail first, then the claps themselves and their spread
func farmClapTimes(d float64) (tail, clap, spread float64) {
	d = math.Max(0, math.Min(1, d))
	if d < 0.5 {
		return 0.08 * math.Pow(15, d*2), 0.035, 1
	}
	u := (d - 0.5) * 2
	return 1.2 * math.Pow(5/1.2, u), 0.035 * (1 + 5*u), 1 + 5*u*u
}

// farmBlend: where a knob is between named positions ("CONGA", "CONGA>BONGO")
func farmBlend(names []string, v float64) string {
	s := math.Max(0, math.Min(1, v)) * float64(len(names)-1)
	i := int(s)
	if i >= len(names)-1 {
		return names[len(names)-1]
	}
	f := s - float64(i)
	switch {
	case f < 0.08:
		return names[i]
	case f > 0.92:
		return names[i+1]
	}
	return names[i] + ">" + names[i+1]
}

func farmSecs(s float64) string {
	if s >= 1 {
		return fmt.Sprintf("%.1f S", s)
	}
	return fmt.Sprintf("%d MS", int(s*1000+0.5))
}

func farmHz(hz float64) string {
	if hz >= 1000 {
		return fmt.Sprintf("%.1f KHZ", hz/1000)
	}
	return fmt.Sprintf("%d HZ", int(hz+0.5))
}

func farmPieceDef(piece int) instDef {
	pitch := param{key: "v1", label: "PITCH", max: 1, show: func(v float64) string {
		p := farmMap(v, farmPitch[piece][0], farmPitch[piece][1])
		if piece == farmHat808 || piece == farmSpecHat {
			st := 12 * math.Log2(p)
			if math.Abs(st) < 0.05 {
				return "0 ST"
			}
			return fmt.Sprintf("%+.1f ST", st)
		}
		return farmHz(p)
	}}
	decay := param{key: "v2", label: "DECAY", max: 1, show: func(v float64) string {
		if piece == farmClap {
			tail, _, _ := farmClapTimes(v)
			return farmSecs(tail)
		}
		return farmSecs(farmMap(v, farmDecay[piece][0], farmDecay[piece][1]))
	}}
	gain := param{key: "v3", label: "GAIN", max: 1, show: func(v float64) string {
		if v < 0.01 {
			return "-INF"
		}
		return fmt.Sprintf("%+.1f DB", 20*math.Log10(2*v*v))
	}}
	accent := param{key: "v4", label: "ACCENT", max: 1, show: func(v float64) string {
		db := (v - 0.5) * 24
		if math.Abs(db) < 0.3 {
			return "NONE"
		}
		return fmt.Sprintf("%+d DB", int(math.Round(db)))
	}}
	semisP := func(key, label string, f func(v float64) float64) param {
		return param{key: key, label: label, max: 1, show: func(v float64) string { return fmt.Sprintf("+%d ST", int(f(v)+0.5)) }}
	}
	squash := cont("o3", "SQUASH")
	var x, y param
	hint := "X AND Y AS THE MODULE'S  ·  SQUASH: FULL LEVEL A MOMENT, THEN THE DECAY"
	switch piece {
	case farmTechno:
		x, y = semisP("o1", "PUNCH", func(v float64) float64 { return v * 36 }), cont("o2", "DRIVE")
		hint = "PUNCH: THE PITCH DROP  ·  DRIVE SHAPES THE LOUD PART MOST"
	case farmRumble:
		x, y = cont("o1", "NOISE"), cont("o2", "DRIVE")
		hint = "NOISE MOVES THE PITCH, NO TWO HITS THE SAME  ·  DRIVE SWELLS AS IT DECAYS"
	case farm909:
		x = param{key: "o1", label: "TONE", max: 1, show: func(v float64) string {
			if v > 0.6 {
				return fmt.Sprintf("XMOD %d", int((v-0.6)/0.4*99+0.5))
			}
			return pct(v)
		}}
		y = cont("o2", "NOISE")
		hint = "TONE: THE SHELL'S MODES, PAST 60% CROSS-MOD  ·  NOISE: 8-BIT  ·  SHORT DECAY DAMPS THE SHELL"
	case farm808:
		x = param{key: "o1", label: "TONE", max: 1, show: func(v float64) string { return fmt.Sprintf("LOW %d HIGH %d", int((1-v)*99+0.5), int(v*99+0.5)) }}
		y = cont("o2", "NOISE")
		hint = "TONE: THE LOWER > THE UPPER SHELL  ·  DECAY IS THE NOISE'S"
	case farmStudio:
		x = param{key: "o1", label: "MORPH", max: 1, show: func(v float64) string { return farmBlend([]string{"SOFT", "MEDIUM", "HARD"}, v) }}
		y = cont("o2", "SNARE")
		hint = "MORPH: THREE HIT STRENGTHS  ·  SNARE: THE NOISE, COMPRESSED"
	case farmBreak:
		x, y = cont("o1", "INTENSITY"), cont("o2", "SNARE")
		hint = "INTENSITY: HARDER AND TOWARD THE RIM  ·  A VINYL FINISH"
	case farmClap:
		names := make([]string, 12)
		for i := range names {
			names[i] = fmt.Sprint(i + 1)
		}
		x, y = stepParam("o1", "QUANTITY", 12, names), cont("o2", "RANDOM")
		squash = cont("o3", "RESONANCE")
		hint = "QUANTITY: 4 IS THE 909  ·  DECAY: THE TAIL, THEN THE CLAPS  ·  SHIFT + K3  PRESENCE"
	case farmRim:
		x = cont("o1", "TONE")
		y = param{key: "o2", label: "CLICK", max: 1, show: func(v float64) string { return fmt.Sprintf("%.1f MS", 0.2*math.Pow(20, v)) }}
		hint = "TONE: MORE MODES  ·  CLICK: LONGER, DARKER  ·  LONG DECAY: A NOISE TAIL"
	case farmHat808:
		x = param{key: "o1", label: "FILTER", max: 1, show: func(v float64) string {
			if v < 0.02 {
				return "COWBELL"
			}
			return farmHz(1500 * math.Pow(8, v))
		}}
		y = cont("o2", "NOISE")
		hint = "SIX SQUARES  ·  FILTER AT 0: ONLY THE COWBELL PAIR  ·  PITCH BARELY MOVES THAT PAIR"
	case farmSpecHat:
		x = param{key: "o1", label: "CHARACTER", max: 1, show: func(v float64) string { return farmBlend(farmCymbals, v) }}
		y = cont("o2", "RESONANCE")
		hint = "12 BANDS OF NOISE FROM 5 CYMBALS  ·  RESONANCE: RINGING, LESS NOISE"
	case farmShaker:
		x = param{key: "o1", label: "TYPE", max: 1, show: func(v float64) string { return farmBlend([]string{"LARGE", "EGG", "CABASA"}, v) }}
		y = param{key: "o2", label: "PUSH/PULL", max: 1, show: func(v float64) string {
			d := int(math.Round((v - 0.5) * 2 * 99))
			switch {
			case d < -2:
				return fmt.Sprintf("PUSH LOW %d", -d)
			case d > 2:
				return fmt.Sprintf("PULL LOW %d", d)
			}
			return "EVEN"
		}}
		hint = "PUSH, THEN PULL: DECAY IS THE TIME BETWEEN  ·  PUSH/PULL: JUST OFF CENTRE"
	case farmTom:
		x, y = cont("o1", "DEPTH"), cont("o2", "INTENSITY")
		hint = "TWO SKINS  ·  DEPTH: THE BOTTOM SKIN'S TUNING AND THE BEND  ·  INTENSITY: THE STICK"
	case farmHand:
		x = param{key: "o1", label: "DRUM", max: 1, show: func(v float64) string { return farmBlend(farmHands, v) }}
		y = param{key: "o2", label: "POSITION", max: 1, show: func(v float64) string {
			switch {
			case v < 0.03:
				return "CENTRE"
			case v > 0.97:
				return "EDGE"
			}
			return pct(v)
		}}
		hint = "DRUM: NINE HAND DRUMS' MODES  ·  POSITION: CENTRE > EDGE (THE SLAP)"
	case farmSynth:
		x, y = msParam("o1", "PITCH DECAY", 0.002, 1.5), semisP("o2", "PITCH DEPTH", func(v float64) float64 { return v * v * 60 })
		hint = "A SINE AND ITS PITCH SWEEP  ·  FOR PEWS AND ELECTRO TOMS"
	case farmBell:
		x = param{key: "o1", label: "BELL TYPE", max: 1, show: func(v float64) string { return farmBlend(farmBells, v) }}
		y = cont("o2", "COUPLING")
		hint = "SIX MODES FROM FIVE METALS  ·  COUPLING: FM BETWEEN THEM"
	case farmBloop:
		x = param{key: "o1", label: "LFO RATE", max: 1, show: func(v float64) string { return farmHz(0.5 * math.Pow(4000, v)) }}
		y = param{key: "o2", label: "DEPTH/WAVE", max: 1, show: func(v float64) string {
			z := math.Min(v*2.999, 2.999)
			zone := int(z)
			return fmt.Sprintf("%s %d", []string{"UP", "SQUARE", "DOWN"}[zone], int((z-float64(zone))*99+0.5))
		}}
		hint = "THE LFO RESTARTS EACH HIT  ·  DEPTH/WAVE: UP RAMP, SQUARE, DOWN RAMP"
	}
	model := oscLayer{farmTabNames[piece], [3]param{x, y, squash}, nil, 0}
	if piece == farmClap {
		model.alt, model.altK = ptr(cont("o4", "PRESENCE")), 2
	}
	fx := oscLayer{"FX", [3]param{stepParam("x10", "TYPE", 8, farmFxNames), cont("x11", "FX 1"), cont("x12", "FX 2")}, nil, 0}
	return instDef{name: "FARM", style: "DRUM FARM · " + farmPieceNames[piece], col: 0xD0A060,
		v: [4]param{pitch, decay, gain, accent}, vAlt: 2, osc: []oscLayer{model, fx},
		vHint: "THE SOUND (INSTRUMENT K2) IS THE MODEL  ·  SHIFT + K3  ACCENT",
		oHint: hint}
}

var farmParts = func() (ps [16]instDef) {
	for i := range ps {
		ps[i] = farmPieceDef(i)
	}
	return
}()

var farmDef = farmParts[0] // FARM: its def follows the model (farmParts, a.idef)

// farmEnv: one hit's level at t (s), roughly as the engine shapes it
func farmEnv(piece int, v [4]float64, L [4]float64, t float64) float64 {
	T := farmMap(v[1], farmDecay[piece][0], farmDecay[piece][1])
	hold := L[2] * L[2] * math.Min(0.3, 0.5*T)
	dec := func(t, T60 float64) float64 {
		if t < 0 {
			return 0
		}
		return math.Exp(-6.9 * t / T60)
	}
	switch piece {
	case farmClap:
		n := 1 + int(math.Round(L[0]*11))
		tail, clap, spread := farmClapTimes(v[1])
		sp := 0.0105 * spread
		e := 0.0
		for i := 0; i < n; i++ {
			e = math.Max(e, dec(t-float64(i)*sp, clap))
		}
		return math.Max(e, 0.45*dec(t-float64(n-1)*sp, tail))
	case farmShaker:
		gap := T
		ln, atk := gap*0.9, gap*0.27
		sh := func(ts float64) float64 {
			switch {
			case ts < 0:
				return 0
			case ts < atk:
				return ts / atk
			case ts < atk+hold:
				return 1
			}
			return math.Exp(-5.76 * (ts - atk - hold) / (ln - atk))
		}
		return math.Max(sh(t), sh(t-gap))
	case farmBloop:
		return math.Min(1, t/0.001) * dec(t-hold, T)
	}
	if t < hold {
		return 1
	}
	return dec(t-hold, T)
}

// farmTonal: the pieces drawn as their wave (the rest as noise)
func farmTonal(piece int) bool {
	switch piece {
	case farmTechno, farmRumble, farmTom, farmSynth, farmBloop, farmHand:
		return true
	}
	return false
}

// farmPitchAt: the main pitch (Hz at note 60) of a tonal piece at t
func farmPitchAt(piece int, v [4]float64, L [4]float64, t float64) float64 {
	f0 := farmMap(v[0], farmPitch[piece][0], farmPitch[piece][1])
	switch piece {
	case farmTechno:
		return f0 * math.Pow(2, L[0]*36*math.Exp(-t/0.009)/12)
	case farmRumble:
		return f0 * math.Pow(2, 18*math.Exp(-t/0.03)/12)
	case farmTom:
		return f0 * math.Pow(2, L[0]*12*math.Exp(-t/0.06)/12)
	case farmSynth:
		return f0 * math.Pow(2, L[1]*L[1]*60*math.Exp(-t/(0.002*math.Pow(750, L[0])))/12)
	case farmBloop:
		lr := 0.5 * math.Pow(4000, L[0])
		z := math.Min(L[1]*2.999, 2.999)
		zone := int(z)
		p := math.Mod(t*lr, 1)
		lfo := []float64{2*p - 1, 1, 1 - 2*p}[zone]
		if zone == 1 && p >= 0.5 {
			lfo = -1
		}
		return f0 * math.Pow(2, (z-float64(zone))*24*lfo/12)
	}
	return f0
}

// drawFarmLive: one hit as the engine shapes it: its envelope, filled with its wave (the kicks' and
// toms' falling pitch) or with noise
func drawFarmLive(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	piece := farmPiece(X[3][3])
	L := X[0]
	top, bot := gy0+16, gy1-4
	mid, amp := (top+bot)/2, (bot-top)/2*0.9
	T := farmMap(v[1], farmDecay[piece][0], farmDecay[piece][1])
	hold := L[2] * L[2] * math.Min(0.3, 0.5*T)
	span := T*0.8 + hold
	switch piece {
	case farmShaker:
		span = T * 2
	case farmClap:
		tail, _, spread := farmClapTimes(v[1])
		span = tail*0.6 + 0.0105*spread*float64(int(math.Round(L[0]*11)))
	}
	span = math.Min(3, math.Max(0.12, span))
	W := gx1 - gx0 - 8
	r := rand.New(rand.NewSource(int64(piece) + 1))
	var xs, ys, ex, ey, eyl []float64
	ph := 0.0
	tonal := farmTonal(piece) && farmPitchAt(piece, v, L, span*0.5)*span < 70 // few enough cycles to see
	for x := 0.0; x <= W*2; x++ {
		t := x / (W * 2) * span
		e := farmEnv(piece, v, L, t)
		var s float64
		if tonal {
			ph += farmPitchAt(piece, v, L, t) * span / (W * 2)
			s = math.Sin(2 * math.Pi * ph)
		} else {
			s = r.Float64()*2 - 1
		}
		xs = append(xs, gx0+4+x/2)
		ys = append(ys, mid-amp*e*s)
		ex = append(ex, gx0+4+x/2)
		ey = append(ey, mid-amp*e)
		eyl = append(eyl, mid+amp*e)
	}
	if !tonal && farmTonal(piece) { // too many cycles: the envelope, filled
		c.FillBand(ex, ey, eyl, col, 0.35)
	} else {
		c.Polyline(xs, ys, 1, col, 0.8)
	}
	c.Polyline(ex, ey, 1.5, uText, 0.5)
	c.Text(gx0+4, gy0+6, farmPieceNames[piece], gfx.Small, uText, gfx.Left|gfx.Mid)
	c.Text(gx1-4, gy0+6, fmt.Sprintf("%.2f S", span), gfx.Small, uDim, gfx.Right|gfx.Mid)
}

// farmPartials: a modal piece's modes at note 60 (Hz, level)
func farmPartials(piece int, v [4]float64, L [4]float64) (fs, as []float64) {
	f0 := farmMap(v[0], farmPitch[piece][0], farmPitch[piece][1])
	X, Y := L[0], L[1]
	add := func(f, a float64) { fs, as = append(fs, f), append(as, a) }
	lerp := func(a, b, f float64) float64 { return a + (b-a)*f }
	switch piece {
	case farm909:
		xr := math.Min(X, 0.6) / 0.6
		add(f0, 1)
		add(f0*(1.6+0.7*xr), 0.35+0.5*xr)
	case farm808:
		add(f0, 1-X)
		add(f0*1.83, X)
	case farmStudio:
		R := []float64{1, 1.78, 2.22, 2.59, 3.19, 3.73}
		A := [3][6]float64{{1, .35, .2, .1, .05, .03}, {1, .6, .45, .3, .2, .12}, {.9, .8, .7, .55, .4, .3}}
		a := 0
		if X >= 0.5 {
			a = 1
		}
		fr := X*2 - float64(a)
		for k := range R {
			add(f0*R[k], lerp(A[a][k], A[a+1][k], fr))
		}
	case farmBreak:
		R := []float64{1, 1.594, 2.136, 2.296, 2.653, 2.918, 3.156, 3.501}
		C := []float64{1, .2, .1, .55, .1, .08, .3, .05}
		E := []float64{.7, .8, .7, .4, .6, .5, .35, .4}
		for k := range R {
			add(f0*R[k], lerp(C[k], E[k], X))
		}
	case farmRim:
		R := []float64{1, 3.66, 2.31, 5.12, 6.73}
		A := []float64{1, .6, X * .7, X * .5, X * .35}
		for k := range R {
			add(f0*R[k], A[k])
		}
	case farmTom:
		R := []float64{1, 1.59, 2.14}
		T, B := []float64{1, .35, .18}, []float64{.7, .2, .08}
		for k := range R {
			add(f0*R[k], T[k]*(0.4+0.6*Y))
			add(f0*(1+0.5*X)*R[k], B[k])
		}
	case farmHand:
		xf := X * 8
		a := min(7, int(xf))
		fr := xf - float64(a)
		for k := 0; k < 6; k++ {
			add(f0*lerp(farmHandR[a][k], farmHandR[a+1][k], fr), lerp(farmHandC[k], farmHandE[k], Y))
		}
	case farmBell:
		xf := X * 4
		a := min(3, int(xf))
		fr := xf - float64(a)
		for k := 0; k < 6; k++ {
			add(f0*farmBellR[a][k]*math.Pow(farmBellR[a+1][k]/farmBellR[a][k], fr), lerp(farmBellA[a][k], farmBellA[a+1][k], fr))
		}
	case farmHat808:
		for k, f := range []float64{205.3, 304.4, 369.6, 522.7, 540, 800} {
			a := 1.0
			if k < 4 {
				a = math.Min(1, X/0.15)
				f *= f0
			} else {
				f *= math.Pow(f0, 0.08)
			}
			add(f, a)
		}
	case farmSpecHat:
		xf := X * 4
		a := min(3, int(xf))
		fr := xf - float64(a)
		for k := 0; k < 12; k++ {
			add(lerp(farmSpecF[a][k], farmSpecF[a+1][k], fr)*f0, lerp(farmSpecG[a][k], farmSpecG[a+1][k], fr))
		}
	}
	return
}

// drawFarmOsc: MODEL: the modes on a log frequency axis (20 Hz - 20 kHz), the claps or shakes in
// time, or the pitch sweep; FX: the effect's curve
func drawFarmOsc(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64, sel int, info func(string)) {
	piece := farmPiece(X[3][3])
	L := X[0]
	top, bot := gy0+18, gy1-2
	mid := (top + bot) / 2
	W := gx1 - gx0 - 8
	logX := func(f float64) float64 {
		return gx0 + 4 + W*math.Log(math.Max(20, math.Min(20000, f))/20)/math.Log(1000)
	}
	if sel == 1 {
		drawFarmFx(c, col, X[1], top, bot, info)
		return
	}
	switch piece {
	case farmClap, farmShaker: // in time: the bursts, filled with noise
		span := 0.25
		if piece == farmShaker {
			span = farmMap(v[1], farmDecay[piece][0], farmDecay[piece][1]) * 2
		}
		r := rand.New(rand.NewSource(int64(piece)))
		var xs, ys []float64
		amp := (bot - top) / 2 * 0.9
		for x := 0.0; x <= W; x++ {
			t := x / W * span
			xs = append(xs, gx0+4+x)
			ys = append(ys, mid-amp*farmEnv(piece, v, L, t)*(r.Float64()*2-1))
		}
		c.Polyline(xs, ys, 1, col, 0.9)
		if piece == farmClap {
			info(fmt.Sprintf("%d CLAPS · %s", 1+int(math.Round(L[0]*11)), farmHz(farmMap(v[0], 500, 3000))))
		} else {
			info(farmBlend([]string{"LARGE", "EGG", "CABASA"}, L[0]))
		}
	case farmTechno, farmRumble, farmSynth, farmBloop: // the pitch over the first half second (20 Hz - 5 kHz)
		var xs, ys []float64
		span := 0.5
		for x := 0.0; x <= W; x++ {
			f := farmPitchAt(piece, v, L, x/W*span)
			xs = append(xs, gx0+4+x)
			ys = append(ys, bot-(bot-top)*math.Log(math.Max(20, math.Min(5000, f))/20)/math.Log(250))
		}
		c.Polyline(xs, ys, 2, col, 1)
		info(fmt.Sprintf("%s > %s", farmHz(farmPitchAt(piece, v, L, 0)), farmHz(farmPitchAt(piece, v, L, span))))
	default: // the modes (bands) where they ring, each as tall as it's loud
		fs, as := farmPartials(piece, v, L)
		for i, f := range fs {
			h := (bot - top - 4) * math.Max(0.03, math.Min(1, as[i]))
			c.Line(logX(f), bot, logX(f), bot-h, 2, col, 0.9)
		}
		c.Line(gx0+4, bot, gx1-4, bot, 1, uFaint, 1)
		if piece == farmHat808 {
			fc := 1500 * math.Pow(8, L[0])
			xs, ys := svfResponse(fc, 1, 1/1.4, 1/1.4, top, bot+20)
			c.Polyline(xs, ys, 1, uText, 0.4)
		}
		switch piece {
		case farmSpecHat:
			info(farmBlend(farmCymbals, L[0]))
		case farmBell:
			info(farmBlend(farmBells, L[0]))
		case farmHand:
			info(farmBlend(farmHands, L[0]))
		default:
			if len(fs) > 0 {
				info(farmHz(fs[0]))
			}
		}
	}
}

// drawFarmFx: the FX layer: the effect's curve (in > out, over time, or its filter)
func drawFarmFx(c *gfx.Canvas, col uint32, F [4]float64, top, bot float64, info func(string)) {
	fx := max(0, min(7, int(math.Round(F[0]*7))))
	f1, f2 := F[1], F[2]
	mid, amp := (top+bot)/2, (bot-top)/2*0.9
	W := gx1 - gx0 - 8
	curve := func(f func(u float64) float64) { // u -1..1 across, out up
		var xs, ys []float64
		for x := 0.0; x <= W; x++ {
			xs = append(xs, gx0+4+x)
			ys = append(ys, mid-amp*math.Max(-1.1, math.Min(1.1, f(x/W*2-1))))
		}
		c.Polyline(xs, ys, 2, col, 1)
	}
	c.Line(gx0+4, mid, gx1-4, mid, 1, uFaint, 0.6)
	switch fx {
	case 0:
		curve(func(u float64) float64 { return u })
		info("OFF")
	case 1: // DISTORT: hard clip of the driven input
		g := 1 + 60*f1*f1
		curve(func(u float64) float64 { return math.Max(-1, math.Min(1, u*g)) })
		info(fmt.Sprintf("DISTORT x%.0f · EQ %s", g, farmHz(200*math.Pow(25, f2))))
	case 2: // FOLD
		th := 1 - 0.95*f2
		curve(func(u float64) float64 {
			q := (u/th + 1) * 0.25
			fo := (1 - 4*math.Abs(q-math.Floor(q)-0.5)) * math.Sqrt(th)
			return u + f1*(fo-u)
		})
		info(fmt.Sprintf("FOLD · MIX %d · AT %d", int(f1*99+0.5), int(th*99+0.5)))
	case 3: // CRUSH: the steps
		bits := 1 + 14*f1
		q := math.Pow(2, bits)
		curve(func(u float64) float64 { return math.Round(u*q) / q })
		info(fmt.Sprintf("%.0f BITS · %s", bits+1, farmHz(1000*math.Pow(48, f2))))
	case 4: // RING: its wave, as deep as it goes
		d := math.Abs(f1-0.5) * 2
		curve(func(u float64) float64 {
			p := (u + 1) / 2 * 3
			p -= math.Floor(p)
			m := 1 - 2*p
			if f1 < 0.5 {
				m = -1
				if p < 0.5 {
					m = 1
				}
			}
			return 1 - d + d*m
		})
		w := "SAW"
		if f1 < 0.5 {
			w = "SQUARE"
		}
		info(fmt.Sprintf("RING %s %d · %s", w, int(d*99+0.5), farmHz(math.Pow(4000, f2))))
	case 5: // DIVE: the pitch over a second
		tau := farmMap(f2, 0.02, 2)
		curve(func(u float64) float64 { t := (u + 1) / 2; return 1 - 2*(36*f1*(1-math.Exp(-t/tau)))/36 })
		info(fmt.Sprintf("DIVE -%d ST · %s", int(36*f1+0.5), farmSecs(tau)))
	case 6: // COMPRESS: the gain over a second, from the hit
		rel := farmMap(f2, 0.005, 1)
		curve(func(u float64) float64 { t := (u + 1) / 2; return 2*(1-0.97*f1*math.Exp(-6.9*t/rel)) - 1 })
		info(fmt.Sprintf("COMPRESS %d · %s", int(f1*99+0.5), farmSecs(rel)))
	case 7: // DJ EQ: the filter
		cc := f1 - 0.5
		q := 0.7 + 7.3*f2*f2
		if math.Abs(cc) < 0.02 {
			curve(func(u float64) float64 { return 0.3 })
			info("DJ EQ · FLAT")
			return
		}
		mode, hz, name := 0, 20000*math.Pow(200, cc*2), "LP"
		if cc > 0 {
			mode, hz, name = 2, 20*math.Pow(400, cc*2), "HP"
		}
		xs, ys := svfResponse(hz, mode, 1/q, 1, top, bot)
		c.Polyline(xs, ys, 2, col, 1)
		info(fmt.Sprintf("DJ EQ %s %s", name, farmHz(hz)))
	}
}

func init() {
	instPiece[13] = func(x33 float64) *instDef { return &farmParts[farmPiece(x33)] }
	instVoiceDraw[13] = drawFarmLive
	instOscDraw[13] = drawFarmOsc
	instLayer[13] = "LAYER"
}
