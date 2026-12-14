package main

// 0.17.2: CHOP › TUNE K3 (a pad's LEVEL) rides as automation under SEQ RECORD: a pad_level
// lock on the pad's sample track, the pad and level in one number; the pad's own LEVEL stays.

import (
	"bytes"
	"math"
	"strings"
	"testing"

	"fmstep/internal/seq"
)

func TestPadLevelLockEncoding(t *testing.T) {
	for _, c := range []struct {
		slot  int
		level float64
	}{{0, 0}, {5, 1}, {127, 1.5}, {128 + 37, 0.42}, {1023, 0.9}} {
		pad, lv := padLevelOf(padLevelLock(c.slot, c.level))
		if pad != c.slot%trackPads || math.Abs(lv-c.level) > 1e-3 {
			t.Errorf("slot %d level %v: back as pad %d level %v", c.slot, c.level, pad, lv)
		}
	}
	// float32 in the engine: pad 127, level 1.5 still decodes to that pad
	e := float32(padLevelLock(127, 1.5))
	if int(math.Floor(float64(e))) != 127 {
		t.Fatalf("float32 %v leaves pad 127", e)
	}
	if got := lockShow(seq.Lock{Key: "pad_level", V: padLevelLock(4, 1.5)}); got != "A05 99" {
		t.Fatalf("lockShow: %q", got)
	}
}

func TestPadLevelRideRecords(t *testing.T) {
	a := testApp()
	w := &padLvlWC{}
	a.dsp = &dsp{in: w}
	a.smp.view, a.pui.page = smpShaper, pageTune
	a.smp.ask = -1
	i := a.padSel()
	s := a.pslot(i)
	s.Path, s.Level = "x.wav", 1.0
	a.sq.recArm, a.sq.playing = true, true
	for v := 127; v >= 0; v-- { // the ride: the knob from the top to nothing (picked up at the pad's level)
		a.onKnob(2, v)
	}
	if s.Level != 1.0 {
		t.Fatalf("the pad's own LEVEL moved to %v; the ride should only record", s.Level)
	}
	out := w.String()
	if !strings.Contains(out, "TLT 8 pad_level 0\n") {
		t.Fatalf("the ride should end on level 0 for pad A01 of track 9:\n%s", out[max(0, len(out)-300):])
	}
	if !strings.Contains(out, "TLT ") || !strings.Contains(out, " pad_level ") {
		t.Fatalf("no pad_level lock sent:\n%s", out)
	}
	// stopped: the knob sets the pad's LEVEL again
	a.sq.recArm = false
	a.pui.recLvlOn = false
	for v := 0; v <= 127; v++ {
		a.onKnob(2, v)
	}
	if s.Level == 1.0 {
		t.Fatal("without SEQ RECORD the knob should set the LEVEL")
	}
}

// pad_level is a track key, so saved projects keep its locks
func TestPadLevelLockSurvivesSave(t *testing.T) {
	p := seq.Default()
	st := &p.Pat[0].S[8][3]
	st.SetLock("pad_level", padLevelLock(8*0+5, 0.75))
	b, err := p.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	var q seq.Project
	if err := q.UnmarshalJSON(b); err != nil {
		t.Fatal(err)
	}
	if v, ok := q.Pat[0].S[8][3].LockValue("pad_level"); !ok || math.Abs(v-padLevelLock(5, 0.75)) > 1e-3 {
		t.Fatalf("pad_level lock after save/load: %v %v", v, ok)
	}
}

type padLvlWC struct{ bytes.Buffer }

func (*padLvlWC) Close() error { return nil }
