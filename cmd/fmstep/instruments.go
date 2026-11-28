package main

// 0.9.40: tracks 1-8 are eight instruments (engines 24-31, dsp/instruments.h).
// Page 1 INSTRUMENT picks one; page 2 is that instrument's own VOICE page and
// page 3 its OSCILLATOR page (their knobs and pictures change with it); page 4
// is the LFO. A CLASSIC sound (a Plaits engine, the sounds before 0.9.40)
// shows its old SOUND knobs on page 2 and its MODEL on page 3.

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"

	"fmstep/internal/gfx"
	"fmstep/internal/seq"
	"fmstep/internal/sound"
)

type instDef struct {
	name, style string
	col         uint32
	v           [4]param // VOICE: K1-K3, and v[3] on SHIFT + K(vAlt)
	vAlt        int
	o           [4]param // OSCILLATOR: K1-K3, o[3] (if any) on SHIFT + K(oAlt)
	oAlt        int
	vHint       string
	oHint       string
}

func stepParam(key, label string, n int, names []string) param {
	return param{key: key, label: label, max: 1, steps: n, show: func(v float64) string {
		i := int(math.Round(v * float64(n-1)))
		if i < 0 {
			i = 0
		}
		if i >= len(names) {
			i = len(names) - 1
		}
		return names[i]
	}}
}

func msParam(key, label string, lo, hi float64) param {
	return param{key: key, label: label, max: 1, show: func(v float64) string {
		ms := lo * math.Pow(hi/lo, v) * 1000
		if ms >= 1000 {
			return fmt.Sprintf("%.1f S", ms/1000)
		}
		return fmt.Sprintf("%d MS", int(ms+0.5))
	}}
}

func centsParam(key, label string, max float64) param {
	return param{key: key, label: label, max: 1, show: func(v float64) string { return fmt.Sprintf("%d C", int(v*max+0.5)) }}
}

var fmRatioNames = []string{"1:1:1:1", "1:2:2:2", "1:2:3:4", "1:1:2:3.5", "1:3:5:7", "1:.5:1:2", "1:1.4:2.8", "1:7:3:14"}

