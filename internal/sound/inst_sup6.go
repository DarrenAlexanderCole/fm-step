package sound

// SUP6 (kind 19, engine 43): after the UDO Super 6 (Instruments/66e4297ca75f0eb7e730884b_UDO_Super6_Manual.pdf; dsp/inst_sup6.h).
// VOICE v1 FREQ (20 Hz .. 20 kHz: 20 * 1000^v), v2 RES (self-oscillates at the top), v3 ENV (ENV 1 into the cutoff),
// v4 DRIVE (OFF, 1, 2: halves) · DDS 1: o1 WAVE (SINE, SAW, SQUARE, TRI, NOISE, ALT: fifths), o2 RANGE (64' .. 2':
// fifths, 8' = .6), o3 SUPER (OFF, 1/2, ON: halves), o4 ALT WAVE (VOX A, VOX O, RESO, ORGAN, GLASS, SYNC, DIGI 1,
// DIGI 2: sevenths) · DDS 2: x10 WAVE (SINE, SAW, SQUARE, TRI, NOISE, PULSE: fifths), x11 RANGE (SUB, 32' .. 2':
// fifths, 8' = .6), x12 TUNE (+/- 10 st, .5: 0, .85: +7), x13 MODE (NORM, SYNC, X-FADE: halves)
// X-MOD: x20 MIX (.5: both full; X-FADE: the split, .5 = C4), x21 CROSS MOD, x22 PITCH ENV (ENV 1 into DDS 2),
// x23 DRIFT · PW/SWM: x30 PW/DETUNE, x31 PWM/SWM (LFO 1), x32 LFO RATE, x33 LFO WAVE (TRI, SQUARE, RANDOM,
// SAW, HF, HF TRK: fifths) · VCF: x40 HPF (OFF, 150, 300, 500 HZ, TRK: quarters), x41 KEYTRACK (OFF, 1/2, ON),
// x42 DDS 2 (into the cutoff), x43 DYNAMICS (OFF, 1/2, ON) · ENV 1: x50 ATTACK, x51 DECAY (1 ms * 10000^v),
// x52 SUSTAIN, x53 MODE (NORM, INV, LOOP: halves). ENV 1's release is the AMP page's.
// The sounds follow the manual: the super oscillator's "wide and thick single oscillator sounds" (p61), the
// cross mod's "complex or bell-like timbres" (p64), hard sync swept by ENV 1 ("Robot Rock", p33), the
// sub oscillator's "harmonically rich bass tones" (p35), ENV 1 looping "as an additional LFO" (p50),
// the HPF's band-pass (p41) and the alternative waves (p29).
var SUP6Sounds = []Preset{
	inst2(19, "SUPER 6 PAD", kv{"v1": 0.56, "v2": 0.12, "v3": 0.25, "v4": 0.5,
		"o1": 0.2, "o2": 0.6, "o3": 1, "o4": 0, "x10": 0.2, "x11": 0.6, "x12": 0.505, "x13": 0,
		"x20": 0.3, "x21": 0, "x22": 0, "x23": 0.25, "x30": 0.55, "x31": 0.3, "x32": 0.35, "x33": 0,
		"x40": 0.25, "x41": 0.5, "x42": 0, "x43": 0.5, "x50": 0.6, "x51": 0.7, "x52": 0.6, "x53": 0,
		"voices": 6, "attack": 0.62, "decay2": 0.6, "sustain": 0.9, "release": 0.72, "reverb_send": 0.3}),
	inst2(19, "XMOD BELL", kv{"v1": 0.62, "v2": 0.05, "v3": 0.45, "v4": 0.5,
		"o1": 0, "o2": 0.6, "o3": 0, "o4": 0, "x10": 0, "x11": 0.8, "x12": 0.85, "x13": 0,
		"x20": 0.2, "x21": 0.55, "x22": 0, "x23": 0.1, "x30": 0, "x31": 0, "x32": 0.3, "x33": 0,
		"x40": 0.25, "x41": 1, "x42": 0, "x43": 1, "x50": 0, "x51": 0.62, "x52": 0.15, "x53": 0,
		"voices": 6, "attack": 0, "decay2": 0.62, "sustain": 0, "release": 0.62, "reverb_send": 0.3}),
	inst2(19, "ROBOT SYNC", kv{"v1": 0.62, "v2": 0.15, "v3": 0.3, "v4": 1,
		"o1": 0.2, "o2": 0.6, "o3": 0, "o4": 0, "x10": 0.2, "x11": 0.6, "x12": 0.75, "x13": 0.5,
		"x20": 0.85, "x21": 0.18, "x22": 0.55, "x23": 0.1, "x30": 0, "x31": 0, "x32": 0.3, "x33": 0,
		"x40": 0, "x41": 0.5, "x42": 0, "x43": 0.5, "x50": 0, "x51": 0.5, "x52": 0.15, "x53": 0,
		"voices": 1, "attack": 0.05, "decay2": 0.5, "sustain": 0.9, "release": 0.3, "reverb_send": 0.12}),
	inst2(19, "SUB OSC BASS", kv{"v1": 0.3, "v2": 0.35, "v3": 0.45, "v4": 1,
		"o1": 0.4, "o2": 0.4, "o3": 0, "o4": 0, "x10": 0.2, "x11": 0, "x12": 0.5, "x13": 0,
		"x20": 0.5, "x21": 0, "x22": 0, "x23": 0.05, "x30": 0, "x31": 0, "x32": 0.3, "x33": 0,
		"x40": 0, "x41": 0.5, "x42": 0, "x43": 0.5, "x50": 0, "x51": 0.42, "x52": 0.1, "x53": 0,
		"voices": 1, "attack": 0.05, "decay2": 0.5, "sustain": 0.85, "release": 0.2, "reverb_send": 0}),
	inst2(19, "LOOP ENV PULSE", kv{"v1": 0.32, "v2": 0.45, "v3": 0.5, "v4": 0.5,
		"o1": 0.2, "o2": 0.6, "o3": 0, "o4": 0, "x10": 1, "x11": 0.6, "x12": 0.5, "x13": 0,
		"x20": 0.5, "x21": 0, "x22": 0, "x23": 0.1, "x30": 0.3, "x31": 0.4, "x32": 0.4, "x33": 0,
		"x40": 0, "x41": 0.5, "x42": 0, "x43": 0, "x50": 0.42, "x51": 0.5, "x52": 0.1, "x53": 1,
		"voices": 4, "attack": 0.1, "decay2": 0.5, "sustain": 0.9, "release": 0.45, "reverb_send": 0.2}),
	inst2(19, "XMOD GROWL", kv{"v1": 0.4, "v2": 0.3, "v3": 0.4, "v4": 1,
		"o1": 0.2, "o2": 0.4, "o3": 0, "o4": 0, "x10": 0.2, "x11": 0.4, "x12": 0.51, "x13": 0,
		"x20": 0.15, "x21": 0.45, "x22": 0, "x23": 0.1, "x30": 0, "x31": 0, "x32": 0.3, "x33": 0,
		"x40": 0, "x41": 0.5, "x42": 0.3, "x43": 0.5, "x50": 0, "x51": 0.5, "x52": 0.3, "x53": 0,
		"voices": 1, "attack": 0.05, "decay2": 0.5, "sustain": 0.9, "release": 0.2, "reverb_send": 0}),
	inst2(19, "VOX BAND", kv{"v1": 0.58, "v2": 0.42, "v3": 0.2, "v4": 0.5,
		"o1": 1, "o2": 0.6, "o3": 0.5, "o4": 0, "x10": 0.6, "x11": 0.8, "x12": 0.5, "x13": 0,
		"x20": 0.25, "x21": 0, "x22": 0, "x23": 0.2, "x30": 0.3, "x31": 0.4, "x32": 0.4, "x33": 0,
		"x40": 1, "x41": 1, "x42": 0, "x43": 0.5, "x50": 0.55, "x51": 0.65, "x52": 0.7, "x53": 0,
		"voices": 6, "attack": 0.5, "decay2": 0.6, "sustain": 0.9, "release": 0.6, "reverb_send": 0.3}),
	inst2(19, "UDO BRASS", kv{"v1": 0.36, "v2": 0.1, "v3": 0.55, "v4": 0.5,
		"o1": 0.2, "o2": 0.6, "o3": 0.5, "o4": 0, "x10": 0.2, "x11": 0.6, "x12": 0.51, "x13": 0,
		"x20": 0.3, "x21": 0, "x22": 0, "x23": 0.15, "x30": 0.3, "x31": 0, "x32": 0.3, "x33": 0,
		"x40": 0, "x41": 0.5, "x42": 0, "x43": 0.5, "x50": 0.45, "x51": 0.62, "x52": 0.55, "x53": 0,
		"voices": 6, "attack": 0.35, "decay2": 0.6, "sustain": 0.85, "release": 0.5, "reverb_send": 0.2}),
}
