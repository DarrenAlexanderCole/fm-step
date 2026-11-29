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
	"fmt"
	"math"
	"time"

	"fmstep/internal/gfx"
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
}

func defaultPadFx() padFx {
	return padFx{MRate: 0.3, MDepth: 0.5, DDiv: 4, DFb: 0.35, DTone: 0.6, RSize: 0.5, RTone: 0.6}
}

func (f *padFx) on() bool { return f.MAmt > 0 || f.DAmt > 0 || f.RAmt > 0 }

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
	}
	return nil
}

var fxKeys = []string{"mtype", "mrate", "mdepth", "mamt", "ddiv", "dfb", "dtone", "damt", "rsize", "rtone", "ramt"}

var modTypes = []string{"CHORUS", "FLANGER", "PHASER", "TREMOLO", "VIBRATO"}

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
	fxModType  = param{key: "mtype", label: "TYPE", max: 4, steps: 5, show: func(v float64) string { return modTypes[int(math.Round(v))] }}
	fxDlyTime  = param{key: "ddiv", label: "TIME", max: 10, steps: 11, show: func(v float64) string { return divNames[int(math.Round(v))] }}
	fxDlyFb    = param{key: "dfb", label: "FEEDBACK", max: 1, show: pct}
	fxDlyAmt   = param{key: "damt", label: "AMOUNT", max: 1, show: fxAmtShow}
	fxDlyTone  = param{key: "dtone", label: "TONE", max: 1, show: pct}
	fxRvSize   = param{key: "rsize", label: "SIZE", max: 1, show: pct}
	fxRvTone   = param{key: "rtone", label: "TONE", max: 1, show: pct}
	fxRvAmt    = param{key: "ramt", label: "AMOUNT", max: 1, show: fxAmtShow}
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
	alt  *param // SHIFT + K3
	hint string
}

// the three effect pages, in CHOP's order (pageMod, pageDelay, pageReverb)
var fxPages = [3]fxPage{
	{"MOD", [3]param{fxModRate, fxModDepth, fxModAmt}, &fxModType, "SHIFT + K3: TYPE"},
	{"DELAY", [3]param{fxDlyTime, fxDlyFb, fxDlyAmt}, &fxDlyTone, "SHIFT + K3: TONE"},
	{"REVERB", [3]param{fxRvSize, fxRvTone, fxRvAmt}, nil, ""},
}

func isFxPage(p int) bool { return p >= pageMod && p <= pageReverb }

// the sample track CHOP is on (8 + bank)
func (a *app) chopTrack() int { return 8 + a.pads.bank }

