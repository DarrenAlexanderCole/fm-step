package sound

// 0.17.0 HEXD (kind 12, engine 36): after the Erica Synths x Hexinverter HexDrums
// (Instruments/HEX DRUMS.pdf). Like DRUM, each sound is a piece of the kit: x33 = piece / 9
// (0 BD1, 1 BD2, 2 MACHINE, 3 SNARE, 4 CLAP, 5 RIM, 6 CL HAT, 7 OP HAT, 8 CRASH, 9 RIDE).
// The knobs per piece are in dsp/inst_hexd.h and cmd/fmstep/inst_hexd.go. Each piece runs its
// own envelopes; the AMP page only lets the note through (attack 0, sustain 1, release 0).

func hexd(name string, piece int, p kv) Preset {
	q := kv{"x33": float64(piece) / 9, "voices": 2, "attack": 0, "decay2": 0.5, "sustain": 1, "release": 0, "reverb_send": 0}
	for k, v := range p {
		q[k] = v
	}
	return inst2(12, name, q)
}

var HEXDSounds = []Preset{
	// BD1: v1 PITCH, v2 PITCH DECAY, v3 DECAY, v4 DRIVE · o1 AMOUNT, o2 CLICK, o3 SUB, o4 WAVE (SINE, SQUARE)
	hexd("BD9 KICK", 0, kv{"v1": 0.27, "v2": 0.33, "v3": 0.45, "v4": 0.1, "o1": 0.6, "o2": 0.4, "o3": 0.2, "o4": 0}),
	// BD2: v1 PITCH, v2 TONE, v3 DECAY, v4 DRIVE · o1 ACCENT, o2 BEND, o3 BEND TIME
	hexd("808 KICK", 1, kv{"v1": 0.38, "v2": 0.35, "v3": 0.55, "v4": 0, "o1": 0.3, "o2": 0.15, "o3": 0.3}),
	// MACHINE: v1 PITCH, v2 DETUNE, v3 DECAY, v4 DRIVE · MEMBRANE: o1 MEMB 1, o2 MEMB 2, o3 AMOUNT, o4 PITCH DECAY
	// SNAPPY: x10 NOISE PITCH, x11 NOISE DECAY (full: drone), x12 NOISE LEVEL, x13 CLICK
	hexd("MACHINE", 2, kv{"v1": 0.45, "v2": 0.62, "v3": 0.45, "v4": 0.15, "o1": 0.8, "o2": 0.6, "o3": 0.35, "o4": 0.25,
		"x10": 0.85, "x11": 0.3, "x12": 0.4, "x13": 0.3}),
	// SNARE: v1 SHELL PITCH, v2 SNAPPY (shell / snappy), v3 DECAY, v4 TONE · o1 CUTOFF, o2 FILTER (HP, BP), o3 RESONANCE, o4 DRIVE
	hexd("HEX SNARE", 3, kv{"v1": 0.5, "v2": 0.55, "v3": 0.45, "v4": 0.35, "o1": 0.55, "o2": 0, "o3": 0, "o4": 0.1}),
	// CLAP: v1 PITCH, v2 SUSTAIN, v3 REVERB DECAY, v4 DRIVE · o1 CUTOFF, o2 FILTER (OFF, ON), o3 REVERB (OFF, INT, EXT), o4 SPREAD
	hexd("HEX CLAP", 4, kv{"v1": 1, "v2": 0.5, "v3": 0.4, "v4": 0.1, "o1": 0.42, "o2": 1, "o3": 0.5, "o4": 0.3, "reverb_send": 0.1}),
	// RIM: v1 PITCH, v2 CUTOFF, v3 MOD DECAY, v4 RESONANCE · o1 MODE (HI, LOW, CLV), o2 FILTER (LP, BP, HP), o3 FILTER MOD, o4 DRIVE
	hexd("RIMSHOT", 5, kv{"v1": 0.5, "v2": 0.55, "v3": 0.35, "v4": 0.3, "o1": 0, "o2": 1, "o3": 0.5, "o4": 0.15}),
	// CL / OP HAT: v1 TUNE, v2 CUTOFF, v3 DECAY, v4 DRIVE · o1 FILTER (OFF, ON), o2 NOISE, o3 RESONANCE
	hexd("CLOSED HAT", 6, kv{"v1": 0.5, "v2": 0.6, "v3": 0.4, "v4": 0, "o1": 1, "o2": 0.2, "o3": 0.3, "voices": 3}),
	hexd("OPEN HAT", 7, kv{"v1": 0.5, "v2": 0.6, "v3": 0.45, "v4": 0, "o1": 1, "o2": 0.2, "o3": 0.3, "voices": 3}),
	// CRASH / RIDE (synthesised): v1 PITCH, v2 COLOUR, v3 DECAY, v4 DRIVE · o1 METAL, o2 BELL, o3 STICK, o4 LOOP (RIDE)
	hexd("CRASH", 8, kv{"v1": 0.5, "v2": 0.5, "v3": 0.65, "v4": 0, "o1": 0.55, "o2": 0.15, "o3": 0.5, "voices": 3, "reverb_send": 0.1}),
	hexd("RIDE", 9, kv{"v1": 0.5, "v2": 0.45, "v3": 0.6, "v4": 0, "o1": 0.7, "o2": 0.5, "o3": 0.3, "o4": 0, "voices": 3, "reverb_send": 0.1}),
	// variations
	hexd("BD9 SQUARE", 0, kv{"v1": 0.22, "v2": 0.25, "v3": 0.4, "v4": 0.35, "o1": 0.75, "o2": 0.6, "o3": 0.35, "o4": 1}),
	hexd("BD9 TOM", 0, kv{"v1": 0.48, "v2": 0.6, "v3": 0.5, "v4": 0, "o1": 0.3, "o2": 0.15, "o3": 0, "o4": 0, "reverb_send": 0.1}),
	hexd("ZAP SNARE", 3, kv{"v1": 0.62, "v2": 0.6, "v3": 0.42, "v4": 0.5, "o1": 0.45, "o2": 1, "o3": 1, "o4": 0.25}),
	hexd("8-BIT CLAP", 4, kv{"v1": 0.45, "v2": 0.55, "v3": 0.35, "v4": 0.2, "o1": 0.5, "o2": 0, "o3": 1, "o4": 0.5}),
	hexd("CLAVE", 5, kv{"v1": 0.5, "v2": 0.7, "v3": 0.4, "v4": 0.2, "o1": 1, "o2": 1, "o3": 0.5, "o4": 0}),
	hexd("MACHINE DRONE", 2, kv{"v1": 0.3, "v2": 0.3, "v3": 0.7, "v4": 0.4, "o1": 0.7, "o2": 0.7, "o3": 0.1, "o4": 0.2,
		"x10": 0.55, "x11": 1, "x12": 0.35, "x13": 0}),
	hexd("RIDE LOOP", 9, kv{"v1": 0.5, "v2": 0.45, "v3": 0.75, "v4": 0, "o1": 0.7, "o2": 0.6, "o3": 0.45, "o4": 1, "voices": 3, "reverb_send": 0.1}),
}
