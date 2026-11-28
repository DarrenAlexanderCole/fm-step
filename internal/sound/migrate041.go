package sound

import "math"

// migrate041 turns a sound saved before 0.9.41 into 0.9.41's knobs:
//   - LFO SHAPE was 0..4 (SINE, TRI, SAW, SQUARE, S&H); now 0..1, smooth
//   - an instrument's stepped OSCILLATOR knobs became smooth SHAPE knobs, and
//     the instruments with several oscillators / operators got one layer each
//     (o1..o4 = layer 1, x<layer><knob> = layers 2-4), so each can be shaped
//
// The sound is meant to stay as close to how it sounded as the new knobs allow.
func migrate041(p map[string]float64) {
	defer func() { p["inst_ver"] = 2 }()
	if v := p["lfo_shape"]; v > 0 {
		p["lfo_shape"] = math.Min(1, math.Round(v)/4)
	}
	if !IsInst(p["engine"]) {
		return
	}
	set := func(m map[string]float64) {
		for k, v := range m {
			p[k] = v
		}
	}
	idx := func(v float64, n int) int { return max(0, min(n-1, int(math.Round(v*float64(n-1))))) }
	// the old waves as SHAPE values: saw, square, pulse 25 %, triangle
	waveShape := []float64{0.5, 0.75, 0.75 + 0.25*(0.25/0.42), 0.25}
	switch int(math.Round(p["engine"])) - InstBase {
	case 0: // ADDITIVE: PARTIALS is smooth now (same scale); COLOUR layer off
		set(kv{"x10": 0, "x11": 0, "x12": 0, "x13": 0.5})
	case 1: // SUBTRACTIVE: OSC 1 + OSC 2 with their own shape, tune and level
		sh := waveShape[idx(p["o1"], 4)]
		det, mix := p["o2"]*40, p["o3"]
		oct := 0.0
		if p["o4"] < 0.33 {
			oct = -12
		} else if p["o4"] > 0.66 {
			oct = 12
		}
		set(kv{"o1": sh, "o2": 0.5, "o3": 1 - 0.5*mix, "o4": 0.5,
			"x10": sh, "x11": 0.5 + oct/48, "x12": mix, "x13": 0.5 + det/100})
	case 2: // BASS: OSC (shape, cutoff, resonance) + SUB (level, shape, octave)
		sh := 0.5
		if p["o1"] > 0.5 {
			sh = 0.75
		}
		set(kv{"o1": sh, "x10": p["o4"], "x11": 0, "x12": 0, "x13": 0.5, "o4": 0})
	case 3: // NOISE: BAND as it was; TEXTURE off
		set(kv{"x10": 0, "x11": 0, "x12": 0, "x13": 0.5})
	case 4: // GRANULAR: SOURCE runs through all 8 waves; MOTION off
		src := []float64{0, 1, 2, 5}[idx(p["o1"], 4)]
		set(kv{"o1": src / 7, "x10": 0, "x11": 0, "x12": 0, "x13": 0.5})
	case 5: // MONO SYNTH: OSC 1 saw, OSC 2 square (its detune), OSC 3 triangle (its octave, its mix)
		det, mix3 := p["o1"]*30, p["o3"]
		oct3 := -24 + 12*float64(idx(p["o2"], 4))
		set(kv{"o1": 0.5, "o2": 0.5, "o3": 0.5 * (1 - 0.6*mix3), "o4": 0.5,
			"x10": 0.75, "x11": 0.5, "x12": 0.4 * (1 - 0.6*mix3), "x13": 0.5 + det/60,
			"x20": 0.25, "x21": 0.5 + oct3/48, "x22": 0.6 * mix3, "x23": 0.5})
	case 6: // FM SYNTH: the ratio set becomes each operator's RATIO, MOD DECAY each modulator's DECAY
		ratios := [8][4]float64{{1, 1, 1, 1}, {1, 2, 2, 2}, {1, 2, 3, 4}, {1, 1, 2, 3.5}, {1, 3, 5, 7}, {1, 0.5, 1, 2}, {1, 1.414, 2.828, 3.5}, {1, 7, 3, 14}}
		car := []int{1, 1, 1, 3, 5, 7, 7, 15}
		alg, rs := idx(p["v1"], 8), idx(p["v2"], 8)
		mdec, velb, det := p["o1"], p["o2"], p["o3"]*12
		for k := 0; k < 4; k++ {
			dec := mdec
			if car[alg]&(1<<k) != 0 {
				dec = 1 // a carrier: held (the AMP page shapes it)
			}
			d := 0.0
			if k > 0 {
				d = -det
				if k&1 == 1 {
					d = det
				}
			}
			r := math.Log2(ratios[rs][k]/0.5) / 5
			vals := []float64{r, 1, dec, 0.5 + d/24}
			for j, v := range vals {
				p[LayerKey(k, j)] = v
			}
		}
		p["v2"] = velb
	case 7: // WAVETABLE: UNISON 1-4 in steps -> 1-7, smooth; STACK off
		uni := 1 + idx(p["v3"], 4)
		set(kv{"v3": float64(uni-1) / 6, "o4": 0})
	}
}

// LayerKey: the key of knob j (0..3) of OSCILLATOR layer l (0..3).
func LayerKey(l, j int) string {
	if l == 0 {
		return "o" + string(rune('1'+j))
	}
	return "x" + string(rune('0'+l)) + string(rune('0'+j))
}
