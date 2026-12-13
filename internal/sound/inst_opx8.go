package sound

// OPX8Sounds (0.17.0): OPX8's factory sounds (kind 14, engine 38; dsp/inst_opx8.h), after the
// FM-X engine of the Yamaha MODX. Our own patches, none of Yamaha's.
//
// VOICE: v1 ALGORITHM (1-32: (n - 1) / 31), v2 FEEDBACK (0-7: sevenths), v3 BRIGHT (.5: 0 dB),
// v4 FILTER (.5: off, under it LP closing, over it HP opening).
// OP 1+2: o1 LEVEL 1, o2 LEVEL 2, o3 RATIO 1, o4 RATIO 2 · OP 3+4: x10.. · OP 5+6: x20.. · OP 7+8: x30..
// LEVEL 99: 1. RATIO: the coarse ratio n is n / 31 (0.50: 0); 1.5 is 1.5 / 31 (it glides between).
// FORM: x40 FORM (SINE, ALL, ODD, RES: thirds), x41 SKIRT, x42 RES (harmonic h: (h - 1) / 15),
// x43 TARGET (CARRIERS, MODULATORS, ALL, OP 1-8: tenths).
// MOD EG: x50 ATTACK, x51 DECAY, x52 SUSTAIN, x53 SCALING.
// AMP: attack ln(t / 1 ms) / ln(4000), decay2 / release ln(t / 10 ms) / ln(600).
var OPX8Sounds = []Preset{
	// four carrier / modulator pairs, slightly apart: a tine (OP 4 at 14, gone at once by SCALING), the body, the bark
	inst2(14, "8OP E.PIANO", kv{"v1": 6.0 / 31, "v2": 0, "v3": 0.55, "v4": 0.5,
		"o1": 0.99, "o2": 0.72, "o3": 1.0 / 31, "o4": 1.0 / 31,
		"x10": 0.8, "x11": 0.62, "x12": 1.09 / 31, "x13": 14.0 / 31,
		"x20": 0.62, "x21": 0.55, "x22": 0.92 / 31, "x23": 1.0 / 31,
		"x30": 0.45, "x31": 0.5, "x32": 4.0 / 31, "x33": 1.0 / 31,
		"x40": 0, "x41": 0.3, "x42": 0, "x43": 0,
		"x50": 0, "x51": 0.55, "x52": 0.35, "x53": 0.35,
		"voices": 8, "attack": 0, "decay2": 0.83, "sustain": 0.25, "release": 0.56, "reverb_send": 0.18}),
	// two carriers, each under three modulators at bell ratios (3.5, 5, 7 / 2.76, 9, 11)
	inst2(14, "GLASS BELL", kv{"v1": 9.0 / 31, "v2": 0, "v3": 0.5, "v4": 0.5,
		"o1": 0.95, "o2": 0.7, "o3": 1.0 / 31, "o4": 3.5 / 31,
		"x10": 0.55, "x11": 0.5, "x12": 5.0 / 31, "x13": 7.0 / 31,
		"x20": 0.92, "x21": 0.6, "x22": 2.0 / 31, "x23": 2.76 / 31,
		"x30": 0.5, "x31": 0.45, "x32": 9.0 / 31, "x33": 11.0 / 31,
		"x40": 0, "x41": 0.3, "x42": 0, "x43": 0,
		"x50": 0, "x51": 0.7, "x52": 0.2, "x53": 0.38,
		"voices": 8, "attack": 0, "decay2": 0.95, "sustain": 0, "release": 0.8, "reverb_send": 0.3}),
	// a 4-stack for the punch, a sub pair at 0.50, and OP 7 as a RES operator: a formant that growls
	inst2(14, "RES BASS", kv{"v1": 4.0 / 31, "v2": 5.0 / 7, "v3": 0.5, "v4": 0.38,
		"o1": 0.99, "o2": 0.78, "o3": 1.0 / 31, "o4": 1.0 / 31,
		"x10": 0.62, "x11": 0.5, "x12": 1.0 / 31, "x13": 2.0 / 31,
		"x20": 0.9, "x21": 0.55, "x22": 0, "x23": 0,
		"x30": 0.88, "x31": 0.6, "x32": 1.0 / 31, "x33": 1.0 / 31,
		"x40": 1, "x41": 0.55, "x42": 4.0 / 15, "x43": 9.0 / 10,
		"x50": 0, "x51": 0.42, "x52": 0.3, "x53": 0.15,
		"voices": 2, "attack": 0, "decay2": 0.5, "sustain": 0.9, "release": 0.25, "reverb_send": 0}),
	// OP 8 into seven carriers at 1-7, each an ALL operator (a saw-like spectrum of its own): additive
	// strings the MOD EG and the low-pass open slowly
	inst2(14, "SPECTRAL PAD", kv{"v1": 20.0 / 31, "v2": 0, "v3": 0.4, "v4": 0.32,
		"o1": 0.95, "o2": 0.8, "o3": 1.0 / 31, "o4": 2.03 / 31,
		"x10": 0.62, "x11": 0.55, "x12": 2.97 / 31, "x13": 4.0 / 31,
		"x20": 0.5, "x21": 0.45, "x22": 1.08 / 31, "x23": 0,
		"x30": 0.6, "x31": 0.4, "x32": 0.93 / 31, "x33": 5.0 / 31,
		"x40": 1.0 / 3, "x41": 0.55, "x42": 0, "x43": 0,
		"x50": 0.75, "x51": 0.8, "x52": 0.7, "x53": 0,
		"voices": 8, "attack": 0.72, "decay2": 0.7, "sustain": 0.9, "release": 0.75, "reverb_send": 0.35}),
	// a 6-stack and a pair, the modulators ODD (squares inside the FM), feedback on OP 8
	inst2(14, "ODD LEAD", kv{"v1": 1.0 / 31, "v2": 4.0 / 7, "v3": 0.45, "v4": 0.42,
		"o1": 0.99, "o2": 0.6, "o3": 1.0 / 31, "o4": 1.0 / 31,
		"x10": 0.5, "x11": 0.4, "x12": 2.0 / 31, "x13": 1.0 / 31,
		"x20": 0.35, "x21": 0.4, "x22": 3.0 / 31, "x23": 1.0 / 31,
		"x30": 0.8, "x31": 0.55, "x32": 2.01 / 31, "x33": 1.0 / 31,
		"x40": 2.0 / 3, "x41": 0.45, "x42": 0, "x43": 0.1,
		"x50": 0.2, "x51": 0.6, "x52": 0.75, "x53": 0.1,
		"voices": 1, "attack": 0.25, "decay2": 0.5, "sustain": 0.9, "release": 0.4, "reverb_send": 0.15}),
	// eight sines at the drawbars' footages (16', 8', 5 1/3', 4', 2 2/3', 2', 1 1/3', 1'): the eight-op organ
	inst2(14, "8 BAR ORGAN", kv{"v1": 1, "v2": 0, "v3": 0.5, "v4": 0.5,
		"o1": 0.9, "o2": 0.99, "o3": 0, "o4": 1.0 / 31,
		"x10": 0.85, "x11": 0.8, "x12": 1.5 / 31, "x13": 2.0 / 31,
		"x20": 0.6, "x21": 0.7, "x22": 3.0 / 31, "x23": 4.0 / 31,
		"x30": 0.4, "x31": 0.55, "x32": 6.0 / 31, "x33": 8.0 / 31,
		"x40": 0, "x41": 0.3, "x42": 0, "x43": 0,
		"x50": 0, "x51": 0.5, "x52": 1, "x53": 0,
		"voices": 8, "attack": 0.2, "decay2": 0.5, "sustain": 1, "release": 0.12, "reverb_send": 0.15}),
	// RES carriers: OP 1 and 3 (a hair apart) ring around the 3rd harmonic, OP 7 at ratio 3 around the
	// 9th: a vowel's two formants, under gentle modulators
	inst2(14, "FORMANT CHOIR", kv{"v1": 6.0 / 31, "v2": 0, "v3": 0.35, "v4": 0.5,
		"o1": 0.95, "o2": 0.45, "o3": 1.0 / 31, "o4": 1.0 / 31,
		"x10": 0.92, "x11": 0.4, "x12": 1.01 / 31, "x13": 2.0 / 31,
		"x20": 0.0, "x21": 0.0, "x22": 1.0 / 31, "x23": 1.0 / 31,
		"x30": 0.85, "x31": 0.35, "x32": 3.0 / 31, "x33": 1.0 / 31,
		"x40": 1, "x41": 0.62, "x42": 2.0 / 15, "x43": 0,
		"x50": 0.7, "x51": 0.6, "x52": 0.8, "x53": 0,
		"voices": 8, "attack": 0.75, "decay2": 0.6, "sustain": 0.9, "release": 0.72, "reverb_send": 0.35}),
}