var instDefs = [8]instDef{
	{"ADDITIVE", "SINE PARTIALS · ORGANS, BELLS", 0x7FE0FF,
		[4]param{cont("v1", "BRIGHT"), cont("v2", "ODD/EVEN"), cont("v3", "PARTIAL DECAY"), cont("v4", "STRETCH")}, 0,
		[4]param{stepParam("o1", "PARTIALS", 13, []string{"4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15", "16"}), centsParam("o2", "SPREAD", 12), cont("o3", "SUB")}, -1,
		"SHIFT + K1  STRETCH (BELLS)", "THE PARTIALS' COUNT, DETUNE AND A SUB"},
	{"SUBTRACTIVE", "2 OSC + FILTER · PADS, CHORDS", 0xFFA040,
		[4]param{cont("v1", "CUTOFF"), cont("v2", "RESONANCE"), cont("v3", "FILTER ENV"), cont("v4", "KEY TRACK")}, 2,
		[4]param{stepParam("o1", "WAVE", 4, []string{"SAW", "SQUARE", "PULSE", "TRI"}), centsParam("o2", "DETUNE", 40), cont("o3", "OSC 2 MIX"),
			stepParam("o4", "OSC 2 OCT", 3, []string{"-1 OCT", "0", "+1 OCT"})}, 0,
		"SHIFT + K3  KEY TRACK  ·  ENVELOPE: THE AMP DECAY", "SHIFT + K1  OSC 2 OCTAVE"},
	{"BASS", "MONO · SLIDE + ACCENT", 0xFF3F6A,
		[4]param{cont("v1", "ACCENT"), msParam("v2", "SLIDE", 0.005, 0.405), cont("v3", "SNAP"), cont("v4", "DRIVE")}, 2,
		[4]param{stepParam("o1", "WAVE", 2, []string{"SAW", "SQUARE"}), cont("o2", "CUTOFF"), cont("o3", "RESONANCE"), cont("o4", "SUB")}, 0,
		"SHIFT + K3  DRIVE  ·  HARD HITS ACCENT  ·  HELD NOTES SLIDE", "SHIFT + K1  SUB OSCILLATOR"},
	{"NOISE", "TUNED NOISE · HATS, SNARES, WIND", 0xC8C8C0,
		[4]param{cont("v1", "COLOUR"), cont("v2", "PITCH"), cont("v3", "SNAP"), cont("v4", "CRUSH")}, 0,
		[4]param{cont("o1", "RESONANCE"), cont("o2", "BODY"), cont("o3", "HIGHPASS")}, -1,
		"SHIFT + K1  CRUSH  ·  THE NOTE MOVES THE PITCH", "BODY: A TUNED THUMP UNDER THE NOISE"},
	{"GRANULAR", "GRAIN CLOUDS · TEXTURES", 0xB07CFF,
		[4]param{msParam("v1", "SIZE", 0.008, 0.32), param{key: "v2", label: "DENSITY", max: 1, show: func(v float64) string { return fmt.Sprintf("%d/S", int(3*math.Pow(50, v)+0.5)) }},
			cont("v3", "SPRAY"), param{key: "v4", label: "SCATTER", max: 1, show: func(v float64) string { return fmt.Sprintf("%.1f ST", v*12) }}}, 2,
		[4]param{stepParam("o1", "SOURCE", 4, []string{"SINE", "TRI", "SAW", "VOWEL"}), cont("o2", "OCTAVES"), centsParam("o3", "DETUNE", 25)}, -1,
		"SHIFT + K3  PITCH SCATTER", "WHAT THE GRAINS ARE MADE OF"},
	{"MONO SYNTH", "3 OSC + LADDER · LEADS", 0xD6F55C,
		[4]param{msParam("v1", "GLIDE", 0.002, 1.0), cont("v2", "OSC 3 MOD"), cont("v3", "DRIVE"), stepParam("v4", "LEGATO", 2, []string{"OFF", "ON"})}, 0,
		[4]param{centsParam("o1", "DETUNE", 30), stepParam("o2", "OSC 3 OCT", 4, []string{"-2 OCT", "-1 OCT", "0", "+1 OCT"}), cont("o3", "OSC 3 MIX")}, -1,
		"SHIFT + K1  LEGATO  ·  THE FILTER: SUB + FILTER", "OSC 1 SAW  ·  OSC 2 SQUARE  ·  OSC 3 TRIANGLE"},
	{"FM SYNTH", "4 OPERATORS · KEYS, BELLS, BASS", 0x20E8E0,
		[4]param{stepParam("v1", "ALGORITHM", 8, []string{"1", "2", "3", "4", "5", "6", "7", "8"}), stepParam("v2", "RATIO", 8, fmRatioNames), cont("v3", "INDEX"), cont("v4", "FEEDBACK")}, 2,
		[4]param{param{key: "o1", label: "MOD DECAY", max: 1, show: func(v float64) string {
			if v > 0.97 {
				return "HELD"
			}
			return msParam("", "", 0.03, 3).show(v)
		}}, cont("o2", "VEL > BRIGHT"), centsParam("o3", "DETUNE", 12)}, -1,
		"SHIFT + K3  FEEDBACK", "HOW THE BRIGHTNESS FALLS AFTER EACH NOTE"},
	{"WAVETABLE", "SWEEPING WAVES · MODERN", 0xFF3FA4,
		[4]param{cont("v1", "POSITION"), cont("v2", "WARP"), stepParam("v3", "UNISON", 4, []string{"1", "2", "3", "4"}), cont("v4", "SWEEP")}, 0,
		[4]param{centsParam("o1", "SPREAD", 34), cont("o2", "SUB"), cont("o3", "TONE")}, -1,
		"SHIFT + K1  SWEEP (POSITION FOLLOWS EACH NOTE)", "UNISON SPREAD, A SUB AND THE TONE"},
}

var instWaveNames = []string{"SINE", "TRIANGLE", "SAW", "SQUARE", "PULSE", "VOWEL", "ORGAN", "GLASS"}

var (
	pInstr = param{key: "engine", label: "INSTRUMENT", choices: []float64{24, 25, 26, 27, 28, 29, 30, 31},
		show: func(v float64) string { return fmt.Sprint(int(v) - sound.InstBase + 1) }}
	pISound = param{key: "_isound", label: "SOUND", max: 2, steps: 3, show: func(v float64) string { return fmt.Sprint(int(v) + 1) }}
	// 0.9.40 LFO page (was WOBBLE)
	pLfoShape  = param{key: "lfo_shape", label: "SHAPE", max: 4, steps: 5, show: func(v float64) string { return lfoShapes[int(v)] }}
	pLfoTarget = param{key: "lfo_target", label: "TARGET", max: 4, steps: 5, show: func(v float64) string { return lfoTargets[int(v)] }}
	lfoShapes  = []string{"SINE", "TRI", "SAW", "SQUARE", "S&H"}
	lfoTargets = []string{"CUTOFF", "PITCH", "VOICE K1", "LEVEL", "PAN"}
)

