package sound

// The eight instruments of tracks 1-8 (0.9.40), engines 24-31 in fmstep-dsp,
// and three factory sounds for each. The 16 sounds before 0.9.40 (Plaits,
// engines 0-23) stay as they were: the CLASSIC sounds in the Sounds banks.

const InstBase = 24

var InstNames = [8]string{"ADDITIVE", "SUBTRACTIVE", "BASS", "NOISE", "GRANULAR", "MONO SYNTH", "FM SYNTH", "WAVETABLE"}

// IsInst: an instrument engine (not a CLASSIC Plaits one).
func IsInst(engine float64) bool { return engine >= InstBase-0.5 && engine < InstBase+7.5 }

type kv = map[string]float64

func inst(kind int, name string, p kv) Preset {
	base := kv{"engine": float64(InstBase + kind), "cutoff": 1, "resonance": 0, "drive": 0, "sub_level": 0,
		"wobble_depth": 0, "level": 0.8, "voices": 6, "attack": 0.02, "decay2": 0.45, "sustain": 0.8, "release": 0.3,
		"delay_send": 0, "reverb_send": 0.12}
	for k, v := range p {
		base[k] = v
	}
	return Complete(Preset{Name: name, P: base})
}

// inst2: a sound written with 0.9.41's knobs (no migration).
func inst2(kind int, name string, p kv) Preset {
	q := kv{"inst_ver": 2, "x10": 0, "x11": 0, "x12": 0, "x13": 0.5, "x20": 0, "x21": 0.5, "x22": 0, "x23": 0.5, "x30": 0, "x31": 0.5, "x32": 0, "x33": 0.5}
	for k, v := range p {
		q[k] = v
	}
	return inst(kind, name, q)
}

