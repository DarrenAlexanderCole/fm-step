package sound

// BS2 (kind 16): after the Novation Bass Station II (Instruments/bass_station_ii_user_guide_4.14_v3_en.pdf).
// VOICE v1 FREQUENCY (20 Hz .. 20 kHz: 20 * 1000^v), v2 RESONANCE, v3 MOD ENV (.5: none, +/- 8 oct), v4 DISTORTION
// OSC 1: o1 RANGE (16', 8', 4', 2': thirds), o2 WAVE (SINE, TRI, SAW, PULSE: thirds), o3 PULSE WIDTH (5 .. 95 %, both),
// o4 PW MOD (.5: none; left the Mod Env, right LFO 2) · OSC 2: x10 PITCH (+/- 24 st on the semitones: .5 + st/48),
// x11 FINE (+/- 100 c), x12 WAVE, x13 SYNC 1-2 · MIXER: x20 OSC 1, x21 OSC 2, x22 SUB,
// x23 SUB WAVE (-1 SINE, -1 PULSE, -1 SQUARE, -2 SINE, -2 PULSE, -2 SQUARE: fifths)
// RING: x30 RING 1*2, x31 NOISE, x32 GLIDE (OFF at 0, 2 ms * 2500^v), x33 ENV PITCH (.5: none, +/- 8 oct)
// FILTER: x40 TYPE (CLASSIC LP12, LP24, BP12, BP24, HP12, HP24, ACID: sixths), x41 OVERDRIVE, x42 OSC FILT MOD,
// x43 TRACKING (1: full) · MOD ENV: x50 ATTACK, x51 DECAY, x52 SUSTAIN, x53 RELEASE (0: the AMP page's).
// The sounds follow the guide's own pointers: the Acid filter for bass (p15), the sub "to create great bass
// sounds" (p14), ring modulation's clangour (p10), Osc Sync with Osc 1 turned down (p14), pulse width
// modulation's "fat" quality (p9), paraphonic chords (p14), Osc Filter Mod (p18).
var BS2Sounds = []Preset{
	inst2(16, "ACID LINE", kv{"v1": 0.3, "v2": 0.82, "v3": 0.75, "v4": 0.3,
		"o1": 1.0 / 3, "o2": 2.0 / 3, "o3": 0.5, "o4": 0.5, "x10": 0.5, "x11": 0.5, "x12": 2.0 / 3, "x13": 0,
		"x20": 0.9, "x21": 0, "x22": 0, "x23": 0.4, "x30": 0, "x31": 0, "x32": 0.42, "x33": 0.5,
		"x40": 1, "x41": 0.35, "x42": 0, "x43": 0.6, "x50": 0, "x51": 0.52, "x52": 0, "x53": 0,
		"voices": 1, "attack": 0, "decay2": 0.5, "sustain": 0.85, "release": 0.18, "reverb_send": 0, "delay_send": 0.1}),
	inst2(16, "STATION SUB", kv{"v1": 0.36, "v2": 0.12, "v3": 0.62, "v4": 0.08,
		"o1": 1.0 / 3, "o2": 1, "o3": 0.5, "o4": 0.5, "x10": 0.5, "x11": 0.53, "x12": 2.0 / 3, "x13": 0,
		"x20": 0.6, "x21": 0.35, "x22": 0.9, "x23": 0, "x30": 0, "x31": 0, "x32": 0.3, "x33": 0.5,
		"x40": 1.0 / 6, "x41": 0.25, "x42": 0, "x43": 0.5, "x50": 0, "x51": 0.5, "x52": 0.35, "x53": 0,
		"voices": 1, "attack": 0.15, "decay2": 0.5, "sustain": 0.9, "release": 0.22, "reverb_send": 0}),
	inst2(16, "RING LEAD", kv{"v1": 0.62, "v2": 0.3, "v3": 0.62, "v4": 0.22,
		"o1": 1.0 / 3, "o2": 2.0 / 3, "o3": 0.5, "o4": 0.5, "x10": 0.5 + 7.0/48, "x11": 0.52, "x12": 1, "x13": 0,
		"x20": 0.35, "x21": 0.2, "x22": 0, "x23": 0, "x30": 0.8, "x31": 0, "x32": 0.38, "x33": 0.5,
		"x40": 0, "x41": 0.2, "x42": 0, "x43": 1, "x50": 0.1, "x51": 0.62, "x52": 0.45, "x53": 0,
		"voices": 1, "attack": 0.1, "decay2": 0.5, "sustain": 0.9, "release": 0.4, "reverb_send": 0.15, "delay_send": 0.15}),
	inst2(16, "SYNC SCREAM", kv{"v1": 0.62, "v2": 0.2, "v3": 0.6, "v4": 0.25,
		"o1": 1.0 / 3, "o2": 2.0 / 3, "o3": 0.5, "o4": 0.5, "x10": 0.75, "x11": 0.5, "x12": 2.0 / 3, "x13": 1,
		"x20": 0, "x21": 0.9, "x22": 0.3, "x23": 0, "x30": 0, "x31": 0, "x32": 0.3, "x33": 0.75,
		"x40": 1.0 / 6, "x41": 0.3, "x42": 0, "x43": 1, "x50": 0, "x51": 0.68, "x52": 0.25, "x53": 0,
		"voices": 1, "attack": 0.1, "decay2": 0.5, "sustain": 0.9, "release": 0.35, "reverb_send": 0.15}),
	inst2(16, "PARA PWM PAD", kv{"v1": 0.5, "v2": 0.18, "v3": 0.6, "v4": 0,
		"o1": 1.0 / 3, "o2": 1, "o3": 0.42, "o4": 0.85, "x10": 0.5, "x11": 0.56, "x12": 2.0 / 3, "x13": 0,
		"x20": 0.5, "x21": 0.42, "x22": 0.12, "x23": 0, "x30": 0, "x31": 0.03, "x32": 0, "x33": 0.5,
		"x40": 0, "x41": 0, "x42": 0, "x43": 0.5, "x50": 0.62, "x51": 0.75, "x52": 0.6, "x53": 0,
		"voices": 6, "attack": 0.72, "decay2": 0.6, "sustain": 0.9, "release": 0.78, "reverb_send": 0.3}),
	inst2(16, "DIRTY REESE", kv{"v1": 0.4, "v2": 0.32, "v3": 0.6, "v4": 0.42,
		"o1": 1.0 / 3, "o2": 2.0 / 3, "o3": 0.5, "o4": 0.5, "x10": 0.5, "x11": 0.58, "x12": 2.0 / 3, "x13": 0,
		"x20": 0.75, "x21": 0.75, "x22": 0.45, "x23": 0.4, "x30": 0, "x31": 0, "x32": 0.4, "x33": 0.5,
		"x40": 1.0 / 6, "x41": 0.6, "x42": 0.12, "x43": 0.4, "x50": 0.3, "x51": 0.65, "x52": 0.5, "x53": 0,
		"voices": 1, "attack": 0.12, "decay2": 0.5, "sustain": 0.9, "release": 0.2, "reverb_send": 0}),
	inst2(16, "SQUELCH FILTMOD", kv{"v1": 0.36, "v2": 0.9, "v3": 0.72, "v4": 0.15,
		"o1": 1.0 / 3, "o2": 1, "o3": 0.3, "o4": 0.5, "x10": 0.5 - 12.0/48, "x11": 0.5, "x12": 0, "x13": 0,
		"x20": 0.85, "x21": 0, "x22": 0.25, "x23": 0.4, "x30": 0, "x31": 0, "x32": 0, "x33": 0.5,
		"x40": 1, "x41": 0.5, "x42": 0.45, "x43": 0.6, "x50": 0, "x51": 0.45, "x52": 0.1, "x53": 0,
		"voices": 1, "attack": 0, "decay2": 0.5, "sustain": 0.85, "release": 0.15, "reverb_send": 0, "delay_send": 0.12}),
	inst2(16, "BP PLUCK", kv{"v1": 0.42, "v2": 0.55, "v3": 0.72, "v4": 0.1,
		"o1": 0.6667, "o2": 2.0 / 3, "o3": 0.5, "o4": 0.5, "x10": 0.5 + 12.0/48, "x11": 0.54, "x12": 1, "x13": 0,
		"x20": 0.9, "x21": 0.55, "x22": 0, "x23": 0, "x30": 0, "x31": 0.05, "x32": 0, "x33": 0.5,
		"x40": 0.5, "x41": 0.15, "x42": 0, "x43": 1, "x50": 0, "x51": 0.48, "x52": 0, "x53": 0.45,
		"voices": 4, "attack": 0, "decay2": 0.48, "sustain": 0, "release": 0.4, "reverb_send": 0.25}),
}
