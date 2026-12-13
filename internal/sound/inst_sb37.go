package sound

// SB37 (kind 9): after the Moog Subsequent 37 (Instruments/Subsequent_37_Manual_0.pdf).
// VOICE v1 CUTOFF (20 Hz .. 20 kHz: 20 * 1000^v), v2 RESONANCE (0-10; past .7 it sings), v3 EG AMOUNT (.5: none),
// v4 MULTIDRIVE · OSC 1: o1 OCTAVE (16', 8', 4', 2': thirds), o2 WAVE (TRI 0, SAW 1/3, SQUARE 2/3, PULSE 1),
// o3 LEVEL (.5 = 5, unity), o4 KB RESET · OSC 2: x10 OCTAVE, x11 WAVE, x12 LEVEL, x13 HARD SYNC
// TUNE: x20 FREQUENCY (OSC 2 +/- 7 st, .5: 0, 1: a fifth up), x21 BEAT (+/- 3.5 Hz, .5: 0), x22 GLIDE,
// x23 GLIDE TYPE (LCR, LCT, EXP, LCR / LCT / EXP LEGATO: fifths) · MIXER: x30 SUB OSC, x31 NOISE, x32 FDBK
// FILTER: x40 SLOPE (6, 12, 18, 24 DB: thirds), x41 KB TRACK (.5: 1:1), x42 VEL AMT
// FILT EG: x50 ATTACK, x51 DECAY, x52 SUSTAIN, x53 RELEASE (1 ms * 10000^v). The AMP page is the amp EG.
// The sounds follow what the manual sets out to make: the sub oscillator's "monstrous Moog bass" (p27),
// FREQUENCY fully up for "power chords with just one finger" (p26), HARD SYNC (p26), the mixer
// FEEDBACK's grit (p27), noise "for programming punchy percussion" (p27), the slopes (p29).
var SB37Sounds = []Preset{
	inst2(9, "MOOG SUB BASS", kv{"v1": 0.34, "v2": 0.2, "v3": 0.75, "v4": 0.2,
		"o1": 1.0 / 3, "o2": 1.0 / 3, "o3": 0.6, "o4": 1, "x10": 1.0 / 3, "x11": 1.0 / 3, "x12": 0.5, "x13": 0,
		"x20": 0.5, "x21": 0.56, "x22": 0.2, "x23": 0.6, "x30": 0.7, "x31": 0, "x32": 0, "x33": 0,
		"x40": 1, "x41": 0.35, "x42": 0.4, "x43": 0, "x50": 0, "x51": 0.5, "x52": 0.25, "x53": 0.45,
		"voices": 1, "attack": 0.1, "decay2": 0.5, "sustain": 0.9, "release": 0.25, "reverb_send": 0}),
	inst2(9, "POWER FIFTH", kv{"v1": 0.5, "v2": 0.25, "v3": 0.68, "v4": 0.45,
		"o1": 1.0 / 3, "o2": 1.0 / 3, "o3": 0.6, "o4": 0, "x10": 1.0 / 3, "x11": 1.0 / 3, "x12": 0.6, "x13": 0,
		"x20": 1, "x21": 0.5, "x22": 0.3, "x23": 0, "x30": 0.3, "x31": 0, "x32": 0, "x33": 0,
		"x40": 1, "x41": 0.5, "x42": 0.3, "x43": 0, "x50": 0.3, "x51": 0.62, "x52": 0.5, "x53": 0.55,
		"voices": 1, "attack": 0.2, "decay2": 0.5, "sustain": 0.9, "release": 0.4, "reverb_send": 0.12}),
	inst2(9, "SYNC LEAD", kv{"v1": 0.62, "v2": 0.15, "v3": 0.62, "v4": 0.3,
		"o1": 1.0 / 3, "o2": 1.0 / 3, "o3": 0.2, "o4": 1, "x10": 2.0 / 3, "x11": 1.0 / 3, "x12": 0.65, "x13": 1,
		"x20": 0.86, "x21": 0.5, "x22": 0.25, "x23": 0.6, "x30": 0.25, "x31": 0, "x32": 0, "x33": 0,
		"x40": 1, "x41": 0.5, "x42": 0.3, "x43": 0, "x50": 0.1, "x51": 0.6, "x52": 0.45, "x53": 0.5,
		"voices": 1, "attack": 0.1, "decay2": 0.5, "sustain": 0.9, "release": 0.35, "reverb_send": 0.15}),
	inst2(9, "FEEDBACK GROWL", kv{"v1": 0.4, "v2": 0.35, "v3": 0.7, "v4": 0.55,
		"o1": 0, "o2": 2.0 / 3, "o3": 0.55, "o4": 0, "x10": 1.0 / 3, "x11": 1.0 / 3, "x12": 0.5, "x13": 0,
		"x20": 0.5, "x21": 0.6, "x22": 0, "x23": 0, "x30": 0.4, "x31": 0, "x32": 0.7, "x33": 0,
		"x40": 2.0 / 3, "x41": 0.4, "x42": 0.5, "x43": 0, "x50": 0, "x51": 0.55, "x52": 0.35, "x53": 0.5,
		"voices": 1, "attack": 0.1, "decay2": 0.5, "sustain": 0.9, "release": 0.25, "reverb_send": 0}),
	inst2(9, "37 BRASS", kv{"v1": 0.4, "v2": 0.1, "v3": 0.74, "v4": 0.15,
		"o1": 1.0 / 3, "o2": 1.0 / 3, "o3": 0.5, "o4": 0, "x10": 1.0 / 3, "x11": 1.0 / 3, "x12": 0.5, "x13": 0,
		"x20": 0.505, "x21": 0.55, "x22": 0, "x23": 0, "x30": 0, "x31": 0, "x32": 0, "x33": 0,
		"x40": 1, "x41": 0.5, "x42": 0.6, "x43": 0, "x50": 0.54, "x51": 0.68, "x52": 0.55, "x53": 0.6,
		"voices": 4, "attack": 0.42, "decay2": 0.6, "sustain": 0.85, "release": 0.5, "reverb_send": 0.2}),
	inst2(9, "NOISE PERC", kv{"v1": 0.5, "v2": 0.62, "v3": 0.82, "v4": 0.35,
		"o1": 1.0 / 3, "o2": 0, "o3": 0.25, "o4": 1, "x10": 1.0 / 3, "x11": 0, "x12": 0, "x13": 0,
		"x20": 0.5, "x21": 0.5, "x22": 0, "x23": 0, "x30": 0, "x31": 0.75, "x32": 0, "x33": 0,
		"x40": 1, "x41": 0.7, "x42": 0.6, "x43": 0, "x50": 0, "x51": 0.4, "x52": 0, "x53": 0.4,
		"voices": 3, "attack": 0, "decay2": 0.42, "sustain": 0, "release": 0.3, "reverb_send": 0.1}),
	inst2(9, "SOFT TRI PAD", kv{"v1": 0.5, "v2": 0.15, "v3": 0.6, "v4": 0,
		"o1": 1.0 / 3, "o2": 0.1, "o3": 0.5, "o4": 0, "x10": 2.0 / 3, "x11": 0.5, "x12": 0.3, "x13": 0,
		"x20": 0.5, "x21": 0.58, "x22": 0, "x23": 0, "x30": 0.2, "x31": 0.05, "x32": 0, "x33": 0,
		"x40": 1.0 / 3, "x41": 0.5, "x42": 0.3, "x43": 0, "x50": 0.7, "x51": 0.75, "x52": 0.6, "x53": 0.75,
		"voices": 6, "attack": 0.72, "decay2": 0.6, "sustain": 0.9, "release": 0.75, "reverb_send": 0.3}),
}
