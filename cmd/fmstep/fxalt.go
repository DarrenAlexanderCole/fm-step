package main

import (
	"fmt"
	"math"
)

// 0.9.55: DATA in the EFFECTS view (or with KNOB FX held) sets the picked
// fader effect's second setting; PUSH puts it back. The defaults are the
// sound the effects had before.
//
//	LOW PASS / HIGH PASS  RESONANCE
//	SLICER                RATE   (AUTO: the fader picks it, or 1/4 .. 1/32)
//	STUTTER               LENGTH (AUTO, or 1/4 .. 1/32)
//	DELAY                 REPEATS · SHIFT + DATA: TIME (1/16 .. 1/2)
//	REVERB                SIZE   (ROOM .. the old endless WASH, as the fader comes up)
//	PAN                   the pan itself, in fine steps (as the fader)
//	VOLUME                MASTER / T1-T16 (volStep)
type fxAlt struct {
	key, label string
	def        float64
	choices    []string // a list (values 0..n-1); none: 0..1 in 2% steps
}

var divAuto = []string{"AUTO", "1/4", "1/8", "1/16", "1/32"}

var fxAlts = map[string]fxAlt{
	"fx_lp":      {"fx_lp_res", "RESONANCE", 0, nil},
	"fx_hp":      {"fx_hp_res", "RESONANCE", 0, nil},
	"fx_slicer":  {"fx_slice_rate", "RATE", 0, divAuto},
	"fx_stutter": {"fx_stut_len", "LENGTH", 0, divAuto},
	"fx_space":   {"fx_dly_rep", "REPEATS", 0.5, nil},
	"fx_wash":    {"fx_rv_size", "SIZE", 0, nil},
}

var dlyTime = fxAlt{"fx_dly_div", "TIME", 2, []string{"1/16", "1/8", "1/8 DOTTED", "1/4", "1/4 DOTTED", "1/2"}}

func (a *app) fxAltVal(al fxAlt) float64 {
	if a.fxAltV == nil {
		a.fxAltV = map[string]float64{}
	}
	if v, ok := a.fxAltV[al.key]; ok {
		return v
	}
	return al.def
}

func fxAltShow(al fxAlt, v float64) string {
	if al.choices != nil {
		return al.choices[int(math.Round(v))]
	}
	if al.key == "fx_rv_size" {
		switch {
		case v < 0.01:
			return "AS SET"
		case v < 0.4:
			return fmt.Sprintf("ROOM %d%%", int(math.Round(v*100)))
		case v < 0.8:
			return fmt.Sprintf("HALL %d%%", int(math.Round(v*100)))
		}
		return fmt.Sprintf("WASH %d%%", int(math.Round(v*100)))
	}
	return fmt.Sprintf("%d%%", int(math.Round(v*100)))
}

// fxOwnsData: DATA / PUSH work the picked fader effect
func (a *app) fxOwnsData() bool {
	return (a.mode == modeFX || a.sq.fxHeld) && a.smp.view == smpOff && !a.mt.view
}

// the second setting DATA works for the picked effect (ok false: PAN / VOLUME)
func (a *app) fxAltFor(shift bool) (fxAlt, bool) {
	key := faderTargets[a.faderIdx].key
	if key == "fx_space" && shift {
		return dlyTime, true
	}
	al, ok := fxAlts[key]
	return al, ok
}

func (a *app) fxData(d int) {
	if a.sq.fxHeld {
		a.sq.fxUsed = true
	}
	ft := faderTargets[a.faderIdx]
	switch ft.key {
	case "fx_vol":
		a.volStep(d)
		return
	case "fx_pan": // the pan itself, 2% a click
		i := a.faderIdx
		a.fxGoal[i] = math.Max(0, math.Min(1, a.fxGoal[i]+float64(d)*0.02))
		a.faderVal = -1 // the fader takes over again when it moves
		a.say("PAN " + fxAmount(i, a.fxGoal[i]) + "  ·  DATA OR THE FADER  ·  PUSH: CENTRE")
		a.dirty = true
		return
	}
	al, ok := a.fxAltFor(a.shift)
	if !ok {
		return
	}
	if a.shift {
		a.util.shiftUsed = true
	}
	v := a.fxAltVal(al)
	if al.choices != nil {
		v = math.Max(0, math.Min(float64(len(al.choices)-1), v+float64(d)))
	} else {
		v = math.Max(0, math.Min(1, math.Round((v+float64(d)*0.02)*100)/100))
	}
	a.fxAltSet(al, v)
	hint := "  ·  PUSH: BACK"
	if ft.key == "fx_space" {
		hint = "  ·  SHIFT + DATA: TIME" + hint
		if a.shift {
			hint = "  ·  DATA: REPEATS  ·  PUSH: BACK"
		}
	}
	a.say(ft.label + " " + al.label + ": " + fxAltShow(al, v) + hint)
}

func (a *app) fxAltSet(al fxAlt, v float64) {
	a.fxAltVal(al)
	a.fxAltV[al.key] = v
	a.dsp.set(al.key, v)
	a.dirty = true
}

// fxPush: PUSH in the EFFECTS view: the picked effect's setting back
func (a *app) fxPush() {
	ft := faderTargets[a.faderIdx]
	switch ft.key {
	case "fx_vol":
		a.volSet(-1)
		return
	case "fx_pan":
		a.fxGoal[a.faderIdx], a.faderVal = 0.5, -1
		a.say("PAN CENTRE")
		a.dirty = true
		return
	}
	al, ok := a.fxAltFor(a.shift)
	if !ok {
		return
	}
	a.fxAltSet(al, al.def)
	a.say(ft.label + " " + al.label + ": " + fxAltShow(al, al.def) + " (AS IT WAS)")
}

// the line a tile shows for its second setting ("" for none)
func (a *app) fxAltLine(i int) string {
	key := faderTargets[i].key
	al, ok := fxAlts[key]
	if !ok {
		return ""
	}
	v := a.fxAltVal(al)
	switch key {
	case "fx_lp", "fx_hp":
		if v < 0.005 {
			return ""
		}
		return "RES " + fxAltShow(al, v)
	case "fx_space":
		t := dlyTime.choices[int(math.Round(a.fxAltVal(dlyTime)))]
		if t == "1/8 DOTTED" {
			t = "1/8D"
		} else if t == "1/4 DOTTED" {
			t = "1/4D"
		}
		return t
	case "fx_wash":
		if v < 0.01 {
			return ""
		}
		return fxAltShow(al, v)
	}
	if v < 0.5 {
		return ""
	}
	return fxAltShow(al, v)
}