// the current track's instrument (0..7), or -1 for a CLASSIC sound
func (a *app) instKind() int {
	e := a.preset.P["engine"]
	if !sound.IsInst(e) {
		return -1
	}
	return int(math.Round(e)) - sound.InstBase
}

func (a *app) instCol() uint32 {
	if k := a.instKind(); k >= 0 {
		return instDefs[k].col
	}
	return tcol(a.proj.Track)
}

// syncPages points the VOICE and OSCILLATOR pages at the current instrument.
func (a *app) syncPages() {
	if a.preset == nil {
		return
	}
	vi, oi := pageIndex("VOICE"), pageIndex("OSCILLATOR")
	if pages[vi].name != "VOICE" || pages[oi].name != "OSCILLATOR" {
		return
	}
	k := a.instKind()
	if k < 0 { // CLASSIC: the old SOUND and MODEL knobs
		pages[vi].title = "SOUND"
		pages[vi].p = [3]param{cont("harmonics", "HARMONICS"), cont("timbre", "TIMBRE"), cont("morph", "MORPH")}
		pages[vi].alt = [3]*param{}
		pages[oi].title = "MODEL"
		pages[oi].p = [3]param{pClassicEngine, cont("decay", "LPG DECAY"), cont("lpg_colour", "LPG COLOUR")}
		pages[oi].alt = [3]*param{}
		return
	}
	d := &instDefs[k]
	pages[vi].title = d.name
	pages[vi].p = [3]param{d.v[0], d.v[1], d.v[2]}
	pages[vi].alt = [3]*param{}
	pages[vi].alt[d.vAlt] = &instDefs[k].v[3]
	pages[oi].title = "OSCILLATOR"
	pages[oi].p = [3]param{d.o[0], d.o[1], d.o[2]}
	pages[oi].alt = [3]*param{}
	if d.oAlt >= 0 {
		pages[oi].alt[d.oAlt] = &instDefs[k].o[3]
	}
}

// pClassicEngine: OSCILLATOR on a CLASSIC sound picks any of the 24 models.
var pClassicEngine = param{key: "engine", label: "MODEL", max: 23, steps: 24, show: func(v float64) string { return engineNames[int(v)] }}

func (a *app) pageHint(pg *page) string {
	k := a.instKind()
	switch pg.name {
	case "VOICE":
		if k >= 0 {
			return instDefs[k].vHint
		}
		return "A CLASSIC SOUND  ·  INSTRUMENT PAGE: THE 8 SYNTHS"
	case "OSCILLATOR":
		if k >= 0 {
			return instDefs[k].oHint
		}
		return "K1  ANY OF THE 24 CLASSIC MODELS"
	case "INSTRUMENT":
		return "K1  THE SYNTH  ·  K2  ITS SOUNDS  ·  K3  VOICES"
	case "LFO":
		return "SHIFT + K1  TARGET  ·  " + lfoTargets[int(a.val("lfo_target"))]
	}
	return pageHints[pg.name]
}

// instLoad puts an instrument's factory sound on the current track, keeping
// the track's mixer settings (level, pan, sends, EQ).
func (a *app) instLoad(kind, idx int) {
	if kind < 0 || kind > 7 {
		return
	}
	ps := sound.InstSounds[kind]
	idx = (idx%len(ps) + len(ps)) % len(ps)
	p := sound.Complete(ps[idx])
	for _, k := range instKeep {
		if v, ok := a.preset.P[k]; ok {
			p.P[k] = v
		}
	}
	a.allNotesOff()
	a.load(p)
	a.isound[a.proj.Track] = idx
	a.proj.Tracks[a.proj.Track].Slot = 0
	a.modified = false
	a.say(fmt.Sprintf("T%d  %s  ·  %s", a.proj.Track+1, instDefs[kind].name, p.Name))
	a.log("INSTRUMENT track=%d kind=%s sound=%q", a.proj.Track+1, instDefs[kind].name, p.Name)
}

var instKeep = []string{"level", "pan", "eq_low", "eq_mid", "eq_high", "eq_mid_freq", "eq_low_freq", "eq_high_freq"}

