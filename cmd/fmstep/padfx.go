package main

// PAD DESIGN (0.9.46): effects in CHOP. After ENV, TRIM and TUNE come MOD,
// DELAY and REVERB, drawn like the instruments' parameter pages. The middle
// button above the screen switches between the PAD (the pad picked) and the
// TRACK (the whole sample track: all 16 pads of the bank).
//
//   MOD      K1 RATE · K2 DEPTH · K3 AMOUNT (SHIFT + K3: TYPE: CHORUS, FLANGER,
//            PHASER, TREMOLO, VIBRATO)
//   DELAY    K1 TIME (synced) · K2 FEEDBACK · K3 AMOUNT (SHIFT + K3: TONE)
//   REVERB   K1 SIZE · K2 TONE · K3 AMOUNT
//
// AMOUNT starts at 0: off. A pad's effects are kept with the pad
// (pads.json, "fx"); the track's are the sample track's own parameters
// (tfx_*), kept with the project and lockable on steps like any other.

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"fmstep/internal/gfx"
	"fmstep/internal/sound"
)

// padFx: a pad's effects (the same keys as the track's, without "tfx_")
type padFx struct {
	MType  float64 `json:"mtype"`
	MRate  float64 `json:"mrate"`
	MDepth float64 `json:"mdepth"`
	MAmt   float64 `json:"mamt"`
	DDiv   float64 `json:"ddiv"`
	DFb    float64 `json:"dfb"`
	DTone  float64 `json:"dtone"`
	DAmt   float64 `json:"damt"`
	RSize  float64 `json:"rsize"`
	RTone  float64 `json:"rtone"`
	RAmt   float64 `json:"ramt"`
	// 0.9.47 EQ (as the instruments': 0.5 = flat)
	EqLow   float64 `json:"eql"`
	EqMid   float64 `json:"eqm"`
	EqHigh  float64 `json:"eqh"`
	EqMidF  float64 `json:"eqmf"`
	EqLowF  float64 `json:"eqlf"`
	EqHighF float64 `json:"eqhf"`
	// 0.9.49 FILTER: high pass, low pass (0..1: 20 Hz .. 20 kHz), depth
	FHp  float64 `json:"fhp"`
	FLp  float64 `json:"flp"`
	FRes float64 `json:"fres"`
}

func defaultPadFx() padFx {
	return padFx{MRate: 0.3, MDepth: 0.5, DDiv: 4, DFb: 0.35, DTone: 0.6, RSize: 0.5, RTone: 0.6,
		EqLow: 0.5, EqMid: 0.5, EqHigh: 0.5, EqMidF: 0.5, EqLowF: 0.574, EqHighF: 0.5283, FLp: 1}
}

// UnmarshalJSON starts from the defaults, so a 0.9.46 kit (no EQ yet) comes in flat.
func (f *padFx) UnmarshalJSON(b []byte) error {
	type plain padFx
	*f = defaultPadFx()
	return json.Unmarshal(b, (*plain)(f))
}

func (f *padFx) eqOn() bool {
	return math.Abs(f.EqLow-0.5) > 0.004 || math.Abs(f.EqMid-0.5) > 0.004 || math.Abs(f.EqHigh-0.5) > 0.004
}

func (f *padFx) filtOn() bool { return f.FHp > 0.004 || f.FLp < 0.996 }

func (f *padFx) on() bool { return f.MAmt > 0 || f.DAmt > 0 || f.RAmt > 0 || f.eqOn() || f.filtOn() }

func (f *padFx) ptr(key string) *float64 {
	switch key {
	case "mtype":
		return &f.MType
	case "mrate":
		return &f.MRate
	case "mdepth":
		return &f.MDepth
	case "mamt":
		return &f.MAmt
	case "ddiv":
		return &f.DDiv
	case "dfb":
		return &f.DFb
	case "dtone":
		return &f.DTone
	case "damt":
		return &f.DAmt
	case "rsize":
		return &f.RSize
	case "rtone":
		return &f.RTone
	case "ramt":
		return &f.RAmt
	case "eq_low":
		return &f.EqLow
	case "eq_mid":
		return &f.EqMid
	case "eq_high":
		return &f.EqHigh
	case "eq_mid_freq":
		return &f.EqMidF
	case "eq_low_freq":
		return &f.EqLowF
	case "eq_high_freq":
		return &f.EqHighF
	case "fhp":
		return &f.FHp
	case "flp":
		return &f.FLp
	case "fres":
		return &f.FRes
	}
	return nil
}

