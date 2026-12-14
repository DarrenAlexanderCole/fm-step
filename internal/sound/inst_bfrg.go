package sound

// 0.18.5 BFRG (kind 22, engine 46): after the Erica Synths x Richie Hawtin Bullfrog Drums
// (Instruments/DRUMS_MANUAL_web_May26.pdf). Like DRUM, each sound is a piece of the kit: x33 =
// piece / 6 (0 KICK, 1 SNARE, 2 TOM, 3 CLAP, 4 METAL, 5 HIHAT, 6 CYMBAL: synthesised stand-ins for
// the Bullfrog's sample folders A-G). The knobs per piece are in dsp/inst_bfrg.h and
// cmd/fmstep/inst_bfrg.go. Each piece runs its own envelope; the AMP page only lets the note
// through (attack 0, sustain 1, release 0).
//
// Every piece: VOICE v1 PITCH (the speed, +/-24 st: .5 as is), v2 DECAY (>= .97 OFF), v3 CUTOFF
// (the DJ filter: .5 open, left LP, right HP), v4 RESONANCE · o4 DRIVE · PLAYBACK: x10 START,
// x11 LOOP POINT, x12 LOOP (OFF, ON), x13 DIRECTION (FWD, REV).

func bfrg(name string, piece int, p kv) Preset {
	q := kv{"x33": float64(piece) / 6, "voices": 2, "attack": 0, "decay2": 0.5, "sustain": 1, "release": 0, "reverb_send": 0,
		"v1": 0.5, "v2": 1, "v3": 0.5, "v4": 0, "o4": 0, "x10": 0, "x11": 0, "x12": 0, "x13": 0}
	for k, v := range p {
		q[k] = v
	}
	return inst2(22, name, q)
}

var BFRGSounds = []Preset{
	// KICK: o1 BODY, o2 PUNCH, o3 CLICK
	bfrg("HAWTIN KICK", 0, kv{"o1": 0.45, "o2": 0.55, "o3": 0.45, "o4": 0.12}),
	// SNARE: o1 TONE, o2 SNAP, o3 CRACK
	bfrg("BFRG SNARE", 1, kv{"o1": 0.45, "o2": 0.4, "o3": 0.5, "o4": 0.1}),
	// TOM: o1 BEND, o2 LENGTH, o3 MODES
	bfrg("LOW TOM", 2, kv{"o1": 0.35, "o2": 0.35, "o3": 0.45}),
	// CLAP: o1 SPREAD, o2 TAIL, o3 TONE
	bfrg("BFRG CLAP", 3, kv{"o1": 0.45, "o2": 0.4, "o3": 0.45, "o4": 0.1}),
	// METAL: o1 RATIO, o2 CLANG, o3 LENGTH
	bfrg("CLANK", 4, kv{"o1": 0.42, "o2": 0.55, "o3": 0.3}),
	// HIHAT: o1 DECAY, o2 METAL, o3 TONE
	bfrg("TIGHT HAT", 5, kv{"o1": 0.08, "o2": 0.45, "o3": 0.55, "voices": 3}),
	// CYMBAL: o1 BELL, o2 LENGTH, o3 WASH
	bfrg("RIDE WASH", 6, kv{"o1": 0.45, "o2": 0.35, "o3": 0.55, "voices": 3, "reverb_send": 0.1}),
	// variations: the Bullfrog's playback tricks on them
	bfrg("PLUS 8 KICK", 0, kv{"v1": 0.47, "v3": 0.38, "v4": 0.35, "o1": 0.62, "o2": 0.7, "o3": 0.3, "o4": 0.45}),
	bfrg("TOOL KICK", 0, kv{"v1": 0.52, "v2": 0.62, "o1": 0.3, "o2": 0.4, "o3": 0.7, "o4": 0.6}),
	bfrg("OPEN HAT", 5, kv{"o1": 0.62, "o2": 0.5, "o3": 0.45, "voices": 3}),
	bfrg("REV CYMBAL", 6, kv{"o1": 0.3, "o2": 0.4, "o3": 0.5, "x13": 1, "voices": 3, "reverb_send": 0.1}),
	bfrg("LOOP CLANK", 4, kv{"v2": 0.6, "o1": 0.7, "o2": 0.75, "o3": 0.45, "x11": 0.15, "x12": 1, "o4": 0.25}),
	bfrg("SKIP SNARE", 1, kv{"v1": 0.56, "v3": 0.62, "v4": 0.4, "o1": 0.3, "o2": 0.55, "o3": 0.7, "x10": 0.25}),
	bfrg("ACID PERC", 2, kv{"v1": 0.6, "v2": 0.5, "v3": 0.3, "v4": 0.8, "o1": 0.7, "o2": 0.4, "o3": 0.8, "o4": 0.5}),
	bfrg("STUTTER CLAP", 3, kv{"v2": 0.55, "o1": 0.3, "o2": 0.2, "o3": 0.55, "x11": 0.0, "x12": 1}),
	bfrg("REV KICK", 0, kv{"v1": 0.5, "o1": 0.5, "o2": 0.6, "o3": 0.3, "x13": 1, "o4": 0.2}),
}