// migrateInstruments (once, 0.9.40): tracks 1-8 of the session become the
// eight instruments, in order. A copy of the session is kept first; the old
// sounds also stay in the Sounds banks (CLASSIC).
func (a *app) migrateInstruments() {
	if a.char["inst_0940"] != 0 {
		return
	}
	a.char["inst_0940"] = 1
	defer a.saveCharacter()
	if b, err := os.ReadFile(a.projectPath()); err == nil {
		keep := filepath.Join(filepath.Dir(a.projectPath()), "before_0.9.40")
		os.MkdirAll(keep, 0755)
		os.WriteFile(filepath.Join(keep, filepath.Base(a.projectPath())), b, 0644)
		a.log("SESSION_KEPT %s", keep)
	}
	for t := 0; t < seq.Synths && t < 8; t++ {
		tr := &a.proj.Tracks[t]
		p := sound.Complete(sound.InstSounds[t][0])
		for _, k := range instKeep {
			if v, ok := tr.Sound.P[k]; ok {
				p.P[k] = v
			}
		}
		p.P["delay_send"] = tr.Sound.P["delay_send"]
		tr.Sound = p
		tr.Slot = 0
	}
	a.dsp.lines(a.proj.Commands())
	a.selectTrack(a.proj.Track)
	a.sq.projDirty = true
	a.log("INSTRUMENTS_MIGRATED tracks=1-8")
}

// ------------------------------------------------------------------ pictures

func (a *app) graphInstrument(c *gfx.Canvas) {
	k := a.instKind()
	name, style := "CLASSIC", "A SOUND FROM BEFORE 0.9.40  ·  "+engineNames[int(a.val("engine"))]
	col := uint32(uDim)
	if k >= 0 {
		name, style, col = instDefs[k].name, instDefs[k].style, instDefs[k].col
	}
	c.Text(gx0+4, gy0+12, name, gfx.Big, uText, gfx.Left|gfx.Mid)
	c.Text(gx0+10+gfx.Big.Width(name), gy0+13, style, gfx.Small, uDim, gfx.Left|gfx.Mid)
	_ = col
	for i, d := range instDefs {
		w := (gx1 - gx0 - 8 - 3*6) / 4
		x := gx0 + 4 + float64(i%4)*(w+6)
		y := gy0 + 32.0 + float64(i/4)*24
		if i == k {
			c.RoundRect(x, y, w, 19, 9.5, d.col, 0.95)
			c.Text(x+w/2, y+9.5, d.name, gfx.Small, uBG, gfx.Center|gfx.Mid)
		} else {
			c.RoundRectLine(x, y, w, 19, 9.5, 1, uFaint, 1)
			c.Circle(x+8, y+9.5, 2.5, d.col, 0.8)
			c.Text(x+w/2+3, y+9.5, d.name, gfx.Small, uDim, gfx.Center|gfx.Mid)
		}
	}
}

func (a *app) graphVoice(c *gfx.Canvas) {
	k := a.instKind()
	if k < 0 {
		a.graphSound(c, tcol(a.proj.Track))
		return
	}
	col := instDefs[k].col
	v := [4]float64{a.val("v1"), a.val("v2"), a.val("v3"), a.val("v4")}
	o := [4]float64{a.val("o1"), a.val("o2"), a.val("o3"), a.val("o4")}
	switch k {
	case 0:
		drawAdditiveLive(c, col, v, o)
	case 1:
		drawSubtractiveLive(c, col, v, o)
	case 2:
		drawBassLive(c, col, v)
	case 3:
		drawNoiseLive(c, col, v, o)
	case 4:
		drawGranularLive(c, col, v)
	case 5:
		drawMonoLive(c, col, v, o)
	case 6:
		drawFMLive(c, col, v)
	case 7:
		drawWavetableLive(c, col, v)
	}
}

func drawAdditiveLive(c *gfx.Canvas, col uint32, v, o [4]float64) {
	np := 4 + int(math.Round(o[0]*12))
	tilt := 2.4 - 2.2*v[0]
	wodd, wev := math.Min(1, 2*(1-v[1])), math.Min(1, 2*v[1])
	for i := 0; i < 16; i++ {
		n := float64(i + 1)
		lv := math.Pow(n, -tilt)
		if i > 0 {
			if i%2 == 1 {
				lv *= wev
			} else {
				lv *= wodd
			}
		}
		lv *= math.Exp(-v[2] * v[2] * 3 * float64(i) / 15)
		h := math.Max(2, 70*lv)
		x := 22 + float64(i)*17.5
		al := 0.25 + 0.65*lv
		if i >= np {
			al, h = 0.08, 2
		}
		c.RoundRect(x, gy1-h, 11, h, 3, col, al)
		if i < np {
			c.RoundRect(x, gy1-h, 11, 3, 1.5, uText, 0.8)
		}
	}
	c.Text(gx1-4, gy0+6, fmt.Sprintf("%d PARTIALS", np), gfx.Small, uDim, gfx.Right|gfx.Mid)
	if v[3] > 0.02 {
		c.Text(gx0+4, gy0+6, "STRETCHED", gfx.Small, uOrange, gfx.Left|gfx.Mid)
	}
}

