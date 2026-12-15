package sound

// LYRASounds: LYRA's factory sounds (kind 25, engine 49; dsp/inst_lyra.h), after the SOMA Lyra-8
// (Instruments/LYRA-8_manual_Eng_V2_1.pdf). Our own patches, none of SOMA's; the kinds follow the
// manual's "mastering the instrument" steps (p8-9: the organ, FM, the LFO, HOLD drones, distortion).
//
// VOICE v1 SHARP (gain 1 + 30 v^3), v2 MOD (3 v^2 oct at 110 Hz; LFO 2 v^2 oct), v3 DRIVE (1 + 60 v^2), v4 MIX ·
// PAIR: o1 TUNE B (.5: with A, +/- 12 st across), o2 BEAT (8 Hz * v^2), o3 RANGE (BASS, MID, HIGH:
// halves), o4 BLEND (A .. B) · MOD: x10 SOURCE (OFF, PAIR, LFO, TOTAL FB: thirds), x11 NEXT (x 2^(4v-2):
// .5 x1, .75 x2), x12 STRUCT (OPEN, LOOP) · SENSOR: x20 TOUCH (3 ms * 1000^v), x21 HOLD, x22 BEND,
// x23 FAST · HYPER LFO: x30 FREQ A, x31 FREQ B (0.05 Hz * 800^v), x32 AND/OR (OR 0, AND 1), x33 LINK ·
// ORGANISM: x40 VIBRATO, x41 DRIFT, x42 NOISE. The AMP page: attack ln(t / 1 ms) / ln(4000), decay2 /
// release ln(t / 10 ms) / ln(600). The MOD DELAY is the track's DELAY (delay_send, delay_feedback).
var LYRASounds = []Preset{
	// a drone (p9: HOLD on, play the knobs): a fifth, slow touch, the pair falls to HOLD and stays
	inst2(25, "SLOW DRONE", kv{"v1": 0.15, "v2": 0.3, "v3": 0.18, "v4": 0.5,
		"o1": 0.7917, "o2": 0.25, "o3": 0.5, "o4": 0.45, "x10": 1.0 / 3, "x11": 0.646, "x12": 0, "x13": 0,
		"x20": 0.75, "x21": 0.5, "x22": 0.2, "x23": 0, "x30": 0.3, "x31": 0.4, "x32": 0, "x33": 0,
		"x40": 0.2, "x41": 0.5, "x42": 0.2, "x43": 0,
		"voices": 8, "attack": 0.855, "decay2": 0.7, "sustain": 1, "release": 1, "delay_send": 0.25, "delay_feedback": 0.55, "reverb_send": 0.4}),
	// FM growl (p8 step 2): the pairs in a closed loop, low, half sharp, through the distortion
	inst2(25, "FM GROWL", kv{"v1": 0.5, "v2": 0.55, "v3": 0.45, "v4": 0.7,
		"o1": 0.5, "o2": 0.3, "o3": 0.5, "o4": 0.5, "x10": 1.0 / 3, "x11": 0.25, "x12": 1, "x13": 0,
		"x20": 0.2, "x21": 0, "x22": 0.35, "x23": 0, "x30": 0.4, "x31": 0.5, "x32": 0, "x33": 0,
		"x40": 0, "x41": 0.4, "x42": 0.1, "x43": 0,
		"voices": 4, "attack": 0.2, "decay2": 0.6, "sustain": 0.9, "release": 0.6, "reverb_send": 0.1}),
	// a choir of sharp pairs, beating, the vibratos each their own
	inst2(25, "SHARP CHOIR", kv{"v1": 0.75, "v2": 0.15, "v3": 0.1, "v4": 0.4,
		"o1": 0.5, "o2": 0.45, "o3": 0.5, "o4": 0.5, "x10": 1.0 / 3, "x11": 0.75, "x12": 0, "x13": 0,
		"x20": 0.55, "x21": 0.2, "x22": 0.15, "x23": 0, "x30": 0.3, "x31": 0.4, "x32": 0, "x33": 0,
		"x40": 0.45, "x41": 0.35, "x42": 0.1, "x43": 0,
		"voices": 8, "attack": 0.75, "decay2": 0.6, "sustain": 1, "release": 0.86, "reverb_send": 0.5}),
	// the HYPER LFO on the pitch (p9 step 3): 4 Hz AND 6 Hz, linked: rhythmic flutter
	inst2(25, "HYPER FLUTTER", kv{"v1": 0.4, "v2": 0.35, "v3": 0.2, "v4": 0.5,
		"o1": 0.7083, "o2": 0.2, "o3": 0.5, "o4": 0.5, "x10": 2.0 / 3, "x11": 0.5, "x12": 0, "x13": 0,
		"x20": 0.3, "x21": 0.3, "x22": 0.1, "x23": 0, "x30": 0.6555, "x31": 0.716, "x32": 1, "x33": 1,
		"x40": 0, "x41": 0.3, "x42": 0.15, "x43": 0,
		"voices": 6, "attack": 0.4, "decay2": 0.6, "sustain": 1, "release": 0.75, "delay_send": 0.3, "reverb_send": 0.3}),
	// everything through itself (p4 #10: TOTAL FB) and the distortion full: a distorted mass
	inst2(25, "DISTORTED MASS", kv{"v1": 0.6, "v2": 0.32, "v3": 0.85, "v4": 1,
		"o1": 0.5417, "o2": 0.35, "o3": 0, "o4": 0.5, "x10": 1, "x11": 0.5, "x12": 0, "x13": 0,
		"x20": 0.45, "x21": 0.4, "x22": 0.25, "x23": 0, "x30": 0.3, "x31": 0.4, "x32": 0, "x33": 0,
		"x40": 0.1, "x41": 0.5, "x42": 0.35, "x43": 0,
		"voices": 8, "attack": 0.68, "decay2": 0.6, "sustain": 1, "release": 0.94, "reverb_send": 0.25}),
	// a glassy bell: sine-ish pairs an octave apart, the next pair at x3.5 fading with the envelope
	inst2(25, "GLASSY BELL", kv{"v1": 0, "v2": 0.4, "v3": 0, "v4": 0,
		"o1": 1, "o2": 0.15, "o3": 1, "o4": 0.35, "x10": 1.0 / 3, "x11": 0.952, "x12": 0, "x13": 0,
		"x20": 0, "x21": 0, "x22": 0, "x23": 0, "x30": 0.3, "x31": 0.4, "x32": 0, "x33": 0,
		"x40": 0.1, "x41": 0.2, "x42": 0.05, "x43": 0,
		"voices": 8, "attack": 0, "decay2": 0.78, "sustain": 0, "release": 0.78, "delay_send": 0.2, "reverb_send": 0.4}),
	// the organ (p8 step 1): no modulation, an octave pair, the vibratos on
	inst2(25, "ORGAN EIGHT", kv{"v1": 0.3, "v2": 0, "v3": 0.1, "v4": 0.3,
		"o1": 1, "o2": 0.1, "o3": 0.5, "o4": 0.4, "x10": 0, "x11": 0.5, "x12": 0, "x13": 0,
		"x20": 0.25, "x21": 0, "x22": 0.1, "x23": 0, "x30": 0.3, "x31": 0.4, "x32": 0, "x33": 0,
		"x40": 0.3, "x41": 0.3, "x42": 0.1, "x43": 0,
		"voices": 8, "attack": 0.36, "decay2": 0.6, "sustain": 1, "release": 0.6, "delay_send": 0.2, "reverb_send": 0.3}),
	// a raga drone in the bass: the loop near its top (p8: it starts to behave as an LFO), held
	inst2(25, "RAGA LOOP", kv{"v1": 0.3, "v2": 0.6, "v3": 0.3, "v4": 0.6,
		"o1": 0.7917, "o2": 0.1, "o3": 0.5, "o4": 0.4, "x10": 1.0 / 3, "x11": 0.42, "x12": 1, "x13": 0,
		"x20": 0.7, "x21": 0.6, "x22": 0.3, "x23": 0, "x30": 0.3, "x31": 0.4, "x32": 0, "x33": 0,
		"x40": 0.15, "x41": 0.6, "x42": 0.25, "x43": 0,
		"voices": 4, "attack": 0.8, "decay2": 0.7, "sustain": 1, "release": 1, "delay_send": 0.3, "delay_feedback": 0.6, "reverb_send": 0.45}),
}
