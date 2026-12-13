package sound

// IMPAC (kind 10, engine 34): after the Arturia DrumBrute Impact (Instruments/drumbrute-impact_Manual_1_0_EN.pdf).
// Each sound is a piece of the kit, x33 = piece / 9: 0 KICK, 1 SNARE 1, 2 SNARE 2, 3 TOM HI, 4 TOM LO,
// 5 CYMBAL, 6 COWBELL, 7 CL HAT, 8 OP HAT, 9 FM DRUM.
// VOICE v1, v2 the piece's knobs (KICK PITCH, DECAY · SNARE 1 TONE/SNAP, DECAY · SNARE 2 TONE, DECAY · TOMS
// PITCH, DECAY · CYMBAL PITCH, CYM DECAY · COWBELL PITCH, DECAY · HATS HATS TONE, DECAY · FM DRUM CARRIER, DECAY),
// v3 COLOR (OFF, ON; COWBELL: TONE), v4 DIST (0 off) · o1..o3 the piece's insides, o4 ACCENT.
// It runs its own envelopes (dsp/inst_impac.h); the AMP page only lets the note through.
var IMPACSounds = []Preset{
	impac(0, "KICK", kv{"v1": 0.35, "v2": 0.5, "v3": 0, "v4": 0, "o1": 0.6, "o2": 0.35, "o3": 0.5, "o4": 0.5}, 2, 0),
	impac(1, "SNARE 1", kv{"v1": 0.5, "v2": 0.35, "v3": 0, "v4": 0, "o1": 0.4, "o2": 0.4, "o3": 0.6, "o4": 0.5}, 2, 0.1),
	impac(2, "SNARE 2", kv{"v1": 0.5, "v2": 0.4, "v3": 0, "v4": 0, "o1": 0.35, "o2": 0.5, "o3": 0.5, "o4": 0.5}, 2, 0.1),
	impac(3, "TOM HI", kv{"v1": 0.5, "v2": 0.4, "v3": 0, "v4": 0, "o1": 0.45, "o2": 0.3, "o3": 0.5, "o4": 0.5}, 3, 0.1),
	impac(4, "TOM LO", kv{"v1": 0.5, "v2": 0.4, "v3": 0, "v4": 0, "o1": 0.45, "o2": 0.3, "o3": 0.5, "o4": 0.5}, 3, 0.1),
	impac(5, "CYMBAL", kv{"v1": 0.5, "v2": 0.55, "v3": 0, "v4": 0, "o1": 0.75, "o2": 0.45, "o3": 0.6, "o4": 0.5}, 3, 0.15),
	impac(6, "COWBELL", kv{"v1": 0.5, "v2": 0.35, "v3": 0.6, "v4": 0, "o1": 0.4667, "o2": 0.35, "o3": 0.4, "o4": 0.5}, 2, 0.1),
	impac(7, "CL HAT", kv{"v1": 0.5, "v2": 0.4, "v3": 0, "v4": 0, "o1": 0.6, "o2": 0.2, "o3": 0.5, "o4": 0.5}, 3, 0.05),
	impac(8, "OP HAT", kv{"v1": 0.5, "v2": 0.35, "v3": 0, "v4": 0, "o1": 0.6, "o2": 0.2, "o3": 0.6, "o4": 0.5}, 3, 0.05),
	impac(9, "FM DRUM", kv{"v1": 0.45, "v2": 0.45, "v3": 0, "v4": 0, "o1": 0.55, "o2": 0.45, "o3": 0.5, "o4": 0.5}, 2, 0.1),
	// variations: the COLOR on, DIST, other settings
	impac(0, "KICK DRIVE", kv{"v1": 0.3, "v2": 0.6, "v3": 1, "v4": 0, "o1": 0.65, "o2": 0.4, "o3": 0.55, "o4": 0.5}, 2, 0),
	impac(0, "KICK DIST BOOM", kv{"v1": 0.15, "v2": 0.85, "v3": 0, "v4": 0.45, "o1": 0.45, "o2": 0.2, "o3": 0.5, "o4": 0.5}, 2, 0),
	impac(1, "SNARE BODY", kv{"v1": 0.4, "v2": 0.45, "v3": 1, "v4": 0, "o1": 0.4, "o2": 0.35, "o3": 0.7, "o4": 0.5}, 2, 0.12),
	impac(2, "CLAP", kv{"v1": 0.55, "v2": 0.45, "v3": 1, "v4": 0, "o1": 0.3, "o2": 0.2, "o3": 0.45, "o4": 0.5}, 2, 0.15),
	impac(4, "TOM LO LONG", kv{"v1": 0.4, "v2": 0.4, "v3": 1, "v4": 0, "o1": 0.55, "o2": 0.25, "o3": 0.6, "o4": 0.5}, 3, 0.12),
	impac(7, "CL HAT LONG", kv{"v1": 0.55, "v2": 0.4, "v3": 1, "v4": 0, "o1": 0.6, "o2": 0.2, "o3": 0.5, "o4": 0.5}, 3, 0.05),
	impac(8, "OP HAT HARMONIC", kv{"v1": 0.45, "v2": 0.4, "v3": 1, "v4": 0, "o1": 0.8, "o2": 0.3, "o3": 0.7, "o4": 0.5}, 3, 0.08),
	impac(5, "CYM TONE", kv{"v1": 0.55, "v2": 0.6, "v3": 1, "v4": 0, "o1": 0.85, "o2": 0.4, "o3": 0.75, "o4": 0.5}, 3, 0.18),
	impac(9, "FM ZAP", kv{"v1": 0.35, "v2": 0.3, "v3": 1, "v4": 0, "o1": 0.7, "o2": 0.6, "o3": 0.55, "o4": 0.5}, 2, 0.1),
	impac(9, "FM BELL TOM", kv{"v1": 0.6, "v2": 0.6, "v3": 0, "v4": 0, "o1": 0.79, "o2": 0.35, "o3": 0.5, "o4": 0.5}, 2, 0.15),
}

// impac: one IMPAC sound: the piece in x33, the settings of a drum (the AMP page passes the note).
func impac(piece int, name string, p kv, voices, rev float64) Preset {
	q := kv{"x33": float64(piece) / 9, "voices": voices, "attack": 0, "decay2": 0.5, "sustain": 1, "release": 0, "reverb_send": rev}
	for k, v := range p {
		q[k] = v
	}
	return inst2(10, name, q)
}