func drawSubtractiveLive(c *gfx.Canvas, col uint32, v, o [4]float64) {
	for i := 0; i < 40; i++ {
		x := gx0 + 4 + float64(i)*7.2
		h := 46 * math.Pow(float64(i+1), -0.7)
		if int(math.Round(o[0]*3)) == 1 && i%2 == 1 {
			h *= 0.1
		}
		c.Line(x, gy1, x, gy1-h, 2, uText, 0.22)
	}
	var xs, ys []float64
	fc := v[0]
	q := v[1]
	for x := gx0 + 2; x < gx1-2; x++ {
		f := (x - gx0) / (gx1 - gx0)
		d := f - fc
		y := gy0 + 30.0
		if d > 0 {
			y += d * 200
		}
		y -= 34 * q * math.Exp(-d*d/0.0012)
		xs = append(xs, x)
		ys = append(ys, math.Max(gy0+4, math.Min(gy1, y)))
	}
	c.FillUnder(xs, ys, gy1, col, 0.35)
	c.Polyline(xs, ys, 1.8, col, 1)
	if v[2] > 0.02 { // the envelope's reach
		x := gx0 + (gx1-gx0)*math.Min(0.98, fc+v[2]*0.35)
		c.Line(gx0+(gx1-gx0)*fc, gy0+14, x, gy0+14, 1.2, uText, 0.5)
		c.Circle(x, gy0+14, 2.2, uText, 0.8)
	}
	c.Text(gx1-4, gy0+6, "24 DB LOW-PASS", gfx.Small, uDim, gfx.Right|gfx.Mid)
}

func drawBassLive(c *gfx.Canvas, col uint32, v [4]float64) {
	notes := []int{0, 0, 12, -1, 3, 3, 5, -1, 0, 7, 7, 10, -1, 12, 3, 0}
	slide := map[int]bool{1: true, 5: true, 10: true, 14: true}
	acc := map[int]bool{0: true, 4: true, 9: true, 13: true}
	for s, n := range notes {
		x := gx0 + 6 + float64(s)*18
		if n < 0 {
			c.RoundRect(x, gy1-8, 14, 3, 1.5, uFaint, 1)
			continue
		}
		y := gy1 - 8 - float64(n)*5
		al := 0.5
		if acc[s] {
			al = 0.5 + 0.5*v[0]
			c.Glow(x+7, y, 10, col, 0.4*v[0])
		}
		c.RoundRect(x, y-3, 14, 6, 3, col, al)
		if slide[s] && s+1 < len(notes) && notes[s+1] >= 0 {
			y2 := gy1 - 8 - float64(notes[s+1])*5
			c.Line(x+14, y, x+14+4+14*v[1], y2, 1.5, uText, 0.7)
		}
	}
	c.Text(gx0+4, gy0+6, "SLIDE", gfx.Small, uText, gfx.Left|gfx.Mid)
	c.Text(gx0+40, gy0+6, "ACCENT", gfx.Small, col, gfx.Left|gfx.Mid)
}

func drawNoiseLive(c *gfx.Canvas, col uint32, v, o [4]float64) {
	r := rand.New(rand.NewSource(3))
	pos := math.Max(0.02, math.Min(0.98, 0.15+0.75*v[1]))
	q := o[0]
	for x := gx0 + 2; x < gx1-2; x += 2 {
		f := (x - gx0) / (gx1 - gx0)
		band := math.Exp(-(f-pos)*(f-pos)/(0.0005+0.01*(1-q))) * 40 * (0.3 + q)
		tilt := 1 - f*v[0]
		h := 6 + 20*tilt + r.Float64()*10*tilt + band
		c.Line(x, gy1, x, math.Max(gy0+8, gy1-h), 1.6, col, 0.2+0.6*math.Min(1, band/40))
	}
	px := gx0 + pos*(gx1-gx0)
	c.Line(px, gy0+10, px, gy1, 1, uText, 0.5)
	if pos > 0.7 {
		c.Text(px-5, gy0+20, "PITCH", gfx.Small, uText, gfx.Right|gfx.Mid)
	} else {
		c.Text(px+5, gy0+20, "PITCH", gfx.Small, uText, gfx.Left|gfx.Mid)
	}
	names := []string{"WHITE", "PINK", "BROWN"}
	c.Text(gx1-4, gy0+6, names[int(math.Round(v[0]*2))], gfx.Small, uDim, gfx.Right|gfx.Mid)
}