// fxGet / fxSet: the value of an effect key for the PAD or the TRACK
func (a *app) fxGet(key string) float64 {
	if a.pui.track {
		p := a.proj.Tracks[a.chopTrack()].Sound.P
		if v, ok := p["tfx_"+key]; ok {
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
		p["tfx_"+key] = v
		a.sq.projDirty = true
		a.dsp.send("T %d tfx_%s %g", t, key, v)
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

// padSendFx: slot i's effects to the engine
func (a *app) padSendFx(i int) {
	if a.dsp == nil {
		return
	}
	f := defaultPadFx()
	if s := a.pslot(i); s.Fx != nil {
		f = *s.Fx
	}
	a.dsp.send("PFX %d %d %.4f %.4f %.4f %d %.4f %.4f %.4f %.4f %.4f %.4f", i, int(math.Round(f.MType)), f.MRate, f.MDepth, f.MAmt,
		int(math.Round(f.DDiv)), f.DFb, f.DTone, f.DAmt, f.RSize, f.RTone, f.RAmt)
}

// fxParam: what knob k does on this page (SHIFT + K3: the page's other knob)
func (a *app) fxParam(k int) param {
	pg := &fxPages[a.pui.page-pageMod]
	if k == 2 && a.shift && pg.alt != nil {
		return *pg.alt
	}
	return pg.p[k]
}

func (a *app) fxKnob(k, delta int) {
	pr := a.fxParam(k)
	cur := a.fxGet(pr.key)
	who := fmt.Sprintf("pfx%d", a.padSel())
	if a.pui.track {
		who = fmt.Sprintf("tfx%d", a.chopTrack())
	}
	n, ok := a.knobPick(k, delta, who+":"+pr.key, cur/pr.max)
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
	if pr.key == "mtype" {
		a.say("MOD: " + modTypes[int(v)])
	}
	a.dirty = true
}

// fxToggle: the middle button: PAD <-> TRACK
func (a *app) fxToggle() {
	a.pui.track = !a.pui.track
	if a.pui.track {
		if !isFxPage(a.pui.page) {
			a.pui.page = pageMod
		}
		a.say(fmt.Sprintf("TRACK %d EFFECTS  ·  ALL 16 PADS OF BANK %s  ·  MIDDLE: BACK TO THE PAD", a.chopTrack()+1, bankName(a.pads.bank)))
	} else {
		a.say(slotName(a.padSel()) + "  ·  THIS PAD  ·  MIDDLE: THE WHOLE TRACK")
	}
	a.dirty = true
}

// fxStep: left / right on an effect page (and CHOP): the page before / after.
// A pad goes round all six pages; the track round its three.
func (a *app) fxStep(d int) {
	if a.pui.track {
		a.pui.page = pageMod + (a.pui.page-pageMod+d+3)%3
	} else {
		a.pui.page = (a.pui.page + d + len(pageNames)) % len(pageNames)
	}
	a.pui.trimSet = false
	a.say(pageNames[a.pui.page])
}

// ---------------------------------------------------------------- drawing

func (a *app) drawPadFx(c *gfx.Canvas) {
	pi := a.pui.page - pageMod
	pg := &fxPages[pi]
	col := tcol(a.chopTrack())
	title := pg.name
	if pi == 0 {
		title = "MOD · " + modTypes[int(math.Round(a.fxGet("mtype")))]
	}
	w := c.Text(10, 31, title, gfx.Big, uText, gfx.Left|gfx.Mid)
	who := slotName(a.padSel())
	if a.pui.track {
		who = fmt.Sprintf("T%d", a.chopTrack()+1)
	}
	c.Text(10+w+6, 32.5, who, gfx.Small, uFaint, gfx.Left|gfx.Mid)
	sel := 0
	if a.pui.track {
		sel = 1
	}
	segTabs(c, 310, 31, []string{"PAD", "TRACK"}, sel, col)
	c.RoundRect(8, 40, 304, 98, 10, uPanel, 1)
	a.ambientDots(c)
	switch pi {
	case 0:
		a.graphFxMod(c, col)
	case 1:
		a.graphFxDelay(c, col)
	default:
		a.graphFxReverb(c, col)
	}
	if a.fxGet(pg.p[2].key) <= 0.004 {
		c.Text(160, 112, "OFF  ·  TURN K3 (AMOUNT) UP", gfx.Small, uDim, gfx.Center|gfx.Mid)
	}
	for k := 0; k < 3; k++ {
		pr := a.fxParam(k)
		v := a.fxGet(pr.key)
		x := 62 + float64(k)*98
		active := a.ui.touchKey == fmt.Sprintf("smp%d", k) && time.Since(a.ui.touchAt) < 2*time.Second
		uiKnob(c, x, 169, 18.5, v/pr.max, -1, pr.label, pr.show(v), col, active, k == 2 && a.shift && pg.alt != nil)
		c.RoundRect(x-7, 204, 14, 2.6, 1.3, knobCols[k], 0.8)
	}
	if a.pui.track {
		uiPageDots(c, pi, 3, 212)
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

// MOD: the LFO's wave, moving at its rate; DEPTH is how tall, AMOUNT how bright
func (a *app) graphFxMod(c *gfx.Canvas, col uint32) {
	rate, dep, amt := modHz(a.fxGet("mrate")), a.fxGet("mdepth"), a.fxGet("mamt")
	typ := int(math.Round(a.fxGet("mtype")))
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
