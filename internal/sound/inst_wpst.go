package sound

// WPST (kind 20): after the Cre8audio West Pest (Instruments/West+Pest+Manual+v1_2.pdf).
// VOICE v1 FOLD (0 clean .. 1 six folds), v2 RELEASE (15 ms * 600^v, started by the gate's rise),
// v3 SUSTAIN (held while the gate is up), v4 RESONANCE · OSC: o1 WAVE (SINE, TRI, SAW, SIN+TRI, SIN+SAW,
// TRI+SAW, PITCHED NOISE, RANDOM: sevenths), o2 FINE (+/- 1.5 st, .5: 0), o3 GLIDE (0: off),
// o4 OCTAVE (-2 .. +2: quarters, .5: 0) · FM: x10 FM (linear, from the LFO), x11 RATE, x12 RANGE (LOW,
// HIGH, KEY: halves), x13 LFO WAVE (TRI, SQUARE) · TOOL: x20 MODE (DECAY, LFO, RANDOM, KEY: thirds),
// x21 TIME, x22 > FOLD, x23 > RELEASE (.5: none) · DYNAMICS: x30 MODE (COMBO, LOWPASS, VCA: halves),
// x31 STRIKE (velocity), x32 VACTROL (quick .. sluggish).
// The AMP page sits after the gate: these keep it open (SUSTAIN 1, a long RELEASE) so the Dynamics
// Controller's own decay is what's heard, as the manual's "percussive sound with a natural decay" (p10).
// The sounds follow the manual: the plucks (p10), folds up to six (p9), the LFO into the FM (p6), its HIGH
// range for audio-rate FM (p11), the fold mod from the MIDI pitch (p5), pitched noise "a perfect choice
// for percussive sounds" (p8), a random wave for each note (p8), gate hold for drones (p13).
var WPSTSounds = []Preset{
	inst2(20, "BONGO PLUCK", kv{"v1": 0.22, "v2": 0.3, "v3": 0, "v4": 0.62,
		"o1": 0, "o2": 0.5, "o3": 0, "o4": 0.5, "x10": 0, "x11": 0.5, "x12": 0, "x13": 0,
		"x20": 0, "x21": 0.3, "x22": 0.35, "x23": 0.5, "x30": 0, "x31": 0.6, "x32": 0.5, "x33": 0,
		"voices": 4, "attack": 0, "decay2": 0.5, "sustain": 1, "release": 0.86, "reverb_send": 0.15}),
	inst2(20, "FOLDED LEAD", kv{"v1": 0.5, "v2": 0.55, "v3": 0.7, "v4": 0.25,
		"o1": 1.0 / 7, "o2": 0.5, "o3": 0.25, "o4": 0.5, "x10": 0.08, "x11": 0.97, "x12": 0, "x13": 0,
		"x20": 1.0 / 3, "x21": 0.55, "x22": 0.25, "x23": 0.5, "x30": 0, "x31": 0.4, "x32": 0.4, "x33": 0,
		"voices": 1, "attack": 0, "decay2": 0.5, "sustain": 1, "release": 0.6, "reverb_send": 0.12}),
	inst2(20, "PEST DRONE", kv{"v1": 0.4, "v2": 0.7, "v3": 1, "v4": 0.3,
		"o1": 3.0 / 7, "o2": 0.5, "o3": 0, "o4": 0.5, "x10": 0.05, "x11": 0.35, "x12": 0, "x13": 0,
		"x20": 1.0 / 3, "x21": 0.85, "x22": 0.5, "x23": 0.5, "x30": 0, "x31": 0.2, "x32": 0.7, "x33": 0,
		"voices": 3, "level": 0.6, "attack": 0.6, "decay2": 0.5, "sustain": 1, "release": 0.75, "reverb_send": 0.3}),
	inst2(20, "WEST BASS", kv{"v1": 0.3, "v2": 0.35, "v3": 0.4, "v4": 0.35,
		"o1": 1.0 / 7, "o2": 0.5, "o3": 0.15, "o4": 0.25, "x10": 0, "x11": 0.5, "x12": 0, "x13": 0,
		"x20": 0, "x21": 0.35, "x22": 0.4, "x23": 0.5, "x30": 0, "x31": 0.5, "x32": 0.3, "x33": 0,
		"voices": 1, "attack": 0, "decay2": 0.5, "sustain": 1, "release": 0.55, "reverb_send": 0}),
	inst2(20, "KEY FM BELL", kv{"v1": 0.2, "v2": 0.65, "v3": 0, "v4": 0.2,
		"o1": 0, "o2": 0.5, "o3": 0, "o4": 0.5, "x10": 0.45, "x11": 0.624, "x12": 1, "x13": 0,
		"x20": 0, "x21": 0.5, "x22": 0.3, "x23": 0.5, "x30": 0, "x31": 0.5, "x32": 0.6, "x33": 0,
		"voices": 4, "attack": 0, "decay2": 0.5, "sustain": 1, "release": 0.9, "reverb_send": 0.25}),
	inst2(20, "NOISE SNAP", kv{"v1": 0.6, "v2": 0.2, "v3": 0, "v4": 0.5,
		"o1": 6.0 / 7, "o2": 0.5, "o3": 0, "o4": 0.5, "x10": 0, "x11": 0.5, "x12": 0, "x13": 0,
		"x20": 0, "x21": 0.15, "x22": 0.3, "x23": 0.5, "x30": 0, "x31": 0.8, "x32": 0.15, "x33": 0,
		"voices": 3, "attack": 0, "decay2": 0.5, "sustain": 1, "release": 0.7, "reverb_send": 0.1}),
	inst2(20, "DICE PLUCK", kv{"v1": 0.3, "v2": 0.4, "v3": 0, "v4": 0.45,
		"o1": 1, "o2": 0.5, "o3": 0, "o4": 0.5, "x10": 0, "x11": 0.5, "x12": 0, "x13": 0,
		"x20": 2.0 / 3, "x21": 0.25, "x22": 0.55, "x23": 0.5, "x30": 0, "x31": 0.5, "x32": 0.45, "x33": 0,
		"voices": 4, "attack": 0, "decay2": 0.5, "sustain": 1, "release": 0.85, "reverb_send": 0.2}),
	inst2(20, "THRU ZERO", kv{"v1": 0.35, "v2": 0.6, "v3": 0.8, "v4": 0.4,
		"o1": 2.0 / 7, "o2": 0.5, "o3": 0, "o4": 0.25, "x10": 0.75, "x11": 0.5, "x12": 1, "x13": 0,
		"x20": 2.0 / 3, "x21": 0.6, "x22": 0.3, "x23": 0.5, "x30": 0.5, "x31": 0.5, "x32": 0.5, "x33": 0,
		"voices": 1, "attack": 0.2, "decay2": 0.5, "sustain": 1, "release": 0.6, "reverb_send": 0.1}),
}