// InstSounds[kind]: the factory sounds of an instrument (the first is its default).
var InstSounds = [8][]Preset{
	{ // ADDITIVE
		inst(0, "DRAWBAR ORGAN", kv{"v1": 0.55, "v2": 0.45, "v3": 0, "v4": 0, "o1": 0.67, "o2": 0.15, "o3": 0.3, "attack": 0.02, "decay2": 0.4, "sustain": 1, "release": 0.25}),
		inst2(0, "GRIT ORGAN", kv{"v1": 0.7, "v2": 0.45, "v3": 0, "v4": 0, "o1": 0.83, "o2": 0.12, "o3": 0.4, "x10": 0.7, "x11": 0, "x12": 0.15, "attack": 0.01, "decay2": 0.4, "sustain": 1, "release": 0.2}),
		inst2(0, "FUZZ BELL", kv{"v1": 0.8, "v2": 0.35, "v3": 0.6, "v4": 0.5, "o1": 1, "o2": 0.1, "o3": 0, "x10": 0.9, "attack": 0.005, "decay2": 0.7, "sustain": 0, "release": 0.5, "reverb_send": 0.2}),
		inst2(0, "TINE KEYS", kv{"v1": 0.6, "v2": 0.6, "v3": 0.55, "v4": 0.2, "o1": 0.7, "o2": 0.08, "o3": 0.1, "x10": 0.15, "attack": 0.005, "decay2": 0.6, "sustain": 0.2, "release": 0.4}),
		inst(0, "GLASS BELLS", kv{"v1": 0.7, "v2": 0.3, "v3": 0.7, "v4": 0.6, "o1": 1, "o2": 0.1, "o3": 0, "attack": 0.01, "decay2": 0.75, "sustain": 0, "release": 0.6, "reverb_send": 0.25}),
		inst(0, "SOFT PAD", kv{"v1": 0.35, "v2": 0.5, "v3": 0.2, "v4": 0, "o1": 0.5, "o2": 0.6, "o3": 0.2, "attack": 0.55, "decay2": 0.6, "sustain": 0.8, "release": 0.6, "reverb_send": 0.25}),
		inst2(0, "AIR CHOIR", kv{"v1": 0.3, "v2": 0.55, "v3": 0.1, "v4": 0, "o1": 0.5, "o2": 0.5, "o3": 0.1, "x11": 0.3, "x12": 0.5, "attack": 0.6, "decay2": 0.6, "sustain": 0.85, "release": 0.7, "reverb_send": 0.35}),
		inst2(0, "WARM FLUTE", kv{"v1": 0.22, "v2": 0.15, "v3": 0.05, "v4": 0, "o1": 0.25, "o2": 0.04, "o3": 0, "x11": 0.45, "x12": 0.1, "attack": 0.08, "decay2": 0.5, "sustain": 0.9, "release": 0.35, "reverb_send": 0.2}),
	},
	{ // SUBTRACTIVE
		inst(1, "POLY PAD", kv{"v1": 0.45, "v2": 0.3, "v3": 0.35, "v4": 0.3, "o1": 0, "o2": 0.35, "o3": 0.7, "o4": 0.5, "attack": 0.45, "decay2": 0.6, "sustain": 0.8, "release": 0.55, "reverb_send": 0.2}),
		inst(1, "BRASS STAB", kv{"v1": 0.35, "v2": 0.25, "v3": 0.75, "v4": 0.4, "o1": 0, "o2": 0.2, "o3": 0.5, "o4": 0.5, "attack": 0.05, "decay2": 0.35, "sustain": 0.6, "release": 0.25}),
		inst(1, "SQUARE KEYS", kv{"v1": 0.55, "v2": 0.2, "v3": 0.45, "v4": 0.5, "o1": 1.0 / 3, "o2": 0.1, "o3": 0.4, "o4": 1, "attack": 0.02, "decay2": 0.45, "sustain": 0.3, "release": 0.3}),
	},
	{ // BASS
		inst(2, "ACID LINE", kv{"v1": 0.8, "v2": 0.35, "v3": 0.65, "v4": 0.35, "o1": 0, "o2": 0.25, "o3": 0.75, "o4": 0, "voices": 1, "attack": 0.01, "decay2": 0.4, "sustain": 0.7, "release": 0.15, "reverb_send": 0}),
		inst(2, "ROUND SUB", kv{"v1": 0.3, "v2": 0.2, "v3": 0.2, "v4": 0.15, "o1": 1, "o2": 0.35, "o3": 0.2, "o4": 0.6, "voices": 1, "attack": 0.02, "decay2": 0.5, "sustain": 0.9, "release": 0.2, "reverb_send": 0}),
		inst(2, "SNAPPY BASS", kv{"v1": 0.6, "v2": 0.15, "v3": 0.9, "v4": 0.5, "o1": 0, "o2": 0.15, "o3": 0.5, "o4": 0.3, "voices": 1, "attack": 0.01, "decay2": 0.3, "sustain": 0.4, "release": 0.12, "reverb_send": 0}),
		inst2(2, "BIG SUB", kv{"v1": 0.3, "v2": 0.25, "v3": 0.15, "v4": 0.2, "o1": 0.1, "o2": 0.35, "o3": 0.1, "x10": 0.7, "x11": 1, "x12": 0.2, "gain": 0.45, "comp": 0.55, "comp_attack": 0.45, "comp_release": 0.35, "voices": 1, "attack": 0.005, "decay2": 0.55, "sustain": 0.9, "release": 0.2, "reverb_send": 0}),
		inst2(2, "PUNCH BASS", kv{"v1": 0.7, "v2": 0.2, "v3": 0.75, "v4": 0.45, "o1": 0.55, "o2": 0.22, "o3": 0.45, "x10": 0.45, "x11": 0.4, "x12": 0, "gain": 0.5, "comp": 0.7, "comp_attack": 0.55, "comp_release": 0.25, "voices": 1, "attack": 0.005, "decay2": 0.35, "sustain": 0.6, "release": 0.12, "reverb_send": 0}),
	},
	{ // NOISE
		inst(3, "HI-HAT", kv{"v1": 0, "v2": 0.95, "v3": 0.9, "v4": 0, "o1": 0.3, "o2": 0, "o3": 0.8, "voices": 4, "attack": 0, "decay2": 0.3, "sustain": 0, "release": 0.1, "reverb_send": 0.05}),
		inst(3, "SNARE", kv{"v1": 0.25, "v2": 0.65, "v3": 0.75, "v4": 0, "o1": 0.2, "o2": 0.6, "o3": 0.45, "voices": 4, "attack": 0, "decay2": 0.35, "sustain": 0, "release": 0.15, "reverb_send": 0.15}),
		inst(3, "WIND", kv{"v1": 0.55, "v2": 0.5, "v3": 0, "v4": 0, "o1": 0.75, "o2": 0, "o3": 0.2, "voices": 2, "attack": 0.6, "decay2": 0.6, "sustain": 0.8, "release": 0.7,
			"lfo_target": 2, "lfo_shape": 0, "wobble_div": 10, "wobble_depth": 0.6, "reverb_send": 0.3}),
		inst2(3, "RAIN FIELD", kv{"v1": 0.45, "v2": 0.6, "v3": 0, "v4": 0, "o1": 0.2, "o2": 0, "o3": 0.35, "x10": 0.9, "voices": 2, "attack": 0.5, "decay2": 0.6, "sustain": 0.9, "release": 0.8, "reverb_send": 0.3}),
		inst2(3, "OCEAN WIND", kv{"v1": 0.75, "v2": 0.35, "v3": 0, "v4": 0, "o1": 0.6, "o2": 0, "o3": 0.1, "x10": 1, "voices": 2, "attack": 0.8, "decay2": 0.6, "sustain": 0.9, "release": 1, "reverb_send": 0.35}),
		inst2(3, "RADIO STATIC", kv{"v1": 0.1, "v2": 0.8, "v3": 0, "v4": 0.1, "o1": 0.4, "o2": 0, "o3": 0.5, "x11": 0.9, "voices": 2, "attack": 0.01, "decay2": 0.5, "sustain": 0.9, "release": 0.2, "reverb_send": 0.05}),
		inst2(3, "VINYL DUST", kv{"v1": 0.6, "v2": 0.9, "v3": 0, "v4": 0, "o1": 0, "o2": 0, "o3": 0.7, "x11": 0.6, "level": 0.5, "voices": 1, "attack": 0.2, "decay2": 0.5, "sustain": 1, "release": 0.5, "reverb_send": 0}),
		inst2(3, "FUZZ SNARE", kv{"v1": 0.3, "v2": 0.6, "v3": 0.75, "v4": 0, "o1": 0.25, "o2": 0.6, "o3": 0.4, "x12": 0.7, "voices": 4, "attack": 0, "decay2": 0.35, "sustain": 0, "release": 0.15, "reverb_send": 0.12}),
		inst2(3, "DIST NOISE", kv{"v1": 0.4, "v2": 0.5, "v3": 0, "v4": 0, "o1": 0.7, "o2": 0.2, "o3": 0.2, "x12": 1, "voices": 2, "attack": 0.02, "decay2": 0.5, "sustain": 0.8, "release": 0.3, "reverb_send": 0.1}),
	},
	{ // GRANULAR
		inst(4, "CLOUD PAD", kv{"v1": 0.55, "v2": 0.55, "v3": 0.5, "v4": 0.05, "o1": 0.3, "o2": 0.3, "o3": 0.4, "attack": 0.5, "decay2": 0.6, "sustain": 0.9, "release": 0.7, "reverb_send": 0.3}),
		inst(4, "SHIMMER", kv{"v1": 0.35, "v2": 0.75, "v3": 0.7, "v4": 0.3, "o1": 0.66, "o2": 0.7, "o3": 0.2, "attack": 0.3, "decay2": 0.6, "sustain": 0.8, "release": 0.7, "reverb_send": 0.35}),
		inst(4, "GRAIN BELL", kv{"v1": 0.25, "v2": 0.45, "v3": 0.3, "v4": 0, "o1": 0, "o2": 0.4, "o3": 0.1, "attack": 0.01, "decay2": 0.6, "sustain": 0, "release": 0.6, "reverb_send": 0.25}),
	},
	{ // MONO SYNTH (the track filter after it: SUB + FILTER)
		inst(5, "SYNC LEAD", kv{"v1": 0.25, "v2": 0.4, "v3": 0.45, "v4": 1, "o1": 0.3, "o2": 1, "o3": 0.3, "voices": 1, "cutoff": 0.7, "resonance": 0.3, "attack": 0.02, "decay2": 0.4, "sustain": 0.8, "release": 0.25}),
		inst(5, "FAT MONO", kv{"v1": 0.15, "v2": 0.1, "v3": 0.6, "v4": 1, "o1": 0.5, "o2": 1.0 / 3, "o3": 0.5, "voices": 1, "cutoff": 0.55, "resonance": 0.35, "attack": 0.02, "decay2": 0.45, "sustain": 0.8, "release": 0.2}),
		inst(5, "GLIDE BASS", kv{"v1": 0.45, "v2": 0, "v3": 0.5, "v4": 1, "o1": 0.2, "o2": 0, "o3": 0.6, "voices": 1, "cutoff": 0.45, "resonance": 0.45, "attack": 0.01, "decay2": 0.4, "sustain": 0.85, "release": 0.15, "reverb_send": 0}),
	},
	{ // FM SYNTH
		inst(6, "E. PIANO", kv{"v1": 4.0 / 7, "v2": 0, "v3": 0.5, "v4": 0.1, "o1": 0.45, "o2": 0.7, "o3": 0.3, "attack": 0, "decay2": 0.7, "sustain": 0.3, "release": 0.45}),
		inst(6, "FM BELL", kv{"v1": 0, "v2": 6.0 / 7, "v3": 0.55, "v4": 0, "o1": 0.7, "o2": 0.4, "o3": 0.2, "attack": 0.01, "decay2": 0.8, "sustain": 0, "release": 0.7, "reverb_send": 0.25}),
		inst(6, "FM BASS", kv{"v1": 1.0 / 7, "v2": 5.0 / 7, "v3": 0.45, "v4": 0.35, "o1": 0.35, "o2": 0.6, "o3": 0, "voices": 2, "attack": 0.01, "decay2": 0.4, "sustain": 0.6, "release": 0.15, "reverb_send": 0}),
	},
	{ // WAVETABLE
		inst(7, "WAVE PAD", kv{"v1": 0.3, "v2": 0.1, "v3": 2.0 / 3, "v4": 0.3, "o1": 0.5, "o2": 0.1, "o3": 0.6, "attack": 0.45, "decay2": 0.6, "sustain": 0.8, "release": 0.6, "reverb_send": 0.25}),
		inst(7, "DIGI KEYS", kv{"v1": 0.75, "v2": 0.25, "v3": 0, "v4": 0.5, "o1": 0.2, "o2": 0, "o3": 0.8, "attack": 0.01, "decay2": 0.5, "sustain": 0.3, "release": 0.35}),
		inst(7, "SUPER SAW", kv{"v1": 2.0 / 7, "v2": 0, "v3": 1, "v4": 0, "o1": 0.7, "o2": 0.2, "o3": 0.9, "attack": 0.05, "decay2": 0.5, "sustain": 0.9, "release": 0.4}),
	},
}
