package sound

import (
	"math"
	"testing"
)

func TestFactoryComplete(t *testing.T) {
	f := Factory()
	if len(f) != 16 {
		t.Fatalf("got %d presets", len(f))
	}
	for _, p := range f {
		if len(p.P) != len(Defaults) {
			t.Errorf("%s: %d params", p.Name, len(p.P))
		}
	}
}

func TestSlotRoundTrip(t *testing.T) {
	d := t.TempDir()
	p := Factory()[1]
	p.Name = "MY WOB"
	if err := SaveFile(SlotPath(d, 13), p); err != nil {
		t.Fatal(err)
	}
	q, user := LoadSlot(d, 13)
	if !user || q.Name != "MY WOB" || q.P["wobble_depth"] != p.P["wobble_depth"] {
		t.Fatalf("%+v", q)
	}
}

func TestInstSounds(t *testing.T) {
	for k, ps := range InstSounds {
		if len(ps) < 3 {
			t.Fatalf("instrument %d: %d sounds", k, len(ps))
		}
		for _, p := range ps {
			if len(p.P) != len(Defaults) || p.P["engine"] != float64(InstBase+k) || len(p.Name) > 16 {
				t.Errorf("%s: %d params engine %v", p.Name, len(p.P), p.P["engine"])
			}
			for key, v := range p.P {
				if (key[0] == 'v' || key[0] == 'o' || key[0] == 'x') && len(key) <= 3 && (v < 0 || v > 1) {
					t.Errorf("%s %s=%v", p.Name, key, v)
				}
			}
		}
	}
}

func TestMigrate041(t *testing.T) {
	// a 0.9.40 MONO SYNTH: detune 30 c, osc 3 at +1 oct, mixed half
	p := Complete(Preset{Name: "OLD", P: map[string]float64{"engine": 29, "o1": 1, "o2": 1, "o3": 0.5, "lfo_shape": 3}})
	if p.P["inst_ver"] != 2 || p.P["lfo_shape"] != 0.75 || p.P["x21"] != 0.5+12.0/48 || p.P["x13"] != 1 {
		t.Fatalf("%v", p.P)
	}
	// once only
	q := Complete(p)
	if q.P["lfo_shape"] != 0.75 || q.P["x21"] != p.P["x21"] {
		t.Fatal("migrated twice")
	}
	// FM: ratio set 3 (1:2:3:4) -> operator ratios
	f := Complete(Preset{P: map[string]float64{"engine": 30, "v1": 0, "v2": 2.0 / 7, "o1": 0.4}})
	for k, want := range []float64{1, 2, 3, 4} {
		if r := 0.5 * math.Pow(2, 5*f.P[LayerKey(k, 0)]); math.Abs(r-want) > 1e-9 {
			t.Errorf("op %d ratio %v", k+1, r)
		}
	}
	if f.P["x32"] != 0.4 || f.P["o3"] != 1 {
		t.Errorf("decays %v %v", f.P["x32"], f.P["o3"])
	}
}
