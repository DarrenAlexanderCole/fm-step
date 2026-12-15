package sound

// OPSXSounds: OPSX's factory sounds (kind 21, engine 45; dsp/inst_opsx.h), after the Korg opsix's
// altered FM. Our own patches, none of Korg's.
//
// VOICE: v1 ALGORITHM (1-40: (n - 1) / 39), v2 DECAY (the MOD EG; 1: hold), v3 EDGE (the filters'
// RESONANCE, the folder's BIAS, the ring's SHAPE), v4 ALG FB.
// OP 1 .. OP 6 (o1.., x10.., x20.., x30.., x40.., x50..): RATIO (the coarse ratio r is r / 31; 0.50 is 0),
// LEVEL (99: 1), AMOUNT (FB / DEPTH / CUTOFF (.5: 0 ST, +/- 50) / GAIN), MODE (tenths: FM, FM SAW3,
// FM LOFI, RING, FILTER LP, FILTER BP, FILTER HP, FILTER NOISE, FLT FM LP, FLT FM BP, FOLD).
// AMP: attack ln(t / 1 ms) / ln(4000), decay2 / release ln(t / 10 ms) / ln(600).

// opsx operator modes (the MODE knob's steps)
const (
	opsxFM = iota
	opsxSaw3
	opsxLofi
	opsxRing
	opsxFltLP
	opsxFltBP
	opsxFltHP
	opsxNoise
	opsxFfmLP
	opsxFfmBP
	opsxFold
)

// opsxOp: one operator: ratio (0.5, 1 .. 31), level 0..1, amount 0..1, mode
type opsxOp struct {
	r, l, a float64
	m       int
}

// opsxKV: a sound's knobs: algorithm 1-40, DECAY, EDGE, ALG FB, the six operators
func opsxKV(alg int, decay, edge, afb float64, ops [6]opsxOp, rest kv) kv {
	p := kv{"v1": float64(alg-1) / 39, "v2": decay, "v3": edge, "v4": afb}
	for i, o := range ops {
		r := 0.0 // 0.50
		if o.r >= 1 {
			r = o.r / 31
		}
		for j, v := range [4]float64{r, o.l, o.a, float64(o.m) / 10} {
			p[LayerKey(i, j)] = v
		}
	}
	for k, v := range rest {
		p[k] = v
	}
	return p
}

var OPSXSounds = []Preset{
	// a classic: three DX-style pairs (algorithm 5), a 14x tine gone at once, the bark of OP 6's feedback
	inst2(21, "FM E.PIANO", opsxKV(5, 0.55, 0, 0.35, [6]opsxOp{
		{1, 0.95, 0, opsxFM}, {1, 0.64, 0, opsxFM},
		{1.01, 0.86, 0, opsxFM}, {14, 0.42, 0, opsxFM},
		{0.5, 0.7, 0, opsxFM}, {1, 0.55, 0.3, opsxFM},
	}, kv{"voices": 8, "attack": 0, "decay2": 0.83, "sustain": 0.25, "release": 0.5, "reverb_send": 0.18})),
	// four FILTER carriers (algorithm 40) take a soft FM stack (6 into 5) as their input and their own
	// saws under it: two low-passes, two resonant band-passes; the slow attack opens them
	inst2(21, "FILTER PAD", opsxKV(40, 1, 0.62, 0.2, [6]opsxOp{
		{1, 0.99, 0.6, opsxFltLP}, {2.01, 0.95, 0.56, opsxFltBP},
		{0.5, 0.95, 0.7, opsxFltLP}, {3, 0.85, 0.52, opsxFltBP},
		{1, 0.85, 0.2, opsxFM}, {2, 0.5, 0, opsxFM},
	}, kv{"voices": 8, "attack": 0.72, "decay2": 0.7, "sustain": 0.9, "release": 0.72, "reverb_send": 0.35})),
	// OP 1 folds its own sine and OP 2's (a pluck: the MOD EG lets go of the input), a sine sub under it
	inst2(21, "FOLD BASS", opsxKV(5, 0.42, 0.3, 0, [6]opsxOp{
		{0.5, 0.99, 0.55, opsxFold}, {1, 0.7, 0, opsxFM},
		{0.5, 0.85, 0, opsxFM}, {1, 0, 0, opsxFM},
		{1, 0, 0, opsxFM}, {1, 0, 0, opsxFM},
	}, kv{"voices": 2, "attack": 0, "decay2": 0.55, "sustain": 0.85, "release": 0.25, "reverb_send": 0})),
	// two RING carriers, each multiplied by an inharmonic sine (3.5x, 7.13x): the strike rings, then
	// settles into the plain partials as the MOD EG falls; OP 5 a soft FM body
	inst2(21, "RING BELL", opsxKV(5, 0.72, 0.25, 0, [6]opsxOp{
		{1, 0.99, 0.85, opsxRing}, {3.5, 0.9, 0, opsxFM},
		{2, 0.9, 0.8, opsxRing}, {7.13, 0.85, 0, opsxFM},
		{1, 0.78, 0, opsxFM}, {4, 0.4, 0, opsxFM},
	}, kv{"voices": 8, "attack": 0, "decay2": 0.95, "sustain": 0, "release": 0.8, "reverb_send": 0.3})),
	// FILTER FM: OP 2 swings OP 1's resonant low-pass at the note (an audio-rate wah) over a SAW3
	// stack with its own feedback
	inst2(21, "FLT FM LEAD", opsxKV(1, 0.6, 0.55, 0, [6]opsxOp{
		{1, 0.99, 0.55, opsxFfmLP}, {1, 0.62, 0, opsxFM},
		{1, 0.8, 0.35, opsxSaw3}, {2, 0.45, 0, opsxFM},
		{1, 0, 0, opsxFM}, {1, 0, 0, opsxFM},
	}, kv{"voices": 1, "attack": 0.2, "decay2": 0.5, "sustain": 0.9, "release": 0.4, "reverb_send": 0.15})),
	// white noise through three resonant band-passes that follow the keys (1x, 2x, 3x): pitched air,
	// a sine under it
	inst2(21, "RESO NOISE", opsxKV(32, 1, 0.88, 0, [6]opsxOp{
		{1, 0.99, 0.5, opsxNoise}, {2, 0.95, 0.5, opsxNoise},
		{3, 0.88, 0.5, opsxNoise}, {1, 0.75, 0, opsxFM},
		{1, 0, 0, opsxFM}, {1, 0, 0, opsxFM},
	}, kv{"voices": 8, "attack": 0.55, "decay2": 0.6, "sustain": 0.8, "release": 0.6, "reverb_send": 0.35})),
	// a 2-stack into four (algorithm 39): two FOLD carriers swell with the attack, a SAW3 an octave
	// under them, a LOFI sine on top
	inst2(21, "FOLD BRASS", opsxKV(39, 0.75, 0.15, 0.3, [6]opsxOp{
		{1, 0.92, 0.42, opsxFold}, {1.01, 0.85, 0.5, opsxFold},
		{0.5, 0.7, 0.2, opsxSaw3}, {2, 0.4, 0, opsxLofi},
		{1, 0.62, 0, opsxFM}, {2, 0.35, 0.4, opsxFM},
	}, kv{"voices": 6, "attack": 0.42, "decay2": 0.6, "sustain": 0.85, "release": 0.4, "reverb_send": 0.2})),
}