var fxKeys = []string{"mtype", "mrate", "mdepth", "mamt", "ddiv", "dfb", "dtone", "damt", "rsize", "rtone", "ramt"}

var modTypes = []string{"CHORUS", "FLANGER", "PHASER", "TREMOLO", "VIBRATO", "LOW PASS", "HIGH PASS", "BAND PASS"}

const modFilters = 5 // 0.9.47: types from here on are filters: K1 CUTOFF, K2 RESONANCE

func filterHz(v float64) float64 { return 40 * math.Pow(500, v) } // as the engine: 40 Hz .. 20 kHz

func passHz(v float64) float64 { return 20 * math.Pow(1000, v) } // 0.9.49 FILTER: 20 Hz .. 20 kHz

func fxAmtShow(v float64) string {
	if v <= 0.004 {
		return "OFF"
	}
	return pct(v)
}

func modHz(v float64) float64 { return 0.05 * math.Pow(200, v) }

var (
	fxModRate  = param{key: "mrate", label: "RATE", max: 1, show: func(v float64) string { return hzRate(modHz(v)) }}
	fxModDepth = param{key: "mdepth", label: "DEPTH", max: 1, show: pct}
	fxModAmt   = param{key: "mamt", label: "AMOUNT", max: 1, show: fxAmtShow}
	fxModType  = param{key: "mtype", label: "TYPE", max: 7, steps: 8, show: func(v float64) string { return modTypes[int(math.Round(v))] }}
	fxCutoff   = param{key: "mrate", label: "CUTOFF", max: 1, show: func(v float64) string { return hzShow(filterHz(v)) }}
	fxRes      = param{key: "mdepth", label: "RESONANCE", max: 1, show: pct}
	fxDlyTime  = param{key: "ddiv", label: "TIME", max: 10, steps: 11, show: func(v float64) string { return divNames[int(math.Round(v))] }}
	fxDlyFb    = param{key: "dfb", label: "FEEDBACK", max: 1, show: pct}
	fxDlyAmt   = param{key: "damt", label: "AMOUNT", max: 1, show: fxAmtShow}
	fxDlyTone  = param{key: "dtone", label: "TONE", max: 1, show: pct}
	fxRvSize   = param{key: "rsize", label: "SIZE", max: 1, show: pct}
	fxRvTone   = param{key: "rtone", label: "TONE", max: 1, show: pct}
	fxRvAmt    = param{key: "ramt", label: "AMOUNT", max: 1, show: fxAmtShow}
	// 0.9.49 FILTER (it was MOD's place; MOD is on SHIFT)
	fxFHp = param{key: "fhp", label: "HIGH PASS", max: 1, show: func(v float64) string {
		if v <= 0.004 {
			return "OFF"
		}
		return hzShow(passHz(v))
	}}
	fxFLp = param{key: "flp", label: "LOW PASS", max: 1, show: func(v float64) string {
		if v >= 0.996 {
			return "OFF"
		}
		return hzShow(passHz(v))
	}}
	fxFRes     = param{key: "fres", label: "DEPTH", max: 1, show: pct}
	fxModType5 = param{key: "mtype", label: "MOD", max: 4, steps: 5, show: func(v float64) string { return modTypes[max(0, min(4, int(math.Round(v))))] }}
)

func hzRate(hz float64) string {
	if hz < 1 {
		return fmt.Sprintf("%.2f HZ", hz)
	}
	return fmt.Sprintf("%.1f HZ", hz)
}

type fxPage struct {
	name string
	p    [3]param
	alt  [3]*param // SHIFT + knob
	hint string
}

// the effect pages, in CHOP's order (pageEQ, pageMod, pageDelay, pageReverb)
var fxPages = [4]fxPage{
	{"EQ", [3]param{pEqLow, pEqMid, pEqHigh}, [3]*param{&pEqLowFreq, &pEqFreq, &pEqHighFreq}, "SHIFT: FREQUENCIES"},
	{"FILTER", [3]param{fxFHp, fxFLp, fxFRes}, [3]*param{&fxModType5, &fxModRate, &fxModAmt}, "SHIFT: MOD"},
	{"DELAY", [3]param{fxDlyTime, fxDlyFb, fxDlyAmt}, [3]*param{nil, nil, &fxDlyTone}, "SHIFT + K3: TONE"},
	{"REVERB", [3]param{fxRvSize, fxRvTone, fxRvAmt}, [3]*param{}, ""},
}

