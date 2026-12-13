package sound

// FARM (kind 13, engine 37): after Knobula's Drum Farm, its drum synthesiser (Instruments/DRUMFARM.pdf).
// Each sound is one of its 16 models (x33 = model / 15, in kit order, dsp/inst_farm.h).
// VOICE v1 PITCH, v2 DECAY, v3 GAIN (0.707 = 0 dB), v4 ACCENT (0.5 none; 0.625 +3 dB on an accent)
// MODEL o1 X, o2 Y, o3 SQUASH (CLAP: RESONANCE), o4 (CLAP: PRESENCE)
// FX x10 TYPE (OFF, DISTORT, FOLD, CRUSH, RING, DIVE, COMPRESS, DJ EQ: in sevenths), x11 FX 1, x12 FX 2
// It runs its own envelope; the AMP page only lets the note through (as DRUM).
func farmPreset(piece int, name string, p kv) Preset {
	q := kv{"x33": float64(piece) / 15, "v3": 0.707, "v4": 0.625, "o3": 0, "o4": 0, "x10": 0, "x11": 0.5, "x12": 0.5, "x13": 0,
		"voices": 2, "attack": 0, "decay2": 0.5, "sustain": 1, "release": 0, "reverb_send": 0.05}
	for k, v := range p {
		q[k] = v
	}
	return inst2(13, name, q)
}

var FARMSounds = []Preset{
	farmPreset(0, "KICK TECHNO", kv{"v1": 0.37, "v2": 0.47, "o1": 0.45, "o2": 0.35, "reverb_send": 0}),
	farmPreset(1, "KICK RUMBLE", kv{"v1": 0.33, "v2": 0.66, "o1": 0.35, "o2": 0.3, "reverb_send": 0}),
	farmPreset(2, "SNARE 909", kv{"v1": 0.42, "v2": 0.53, "o1": 0.4, "o2": 0.6, "reverb_send": 0.1}),
	farmPreset(3, "SNARE 808", kv{"v1": 0.5, "v2": 0.57, "o1": 0.35, "o2": 0.55, "reverb_send": 0.1}),
	farmPreset(4, "STUDIO SNARE", kv{"v1": 0.37, "v2": 0.57, "o1": 0.6, "o2": 0.6, "o3": 0.25, "reverb_send": 0.1}),
	farmPreset(5, "BREAK SNARE", kv{"v1": 0.41, "v2": 0.55, "o1": 0.55, "o2": 0.5, "x10": 3.0 / 7, "x11": 0.55, "x12": 0.8}),
	farmPreset(6, "SUPER CLAP", kv{"v1": 0.44, "v2": 0.3, "o1": 3.0 / 11, "o2": 0.15, "o3": 0.3, "o4": 0.3, "reverb_send": 0.12}),
	farmPreset(7, "RIM SHOT", kv{"v1": 0.36, "v2": 0.52, "o1": 0.3, "o2": 0.25}),
	farmPreset(8, "HAT 808", kv{"v1": 0.5, "v2": 0.36, "o1": 0.6, "o2": 0.15, "voices": 3}),
	farmPreset(9, "SPECTRAL HAT", kv{"v1": 0.5, "v2": 0.37, "o1": 0, "o2": 0.3, "voices": 3}),
	farmPreset(10, "DOUBLE SHAKER", kv{"v1": 0.58, "v2": 0.44, "o1": 0.5, "o2": 0.55, "voices": 3}),
	farmPreset(11, "TOM TOM", kv{"v1": 0.34, "v2": 0.49, "o1": 0.3, "o2": 0.6, "voices": 3, "reverb_send": 0.1}),
	farmPreset(12, "HAND DRUM", kv{"v1": 0.5, "v2": 0.51, "o1": 0, "o2": 0.3, "voices": 3, "reverb_send": 0.08}),
	farmPreset(13, "SYNTH DRUM", kv{"v1": 0.3, "v2": 0.65, "o1": 0.35, "o2": 0.55, "voices": 3, "reverb_send": 0.1}),
	farmPreset(14, "METAL BELL", kv{"v1": 0.47, "v2": 0.35, "o1": 0, "o2": 0.15, "voices": 3, "reverb_send": 0.1}),
	farmPreset(15, "BLOOP", kv{"v1": 0.59, "v2": 0.56, "o1": 0.55, "o2": 0.2, "voices": 3, "reverb_send": 0.1}),
}