func drawGranularLive(c *gfx.Canvas, col uint32, v [4]float64) {
	r := rand.New(rand.NewSource(7))
	n := 8 + int(v[1]*70)
	size := 4 + v[0]*26
	spread := 4 + v[3]*20
	for i := 0; i < n; i++ {
		x := gx0 + 6 + r.Float64()*(gx1-gx0-12-size)
		y := (gy0+gy1)/2 + 6 + r.NormFloat64()*spread
		y = math.Max(gy0+12, math.Min(gy1-6, y))
		var xs, ys []float64
		for k := 0.0; k <= size; k++ {
			env := math.Sin(math.Pi * k / size)
			xs = append(xs, x+k)
			ys = append(ys, y-env*6*math.Sin(k*1.4))
		}
		c.Polyline(xs, ys, 1, col, 0.3+0.5*r.Float64()*(0.5+v[2]))
	}
	c.Text(gx0+4, gy0+6, fmt.Sprintf("%d GRAINS / S", int(3*math.Pow(50, v[1])+0.5)), gfx.Small, uDim, gfx.Left|gfx.Mid)
}

func drawMonoLive(c *gfx.Canvas, col uint32, v, o [4]float64) {
	shapes := []func(p float64) float64{
		func(p float64) float64 { return 2*p - 1 },
		func(p float64) float64 {
			if p < 0.5 {
				return 1
			}
			return -1
		},
		func(p float64) float64 { return 4*math.Abs(p-0.5) - 1 },
	}
	names := []string{"OSC 1  SAW", "OSC 2  SQUARE", "OSC 3  TRI"}
	mix := []float64{1, 1, 0.3 + 0.7*o[2]}
	for i, f := range shapes {
		y := gy0 + 18 + float64(i)*26
		var xs, ys []float64
		for x := 0.0; x < 110; x++ {
			p := math.Mod(x/36+float64(i)*0.1, 1)
			xs = append(xs, gx0+6+x)
			ys = append(ys, y-8*f(p))
		}
		c.Polyline(xs, ys, 1.4, col, 0.9*mix[i])
		c.Text(gx0+124, y, names[i], gfx.Small, uDim, gfx.Left|gfx.Mid)
		c.Line(gx0+206, y, gx0+234, gy0+44, 1, col, 0.4)
	}
	c.RoundRect(gx0+234, gy0+28, 54, 32, 6, col, 0.6+0.4*v[2])
	c.Text(gx0+261, gy0+44, "LADDER", gfx.Small, uBG, gfx.Center|gfx.Mid)
	if v[1] > 0.02 {
		c.Text(gx0+261, gy0+70, "OSC 3 BENDS 1+2", gfx.Label, uDim, gfx.Center|gfx.Mid)
	}
}

func drawFMLive(c *gfx.Canvas, col uint32, v [4]float64) {
	alg := int(math.Round(v[0] * 7))
	mod := [8][4]int{{-1, 0, 1, 2}, {-1, 0, 0, 2}, {-1, 0, 1, 1}, {-1, -1, 1, 2}, {-1, 0, -1, 2}, {-1, 0, 0, 0}, {-1, -1, -1, 0}, {-1, -1, -1, -1}}[alg]
	car := []int{1, 1, 1, 3, 5, 7, 7, 15}[alg]
	// place: carriers on the bottom row, modulators above what they feed
	var px, py [4]float64
	ncar := 0
	for op := 0; op < 4; op++ {
		if car&(1<<op) != 0 {
			px[op], py[op] = gx0+30+float64(ncar)*62, gy1-26
			ncar++
		}
	}
	for op := 3; op >= 0; op-- { // modulators: one row up per stage, beside their target
		if car&(1<<op) != 0 {
			continue
		}
		t := mod[op]
		depth := 1
		for tt := t; tt >= 0 && car&(1<<tt) == 0; tt = mod[tt] {
			depth++
		}
		px[op] = px[t] + float64(op%2)*34
		py[op] = gy1 - 26 - float64(depth)*26
		if py[op] < gy0+4 {
			py[op] = gy0 + 4
		}
	}
	for op := 0; op < 4; op++ {
		if t := mod[op]; t >= 0 {
			c.Line(px[op]+15, py[op]+22, px[t]+15, py[t], 1.4, uText, 0.6)
		}
	}
	for op := 0; op < 4; op++ {
		carrier := car&(1<<op) != 0
		al := 0.25
		if carrier {
			al = 0.9
		}
		c.RoundRect(px[op], py[op], 30, 22, 5, col, al)
		tc := uint32(uText)
		if carrier {
			tc = uBG
		}
		c.Text(px[op]+15, py[op]+11, fmt.Sprint(op+1), gfx.Value, tc, gfx.Center|gfx.Mid)
	}
	if v[3] > 0.02 {
		c.RoundRectLine(px[3]-4, py[3]-4, 38, 30, 8, 1, uText, 0.25+0.5*v[3])
	}
	c.Text(gx1-4, gy0+6, fmt.Sprintf("ALGORITHM %d / 8", alg+1), gfx.Small, uDim, gfx.Right|gfx.Mid)
	c.Text(gx1-4, gy0+20, "RATIO "+fmRatioNames[int(math.Round(v[1]*7))], gfx.Small, uDim, gfx.Right|gfx.Mid)
}