const nFxPages = len(fxPages)

func isFxPage(p int) bool { return p >= pageEQ && p <= pageReverb }

// the sample track CHOP is on (8 + bank)
func (a *app) chopTrack() int { return a.sampleTrack() }

// fxGet / fxSet: the value of an effect key for the PAD or the TRACK
func (a *app) fxGet(key string) float64 {
	if a.pui.track {
		p := a.proj.Tracks[a.chopTrack()].Sound.P
		if v, ok := p[trackFxKey(key)]; ok {
			return v
		}
		d := defaultPadFx()
		return *d.ptr(key)
	}
	s := a.pslot(a.padSel())
	if s.Fx == nil {
		d := defaultPadFx()
		return *d.ptr(key)
	}
	return *s.Fx.ptr(key)
}

func (a *app) fxSet(key string, v float64) {
	if a.pui.track {
		t := a.chopTrack()
		p := a.proj.Tracks[t].Sound.P
		if p == nil {
			return
		}
		p[trackFxKey(key)] = v
		a.sq.projDirty = true
		a.dsp.send("T %d %s %g", t, trackFxKey(key), v)
		return
	}
	i := a.padSel()
	s := a.pslot(i)
	if s.Fx == nil {
		d := defaultPadFx()
		s.Fx = &d
	}
	*s.Fx.ptr(key) = v
	a.padSendFx(i)
	a.padsChanged()
}

// trackFxKey: the sample track's parameter for an effect key (the EQ is the
// track's own eq_*, as on the instruments; the rest are tfx_*)
func trackFxKey(key string) string {
	if strings.HasPrefix(key, "eq_") {
		return key
	}
	return "tfx_" + key
}

// padSendFx: slot i's effects to the engine
func (a *app) padSendFx(i int) {
	if a.dsp == nil {
		return
	}
	f := defaultPadFx()
	if s := a.pslot(i); s.Fx != nil {
		f = *s.Fx
	}
	a.dsp.send("PFX %d %d %.4f %.4f %.4f %d %.4f %.4f %.4f %.4f %.4f %.4f %.4f %.4f %.4f %.4f %.4f %.4f %.4f %.4f %.4f", i, int(math.Round(f.MType)), f.MRate, f.MDepth, f.MAmt,
		int(math.Round(f.DDiv)), f.DFb, f.DTone, f.DAmt, f.RSize, f.RTone, f.RAmt,
		f.EqLow, f.EqMid, f.EqHigh, f.EqMidF, f.EqLowF, f.EqHighF, f.FHp, f.FLp, f.FRes)
}

// fxParam: what knob k does on this page (SHIFT + K3: the page's other knob)
func (a *app) fxParam(k int) param {
	pg := &fxPages[a.pui.page-pageEQ]
	if a.shift && pg.alt[k] != nil {
		return *pg.alt[k]
	}
	return pg.p[k]
}

// fxWho: whose effects the knobs set (a pad's, or the chopped track's)
func (a *app) fxWho() string {
	if a.pui.track {
		return fmt.Sprintf("tfx%d", a.chopTrack())
	}
	return fmt.Sprintf("pfx%d", a.padSel())
}

func (a *app) fxKnob(k, delta int) {
	pr := a.fxParam(k)
	cur := a.fxGet(pr.key)
	n, ok := a.knobPick(k, delta, a.fxWho()+":"+pr.key, cur/pr.max)
	if !ok {
		return
	}
	v := n * pr.max
	if pr.steps > 0 {
		v = math.Round(v)
	}
	if v == cur {
		return
	}
	a.fxSet(pr.key, v)
	a.pui.fxKey = pr.key
	// 0.9.53: nothing turns an effect on by itself; with AMOUNT at zero the
	// line says where it is
	if pr.key == "mtype" || pr.key == "mrate" {
		if a.fxGet("mamt") <= 0.004 {
			a.say("MOD: " + modTypes[int(math.Round(a.fxGet("mtype")))] + "  ·  AMOUNT IS 0: SHIFT + K3 BRINGS IT IN")
		} else if pr.key == "mtype" {
			a.say("MOD: " + modTypes[int(v)] + "  ·  AMOUNT " + pct(a.fxGet("mamt")) + " (SHIFT + K3)")
		}
	}
	a.dirty = true
}

