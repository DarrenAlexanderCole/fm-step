package sound

// STRX (kind 23): after the Erica Synths SYNTRX II (Instruments/998723.pdf), its re-imagination of the EMS
// Synthi AKS. VOICE v1 LPF (20 Hz .. 20 kHz: 20 * 1000^v), v2 RESONANCE (0-10; from .7 it sings), v3 HPF
// (10 Hz .. 10 kHz: 10 * 1000^v, 0 open), v4 DRIFT · OSC 1: o1 SHAPE (.5 a sine and a square; left inverted
// sharkfin, right sharkfin, the pulse narrowing either way), o2 SINE, o3 PULSE, o4 OCTAVE (-3 .. +3: sixths,
// .5 = 0) · OSC 2: x10 SHAPE (pulse narrows, saw spreads), x11 SAW, x12 PULSE, x13 TUNE (+/- 24 st: .5 + st/48)
// OSC 3: x20 RATE (0.05 * 10000^v Hz), x21 SHAPE (0 triangle, 1 ramp), x22 NOISE, x23 COLOUR (0 LOW, .5 white,
// 1 HIGH) · TRAPEZOID: x30 ATTACK (6 ms * 141.7^v), x31 ON (1.5 s * v^2), x32 DECAY (16 ms * 125^v), x33 OFF
// (14 ms .. 1.3 s across 0 .. .9; from .9 ONE SHOT) · PINS > PITCH: x40 OSC 3 (+/- 24 st * v^2), x41 OSC 2 >
// OSC 1 (36 st * v^2), x42 S&H (+/- 12 st * v^2), x43 TRAP (+24 st * v^2) · PINS > TONE: x50 TRAP > FILTER
// (+8 oct * v), x51 OSC 3 > FILTER (+/- 4 oct * v^2), x52 RING > OUT, x53 TRAP > VCA.
// The sounds follow the manual's "daunting drones to powerful basslines and glitched noisescapes" (p3):
// the looping trapezoid on the VCA (p10, p20), the ring modulator's "metallic, bell-like sounds" (p9),
// OSC 3 into the filter (p21), the S&H's "random voltage steps" (p9), the filter singing from 7 (p8).
var STRXSounds = []Preset{
	inst2(23, "TRAPEZOID SWELL", kv{"v1": 0.5, "v2": 0.35, "v3": 0.1, "v4": 0.3,
		"o1": 0.62, "o2": 0.55, "o3": 0, "o4": 0.5, "x10": 0.35, "x11": 0.45, "x12": 0, "x13": 0.5 + 0.08/48,
		"x20": 0.2, "x21": 0, "x22": 0.05, "x23": 0.3, "x30": 0.85, "x31": 0.45, "x32": 0.75, "x33": 0.5,
		"x40": 0.06, "x41": 0, "x42": 0, "x43": 0, "x50": 0.4, "x51": 0, "x52": 0, "x53": 0.85,
		"voices": 4, "attack": 0.47, "decay2": 0.6, "sustain": 0.9, "release": 0.72, "reverb_send": 0.3}),
	inst2(23, "RING BELLS", kv{"v1": 0.6, "v2": 0.1, "v3": 0.25, "v4": 0.15,
		"o1": 0.5, "o2": 0.35, "o3": 0, "o4": 0.5, "x10": 0, "x11": 0, "x12": 0, "x13": 0.5 + 17.4/48,
		"x20": 0.25, "x21": 0, "x22": 0, "x23": 0.5, "x30": 0, "x31": 0, "x32": 0.93, "x33": 1,
		"x40": 0.05, "x41": 0, "x42": 0, "x43": 0, "x50": 0.3, "x51": 0, "x52": 0.9, "x53": 0,
		"voices": 6, "attack": 0, "decay2": 0.81, "sustain": 0, "release": 0.8, "reverb_send": 0.3}),
	inst2(23, "WILD FM DRONE", kv{"v1": 0.62, "v2": 0.55, "v3": 0.3, "v4": 0.65,
		"o1": 0.3, "o2": 0.6, "o3": 0.2, "o4": 1.0 / 3, "x10": 0.6, "x11": 0.35, "x12": 0, "x13": 0.5 + 7.0/48,
		"x20": 0.19, "x21": 0, "x22": 0.1, "x23": 0.2, "x30": 0.9, "x31": 0.9, "x32": 0.9, "x33": 0.75,
		"x40": 0.2, "x41": 0.42, "x42": 0, "x43": 0, "x50": 0.3, "x51": 0.35, "x52": 0.2, "x53": 0.4,
		"voices": 2, "attack": 0.8, "decay2": 0.6, "sustain": 1, "release": 0.83, "reverb_send": 0.35}),
	inst2(23, "NOISE SWEEP", kv{"v1": 0.32, "v2": 0.78, "v3": 0.05, "v4": 0.2,
		"o1": 0.5, "o2": 0, "o3": 0, "o4": 0.5, "x10": 0, "x11": 0, "x12": 0, "x13": 0.5,
		"x20": 0.25, "x21": 0.5, "x22": 0.85, "x23": 0.5, "x30": 0.9, "x31": 0.5, "x32": 0.95, "x33": 0.65,
		"x40": 0, "x41": 0, "x42": 0, "x43": 0, "x50": 0.55, "x51": 0.6, "x52": 0, "x53": 0.3,
		"voices": 2, "attack": 0.5, "decay2": 0.6, "sustain": 1, "release": 0.75, "reverb_send": 0.3}),
	inst2(23, "SYNTHI BASS", kv{"v1": 0.3, "v2": 0.45, "v3": 0.05, "v4": 0.15,
		"o1": 0.3, "o2": 0.4, "o3": 0.4, "o4": 0.5, "x10": 0.15, "x11": 0.45, "x12": 0, "x13": 0.25,
		"x20": 0.3, "x21": 0, "x22": 0, "x23": 0.5, "x30": 0, "x31": 0.1, "x32": 0.5, "x33": 1,
		"x40": 0, "x41": 0.08, "x42": 0, "x43": 0, "x50": 0.55, "x51": 0, "x52": 0, "x53": 0.35,
		"voices": 1, "attack": 0.1, "decay2": 0.5, "sustain": 0.9, "release": 0.3, "reverb_send": 0}),
	inst2(23, "RANDOM RAIN", kv{"v1": 0.6, "v2": 0.3, "v3": 0.2, "v4": 0.2,
		"o1": 0.75, "o2": 1, "o3": 0, "o4": 2.0 / 3, "x10": 0, "x11": 0, "x12": 0, "x13": 0.5,
		"x20": 0.52, "x21": 0, "x22": 0, "x23": 0.5, "x30": 0, "x31": 0, "x32": 0.33, "x33": 0.2,
		"x40": 0, "x41": 0, "x42": 0.55, "x43": 0, "x50": 0.3, "x51": 0, "x52": 0.2, "x53": 1,
		"voices": 2, "attack": 0, "decay2": 0.5, "sustain": 1, "release": 0.55, "reverb_send": 0.35}),
	inst2(23, "SCI-FI ZAP", kv{"v1": 0.55, "v2": 0.5, "v3": 0.15, "v4": 0.1,
		"o1": 0.85, "o2": 0.4, "o3": 0.3, "o4": 0.5, "x10": 0.3, "x11": 0.3, "x12": 0, "x13": 0.5 + 5.0/48,
		"x20": 0.69, "x21": 1, "x22": 0, "x23": 0.5, "x30": 0, "x31": 0, "x32": 0.42, "x33": 0.45,
		"x40": 0, "x41": 0.2, "x42": 0.25, "x43": 0.85, "x50": 0.35, "x51": 0, "x52": 0.45, "x53": 0.9,
		"voices": 2, "attack": 0, "decay2": 0.5, "sustain": 1, "release": 0.4, "reverb_send": 0.25}),
}
