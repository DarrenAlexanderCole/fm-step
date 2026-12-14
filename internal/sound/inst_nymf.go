package sound

// NYMFSounds: NYMF's factory sounds (kind 17, engine 41; dsp/inst_nymf.h), after the Dreadbox Nymphes
// (Instruments/NYMPHES MANUAL.pdf). Our own patches, none of Dreadbox's; the kinds follow the
// Nymphes' preset list (p20: pads, brass, bass, a lead in unison, S+H VCF).
//
// VOICE v1 CUT (32.7 Hz * 2^(9v)), v2 RES (sings past ~.9), v3 EG (filter EG amount, 8 oct * v^2),
// v4 HPF (0: off, else 15 Hz * 170^v) · OSC: o1 WAVE (SAW 0, SQUARE .5, TRI 1), o2 LVL, o3 SUB,
// o4 PW (.5 at 0, narrower up) · MIX: x10 NOISE, x11 DTN, x12 GLD (0: off, else 2000 * 2000^-v st/s)
// MOD: x20 OSC LFO (12 st * v^2), x21 OSC EG (24 st * v^2), x22 CUT LFO (4 oct * v^2), x23 TRACK (1: 1:1)
// FILT EG: x30 A, x31 D, x32 S, x33 R (1 ms * 10000^v) · LFO 1: x40 RATE, x41 WAVE (TRI, SAW DN,
// SAW UP, SQUARE, S&H: quarters), x42 RANGE (LOW, HIGH, TRACK: halves) · LFO 1 AMP: x50 DELAY
// (5 s * v^2), x51 FADE, x52 KEY SYNC. The AMP page is the amp EG: attack ln(t / 1 ms) / ln(4000),
// decay2 / release ln(t / 10 ms) / ln(600). The play modes are the track's VOICES and UNISON.
var NYMFSounds = []Preset{
	// a slow pad: between saw and square, the sub under it, each voice a little apart, the vibrato late
	inst2(17, "NYMPH PAD", kv{"v1": 0.5, "v2": 0.22, "v3": 0.42, "v4": 0.12,
		"o1": 0.3, "o2": 0.75, "o3": 0.3, "o4": 0.3, "x10": 0.04, "x11": 0.45, "x12": 0, "x13": 0,
		"x20": 0.12, "x21": 0, "x22": 0.18, "x23": 0.5, "x30": 0.72, "x31": 0.75, "x32": 0.55, "x33": 0.75,
		"x40": 0.42, "x41": 0, "x42": 0, "x43": 0, "x50": 0.55, "x51": 0, "x52": 0, "x53": 0,
		"voices": 6, "attack": 0.68, "decay2": 0.6, "sustain": 0.9, "release": 0.78, "reverb_send": 0.35}),
	// poly brass: saws, the filter EG's swell
	inst2(17, "SOFT BRASS", kv{"v1": 0.36, "v2": 0.15, "v3": 0.62, "v4": 0.1,
		"o1": 0, "o2": 0.8, "o3": 0.2, "o4": 0, "x10": 0, "x11": 0.3, "x12": 0, "x13": 0,
		"x20": 0.08, "x21": 0, "x22": 0, "x23": 0.5, "x30": 0.5, "x31": 0.6, "x32": 0.5, "x33": 0.55,
		"x40": 0.55, "x41": 0, "x42": 0, "x43": 0, "x50": 0.5, "x51": 0, "x52": 0, "x53": 0,
		"voices": 6, "attack": 0.38, "decay2": 0.6, "sustain": 0.85, "release": 0.5, "reverb_send": 0.15}),
	// a bass in unison (UNI B: 4 voices on a key, here 3), square and the sub, the filter driven
	inst2(17, "DREAD BASS", kv{"v1": 0.24, "v2": 0.42, "v3": 0.55, "v4": 0.2,
		"o1": 0.45, "o2": 0.9, "o3": 0.85, "o4": 0.1, "x10": 0, "x11": 0.2, "x12": 0.2, "x13": 0,
		"x20": 0, "x21": 0, "x22": 0, "x23": 0.4, "x30": 0, "x31": 0.45, "x32": 0.2, "x33": 0.35,
		"x40": 0.5, "x41": 0, "x42": 0, "x43": 0, "x50": 0, "x51": 0, "x52": 0, "x53": 0,
		"voices": 1, "unison": 3, "uni_spread": 0.15, "attack": 0, "decay2": 0.5, "sustain": 0.9, "release": 0.2, "reverb_send": 0}),
	// a pluck: triangle with some square, the resonance on a short EG, tracking the keys
	inst2(17, "GLASS PLUCK", kv{"v1": 0.45, "v2": 0.45, "v3": 0.6, "v4": 0.15,
		"o1": 0.62, "o2": 1, "o3": 0.35, "o4": 0.2, "x10": 0, "x11": 0.2, "x12": 0, "x13": 0,
		"x20": 0, "x21": 0.06, "x22": 0, "x23": 0.85, "x30": 0, "x31": 0.38, "x32": 0, "x33": 0.38,
		"x40": 0.5, "x41": 0, "x42": 0, "x43": 0, "x50": 0, "x51": 0, "x52": 0, "x53": 0,
		"voices": 6, "attack": 0, "decay2": 0.45, "sustain": 0, "release": 0.45, "reverb_send": 0.25}),
	// a lead in unison (UNI A), detuned, gliding, the vibrato coming in late
	inst2(17, "UNISON LEAD", kv{"v1": 0.5, "v2": 0.25, "v3": 0.4, "v4": 0.1,
		"o1": 0.08, "o2": 0.8, "o3": 0.35, "o4": 0.2, "x10": 0, "x11": 0.65, "x12": 0.3, "x13": 0,
		"x20": 0.17, "x21": 0, "x22": 0, "x23": 0.6, "x30": 0.2, "x31": 0.6, "x32": 0.6, "x33": 0.5,
		"x40": 0.6, "x41": 0, "x42": 0, "x43": 0, "x50": 0.5, "x51": 0, "x52": 1, "x53": 0,
		"voices": 1, "unison": 4, "uni_spread": 0.3, "attack": 0.1, "decay2": 0.5, "sustain": 0.9, "release": 0.35, "reverb_send": 0.2}),
	// S+H VCF: the resonant filter stepped by LFO 1's random wave
	inst2(17, "S+H RIPPLE", kv{"v1": 0.38, "v2": 0.72, "v3": 0.2, "v4": 0.15,
		"o1": 0.2, "o2": 0.8, "o3": 0.25, "o4": 0.2, "x10": 0.05, "x11": 0.2, "x12": 0, "x13": 0,
		"x20": 0, "x21": 0, "x22": 0.55, "x23": 0.5, "x30": 0, "x31": 0.6, "x32": 0.6, "x33": 0.5,
		"x40": 0.62, "x41": 1, "x42": 0, "x43": 0, "x50": 0, "x51": 0, "x52": 0, "x53": 0,
		"voices": 4, "attack": 0, "decay2": 0.5, "sustain": 0.9, "release": 0.45, "reverb_send": 0.3}),
	// the filter alone (p12): no oscillator, CUT 0, RES full, TRACK full: it whistles the note
	inst2(17, "FILTER FLUTE", kv{"v1": 0, "v2": 1, "v3": 0.05, "v4": 0,
		"o1": 1, "o2": 0, "o3": 0, "o4": 0, "x10": 0.02, "x11": 0, "x12": 0, "x13": 0,
		"x20": 0.1, "x21": 0, "x22": 0, "x23": 1, "x30": 0.3, "x31": 0.6, "x32": 1, "x33": 0.5,
		"x40": 0.55, "x41": 0, "x42": 0, "x43": 0, "x50": 0.5, "x51": 0, "x52": 0, "x53": 0,
		"voices": 4, "attack": 0.4, "decay2": 0.5, "sustain": 0.9, "release": 0.45, "reverb_send": 0.3}),
	// a one-shot LFO (DELAY 0, FADE full, p14): one sweep down of the cutoff per key, like a second EG
	inst2(17, "ONE SHOT ZAP", kv{"v1": 0.45, "v2": 0.55, "v3": 0, "v4": 0.2,
		"o1": 0, "o2": 1, "o3": 0.7, "o4": 0, "x10": 0, "x11": 0.15, "x12": 0, "x13": 0,
		"x20": 0.3, "x21": 0, "x22": 0.8, "x23": 0.5, "x30": 0, "x31": 0.5, "x32": 1, "x33": 0.4,
		"x40": 0.3, "x41": 0.25, "x42": 0.5, "x43": 0, "x50": 0, "x51": 1, "x52": 1, "x53": 0,
		"voices": 4, "attack": 0, "decay2": 0.42, "sustain": 0.3, "release": 0.35, "reverb_send": 0.15}),
}
