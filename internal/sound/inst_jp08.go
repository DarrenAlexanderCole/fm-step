package sound

// JP08 (kind 24): after the Roland JP-08, the Boutique Jupiter-8 (Instruments/JP-08_e02_w.pdf).
// VOICE v1 CUTOFF (16 Hz * 2^(10.3 v)), v2 RES, v3 ENV MOD (.5: none; right opens, left the polarity
// turned over; 8 * e^2 octaves), v4 SLOPE (0: -12 dB, 1: -24 dB) · VCO-1: o1 RANGE (64' 32' 16' 8' 4' 2':
// fifths, 8' = .6), o2 WAVE (SINE 0, TRI .2, SAW .4, PULSE .6, SQUARE .8, NOISE 1), o3 CROSS MOD, o4 PULSE
// WIDTH · VCO-2: x10 RANGE (LOW 0, 64' .. 2' in sixths, 8' = 4/6), x11 WAVE, x12 TUNE (.5: 0, +/- 7 st *
// u|u|), x13 SYNC · VCO MOD: x20 LFO MOD, x21 ENV MOD, x22 FREQ MOD (0 VCO-1, .5 VCO-2, 1 both), x23 PWM
// (0 MAN, .5 LFO, 1 ENV-1) · MIX + VCF: x30 SOURCE MIX (.5 both at .7), x31 HPF (0 off, 20 Hz * 100^v),
// x32 KEY FOLLOW (.5 none, 1 = 1:1, 0 = -1:1), x33 VCF ENV (0 ENV-1, 1 ENV-2) · ENV-1: x40 A (1 ms *
// 5000^v), x41 D, x42 S, x43 R (2 ms * 5000^v) · LFO: x50 RATE (0.1 Hz * 300^v), x51 DELAY (3 v^2 s),
// x52 VCF LFO MOD, x53 WAVE (SINE, TRI, SAW, SQUARE, RANDOM, NOISE: fifths). The AMP page is ENV-2.
// The sounds are the Jupiter's classics the sheet's panel points at: two detuned saws with ENV-1 opening
// the 24 dB (brass), a 12 dB with the HPF thinning the low end (strings), SYNC with ENV MOD sweeping
// VCO-2 (the sync lead), CROSS MOD for "metallic sounds", a square + saw bass and a PWM pad.
var JP08Sounds = []Preset{
	inst2(24, "JUPITER BRASS", kv{"v1": 0.44, "v2": 0.1, "v3": 0.85, "v4": 1,
		"o1": 0.6, "o2": 0.4, "o3": 0, "o4": 0, "x10": 4.0 / 6, "x11": 0.4, "x12": 0.545, "x13": 0,
		"x20": 0.1, "x21": 0, "x22": 1, "x23": 0, "x30": 0.5, "x31": 0, "x32": 0.75, "x33": 0,
		"x40": 0.52, "x41": 0.66, "x42": 0.5, "x43": 0.62, "x50": 0.7, "x51": 0.5, "x52": 0, "x53": 0,
		"voices": 6, "attack": 0.41, "decay2": 0.72, "sustain": 0.9, "release": 0.56, "reverb_send": 0.22}),
	inst2(24, "JP STRINGS", kv{"v1": 0.66, "v2": 0.05, "v3": 0.55, "v4": 0,
		"o1": 0.6, "o2": 0.4, "o3": 0, "o4": 0, "x10": 4.0 / 6, "x11": 0.4, "x12": 0.56, "x13": 0,
		"x20": 0.12, "x21": 0, "x22": 1, "x23": 0, "x30": 0.5, "x31": 0.45, "x32": 0.7, "x33": 1,
		"x40": 0.6, "x41": 0.7, "x42": 0.8, "x43": 0.7, "x50": 0.68, "x51": 0.6, "x52": 0, "x53": 1.0 / 5,
		"voices": 6, "attack": 0.72, "decay2": 0.7, "sustain": 1, "release": 0.75, "reverb_send": 0.4}),
	inst2(24, "SYNC LEAD", kv{"v1": 0.62, "v2": 0.2, "v3": 0.7, "v4": 1,
		"o1": 0.6, "o2": 0.4, "o3": 0, "o4": 0, "x10": 4.0 / 6, "x11": 0.4, "x12": 0.92, "x13": 1,
		"x20": 0.14, "x21": 0.55, "x22": 0.5, "x23": 0, "x30": 0.75, "x31": 0.1, "x32": 0.7, "x33": 0,
		"x40": 0, "x41": 0.62, "x42": 0.3, "x43": 0.5, "x50": 0.7, "x51": 0.45, "x52": 0, "x53": 0,
		"voices": 1, "attack": 0.1, "decay2": 0.6, "sustain": 0.9, "release": 0.45, "reverb_send": 0.18}),
	inst2(24, "CROSS MOD BELL", kv{"v1": 0.72, "v2": 0.1, "v3": 0.62, "v4": 0,
		"o1": 0.6, "o2": 0, "o3": 0.55, "o4": 0, "x10": 5.0 / 6, "x11": 0, "x12": 0.8, "x13": 0,
		"x20": 0, "x21": 0, "x22": 0, "x23": 0, "x30": 0.15, "x31": 0.2, "x32": 0.75, "x33": 1,
		"x40": 0, "x41": 0.7, "x42": 0.2, "x43": 0.7, "x50": 0.6, "x51": 0, "x52": 0, "x53": 0,
		"voices": 6, "attack": 0, "decay2": 0.83, "sustain": 0, "release": 0.78, "reverb_send": 0.35}),
	inst2(24, "JP BASS", kv{"v1": 0.36, "v2": 0.35, "v3": 0.8, "v4": 1,
		"o1": 0.4, "o2": 0.8, "o3": 0, "o4": 0, "x10": 0.5, "x11": 0.4, "x12": 0.535, "x13": 0,
		"x20": 0, "x21": 0, "x22": 1, "x23": 0, "x30": 0.5, "x31": 0, "x32": 0.75, "x33": 0,
		"x40": 0, "x41": 0.45, "x42": 0.1, "x43": 0.3, "x50": 0.6, "x51": 0, "x52": 0, "x53": 0,
		"voices": 1, "attack": 0, "decay2": 0.5, "sustain": 1, "release": 0.2, "reverb_send": 0}),
	inst2(24, "PWM PAD", kv{"v1": 0.56, "v2": 0.15, "v3": 0.6, "v4": 0,
		"o1": 0.6, "o2": 0.6, "o3": 0, "o4": 0.7, "x10": 0.5, "x11": 0.4, "x12": 0.53, "x13": 0,
		"x20": 0, "x21": 0, "x22": 1, "x23": 0.5, "x30": 0.45, "x31": 0.3, "x32": 0.6, "x33": 0,
		"x40": 0.75, "x41": 0.8, "x42": 0.6, "x43": 0.75, "x50": 0.4, "x51": 0, "x52": 0.1, "x53": 0,
		"voices": 6, "attack": 0.77, "decay2": 0.7, "sustain": 1, "release": 0.83, "reverb_send": 0.4}),
}