// fxToggle: the middle button: PAD <-> TRACK
func (a *app) fxToggle() {
	a.pui.track = !a.pui.track
	if a.pui.track {
		if !isFxPage(a.pui.page) {
			a.pui.page = pageEQ
		}
		a.say(fmt.Sprintf("TRACK %d EFFECTS  ·  ALL ITS PADS, BANKS A-H  ·  MIDDLE: BACK TO THE PAD", a.chopTrack()+1))
	} else {
		a.say(slotName(a.padSel()) + "  ·  THIS PAD  ·  MIDDLE: THE WHOLE TRACK")
	}
	a.dirty = true
}

// fxStep: left / right on an effect page (and CHOP): the page before / after.
// A pad goes round all six pages; the track round its three.
func (a *app) fxStep(d int) {
	if a.pui.track {
		a.pui.page = pageEQ + (a.pui.page-pageEQ+d+nFxPages)%nFxPages
	} else {
		a.pui.page = (a.pui.page + d + len(pageNames)) % len(pageNames)
	}
	a.pui.trimSet = false
	a.say(pageNames[a.pui.page])
}

// ---------------------------------------------------------------- drawing

func (a *app) drawPadFx(c *gfx.Canvas) {
	pi := a.pui.page - pageEQ
	pg := &fxPages[pi]
	col := tcol(a.chopTrack())
	w := c.Text(10, 31, pg.name, gfx.Big, uText, gfx.Left|gfx.Mid)
	who := slotName(a.padSel())
	if a.pui.track {
		who = fmt.Sprintf("T%d", a.chopTrack()+1)
	}
	c.Text(10+w+6, 32.5, who, gfx.Small, uFaint, gfx.Left|gfx.Mid)
	// 0.9.47: PAD | TRACK under the middle button that switches it
	sel := 0
	if a.pui.track {
		sel = 1
	}
	tabs := []string{"PAD", "TRACK"}
	tw := 0.0
	for _, l := range tabs {
		tw += gfx.Small.Width(l) + 12
	}
	segTabs(c, 160+tw/2, 31, tabs, sel, col)
	c.RoundRect(8, 40, 304, 98, 10, uPanel, 1)
	if pi != 0 {
		a.ambientDots(c)
	}
	switch pi {
	case 0:
		a.graphEQWith(c, col, a.fxGet, a.pui.fxKey)
	case 1:
		a.graphFxPass(c, col)
	case 2:
		a.graphFxDelay(c, col)
	default:
		a.graphFxReverb(c, col)
	}
	if pi > 1 && a.fxGet(pg.p[2].key) <= 0.004 {
		c.Text(160, 112, "OFF  ·  TURN K3 (AMOUNT) UP", gfx.Small, uDim, gfx.Center|gfx.Mid)
	}
	if pi == 1 && a.fxGet("fhp") <= 0.004 && a.fxGet("flp") >= 0.996 {
		c.Text(160, 112, "OFF  ·  K1 HIGH PASS  ·  K2 LOW PASS", gfx.Small, uDim, gfx.Center|gfx.Mid)
	}
	for k := 0; k < 3; k++ {
		pr := a.fxParam(k)
		v := a.fxGet(pr.key)
		x := 62 + float64(k)*98
		active := a.ui.touchKey == fmt.Sprintf("smp%d", k) && time.Since(a.ui.touchAt) < 2*time.Second
		neutral := -1.0
		if bipolarKeys[pr.key] {
			neutral = 0.5
		}
		kc := col
		if strings.HasPrefix(pr.key, "eq_") && !strings.HasSuffix(pr.key, "_freq") && eqDb(v) <= -35.5 {
			kc = uRed
		}
		uiKnob(c, x, 169, 18.5, v/pr.max, neutral, pr.label, pr.show(v), kc, active, a.shift && pg.alt[k] != nil)
		dialAt[k] = dialPos{x, 169, 18.5, true}
		knobShow[k] = knobTarget{a.fxWho() + ":" + pr.key, v / pr.max, true}
		c.RoundRect(x-7, 204, 14, 2.6, 1.3, knobCols[k], 0.8)
	}
	if a.pui.track {
		uiPageDots(c, pi, nFxPages, 212)
	} else {
		uiPageDots(c, a.pui.page, len(pageNames), 212)
	}
	hint := "MIDDLE: TRACK  ·  LEFT / RIGHT: PAGE"
	if a.pui.track {
		hint = "MIDDLE: THE PAD  ·  LEFT / RIGHT: PAGE"
	}
	if pg.hint != "" {
		hint = pg.hint + "  ·  " + hint
	}
	a.uiBottom(c, hint)
}

