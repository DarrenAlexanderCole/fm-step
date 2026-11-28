package sound

import "testing"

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
		if len(ps) != 3 {
			t.Fatalf("instrument %d: %d sounds", k, len(ps))
		}
		for _, p := range ps {
			if len(p.P) != len(Defaults) || p.P["engine"] != float64(InstBase+k) || len(p.Name) > 16 {
				t.Errorf("%s: %d params engine %v", p.Name, len(p.P), p.P["engine"])
			}
			for key, v := range p.P {
				if (key[0] == 'v' || key[0] == 'o') && len(key) == 2 && (v < 0 || v > 1) {
					t.Errorf("%s %s=%v", p.Name, key, v)
				}
			}
		}
	}
}
