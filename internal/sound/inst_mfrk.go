package sound

// MFRK (kind 15): after the Arturia MiniFreak (Instruments/minifreak_Manual_2_0_0_EN.pdf). The engine: dsp/inst_mfrk.h.
// VOICE v1 CUTOFF (20 Hz .. 20 kHz: 20 * 1000^v), v2 RESONANCE (sings near 1), v3 ENV AMT (.5: none; +/- 8 oct as
// 8 e|e|, e = 2v - 1), v4 VELO (velocity to the env amount)
// OSC 1: o1 WAVE, o2 TIMBRE, o3 SHAPE, o4 TYPE (n/9: 0 BASICWAVES, 1 SUPERWAVE, 2 HARMO, 3 KARPLUSSTR, 4 WAVESHAPER,
// 5 TWO OP FM, 6 FORMANT, 7 CHORDS, 8 NOISE, 9 WAVETABLE) · OSC 2: x10 WAVE, x11 TIMBRE, x12 SHAPE, x13 TYPE (n/12:
// the same, 10 FM/RM, 11 MULTI FILTER, 12 DESTROY)
// MIX: x20 VOL 1, x21 VOL 2, x22 TUNE 2 (+/- 24 st: .5 + st/48), x23 GLIDE (0 off)
// FILTER: x30 TYPE (LP 0, BP .5, HP 1), x31 KBD TRACK (.5: 1:1), x32 CYC ENV to cutoff (.5: none)
// CYC ENV: x40 RISE, x41 FALL (1 ms * 10000^v), x42 HOLD / SUSTAIN, x43 MODE (ENV 0, RUN .5, LOOP 1)
// CYC MOD: x50 PITCH (.5: none, +/- 24 st), x51 TIMBRE 1+2, x52 WAVE 1+2, x53 VCA
// The sounds show the Types off one or two at a time, as the manual's descriptions suggest: the JP-8000's
// supersaw (p28), a plucked string (p29), the DX-style two-operator tine (p31), vowels (p32), a chord on
// every key (p33), a wavetable swept by the Cycling Envelope looping (p77), wavefolding (p30), additive
// organ tables (p28), Osc 2 destroying Osc 1 (p45), ring modulation (p40), noise with a pitched body (p36).
var MFRKSounds = []Preset{
	inst2(15, "FREAK SUPERSAW", kv{"v1": 0.6, "v2": 0.2, "v3": 0.75, "v4": 0.4,
		"o1": 0, "o2": 0.55, "o3": 0.7, "o4": 1.0 / 9, "x10": 0.5, "x11": 0.5, "x12": 0.6, "x13": 0,
		"x20": 0.75, "x21": 0.35, "x22": 0.25, "x23": 0, "x30": 0, "x31": 0.3, "x32": 0.5, "x33": 0,
		"x40": 0.5, "x41": 0.6, "x42": 0.5, "x43": 0, "x50": 0.5, "x51": 0.5, "x52": 0.5, "x53": 0,
		"voices": 6, "attack": 0.2, "decay2": 0.6, "sustain": 0.85, "release": 0.65, "reverb_send": 0.25}),
	inst2(15, "KARPLUS HARP", kv{"v1": 0.8, "v2": 0.1, "v3": 0.6, "v4": 0.3,
		"o1": 0, "o2": 0.3, "o3": 0.6, "o4": 3.0 / 9, "x10": 0, "x11": 0.15, "x12": 0.5, "x13": 3.0 / 12,
		"x20": 0.9, "x21": 0.25, "x22": 0.75, "x23": 0, "x30": 0, "x31": 0.5, "x32": 0.5, "x33": 0,
		"x40": 0, "x41": 0.5, "x42": 0, "x43": 0, "x50": 0.5, "x51": 0.5, "x52": 0.5, "x53": 0,
		"voices": 6, "attack": 0, "decay2": 0.83, "sustain": 0, "release": 0.7, "reverb_send": 0.3}),
	inst2(15, "FM TINE PIANO", kv{"v1": 0.85, "v2": 0.1, "v3": 0.5, "v4": 0.5,
		"o1": 3.0 / 16, "o2": 0.35, "o3": 0.15, "o4": 5.0 / 9, "x10": 15.0 / 16, "x11": 0.25, "x12": 0, "x13": 5.0 / 12,
		"x20": 0.8, "x21": 0.3, "x22": 0.5, "x23": 0, "x30": 0, "x31": 0.5, "x32": 0.5, "x33": 0,
		"x40": 0, "x41": 0.72, "x42": 0, "x43": 0, "x50": 0.5, "x51": 0.8, "x52": 0.5, "x53": 0,
		"voices": 6, "attack": 0, "decay2": 0.85, "sustain": 0.25, "release": 0.55, "reverb_send": 0.2}),
	inst2(15, "FORMANT CHOIR", kv{"v1": 0.7, "v2": 0.15, "v3": 0.5, "v4": 0.3,
		"o1": 0.25, "o2": 0.42, "o3": 0.35, "o4": 6.0 / 9, "x10": 0.3, "x11": 0.45, "x12": 0.4, "x13": 6.0 / 12,
		"x20": 0.7, "x21": 0.6, "x22": 0.505, "x23": 0, "x30": 0, "x31": 0.3, "x32": 0.5, "x33": 0,
		"x40": 0.78, "x41": 0.78, "x42": 0, "x43": 1, "x50": 0.5, "x51": 0.65, "x52": 0.5, "x53": 0,
		"voices": 6, "attack": 0.69, "decay2": 0.6, "sustain": 0.9, "release": 0.75, "reverb_send": 0.35}),
	inst2(15, "M7 CHORD STAB", kv{"v1": 0.35, "v2": 0.35, "v3": 0.82, "v4": 0.5,
		"o1": 0, "o2": 0.5, "o3": 0, "o4": 0, "x10": 0.4, "x11": 0.5, "x12": 0, "x13": 7.0 / 12,
		"x20": 0.25, "x21": 0.8, "x22": 0.5, "x23": 0, "x30": 0, "x31": 0.3, "x32": 0.5, "x33": 0,
		"x40": 0.5, "x41": 0.6, "x42": 0.5, "x43": 0, "x50": 0.5, "x51": 0.5, "x52": 0.5, "x53": 0,
		"voices": 4, "attack": 0, "decay2": 0.55, "sustain": 0, "release": 0.45, "reverb_send": 0.2}),
	inst2(15, "WAVETABLE DRIFT", kv{"v1": 0.65, "v2": 0.25, "v3": 0.6, "v4": 0.3,
		"o1": 0.3, "o2": 0.1, "o3": 0.5, "o4": 1, "x10": 0.6, "x11": 0.2, "x12": 0.5, "x13": 9.0 / 12,
		"x20": 0.7, "x21": 0.5, "x22": 0.505, "x23": 0, "x30": 0, "x31": 0.3, "x32": 0.5, "x33": 0,
		"x40": 0.82, "x41": 0.82, "x42": 0.5, "x43": 1, "x50": 0.5, "x51": 0.5, "x52": 0.8, "x53": 0,
		"voices": 6, "attack": 0.75, "decay2": 0.6, "sustain": 0.9, "release": 0.78, "reverb_send": 0.35}),
	inst2(15, "FOLD BASS", kv{"v1": 0.45, "v2": 0.3, "v3": 0.75, "v4": 0.5,
		"o1": 0.15, "o2": 0.15, "o3": 0.2, "o4": 4.0 / 9, "x10": 0, "x11": 0.5, "x12": 0.7, "x13": 0,
		"x20": 0.8, "x21": 0.4, "x22": 0.5, "x23": 0.2, "x30": 0, "x31": 0.3, "x32": 0.5, "x33": 0,
		"x40": 0, "x41": 0.55, "x42": 0, "x43": 0, "x50": 0.5, "x51": 0.85, "x52": 0.5, "x53": 0,
		"voices": 1, "attack": 0, "decay2": 0.5, "sustain": 0.8, "release": 0.3, "reverb_send": 0}),
	inst2(15, "HARMO ORGAN", kv{"v1": 0.85, "v2": 0, "v3": 0.5, "v4": 0,
		"o1": 0.55, "o2": 0.15, "o3": 0.6, "o4": 2.0 / 9, "x10": 0.5, "x11": 0.5, "x12": 0, "x13": 0,
		"x20": 0.8, "x21": 0, "x22": 0.5, "x23": 0, "x30": 0, "x31": 0.5, "x32": 0.5, "x33": 0,
		"x40": 0.5, "x41": 0.6, "x42": 0.5, "x43": 0, "x50": 0.5, "x51": 0.5, "x52": 0.5, "x53": 0,
		"voices": 6, "attack": 0.2, "decay2": 0.6, "sustain": 1, "release": 0.45, "reverb_send": 0.25}),
	inst2(15, "DESTROY LEAD", kv{"v1": 0.6, "v2": 0.35, "v3": 0.7, "v4": 0.4,
		"o1": 0.5, "o2": 0.5, "o3": 0.3, "o4": 0, "x10": 0.35, "x11": 0.3, "x12": 0.4, "x13": 1,
		"x20": 1, "x21": 0.55, "x22": 0.5, "x23": 0.25, "x30": 0, "x31": 0.4, "x32": 0.5, "x33": 0,
		"x40": 0.5, "x41": 0.6, "x42": 0.5, "x43": 0, "x50": 0.5, "x51": 0.5, "x52": 0.5, "x53": 0,
		"voices": 1, "attack": 0.1, "decay2": 0.6, "sustain": 0.9, "release": 0.35, "reverb_send": 0.15}),
	inst2(15, "RING BELLS", kv{"v1": 0.9, "v2": 0.1, "v3": 0.5, "v4": 0.3,
		"o1": 0, "o2": 0, "o3": 0, "o4": 2.0 / 9, "x10": 0, "x11": 0.3, "x12": 0.8, "x13": 10.0 / 12,
		"x20": 0.3, "x21": 0.8, "x22": 0.5 + 7.0/48, "x23": 0, "x30": 0, "x31": 0.5, "x32": 0.5, "x33": 0,
		"x40": 0.5, "x41": 0.6, "x42": 0.5, "x43": 0, "x50": 0.5, "x51": 0.5, "x52": 0.5, "x53": 0,
		"voices": 6, "attack": 0, "decay2": 0.8, "sustain": 0, "release": 0.7, "reverb_send": 0.35}),
	inst2(15, "NOISE TOM", kv{"v1": 0.5, "v2": 0.3, "v3": 0.75, "v4": 0.6,
		"o1": 0.5, "o2": 1, "o3": 0.55, "o4": 8.0 / 9, "x10": 0.5, "x11": 0.5, "x12": 0, "x13": 0,
		"x20": 1, "x21": 0, "x22": 0.5, "x23": 0, "x30": 0, "x31": 0.5, "x32": 0.5, "x33": 0,
		"x40": 0, "x41": 0.4, "x42": 0, "x43": 0, "x50": 0.77, "x51": 0.5, "x52": 0.5, "x53": 0,
		"voices": 4, "attack": 0, "decay2": 0.45, "sustain": 0, "release": 0.4, "reverb_send": 0.15}),
}
