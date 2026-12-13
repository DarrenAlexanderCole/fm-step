package sound

// X999 (kind 11, engine 35): after the Jomox XBASE 999 (Instruments/XBASE999_E.pdf; dsp/inst_x999.h).
// Each sound is a piece of the kit: x33 = piece / 9: 0 KICK, 1 SNARE, 2 LOW TOM, 3 HIGH TOM, 4 CL HAT,
// 5 OP HAT, 6 CLAP, 7 RIM, 8 CRASH, 9 RIDE. It runs its own envelope; the AMP page only lets the note
// through (short release).
//
//	KICK: v1 TUNE (pitch env), v2 PITCH, v3 DECAY, v4 ATTACK · o1 PULSE, o2 NOISE, o3 GATE (16 steps)
//	      · x10 HARMONICS, x11 EQ (8 steps), x12 COMPRESS, x13 SCALE (LIN, SEM)
//	SNARE: v1 TUNE, v2 SNAPPY, v3 DECAY, v4 DETUNE · o1 NOISE TUNE (0 off), o2 TONE DECAY, o3 BALANCE
//	TOMS: v1 TUNE, v2 BEND, v3 DECAY, v4 SKIN · o1 HARMONICS, o2 SKIN TONE, o3 SKIN DECAY
//	samples: v1 TUNE (50/127 = as recorded), v2 DECAY, v3 PEAK TIME, v4 ATTACK
//	      · hats: o1 SAMPLE (909, 808, CR7, JMX), o2 SOURCE (NOR, FIL, NOI), o3 REVERSE, o4 8-BIT
//	        · x10 LP CUTOFF, x11 HP CUTOFF, x12 RESONANCE
//	      · CLAP, RIM, CRASH, RIDE: o1 SAMPLE, o2 REVERSE, o3 8-BIT
const x999Tune0 = 50.0 / 127

func x999(name string, piece int, p kv) Preset {
	q := kv{"x33": float64(piece) / 9, "voices": 2, "attack": 0, "decay2": 0.5, "sustain": 1, "release": 0, "reverb_send": 0,
		"o4": 0, "x10": 0, "x11": 0, "x12": 0, "x13": 0}
	if piece >= 4 {
		q["voices"] = 3
		q["x10"], q["x11"], q["x12"] = 1, 0, 0 // the HH filter wide open
	}
	for k, v := range p {
		q[k] = v
	}
	return inst2(11, name, q)
}

var X999Sounds = []Preset{
	x999("909 KICK", 0, kv{"v1": 0.65, "v2": 0.27, "v3": 0.45, "v4": 0.55, "o1": 0.6, "o2": 0.4, "o3": 0.2,
		"x10": 0.1, "x11": 0, "x12": 0.3, "x13": 0}),
	x999("SNARE", 1, kv{"v1": 0.45, "v2": 0.6, "v3": 0.4, "v4": 0.3, "o1": 0.7, "o2": 0.3, "o3": 0.45, "reverb_send": 0.08}),
	x999("LOW TOM", 2, kv{"v1": 0.4, "v2": 0.4, "v3": 0.45, "v4": 0.3, "o1": 0.1, "o2": 0.4, "o3": 0.3, "reverb_send": 0.08}),
	x999("HIGH TOM", 3, kv{"v1": 0.4, "v2": 0.4, "v3": 0.4, "v4": 0.3, "o1": 0.1, "o2": 0.45, "o3": 0.3, "reverb_send": 0.08}),
	x999("CL HAT", 4, kv{"v1": x999Tune0, "v2": 0.3, "v3": 0.07, "v4": 0, "o1": 0, "o2": 0, "o3": 0, "o4": 0}),
	x999("OP HAT", 5, kv{"v1": x999Tune0, "v2": 0.65, "v3": 0.14, "v4": 0, "o1": 0, "o2": 0, "o3": 0, "o4": 0, "reverb_send": 0.05}),
	x999("CLAP", 6, kv{"v1": x999Tune0, "v2": 0.55, "v3": 0.14, "v4": 0, "o1": 0, "o2": 0, "o3": 0, "reverb_send": 0.1}),
	x999("RIM", 7, kv{"v1": x999Tune0, "v2": 0.4, "v3": 0.07, "v4": 0, "o1": 0, "o2": 0, "o3": 0}),
	x999("CRASH", 8, kv{"v1": x999Tune0, "v2": 0.8, "v3": 0.21, "v4": 0, "o1": 0, "o2": 0, "o3": 0, "reverb_send": 0.12}),
	x999("RIDE", 9, kv{"v1": x999Tune0, "v2": 0.75, "v3": 0.21, "v4": 0, "o1": 0, "o2": 0, "o3": 0, "reverb_send": 0.1}),
	// variations
	x999("LONG 909", 0, kv{"v1": 0.55, "v2": 0.25, "v3": 0.75, "v4": 0.45, "o1": 0.5, "o2": 0.35, "o3": 0.27,
		"x10": 0.05, "x11": 0, "x12": 0, "x13": 0}),
	x999("PUNCH KICK", 0, kv{"v1": 0.8, "v2": 0.3, "v3": 0.4, "v4": 0.8, "o1": 0.75, "o2": 0.5, "o3": 1.0 / 15,
		"x10": 0.25, "x11": 0, "x12": 0.7, "x13": 0}),
	x999("808 BOOM", 0, kv{"v1": 0.2, "v2": 0.22, "v3": 0.8, "v4": 0.15, "o1": 0.3, "o2": 0.1, "o3": 0.13,
		"x10": 0, "x11": 3.0 / 7, "x12": 0, "x13": 0}),
	x999("BASS KICK", 0, kv{"v1": 0.12, "v2": 0.4, "v3": 0.6, "v4": 0.2, "o1": 0.4, "o2": 0, "o3": 0.07,
		"x10": 0.3, "x11": 2.0 / 7, "x12": 0.2, "x13": 1}),
	x999("OSC PERC", 1, kv{"v1": 0.75, "v2": 0, "v3": 0.2, "v4": 0.7, "o1": 0, "o2": 0.25, "o3": 0.6, "reverb_send": 0.08}),
	x999("808 HAT", 4, kv{"v1": x999Tune0, "v2": 0.3, "v3": 0.07, "v4": 0, "o1": 1.0 / 3, "o2": 0, "o3": 0, "o4": 0}),
	x999("NOISE HAT", 4, kv{"v1": x999Tune0, "v2": 0.28, "v3": 0.035, "v4": 0, "o1": 0, "o2": 1, "o3": 0, "o4": 0,
		"x10": 0.75, "x11": 0.6, "x12": 0.45}),
	x999("HAND CLAP", 6, kv{"v1": x999Tune0, "v2": 0.55, "v3": 0.14, "v4": 0, "o1": 1, "o2": 0, "o3": 0, "reverb_send": 0.12}),
	x999("COWBELL", 9, kv{"v1": x999Tune0, "v2": 0.5, "v3": 0.07, "v4": 0, "o1": 1.0 / 3, "o2": 0, "o3": 0}),
	x999("TAMBOURINE", 8, kv{"v1": x999Tune0, "v2": 0.5, "v3": 0.1, "v4": 0, "o1": 2.0 / 3, "o2": 0, "o3": 0}),
	x999("REV CRASH", 8, kv{"v1": x999Tune0, "v2": 1, "v3": 0.95, "v4": 0, "o1": 0, "o2": 1, "o3": 0, "reverb_send": 0.15}),
	x999("CRUSH RIM", 7, kv{"v1": 0.45, "v2": 0.4, "v3": 0.07, "v4": 0, "o1": 1, "o2": 0, "o3": 0.8}),
}
