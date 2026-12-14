package sound

// REV2 (kind 18): after the Sequential Prophet Rev2 (Instruments/Prophet-Rev2-Users-Guide-1.2.2.pdf).
// VOICE v1 CUTOFF (20 Hz .. 20 kHz: 20 * 1000^v), v2 RESONANCE (the 4-pole sings at the top), v3 ENV AMOUNT
// (.5: none), v4 4 POLE (0: 2-pole, 1: 4-pole) · OSC 1: o1 FREQ (+/- 24 st: .5 + st/48), o2 SHAPE (SAW 0,
// SAW+TRI 1/3, TRI 2/3, PULSE 1), o3 SHAPE MOD (.5 the plain wave / a square), o4 SYNC · OSC 2: x10 FREQ,
// x11 SHAPE, x12 SHAPE MOD, x13 FINE TUNE (+/- 50 c, .5: 0) · MIXER: x20 OSC MIX (0 OSC 1, 1 OSC 2), x21 SUB
// OCTAVE, x22 NOISE, x23 OSC SLOP · FILTER: x30 KEY AMOUNT (.5: 1:1), x31 VELOCITY, x32 AUDIO MOD, x33 GLIDE
// (0 off, else 3 ms * 1000^v an octave) · FILT ENV: x40 ATTACK, x41 DECAY, x42 SUSTAIN, x43 RELEASE
// (1 ms * 10000^v) · MOD: x50 AUX > OSC 1 (.5: none, +/- 36 st), x51 AUX DECAY (5 ms * 1000^v), x52 LFO >
// SHAPE, x53 LFO RATE (0.05 Hz * 600^v). The AMP page is the amplifier envelope.
// The sounds follow what the manual points at: SYNC with the aux envelope sweeping OSC 1 (p22), the sub
// octave for "low-register presence" (p22), OSC SLOP's vintage warmth (p22), the LFO on SHAPE MOD "to add
// movement and thickness" (p21), AUDIO MOD for "bell-like FM sounds" in 4-pole at full resonance (p25).
var REV2Sounds = []Preset{
	inst2(18, "PROPHET BRASS", kv{"v1": 0.3, "v2": 0.12, "v3": 0.83, "v4": 1,
		"o1": 0.5, "o2": 0, "o3": 0.5, "o4": 0, "x10": 0.5, "x11": 0, "x12": 0.5, "x13": 0.57,
		"x20": 0.5, "x21": 0, "x22": 0, "x23": 0.4, "x30": 0.5, "x31": 0.6, "x32": 0, "x33": 0,
		"x40": 0.47, "x41": 0.6, "x42": 0.45, "x43": 0.55, "x50": 0.5, "x51": 0.5, "x52": 0, "x53": 0.4,
		"voices": 6, "attack": 0.4, "decay2": 0.6, "sustain": 0.9, "release": 0.55, "reverb_send": 0.2}),
	inst2(18, "SHAPE PAD", kv{"v1": 0.44, "v2": 0.2, "v3": 0.62, "v4": 0,
		"o1": 0.5, "o2": 0, "o3": 0.4, "o4": 0, "x10": 0.5, "x11": 1, "x12": 0.3, "x13": 0.44,
		"x20": 0.45, "x21": 0, "x22": 0.03, "x23": 0.5, "x30": 0.5, "x31": 0.3, "x32": 0, "x33": 0,
		"x40": 0.82, "x41": 0.8, "x42": 0.55, "x43": 0.8, "x50": 0.5, "x51": 0.5, "x52": 0.4, "x53": 0.33,
		"voices": 6, "attack": 0.8, "decay2": 0.6, "sustain": 0.95, "release": 0.82, "reverb_send": 0.35}),
	inst2(18, "SYNC LEAD", kv{"v1": 0.55, "v2": 0.15, "v3": 0.7, "v4": 1,
		"o1": 0.75, "o2": 0, "o3": 0.5, "o4": 1, "x10": 0.5, "x11": 0, "x12": 0.5, "x13": 0.5,
		"x20": 0.2, "x21": 0.2, "x22": 0, "x23": 0.3, "x30": 0.55, "x31": 0.5, "x32": 0, "x33": 0.3,
		"x40": 0.1, "x41": 0.62, "x42": 0.5, "x43": 0.5, "x50": 0.78, "x51": 0.5, "x52": 0, "x53": 0.4,
		"voices": 1, "attack": 0.15, "decay2": 0.5, "sustain": 0.9, "release": 0.4, "reverb_send": 0.15}),
	inst2(18, "POLY PLUCK", kv{"v1": 0.35, "v2": 0.32, "v3": 0.87, "v4": 1,
		"o1": 0.5, "o2": 1.0 / 3, "o3": 0.5, "o4": 0, "x10": 0.75, "x11": 1, "x12": 0.5, "x13": 0.53,
		"x20": 0.35, "x21": 0, "x22": 0, "x23": 0.25, "x30": 0.6, "x31": 0.6, "x32": 0, "x33": 0,
		"x40": 0, "x41": 0.62, "x42": 0, "x43": 0.5, "x50": 0.5, "x51": 0.5, "x52": 0, "x53": 0.4,
		"voices": 6, "attack": 0, "decay2": 0.64, "sustain": 0, "release": 0.5, "reverb_send": 0.25}),
	inst2(18, "REV2 BASS", kv{"v1": 0.24, "v2": 0.3, "v3": 0.74, "v4": 1,
		"o1": 0.5, "o2": 0, "o3": 0.5, "o4": 0, "x10": 0.25, "x11": 1, "x12": 0.5, "x13": 0.54,
		"x20": 0.4, "x21": 0.55, "x22": 0, "x23": 0.2, "x30": 0.4, "x31": 0.5, "x32": 0, "x33": 0,
		"x40": 0, "x41": 0.5, "x42": 0.2, "x43": 0.35, "x50": 0.5, "x51": 0.5, "x52": 0, "x53": 0.4,
		"voices": 1, "attack": 0, "decay2": 0.5, "sustain": 1, "release": 0.25, "reverb_send": 0}),
	inst2(18, "SLOP STRINGS", kv{"v1": 0.5, "v2": 0.05, "v3": 0.56, "v4": 0,
		"o1": 0.5, "o2": 0, "o3": 0.3, "o4": 0, "x10": 0.5, "x11": 0, "x12": 0.7, "x13": 0.42,
		"x20": 0.5, "x21": 0, "x22": 0, "x23": 0.6, "x30": 0.55, "x31": 0.4, "x32": 0, "x33": 0,
		"x40": 0.75, "x41": 0.75, "x42": 0.7, "x43": 0.75, "x50": 0.5, "x51": 0.5, "x52": 0.5, "x53": 0.42,
		"voices": 6, "attack": 0.75, "decay2": 0.6, "sustain": 1, "release": 0.78, "reverb_send": 0.35}),
	inst2(18, "AUDIO MOD BELL", kv{"v1": 0.55, "v2": 1, "v3": 0.6, "v4": 1,
		"o1": 0.75, "o2": 2.0 / 3, "o3": 0.5, "o4": 0, "x10": 0.5, "x11": 2.0 / 3, "x12": 0.5, "x13": 0.5,
		"x20": 1, "x21": 0, "x22": 0, "x23": 0, "x30": 0.5, "x31": 0.3, "x32": 0.75, "x33": 0,
		"x40": 0, "x41": 0.6, "x42": 0.2, "x43": 0.6, "x50": 0.5, "x51": 0.5, "x52": 0, "x53": 0.4,
		"voices": 6, "attack": 0, "decay2": 0.75, "sustain": 0, "release": 0.65, "reverb_send": 0.3}),
}