// graphFxPass (0.9.49 FILTER): the high pass and low pass response over the
// EQ page's grid, the live spectrum behind; a MOD on SHIFT shows its name
func (a *app) graphFxPass(c *gfx.Canvas, col uint32) {
	a.updateSpec()
	Y := func(db float64) float64 { return gy0 + (18-math.Max(-36, math.Min(18, db)))/54*(gy1-gy0) }
	for _, f := range []float64{50, 100, 200, 500, 1000, 2000, 5000, 10000} {
		x := logX(f, gx0, gx1)
		for _, db := range []float64{12, 0, -12, -24} {
			y := Y(db)
			c.Line(x-1.5, y, x+1.5, y, 0.6, 0xFFFFFF, 0.10)
			c.Line(x, y-1.5, x, y+1.5, 0.6, 0xFFFFFF, 0.10)
		}
	}
	c.Line(gx0, Y(0), gx1, Y(0), 0.6, 0xFFFFFF, 0.14)
	sxs, sys := a.specCurve(&a.ui.spec.show, gx0, gy0+6, gx1, gy1, -72, 0)
	c.FillBetween(sxs, sys, gy1, 0xFFFFFF, 0.07)
	c.Polyline(sxs, sys, 0.8, 0xFFFFFF, 0.22)
	hp, lp, dep := a.fxGet("fhp"), a.fxGet("flp"), a.fxGet("fres")
	q := 0.707 + 7*dep*dep
	hf, lf := passHz(hp), passHz(lp)
	const n = 150
	xs, ys := make([]float64, n), make([]float64, n)
	for i := 0; i < n; i++ {
		f := 20 * math.Pow(1000, float64(i)/(n-1))
		h := 1.0
		if hp > 0.004 {
			w := f / hf
			h *= w * w / math.Sqrt((1-w*w)*(1-w*w)+(w/q)*(w/q))
		}
		if lp < 0.996 {
			w := f / lf
			h *= 1 / math.Sqrt((1-w*w)*(1-w*w)+(w/q)*(w/q))
		}
		xs[i], ys[i] = logX(f, gx0, gx1), Y(20*math.Log10(math.Max(1e-6, h)))
	}
	c.FillBetween(xs, ys, Y(-36), col, 0.25)
	c.Polyline(xs, ys, 1.6, col, 1)
	dot := func(f float64, lab string, k int, on bool) {
		if !on {
			return
		}
		x := logX(f, gx0, gx1)
		c.Line(x, gy0+10, x, gy1, 0.8, knobCols[k], 0.35)
		c.Circle(x, Y(0), 6, knobCols[k], 1)
		c.Text(x, Y(0), lab, gfx.Label, uBG, gfx.Center|gfx.Mid)
	}
	dot(hf, "H", 0, hp > 0.004)
	dot(lf, "L", 1, lp < 0.996)
	if m := a.fxGet("mamt"); m > 0.004 {
		t := min(int(math.Round(a.fxGet("mtype"))), len(modTypes)-1)
		c.Text(gx1-4, gy0+6, "+ "+modTypes[t]+" "+pct(m), gfx.Small, uDim, gfx.Right|gfx.Mid)
	}
	for _, l := range []struct {
		f float64
		t string
	}{{100, "100"}, {1000, "1K"}, {10000, "10K"}} {
		c.Text(logX(l.f, gx0, gx1), gy1+5, l.t, gfx.Small, uFaint, gfx.Center|gfx.Mid)
	}
}

