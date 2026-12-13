package sound

import "math"

// The eight instruments of tracks 1-8 (0.9.40), engines 24-31 in fmstep-dsp,
// and three factory sounds for each. The 16 sounds before 0.9.40 (Plaits,
// engines 0-23) stay as they were: the CLASSIC sounds in the Sounds banks.

const InstBase = 24

// InstNames: kind k is engine InstBase+k. Kinds 0-7 are REDUX; OGFM's go on
// the end (engine 32 up), so the numbers already saved never change meaning.
// The engine's kInstCount (dsp/instruments.h) must match len(InstNames).
var InstNames = []string{"NERD", "99OB", "THUD", "FBOX", "DRUM", "MOD26", "FM", "WAVY"}

// InstOwnName (0.14.0): the instruments redone with a name of their own
// (all eight since 0.14.5); their tracks show that name instead of the sound's.
var InstOwnName = []bool{true, true, true, true, true, true, true, true}

// IsInst: an instrument engine (not a Plaits one).
func IsInst(engine float64) bool {
	return engine >= InstBase-0.5 && engine < float64(InstBase+len(InstNames))-0.5
}

// 0.16.7: the engines come in three families, picked with SHIFT + K1 on the
// INSTRUMENT page: PLAITS (engines 0-23, Mutable Instruments' models),
// REDUX (24-31, the instruments rebuilt from their manuals) and OGFM
// (32 up, FM-STEP's own).
const (
	FamPlaits = iota
	FamRedux
	FamOGFM
)

var FamNames = []string{"PLAITS", "REDUX", "OGFM"}

const (
	PlaitsCount = 24
	ReduxCount  = 8
)

// Family: which family an engine belongs to.
func Family(engine float64) int {
	switch e := int(math.Round(engine)); {
	case e < InstBase:
		return FamPlaits
	case e < InstBase+ReduxCount:
		return FamRedux
	}
	return FamOGFM
}

// FamEngines: a family's engines, in K1 order (OGFM's is empty until its first).
func FamEngines(f int) []float64 {
	lo, hi := 0, PlaitsCount
	switch f {
	case FamRedux:
		lo, hi = InstBase, InstBase+ReduxCount
	case FamOGFM:
		lo, hi = InstBase+ReduxCount, InstBase+len(InstNames)
	}
	var out []float64
	for e := lo; e < hi; e++ {
		out = append(out, float64(e))
	}
	return out
}

type kv = map[string]float64

func inst(kind int, name string, p kv) Preset {
	base := kv{"engine": float64(InstBase + kind), "cutoff": 1, "resonance": 0, "drive": 0, "sub_level": 0,
		"wobble_depth": 0, "level": 0.8, "voices": 6, "attack": 0.02, "decay2": 0.45, "sustain": 0.8, "release": 0.3,
		"delay_send": 0, "reverb_send": 0.12}
	for k, v := range p {
		base[k] = v
	}
	return Complete(Preset{Name: name, P: base})
}

// inst2: a sound written with 0.9.41's knobs (no migration).
func inst2(kind int, name string, p kv) Preset {
	q := kv{"inst_ver": 2, "x10": 0, "x11": 0, "x12": 0, "x13": 0.5, "x20": 0, "x21": 0.5, "x22": 0, "x23": 0.5, "x30": 0, "x31": 0.5, "x32": 0, "x33": 0.5}
	for k, v := range p {
		q[k] = v
	}
	return inst(kind, name, q)
}

