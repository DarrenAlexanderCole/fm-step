// Package sound holds FM-STEP's sound presets for the Plaits-based engine
// (fmstep-dsp). A preset is a name plus parameter values keyed by the
// engine's parameter names.
package sound

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

//go:embed factory.json
var factoryJSON []byte

type Preset struct {
	Name string             `json:"name"`
	P    map[string]float64 `json:"p"`
}

// Defaults mirror DefaultParams() in dsp/fmstep_dsp.cc.
var Defaults = map[string]float64{
	"engine": 8, "harmonics": 0.3, "timbre": 0.5, "morph": 0.4, "decay": 0.5, "lpg_colour": 0.5,
	"attack": 0.1, "decay2": 0.4, "sustain": 0.8, "release": 0.35,
	"sub_level": 0, "sub_oct": 1, "cutoff": 0.75, "resonance": 0.2, "drive": 0.2,
	"wobble_div": 4, "wobble_depth": 0,
	"delay_div": 5, "delay_feedback": 0.45, "delay_send": 0, "delay_tone": 0.5,
	"reverb_send": 0.15, "reverb_size": 0.5, "reverb_tone": 0.5,
	"tempo": 120, "voices": 6, "level": 0.8, "pan": 0.5,
	"eq_low": 0.5, "eq_mid": 0.5, "eq_high": 0.5, "eq_mid_freq": 0.5,
	"eq_low_freq": 0.574, "eq_high_freq": 0.5283, // 150 Hz, 6 kHz
	// 0.9.40: the instruments' VOICE (v) and OSCILLATOR (o) knobs, the LFO's shape and target
	"v1": 0.5, "v2": 0.5, "v3": 0.5, "v4": 0, "o1": 0.5, "o2": 0.3, "o3": 0.3, "o4": 0,
	"lfo_shape": 0, "lfo_target": 0,
	// 0.9.41: OSCILLATOR layers 2-4 (osc / operator / layer: x<layer><knob>),
	// GAIN + COMP, and the version of the instrument knobs (Migrate041)
	"x10": 0.5, "x11": 0.5, "x12": 0, "x13": 0.5, "x20": 0.5, "x21": 0.5, "x22": 0, "x23": 0.5,
	"x30": 0.5, "x31": 0.5, "x32": 0, "x33": 0.5,
	"x40": 0.5, "x41": 0.5, "x42": 0, "x43": 0.5, "x50": 0.5, "x51": 0.5, "x52": 0, "x53": 0.5, // 0.14.5 layers 5-6
	"unison": 1, "uni_spread": 0.3, // 0.14.9 UNISON (INSTRUMENT, SHIFT + K3) and its SPREAD (SHIFT + K2)
	"speaker": 0, "room_pos": 0.35, // 0.15.1 the track's SPEAKER (MIXER, SHIFT + K3) and where it stands in the room (SHIFT + K2)
	"pad_level": 0, // 0.17.2 a pad's LEVEL ridden with SEQ RECORD (CHOP › TUNE K3): only its step locks count
	"gain":      0, "comp": 0, "comp_attack": 0.3, "comp_release": 0.3,
	// 0.9.46: a sample track's TRACK effects (CHOP, middle button): MOD, DELAY, REVERB.
	// The AMOUNTs start at 0 (off).
	"tfx_mtype": 0, "tfx_mrate": 0.3, "tfx_mdepth": 0.5, "tfx_mamt": 0,
	"tfx_ddiv": 4, "tfx_dfb": 0.35, "tfx_dtone": 0.6, "tfx_damt": 0,
	"tfx_rsize": 0.5, "tfx_rtone": 0.6, "tfx_ramt": 0,
	"tfx_fhp": 0, "tfx_flp": 1, "tfx_fres": 0, // 0.9.49 FILTER
	"inst_ver": 0,
}

// Factory returns the built-in presets with every parameter filled in.
func Factory() []Preset {
	var ps []Preset
	if err := json.Unmarshal(factoryJSON, &ps); err != nil {
		panic(err)
	}
	for i := range ps {
		ps[i] = Complete(ps[i])
	}
	return ps
}

// Complete fills missing parameters with defaults and drops unknown ones.
func Complete(p Preset) Preset {
	out := Preset{Name: p.Name, P: map[string]float64{}}
	for k, v := range Defaults {
		out.P[k] = v
	}
	for k, v := range p.P {
		if _, ok := Defaults[k]; ok {
			out.P[k] = v
		}
	}
	if out.P["inst_ver"] < 2 {
		migrate041(out.P)
	}
	if len(out.Name) > 16 {
		out.Name = out.Name[:16]
	}
	return out
}

func Keys() []string {
	var ks []string
	for k := range Defaults {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

func SlotPath(dir string, n int) string { return filepath.Join(dir, fmt.Sprintf("sound%02d.json", n)) }

// LoadSlot returns the user's preset in slot n (1..16) or the factory one.
func LoadSlot(dir string, n int) (Preset, bool) {
	if p, err := LoadFile(SlotPath(dir, n)); err == nil {
		return p, true
	}
	f := Factory()
	if n >= 1 && n <= len(f) {
		return f[n-1], false
	}
	return Preset{Name: "INIT", P: Complete(Preset{}).P}, false
}

func LoadFile(path string) (Preset, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Preset{}, err
	}
	var p Preset
	if err := json.Unmarshal(b, &p); err != nil {
		return Preset{}, err
	}
	return Complete(p), nil
}

// SaveFile writes atomically (tmp, fsync, rename).
func SaveFile(path string, p Preset) error {
	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err = f.Write(append(b, '\n')); err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}