// FILTER (MOD, 0.9.47): the response, over the EQ page's frequency grid
func (a *app) graphFxFilter(c *gfx.Canvas, col uint32) {
	typ := int(math.Round(a.fxGet("mtype")))
	fc := filterHz(a.fxGet("mrate"))
	dep := a.fxGet("mdepth")
	q := 0.6 + 9*dep*dep
	amt := a.fxGet("mamt")
	Y := func(db float64) float64 { return gy0 + (18-math.Max(-36, math.Min(18, db)))/54*(gy1-gy0) }
	for _, f := range []float64{50, 100, 200, 500, 1000, 2000, 5000, 10000} {
		x := logX(f, gx0, gx1)
		for _, db := range []float64{12, 0, -12, -24} {
			y := Y(db)
			c.Line(x-1.5, y, x+1.5, y, 0.6, 0xFFFFFF, 0.10)
			c.Line(x, y-1.5, x, y+1.5, 0.6, 0xFFFFFF, 0.10)
		}
	}
	c.Line(gx0, Y(0), gx1, Y(0), 0.6, 0xFFFFFF, 0.14)
	const n = 150
	xs, ys := make([]float64, n), make([]float64, n)
	for i := 0; i < n; i++ {
		f := 20 * math.Pow(1000, float64(i)/(n-1))
		w := f / fc
		den := math.Sqrt((1-w*w)*(1-w*w) + (w/q)*(w/q))
		h := 1 / den // low pass
		switch typ {
		case modFilters + 1:
			h = w * w / den // high pass
		case modFilters + 2:
			h = (w / q) / den * q * 0.7 // band pass
		}
		g := 20 * math.Log10(math.Max(1e-6, (1-amt)+amt*h)) // what AMOUNT lets through
		xs[i], ys[i] = logX(f, gx0, gx1), Y(g)
	}
	c.FillBetween(xs, ys, Y(-36), col, 0.10+0.25*amt)
	c.Polyline(xs, ys, 1.6, col, 0.4+0.6*amt)
	x := logX(fc, gx0, gx1)
	c.Line(x, gy0+10, x, gy1, 0.8, uText, 0.3)
	c.Text(gx0+6, gy0+6, modTypes[typ], gfx.Small, uDim, gfx.Left|gfx.Mid)
	c.Text(gx1-4, gy0+6, hzShow(fc), gfx.Small, uDim, gfx.Right|gfx.Mid)
	for _, l := range []struct {
		f float64
		t string
	}{{100, "100"}, {1000, "1K"}, {10000, "10K"}} {
		c.Text(logX(l.f, gx0, gx1), gy1+5, l.t, gfx.Small, uFaint, gfx.Center|gfx.Mid)
	}
}

// MOD: the LFO's wave, moving at its rate; DEPTH is how tall, AMOUNT how bright
func (a *app) graphFxMod(c *gfx.Canvas, col uint32) {
	rate, dep, amt := modHz(a.fxGet("mrate")), a.fxGet("mdepth"), a.fxGet("mamt")
	typ := min(int(math.Round(a.fxGet("mtype"))), modFilters-1)
	mid := (gy0 + gy1) / 2
	h := (gy1 - gy0 - 18) / 2 * (0.15 + 0.85*dep)
	ph := math.Mod(float64(time.Now().UnixNano())/1e9*rate, 1)
	shown := math.Max(1, math.Min(6, rate*1.5)) // cycles across the card
	n := 140
	xs, ys := make([]float64, n), make([]float64, n)
	for i := 0; i < n; i++ {
		u := float64(i) / float64(n-1)
		xs[i] = gx0 + 6 + u*(gx1-gx0-12)
		s := math.Sin(2 * math.Pi * (u*shown - ph))
		if typ == 3 { // TREMOLO: the level, from full down by DEPTH
			ys[i] = gy0 + 12 + (1-s)/2*2*h
		} else {
			ys[i] = mid - s*h
		}
	}
	al := 0.3 + 0.7*amt
	c.Polyline(xs, ys, 3.5, col, 0.12*al)
	c.Polyline(xs, ys, 1.6, col, al)
	c.Line(gx0+6, mid, gx1-6, mid, 0.5, 0xFFFFFF, 0.08)
	c.Text(gx0+6, gy0+6, modTypes[typ], gfx.Small, uDim, gfx.Left|gfx.Mid)
	c.Text(gx1-4, gy0+6, hzRate(rate), gfx.Small, uDim, gfx.Right|gfx.Mid)
	a.animate(time.Now().Add(100 * time.Millisecond))
}