// InstSounds[kind]: the factory sounds of an instrument (the first is its default).
var InstSounds = [][]Preset{
	{ // NERD (0.14.4): VOICE v1 MODEL (B3, VOX, FARF, PIPE), v2 DRIVE, v3 ROTARY (OFF, SLOW, FAST), v4 VIB/CHORUS (OFF, V1, C1 .. C3)
		// BARS 1-3: o1 16', o2 5 1/3', o3 8', o4 CLICK · BARS 4-6: x10 4', x11 2 2/3', x12 2', x13 TONE
		// BARS 7-9: x20 1 3/5', x21 1 1/3', x22 1', x23 SWELL · PERC: x30 LEVEL, x31 DECAY, x32 HARMONIC, x33 POLY. A drawbar is n / 8.
		inst2(0, "GOSPEL B3", kv{"v1": 0, "v2": 0.25, "v3": 0.5, "v4": 1, "o1": 1, "o2": 1, "o3": 1, "o4": 0.5, "x10": 0, "x11": 0, "x12": 0, "x13": 0.7, "x20": 0, "x21": 0, "x22": 0, "x23": 1,
			"x30": 0, "x31": 0.3, "x32": 1, "x33": 0, "attack": 0, "decay2": 0.5, "sustain": 1, "release": 0.02, "reverb_send": 0.15}),
		inst2(0, "JAZZ PERC", kv{"v1": 0, "v2": 0.1, "v3": 0, "v4": 1, "o1": 1, "o2": 1, "o3": 1, "o4": 0.6, "x10": 0, "x11": 0, "x12": 0, "x13": 0.65, "x20": 0, "x21": 0, "x22": 0, "x23": 1,
			"x30": 0.75, "x31": 0.2, "x32": 1, "x33": 0, "attack": 0, "decay2": 0.5, "sustain": 1, "release": 0.02, "reverb_send": 0.1}),
		inst2(0, "ROCK FAST", kv{"v1": 0, "v2": 0.6, "v3": 1, "v4": 0, "o1": 1, "o2": 1, "o3": 1, "o4": 0.5, "x10": 1, "x11": 1, "x12": 1, "x13": 0.8, "x20": 1, "x21": 1, "x22": 1, "x23": 1,
			"x30": 0, "x31": 0.3, "x32": 1, "x33": 0, "attack": 0, "decay2": 0.5, "sustain": 1, "release": 0.02, "reverb_send": 0.1}),
		inst2(0, "VOX CONTI", kv{"v1": 1.0 / 3, "v2": 0, "v3": 0, "v4": 5.0 / 6, "o1": 0, "o2": 0, "o3": 1, "o4": 0.3, "x10": 1, "x11": 0, "x12": 0.75, "x13": 0.6, "x20": 0, "x21": 0, "x22": 0, "x23": 1,
			"x30": 0, "attack": 0, "decay2": 0.5, "sustain": 1, "release": 0.03, "reverb_send": 0.15}),
		inst2(0, "FARF BUZZ", kv{"v1": 2.0 / 3, "v2": 0.1, "v3": 0, "v4": 1.0 / 6, "o1": 0, "o2": 0, "o3": 1, "o4": 0.3, "x10": 0.75, "x11": 0, "x12": 0, "x13": 0.8, "x20": 0, "x21": 0, "x22": 0, "x23": 1,
			"x30": 0, "attack": 0, "decay2": 0.5, "sustain": 1, "release": 0.03, "reverb_send": 0.15}),
		inst2(0, "CHAPEL PIPE", kv{"v1": 1, "v2": 0, "v3": 0, "v4": 0, "o1": 0.75, "o2": 0, "o3": 1, "o4": 0.5, "x10": 0.75, "x11": 0.25, "x12": 0.5, "x13": 0.5, "x20": 0, "x21": 0, "x22": 0.25, "x23": 1,
			"x30": 0, "attack": 0.05, "decay2": 0.5, "sustain": 1, "release": 0.2, "reverb_send": 0.4}),
	},
	{ // 99OB (0.14.4): VOICE v1 FREQ, v2 RES, v3 MOD, v4 TYPE (X 2-POLE, XA 2-POLE, XA 4-POLE, HP, BP, NOTCH: fifths)
		// OSC 1: o1 WAVE (TRI, SAW, PULSE, SAW+PULSE: thirds), o2 PULSE WIDTH (both), o3 LEVEL, o4 X-MOD · OSC 2: x10 PITCH, x11 WAVE, x12 LEVEL, x13 SYNC
		// CONTROL: x20 DETUNE, x21 VINTAGE, x22 NOISE, x23 F-ENV > OSC 2 · FILTER EG: x30 ATTACK, x31 DECAY, x32 SUSTAIN, x33 RELEASE
		inst2(1, "JUMP BRASS", kv{"v1": 0.36, "v2": 0.15, "v3": 0.62, "v4": 0.4, "o1": 1.0 / 3, "o2": 0, "o3": 0.8, "o4": 0, "x10": 0.5, "x11": 1.0 / 3, "x12": 0.8, "x13": 0,
			"x20": 0.56, "x21": 0.35, "x22": 0, "x23": 0, "x30": 0.42, "x31": 0.55, "x32": 0.55, "x33": 0.4, "attack": 0.08, "decay2": 0.5, "sustain": 0.85, "release": 0.3}),
		inst2(1, "OB PAD", kv{"v1": 0.52, "v2": 0.1, "v3": 0.2, "v4": 0, "o1": 1.0 / 3, "o2": 0, "o3": 0.7, "o4": 0, "x10": 0.5, "x11": 1.0 / 3, "x12": 0.7, "x13": 0,
			"x20": 0.58, "x21": 0.45, "x22": 0, "x23": 0, "x30": 0.6, "x31": 0.6, "x32": 0.7, "x33": 0.6, "attack": 0.5, "decay2": 0.6, "sustain": 0.9, "release": 0.55, "reverb_send": 0.25}),
		inst2(1, "SYNC SWEEP", kv{"v1": 0.6, "v2": 0.2, "v3": 0.55, "v4": 0, "o1": 1.0 / 3, "o2": 0, "o3": 0, "o4": 0, "x10": 0.5, "x11": 1.0 / 3, "x12": 0.9, "x13": 1,
			"x20": 0.5, "x21": 0.3, "x22": 0, "x23": 1, "x30": 0, "x31": 0.55, "x32": 0.2, "x33": 0.4, "voices": 2, "attack": 0.01, "decay2": 0.5, "sustain": 0.85, "release": 0.25}),
		inst2(1, "OB BASS", kv{"v1": 0.32, "v2": 0.35, "v3": 0.55, "v4": 0.4, "o1": 1.0 / 3, "o2": 0, "o3": 0.8, "o4": 0, "x10": 0.5, "x11": 2.0 / 3, "x12": 0.6, "x13": 0,
			"x20": 0.53, "x21": 0.25, "x22": 0, "x23": 0, "x30": 0, "x31": 0.35, "x32": 0, "x33": 0.3, "voices": 2, "attack": 0.003, "decay2": 0.5, "sustain": 0.9, "release": 0.12, "reverb_send": 0}),
		inst2(1, "XMOD KEYS", kv{"v1": 0.45, "v2": 0.3, "v3": 0.5, "v4": 0.2, "o1": 1.0 / 3, "o2": 0, "o3": 0.8, "o4": 0.5, "x10": 0.6458, "x11": 1.0 / 3, "x12": 0.2, "x13": 0,
			"x20": 0.5, "x21": 0.3, "x22": 0, "x23": 0, "x30": 0, "x31": 0.5, "x32": 0.1, "x33": 0.5, "attack": 0.003, "decay2": 0.6, "sustain": 0.2, "release": 0.4, "reverb_send": 0.2}),
	},
	{ // THUD (0.14.0): VOICE v1 CUTOFF, v2 EG AMOUNT, v3 RESONANCE, v4 KEY TRACK · VCO 1 + 2: o1 WAVE 1, o2 WAVE 2, o3 VCO 2 FREQ, o4 BEAT
		// MIX: x10 VCO 1, x11 VCO 2, x12 GLIDE, x13 NOTE SYNC · FILTER EG: x20 ATTACK, x21 DECAY, x22 SUSTAIN, x23 VELOCITY
		inst2(2, "TAURUS", kv{"v1": 0.38, "v2": 0.8, "v3": 0.22, "v4": 0.25, "o1": 0, "o2": 0, "o3": 0, "o4": 0.55, "x10": 0.7, "x11": 0.6, "x12": 0.3, "x13": 0,
			"x20": 0, "x21": 0.5, "x22": 0.3, "x23": 0.5, "voices": 1, "attack": 0.005, "decay2": 0.5, "sustain": 0.85, "release": 0.2, "reverb_send": 0}),
		inst2(2, "PLUCK", kv{"v1": 0.3, "v2": 0.9, "v3": 0.5, "v4": 0.3, "o1": 0.8, "o2": 0, "o3": 0.5, "o4": 0.58, "x10": 0.65, "x11": 0.55, "x12": 0.2, "x13": 1,
			"x20": 0, "x21": 0.45, "x22": 0.05, "x23": 0.6, "voices": 1, "attack": 0.002, "decay2": 0.45, "sustain": 0.6, "release": 0.12, "reverb_send": 0}),
		inst2(2, "ROUND SUB", kv{"v1": 0.3, "v2": 0.68, "v3": 0.1, "v4": 0.25, "o1": 0, "o2": 1, "o3": 0, "o4": 0.5, "x10": 0.6, "x11": 0.55, "x12": 0.25, "x13": 1,
			"x20": 0, "x21": 0.5, "x22": 0.45, "x23": 0.4, "voices": 1, "attack": 0.005, "decay2": 0.55, "sustain": 0.9, "release": 0.2, "reverb_send": 0}),
		inst2(2, "GROWL", kv{"v1": 0.35, "v2": 0.8, "v3": 0.62, "v4": 0.3, "o1": 0.3, "o2": 0, "o3": 0.5, "o4": 0.62, "x10": 1, "x11": 1, "x12": 0.35, "x13": 1,
			"x20": 0.05, "x21": 0.55, "x22": 0.3, "x23": 0.5, "voices": 1, "attack": 0.005, "decay2": 0.5, "sustain": 0.8, "release": 0.15, "reverb_send": 0}),
	},
	{ // FBOX (0.14.2): VOICE v1 FREQ, v2 RES, v3 MODE (LP > NOTCH > HP > BP), v4 VEL > FREQ · VCO 1: o1 WAVE, o2 XMOD, o3 LEVEL, o4 OCT
		// VCO 2: x10 TUNE, x11 WAVE, x12 LEVEL, x13 SYNC · VCO 3: x20 TUNE, x21 SUB, x22 NOISE, x23 VCO 3 > FREQ
		// EG 1: x30 ATTACK, x31 DECAY, x32 AMOUNT, x33 SUSTAIN. TUNE: (x - .5) * 120 semitones.
		inst2(3, "FUSE BASS", kv{"v1": 0.28, "v2": 0.35, "v3": 0, "v4": 0.3, "o1": 0, "o2": 0, "o3": 0.8, "o4": 0,
			"x10": 0.4, "x11": 0.5, "x12": 0.5, "x13": 0, "x20": 0.5, "x21": 0.6, "x22": 0, "x23": 0,
			"x30": 0, "x31": 0.4, "x32": 0.82, "x33": 0.2, "voices": 1, "attack": 0.005, "decay2": 0.5, "sustain": 0.9, "release": 0.2, "reverb_send": 0}),
		inst2(3, "SYNC LEAD", kv{"v1": 0.5, "v2": 0.25, "v3": 0, "v4": 0.3, "o1": 0, "o2": 0, "o3": 0.25, "o4": 0,
			"x10": 0.6667, "x11": 0, "x12": 0.8, "x13": 1, "x20": 0.5, "x21": 0.2, "x22": 0, "x23": 0,
			"x30": 0.02, "x31": 0.5, "x32": 0.75, "x33": 0.5, "voices": 1, "attack": 0.01, "decay2": 0.5, "sustain": 0.8, "release": 0.25}),
		inst2(3, "XMOD ZAP", kv{"v1": 0.55, "v2": 0.6, "v3": 1, "v4": 0.3, "o1": 0.5, "o2": 0.6, "o3": 0.8, "o4": 0,
			"x10": 0.56, "x11": 0.5, "x12": 0, "x13": 0, "x20": 0.5, "x21": 0, "x22": 0, "x23": 0,
			"x30": 0, "x31": 0.3, "x32": 0.7, "x33": 0, "voices": 2, "attack": 0, "decay2": 0.5, "sustain": 0, "release": 0.3, "reverb_send": 0.15}),
		inst2(3, "NOTCH WAH", kv{"v1": 0.5, "v2": 0.55, "v3": 1.0 / 3, "v4": 0, "o1": 0, "o2": 0, "o3": 0.6, "o4": 0,
			"x10": 0.5017, "x11": 0, "x12": 0.6, "x13": 0, "x20": 0.03, "x21": 0, "x22": 0, "x23": 0.45,
			"x30": 0.3, "x31": 0.6, "x32": 0.5, "x33": 1, "voices": 4, "attack": 0.3, "decay2": 0.6, "sustain": 0.9, "release": 0.5, "reverb_send": 0.25}),
		inst2(3, "TRILL", kv{"v1": 0.5, "v2": 0.3, "v3": 0, "v4": 0.2, "o1": 0.5, "o2": 0.4, "o3": 0.7, "o4": 1,
			"x10": 0.05, "x11": 0.5, "x12": 0, "x13": 0, "x20": 0.5, "x21": 0, "x22": 0, "x23": 0,
			"x30": 0, "x31": 0.5, "x32": 0.65, "x33": 0.3, "voices": 1, "attack": 0.01, "decay2": 0.5, "sustain": 0.8, "release": 0.3, "reverb_send": 0.1}),
	},
	{ // DRUM (0.14.0): each sound is a piece of the kit (x33: 0 KICK .. 1 CYMBAL, in fifths).
		// VOICE v1 TUNE, v2 PITCH / BODY / WARP, v3 DECAY, v4 ATTACK · o1..o4 the piece's layer.
		// It runs its own envelope; the AMP page only lets the note through (short release).
		inst2(4, "KICK", kv{"x33": 0, "v1": 0.45, "v2": 0.55, "v3": 0.45, "v4": 0, "o1": 0.45, "o2": 0, "o3": 0.35, "o4": 0.1,
			"voices": 2, "attack": 0, "decay2": 0.5, "sustain": 1, "release": 0, "reverb_send": 0}),
		inst2(4, "SNARE", kv{"x33": 0.2, "v1": 0.6, "v2": 0.5, "v3": 0.3, "v4": 0, "o1": 0.55, "o2": 0, "o3": 0.35, "o4": 0.6,
			"voices": 2, "attack": 0, "decay2": 0.5, "sustain": 1, "release": 0, "reverb_send": 0.1}),
		inst2(4, "HAT", kv{"x33": 0.4, "v1": 0.8, "v2": 0.1, "v3": 0.15, "v4": 0, "o1": 0.65, "o2": 0.2, "o3": 0.15, "o4": 0,
			"voices": 3, "attack": 0, "decay2": 0.5, "sustain": 1, "release": 0, "reverb_send": 0.05}),
		inst2(4, "TOM", kv{"x33": 0.6, "v1": 0.4, "v2": 0.35, "v3": 0.45, "v4": 0, "o1": 0.4, "o2": 0.35, "o3": 0.25, "o4": 0,
			"voices": 3, "attack": 0, "decay2": 0.5, "sustain": 1, "release": 0, "reverb_send": 0.1}),
		inst2(4, "SHAKER", kv{"x33": 0.8, "v1": 0.7, "v2": 0.7, "v3": 0.18, "v4": 0.55, "o1": 0.55, "o2": 0.1, "o3": 0, "o4": 0,
			"voices": 3, "attack": 0, "decay2": 0.5, "sustain": 1, "release": 0, "reverb_send": 0.05}),
		inst2(4, "CYMBAL", kv{"x33": 1, "v1": 0.55, "v2": 0.2, "v3": 0.75, "v4": 0, "o1": 0.6, "o2": 0.25, "o3": 0.7, "o4": 0,
			"voices": 3, "attack": 0, "decay2": 0.5, "sustain": 1, "release": 0, "reverb_send": 0.15}),
	},
	{ // MOD26 (0.14.0): VOICE v1 CUTOFF, v2 RESONANCE, v3 S&H, v4 ENV > FILTER · VCO 1: o1 TUNE, o2 CROSS-MOD, o3 LEVEL, o4 GLIDE
		// VCO 2: x10 TUNE, x11 PULSE WIDTH, x12 LEVEL, x13 NOISE > PWM · VCO 3: x20 TUNE, x21 SHAPE, x22 LEVEL, x23 FINE
		// MOD: x30 RING MOD, x31 NOISE, x32 COLOUR, x33 CLOCK RATE. The AMP page's ADSR also opens the filter.
		inst2(5, "2600 LEAD", kv{"v1": 0.45, "v2": 0.45, "v3": 0, "v4": 0.5, "o1": 0.5, "o2": 0, "o3": 0.7, "o4": 0.35,
			"x10": 0.5, "x11": 0.3, "x12": 0.5, "x13": 0, "x20": 0.5, "x21": 0, "x22": 0.45, "x23": 0.58,
			"x30": 0, "x31": 0, "x32": 1, "x33": 0.5, "voices": 1, "attack": 0.01, "decay2": 0.5, "sustain": 0.7, "release": 0.25}),
		inst2(5, "BLEEPS", kv{"v1": 0.5, "v2": 0.7, "v3": 0.75, "v4": 0.25, "o1": 0.5, "o2": 0, "o3": 0.7, "o4": 0.1,
			"x10": 0.75, "x11": 0.5, "x12": 0.4, "x13": 0, "x20": 0.5, "x21": 0.5, "x22": 0, "x23": 0.5,
			"x30": 0, "x31": 0, "x32": 1, "x33": 0.55, "voices": 1, "attack": 0.005, "decay2": 0.5, "sustain": 0.9, "release": 0.3}),
		inst2(5, "RING BELL", kv{"v1": 0.75, "v2": 0.2, "v3": 0, "v4": 0.2, "o1": 0.5, "o2": 0, "o3": 0, "o4": 0,
			"x10": 0.6458, "x11": 0.5, "x12": 0, "x13": 0, "x20": 0.5, "x21": 0, "x22": 0, "x23": 0.5,
			"x30": 1, "x31": 0, "x32": 1, "x33": 0.5, "voices": 1, "attack": 0.002, "decay2": 0.7, "sustain": 0, "release": 0.8, "reverb_send": 0.25}),
		inst2(5, "CROSS GROWL", kv{"v1": 0.55, "v2": 0.55, "v3": 0, "v4": 0.4, "o1": 0.5, "o2": 0.55, "o3": 0.9, "o4": 0.2,
			"x10": 0.5833, "x11": 0.5, "x12": 0, "x13": 0, "x20": 0.5, "x21": 0, "x22": 0.3, "x23": 0.5,
			"x30": 0.3, "x31": 0, "x32": 1, "x33": 0.5, "voices": 1, "attack": 0.01, "decay2": 0.5, "sustain": 0.8, "release": 0.3}),
		inst2(5, "WIND", kv{"v1": 0.5, "v2": 0.9, "v3": 0.3, "v4": 0.1, "o1": 0.5, "o2": 0, "o3": 0, "o4": 0.4,
			"x10": 0.5, "x11": 0.5, "x12": 0, "x13": 0, "x20": 0.5, "x21": 0, "x22": 0, "x23": 0.5,
			"x30": 0, "x31": 1, "x32": 0.7, "x33": 0.2, "voices": 1, "attack": 0.3, "decay2": 0.6, "sustain": 0.9, "release": 0.8, "reverb_send": 0.3}),
	},
	{ // FM (0.14.5): VOICE v1 ALGORITHM (1-32: (n - 1) / 31), v2 FEEDBACK (0-7: sevenths), v3 VEL > BRIGHT, v4 RATE SCALING
		// OP 1-6 (o1.., x10.. x50..): RATIO (DX coarse n: n / 31, 0.50: 0), LEVEL (99: 1), DECAY (past .97: held), DETUNE (.5: 0)
		inst2(6, "E.PIANO 1", kv{"v1": 4.0 / 31, "v2": 0.857, "v3": 0.6, "v4": 0.3, "o1": 1.0 / 31, "o2": 0.99, "o3": 0.8, "o4": 0.57, "x10": 1.0 / 31, "x11": 0.6, "x12": 0.5, "x13": 0.5, "x20": 1.0 / 31, "x21": 0.99, "x22": 0.8, "x23": 0.43, "x30": 14.0 / 31, "x31": 0.6, "x32": 0.3, "x33": 0.5, "x40": 1.0 / 31, "x41": 0.8, "x42": 0.7, "x43": 0.5, "x50": 1.0 / 31, "x51": 0.5, "x52": 0.45, "x53": 0.5, "attack": 0, "decay2": 0.7, "sustain": 0.5, "release": 0.35}),
		inst2(6, "TUB BELLS", kv{"v1": 4.0 / 31, "v2": 0, "v3": 0.3, "v4": 0.1, "o1": 1.0 / 31, "o2": 0.99, "o3": 0.9, "o4": 0.5, "x10": 0.1129, "x11": 0.72, "x12": 0.8, "x13": 0.5, "x20": 1.0 / 31, "x21": 0.9, "x22": 0.9, "x23": 0.64, "x30": 0.1129, "x31": 0.68, "x32": 0.75, "x33": 0.5, "x40": 2.0 / 31, "x41": 0.7, "x42": 0.85, "x43": 0.5, "x50": 5.0 / 31, "x51": 0.55, "x52": 0.7, "x53": 0.5, "attack": 0, "decay2": 0.8, "sustain": 0, "release": 0.7, "reverb_send": 0.3}),
		inst2(6, "FM BASS", kv{"v1": 0, "v2": 0.7, "v3": 0.6, "v4": 0.2, "o1": 1.0 / 31, "o2": 0.99, "o3": 1, "o4": 0.5, "x10": 1.0 / 31, "x11": 0.88, "x12": 0.38, "x13": 0.5, "x20": 1.0 / 31, "x21": 0.7, "x22": 1, "x23": 0.57, "x30": 1.0 / 31, "x31": 0.66, "x32": 0.45, "x33": 0.5, "x40": 2.0 / 31, "x41": 0.5, "x42": 0.3, "x43": 0.5, "x50": 1.0 / 31, "x51": 0.5, "x52": 1, "x53": 0.5, "voices": 2, "attack": 0, "decay2": 0.5, "sustain": 0.9, "release": 0.15, "reverb_send": 0}),
		inst2(6, "DX BRASS", kv{"v1": 21.0 / 31, "v2": 0.857, "v3": 0.5, "v4": 0.1, "o1": 1.0 / 31, "o2": 0.95, "o3": 1, "o4": 0.5, "x10": 1.0 / 31, "x11": 0.7, "x12": 1, "x13": 0.5, "x20": 1.0 / 31, "x21": 0.9, "x22": 1, "x23": 0.57, "x30": 1.0 / 31, "x31": 0.9, "x32": 1, "x33": 0.43, "x40": 1.0 / 31, "x41": 0.88, "x42": 1, "x43": 0.64, "x50": 1.0 / 31, "x51": 0.72, "x52": 1, "x53": 0.5, "attack": 0.1, "decay2": 0.5, "sustain": 0.85, "release": 0.3}),
		inst2(6, "MARIMBA", kv{"v1": 6.0 / 31, "v2": 0, "v3": 0.5, "v4": 0.4, "o1": 1.0 / 31, "o2": 0.99, "o3": 0.5, "o4": 0.5, "x10": 3.0 / 31, "x11": 0.6, "x12": 0.2, "x13": 0.5, "x20": 1.0 / 31, "x21": 0.85, "x22": 0.45, "x23": 0.5, "x30": 10.0 / 31, "x31": 0.55, "x32": 0.1, "x33": 0.5, "x40": 7.0 / 31, "x41": 0.5, "x42": 0.15, "x43": 0.5, "x50": 1.0 / 31, "x51": 0, "x52": 0.5, "x53": 0.5, "attack": 0, "decay2": 0.5, "sustain": 0, "release": 0.4, "reverb_send": 0.2}),
	},
	{ // WAVY (0.14.5): VOICE v1 CUTOFF, v2 RESONANCE, v3 EG AMOUNT (.5: off), v4 TYPE (LP 24, LP 12, BP, HP: thirds)
		// OSC 1-3 (o1.., x10.., x20..): TABLE (ANALOG, RESO, VOCAL, ORGAN, GLASS, SYNC, PWM, DIGITAL: sevenths), WAVE, LEVEL, PITCH (.5: 0)
		// WAVE ENV: x30 DEPTH (.5: 0), x31 TIME, x32 MODE (SWEEP, LOOP, PING-PONG, STEPS), x33 SPREAD
		// MOD: x40 FM, x41 DETUNE, x42 SATURATION, x43 SYNC · FILTER EG: x50 ATTACK, x51 DECAY, x52 SUSTAIN, x53 RELEASE
		inst2(7, "LUSH LAYERS", kv{"v1": 0.6, "v2": 0.2, "v3": 0.62, "v4": 0, "o1": 1.0 / 7, "o2": 0.2, "o3": 0.6, "o4": 0.5, "x10": 2.0 / 7, "x11": 0.3, "x12": 0.5, "x13": 0.75, "x20": 3.0 / 7, "x21": 0.5, "x22": 0.4, "x23": 0.25, "x30": 0.8, "x31": 0.55, "x32": 2.0 / 3, "x33": 0.7, "x40": 0, "x41": 0.4, "x42": 0.1, "x43": 0, "x50": 0.3, "x51": 0.6, "x52": 0.8, "x53": 0.5, "attack": 0.45, "decay2": 0.6, "sustain": 0.9, "release": 0.6, "reverb_send": 0.3}),
		inst2(7, "PPG SWEEP", kv{"v1": 0.45, "v2": 0.45, "v3": 0.8, "v4": 0, "o1": 1.0 / 7, "o2": 0, "o3": 0.8, "o4": 0.5, "x10": 1.0 / 7, "x11": 0.05, "x12": 0.6, "x13": 0.5, "x20": 0, "x21": 0, "x22": 0, "x23": 0.5, "x30": 0.95, "x31": 0.5, "x32": 0, "x33": 0.2, "x40": 0, "x41": 0.5, "x42": 0.2, "x43": 0, "x50": 0, "x51": 0.5, "x52": 0.3, "x53": 0.4, "attack": 0.01, "decay2": 0.5, "sustain": 0.85, "release": 0.35}),
		inst2(7, "VOX STEPS", kv{"v1": 0.7, "v2": 0.25, "v3": 0.55, "v4": 1.0 / 3, "o1": 2.0 / 7, "o2": 0, "o3": 0.8, "o4": 0.5, "x10": 2.0 / 7, "x11": 0.5, "x12": 0.45, "x13": 0.25, "x20": 0, "x21": 0, "x22": 0, "x23": 0.5, "x30": 0.9, "x31": 0.45, "x32": 1, "x33": 0.3, "x40": 0, "x41": 0.3, "x42": 0, "x43": 0, "x50": 0, "x51": 0.5, "x52": 0.7, "x53": 0.5, "attack": 0.05, "decay2": 0.5, "sustain": 0.9, "release": 0.4, "reverb_send": 0.2}),
		inst2(7, "DIGI BELLS", kv{"v1": 0.75, "v2": 0.15, "v3": 0.6, "v4": 0, "o1": 4.0 / 7, "o2": 0.3, "o3": 0.7, "o4": 0.5, "x10": 1, "x11": 0.4, "x12": 0.4, "x13": 0.75, "x20": 0, "x21": 0, "x22": 0.5, "x23": 0.5, "x30": 0.7, "x31": 0.35, "x32": 0, "x33": 0.5, "x40": 0.35, "x41": 0.2, "x42": 0, "x43": 0, "x50": 0, "x51": 0.4, "x52": 0.1, "x53": 0.5, "attack": 0, "decay2": 0.55, "sustain": 0, "release": 0.5, "reverb_send": 0.3}),
		inst2(7, "SYNC BASS", kv{"v1": 0.35, "v2": 0.3, "v3": 0.78, "v4": 0, "o1": 5.0 / 7, "o2": 0, "o3": 0.8, "o4": 0.5, "x10": 0, "x11": 0.75, "x12": 0.5, "x13": 0.25, "x20": 0, "x21": 0, "x22": 0, "x23": 0.5, "x30": 0.85, "x31": 0.3, "x32": 0, "x33": 0, "x40": 0, "x41": 0, "x42": 0.3, "x43": 0, "x50": 0, "x51": 0.4, "x52": 0.2, "x53": 0.3, "voices": 1, "attack": 0.003, "decay2": 0.5, "sustain": 0.9, "release": 0.12, "reverb_send": 0}),
		inst2(7, "PWM STRINGS", kv{"v1": 0.55, "v2": 0.1, "v3": 0.55, "v4": 1.0 / 3, "o1": 6.0 / 7, "o2": 0.1, "o3": 0.45, "o4": 0.5, "x10": 6.0 / 7, "x11": 0.2, "x12": 0.45, "x13": 0.5, "x20": 6.0 / 7, "x21": 0.3, "x22": 0.25, "x23": 0.75, "x30": 0.7, "x31": 0.72, "x32": 2.0 / 3, "x33": 0.85, "x40": 0, "x41": 0.45, "x42": 0, "x43": 0, "x50": 0.3, "x51": 0.6, "x52": 0.8, "x53": 0.6, "attack": 0.5, "decay2": 0.6, "sustain": 0.9, "release": 0.6, "reverb_send": 0.3}),
	},
}