func drawWavetableLive(c *gfx.Canvas, col uint32, v [4]float64) {
	pos := v[0]
	sel := int(math.Round(pos * 11))
	warp := v[1]
	wk := 0.5 - warp*0.45
	wave := func(p, t float64) float64 {
		if p < wk {
			p = p * 0.5 / wk
		} else {
			p = 0.5 + (p-wk)*0.5/(1-wk)
		}
		ph := p * 2 * math.Pi
		return (1-t)*math.Sin(ph) + t*(math.Sin(ph)+0.5*math.Sin(3*ph)+0.33*math.Sin(5*ph)+0.25*math.Sin(7*ph))
	}
	for f := 11; f >= 0; f-- {
		t := float64(f) / 11
		x0 := gx0 + 26 + float64(f)*8
		y0 := gy1 - 6 - float64(f)*5
		var xs, ys []float64
		for x := 0.0; x <= 170; x++ {
			xs = append(xs, x0+x)
			ys = append(ys, y0-wave(x/170, t)*16)
		}
		al, w := 0.2, 1.0
		if f == sel {
			al, w = 1, 1.8
		}
		c.Polyline(xs, ys, w, col, al)
	}
	fp := pos * 7
	wa := int(math.Min(6, fp))
	c.Text(gx0+4, gy0+6, instWaveNames[wa]+" > "+instWaveNames[wa+1], gfx.Small, uDim, gfx.Left|gfx.Mid)
	c.Text(gx1-4, gy0+6, fmt.Sprintf("POSITION %d", int(pos*99+0.5)), gfx.Small, uText, gfx.Right|gfx.Mid)
}