// DELAY: the hit and its echoes over 4 beats (as on the dub delay page)
func (a *app) graphFxDelay(c *gfx.Canvas, col uint32) {
	beats := []float64{0.125, 1.0 / 6, 0.25, 1.0 / 3, 0.5, 0.75, 2.0 / 3, 1, 1.5, 2, 4}[int(math.Round(a.fxGet("ddiv")))]
	fb := math.Min(0.95*a.fxGet("dfb"), 0.95)
	amt := a.fxGet("damt")
	tone := a.fxGet("dtone")
	span := 4.0
	c.Line(gx0+4, gy1, gx1-4, gy1, 0.6, uLine, 1)
	for b := 0.0; b <= span; b++ {
		x := gx0 + 4 + b/span*(gx1-gx0-8)
		c.Line(x, gy0, x, gy1, 0.5, 0xFFFFFF, 0.06)
	}
	h := gy1 - gy0 - 12
	c.RoundRect(gx0+2, gy1-h, 4, h, 2, uText, 1)
	g := 0.85
	ec := gfx.Mix(gfx.Mix(0x4060FF, col, 0.4+0.6*tone), 0xFFFFFF, 0.15)
	for n := 1; n < 48; n++ {
		t := float64(n) * beats
		if t > span || g < 0.02 {
			break
		}
		x := gx0 + 4 + t/span*(gx1-gx0-8)
		c.RoundRect(x-2, gy1-h*g, 4, h*g, 2, ec, (0.3+0.7*amt)*(0.5+0.5*g))
		g *= math.Max(fb, 0.0001)
	}
	c.Text(gx0+12, gy0+6, fmt.Sprintf("FEEDBACK %d%%", int(a.fxGet("dfb")*100+0.5)), gfx.Small, uDim, gfx.Left|gfx.Mid)
	c.Text(gx1-4, gy0+6, "TONE "+pct(tone), gfx.Small, uDim, gfx.Right|gfx.Mid)
}

// REVERB: the tail
func (a *app) graphFxReverb(c *gfx.Canvas, col uint32) {
	size, tone, amt := a.fxGet("rsize"), a.fxGet("rtone"), a.fxGet("ramt")
	decay := 0.6 + 5*size
	xs, ys := make([]float64, 120), make([]float64, 120)
	for i := range xs {
		t := float64(i) / 119 * 6
		xs[i] = gx0 + 4 + float64(i)*(gx1-gx0-8)/119
		ys[i] = gy1 - (gy1-gy0-14)*math.Exp(-3*t/decay)*(0.3+0.7*math.Max(0.1, amt))
	}
	c.FillUnder(xs, ys, gy1, gfx.Mix(0x4060FF, col, tone), 0.12+0.5*amt)
	c.Polyline(xs, ys, 1.4, col, 0.35+0.65*amt)
	c.Text(gx1-4, gy0+6, fmt.Sprintf("~%.1f S TAIL", decay), gfx.Small, uDim, gfx.Right|gfx.Mid)
}

// resetTrackFx (0.14.6): ERASE + pad on the MIXER. Track t's own effects back to
// where a new track starts: its EQ flat and, on a sample track, the TRACK effects
// (FILTER open, MOD, DELAY and REVERB off). Level, pan, sends, the sound and the
// pads' own effects stay. SHIFT + MINUS undoes it.
func (a *app) resetTrackFx(t int) {
	p := a.proj.Tracks[t].Sound.P
	if p == nil {
		return
	}
	n := 0
	for k, v := range sound.Defaults {
		if !strings.HasPrefix(k, "eq_") && !(t >= 8 && strings.HasPrefix(k, "tfx_")) {
			continue
		}
		if p[k] != v {
			n++
		}
		p[k] = v
		a.dsp.send("T %d %s %g", t, k, v)
	}
	a.sq.projDirty = true
	what := "EQ FLAT"
	if t >= 8 {
		what = "EQ, FILTER, MOD, DELAY, REVERB"
	}
	a.say(fmt.Sprintf("T%d EFFECTS RESET: %s", t+1, what))
	a.log("TRACK_FX_RESET track=%d changed=%d", t+1, n)
}