func (a *app) graphOsc(c *gfx.Canvas) {
	k := a.instKind()
	if k < 0 {
		a.graphModel(c, tcol(a.proj.Track))
		return
	}
	col := instDefs[k].col
	o := [4]float64{a.val("o1"), a.val("o2"), a.val("o3"), a.val("o4")}
	type osc struct {
		f       func(p float64) float64
		rate, a float64
		name    string
	}
	saw := func(p float64) float64 { return 2*p - 1 }
	sq := func(p float64) float64 {
		if p < 0.5 {
			return 1
		}
		return -1
	}
	pulse := func(p float64) float64 {
		if p < 0.25 {
			return 1
		}
		return -1
	}
	tri := func(p float64) float64 { return 4*math.Abs(p-0.5) - 1 }
	sine := func(p float64) float64 { return math.Sin(2 * math.Pi * p) }
	waves := []func(float64) float64{saw, sq, pulse, tri}
	var os []osc
	switch k {
	case 0:
		np := 4 + int(math.Round(o[0]*12))
		add := func(p float64) float64 {
			s := 0.0
			for h := 1; h <= np; h++ {
				s += math.Sin(2*math.Pi*p*float64(h)) / float64(h)
			}
			return s * 0.6
		}
		os = []osc{{add, 1, 1, fmt.Sprintf("%d PARTIALS", np)}, {sine, 0.5, o[2], "SUB"}}
	case 1:
		w := waves[int(math.Round(o[0]*3))]
		os = []osc{{w, 1, 1, "OSC 1"}, {w, 1.0 + o[1]*0.03, o[2], fmt.Sprintf("OSC 2  +%d C", int(o[1]*40+0.5))}}
	case 2:
		w := waves[int(math.Round(o[0]))]
		os = []osc{{w, 1, 1, "OSC"}, {sq, 0.5, o[3], "SUB"}}
	case 3:
		r := rand.New(rand.NewSource(1))
		nz := func(p float64) float64 { return r.Float64()*2 - 1 }
		os = []osc{{nz, 1, 1 - o[0]*0.5, "NOISE"}, {sine, 0.5, o[1], "BODY"}}
	case 4:
		src := []func(float64) float64{sine, tri, saw, func(p float64) float64 { return math.Sin(2*math.Pi*p) + 0.6*math.Sin(6*math.Pi*p) }}
		os = []osc{{src[int(math.Round(o[0]*3))], 1, 1, "GRAIN SOURCE"}}
	case 5:
		oct := []float64{0.25, 0.5, 1, 2}[int(math.Round(o[1]*3))]
		os = []osc{{saw, 1, 1, "OSC 1 SAW"}, {sq, 1 + o[0]*0.03, 0.8, "OSC 2 SQUARE"}, {tri, oct, o[2], "OSC 3 TRI"}}
	case 6:
		os = []osc{{sine, 1, 1, "CARRIER"}, {sine, 2, 0.4 + 0.6*o[1], "MODULATOR"}}
	case 7:
		os = []osc{{saw, 1, 1, "UNISON"}, {saw, 1 + o[0]*0.04, 0.6, "SPREAD"}, {sine, 0.5, o[1], "SUB"}}
	}
	for i, ob := range os {
		var xs, ys []float64
		for x := 0.0; x < gx1-gx0-12; x++ {
			p := math.Mod(x/70*ob.rate+0.1*float64(i), 1)
			xs = append(xs, gx0+6+x)
			ys = append(ys, (gy0+gy1)/2+8-24*ob.f(p)*math.Max(0.08, ob.a))
		}
		al := 1.0
		if i > 0 {
			al = 0.35 + 0.4*ob.a
		}
		c.Polyline(xs, ys, 1.6, col, al)
		c.Text(gx0+4+float64(i)*100, gy0+6, ob.name, gfx.Small, gfx.Mix(uDim, uText, al*0.6), gfx.Left|gfx.Mid)
	}
}

func (a *app) graphLFO(c *gfx.Canvas, col uint32) {
	shape := int(a.val("lfo_shape"))
	depth := a.val("wobble_depth")
	div := divNames[int(a.val("wobble_div"))]
	cycles := map[string]float64{"1/32": 16, "1/16T": 12, "1/16": 8, "1/8T": 6, "1/8": 4, "1/8D": 2.67, "1/4T": 3, "1/4": 2, "1/4D": 1.33, "1/2": 1, "1/1": 0.5}[div]
	if k := a.instKind(); k >= 0 {
		col = instDefs[k].col
	}
	r := rand.New(rand.NewSource(5))
	sh := r.Float64()*2 - 1
	last := -1
	mid := (gy0+gy1)/2 + 4
	var xs, ys []float64
	w := gx1 - gx0 - 70
	for i := 0; i < 140; i++ {
		x := float64(i) / 139
		ph := math.Mod(x*cycles, 1)
		var b float64
		switch shape {
		case 1:
			q := math.Mod(ph+0.25, 1)
			b = 1 - 4*math.Abs(q-0.5)
		case 2:
			q := math.Mod(ph+0.75, 1)
			b = 1 - 2*q
		case 3:
			b = 1
			if ph >= 0.5 {
				b = -1
			}
		case 4:
			if n := int(x * cycles); n != last {
				last, sh = n, r.Float64()*2-1
			}
			b = sh
		default:
			b = math.Cos(2 * math.Pi * ph)
		}
		xs = append(xs, gx0+4+x*w)
		ys = append(ys, mid-(gy1-gy0-22)/2*math.Max(0.04, depth)*b)
	}
	c.FillUnder(xs, ys, gy1, col, 0.2)
	c.Polyline(xs, ys, 1.8, col, 1)
	tgt := lfoTargets[int(a.val("lfo_target"))]
	tw := gfx.Small.Width(tgt) + 14
	c.Line(gx0+4+w, mid, gx1-tw-2, mid, 1.4, col, 1)
	c.RoundRect(gx1-tw, mid-11, tw, 22, 11, col, 0.9)
	c.Text(gx1-tw/2, mid, tgt, gfx.Small, uBG, gfx.Center|gfx.Mid)
	c.Text(gx0+4, gy0+6, lfoShapes[shape]+" · "+div+" · SYNCED", gfx.Small, uDim, gfx.Left|gfx.Mid)
}
