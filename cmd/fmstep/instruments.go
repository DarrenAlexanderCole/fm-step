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
	"strings"
	"time"

	"fmstep/internal/gfx"
	"fmstep/internal/seq"
	"fmstep/internal/sound"
)

// 0.9.41: an instrument's OSCILLATOR page has one layer per oscillator /
// operator / part. The middle screen button steps through them; K1-K3 (and
// one SHIFT knob) shape the layer showing.
type oscLayer struct {
	name string
	p    [3]param
	alt  *param // on SHIFT + K(altK)
	altK int
}

type instDef struct {
	name, style string
	col         uint32
	v           [4]param // VOICE: K1-K3, and v[3] on SHIFT + K(vAlt)
	vAlt        int
	osc         []oscLayer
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

// ---- 0.9.41 smooth oscillator knobs (they match dsp/instruments.h)

var shapeNames = []string{"SINE", "TRI", "SAW", "SQUARE", "PULSE"}

// shapeName: where SHAPE is: a wave's name, or the two it is between.
func shapeName(v float64) string {
	s := math.Max(0, math.Min(1, v)) * 4
	i := int(s)
	if i >= 4 {
		return "PULSE 8%"
	}
	f := s - float64(i)
	switch {
	case i == 3 && f > 0.04:
		return fmt.Sprintf("PULSE %d%%", int(50-42*f+0.5))
	case f < 0.06:
		return shapeNames[i]
	case f > 0.94:
		return shapeNames[i+1]
	}
	return shapeNames[i] + ">" + shapeNames[i+1]
}

// shapeAt: the SHAPE knob's wave at phase ph (0..1), as the engine plays it.
func shapeAt(v, ph float64) float64 {
	ph -= math.Floor(ph)
	sine := func() float64 { return math.Sin(2 * math.Pi * ph) }
	tri := func() float64 { q := math.Mod(ph+0.25, 1); return 1 - 4*math.Abs(q-0.5) }
	saw := func() float64 { return 2*math.Mod(ph+0.5, 1) - 1 }
	pulse := func(pw float64) float64 {
		if ph < pw {
			return 1 - (2*pw - 1)
		}
		return -1 - (2*pw - 1)
	}
	s := math.Max(0, math.Min(1, v)) * 4
	switch {
	case s < 1:
		return sine() + (tri()-sine())*s
	case s < 2:
		return tri() + (saw()-tri())*(s-1)
	case s < 3:
		return saw() + (pulse(0.5)-saw())*(s-2)
	}
	return pulse(0.5 - 0.42*(s-3))
}

func tuneSemis(x, rng float64) float64 {
	st := (x - 0.5) * 2 * rng
	r := math.Round(st)
	f := st - r
	return r + 4*f*f*f
}

func shapeP(key string) param { return param{key: key, label: "SHAPE", max: 1, show: shapeName} }
func tuneP(key string) param {
	return param{key: key, label: "TUNE", max: 1, show: func(v float64) string {
		st := tuneSemis(v, 24)
		if math.Abs(st-math.Round(st)) < 0.02 {
			if math.Round(st) == 0 {
				return "0 ST"
			}
			return fmt.Sprintf("%+d ST", int(math.Round(st)))
		}
		return fmt.Sprintf("%+.2f", st)
	}}
}
func fineP(key string, cents float64) param {
	return param{key: key, label: "FINE", max: 1, show: func(v float64) string { return fmt.Sprintf("%+d C", int(math.Round((v-0.5)*2*cents))) }}
}

func fmRatio(x float64) float64 {
	r := 0.5 * math.Pow(2, math.Max(0, math.Min(1, x))*5)
	h := math.Round(r*2) / 2
	f := (r - h) / 0.5
	return math.Max(0.25, h+0.5*4*f*f*f)
}

func ratioP(key string) param {
	return param{key: key, label: "RATIO", max: 1, show: func(v float64) string {
		r := fmRatio(v)
		if math.Abs(r-math.Round(r*2)/2) < 0.005 {
			return fmt.Sprintf("%g", math.Round(r*2)/2)
		}
		return fmt.Sprintf("%.2f", r)
	}}
}

func opDecayP(key string) param {
	return param{key: key, label: "DECAY", max: 1, show: func(v float64) string {
		if v > 0.97 {
			return "HELD"
		}
		return msParam("", "", 0.03, 3).show(v)
	}}
}

var granWaveNames = []string{"SINE", "TRI", "SAW", "SQUARE", "PULSE", "VOWEL", "ORGAN", "GLASS"}

func granSourceP(key string) param {
	return param{key: key, label: "SHAPE", max: 1, show: func(v float64) string {
		s := math.Max(0, math.Min(1, v)) * 7
		i := min(6, int(s))
		f := s - float64(i)
		switch {
		case f < 0.08:
			return granWaveNames[i]
		case f > 0.92:
			return granWaveNames[i+1]
		}
		return granWaveNames[i] + ">" + granWaveNames[i+1]
	}}
}

func oscs3(names ...string) []oscLayer {
	var ls []oscLayer
	for i, n := range names {
		k := func(j int) string { return sound.LayerKey(i, j) }
		ls = append(ls, oscLayer{n, [3]param{shapeP(k(0)), tuneP(k(1)), cont(k(2), "LEVEL")}, ptr(fineP(k(3), 30)), 2})
	}
	return ls
}

var instDefs = [8]instDef{
	{"ADDITIVE", "SINE PARTIALS · ORGANS, BELLS", 0x7FE0FF,
		[4]param{cont("v1", "BRIGHT"), cont("v2", "ODD/EVEN"), cont("v3", "PARTIAL DECAY"), cont("v4", "STRETCH")}, 2,
		[]oscLayer{
			{"PARTIALS", [3]param{{key: "o1", label: "PARTIALS", max: 1, show: func(v float64) string { return fmt.Sprintf("%.1f", 4+12*v) }}, centsParam("o2", "SPREAD", 12), cont("o3", "SUB")}, nil, 0},
			{"COLOUR", [3]param{cont("x10", "GRIT"), cont("x11", "BREATH"), cont("x12", "SHIMMER")}, nil, 0},
		},
		"SHIFT + K3  STRETCH (BELLS)", "GRIT: RAW AND DRIVEN  ·  BREATH: AIR  ·  SHIMMER: MOVEMENT"},
	{"SUBTRACTIVE", "2 OSC + FILTER · PADS, CHORDS", 0xFFA040,
		[4]param{cont("v1", "CUTOFF"), cont("v2", "RESONANCE"), cont("v3", "FILTER ENV"), cont("v4", "KEY TRACK")}, 2,
		[]oscLayer{
			{"OSC 1", [3]param{shapeP("o1"), tuneP("o2"), cont("o3", "LEVEL")}, ptr(fineP("o4", 50)), 2},
			{"OSC 2", [3]param{shapeP("x10"), tuneP("x11"), cont("x12", "LEVEL")}, ptr(fineP("x13", 50)), 2},
		},
		"SHIFT + K3  KEY TRACK  ·  ENVELOPE: THE AMP DECAY", "SHIFT + K3  FINE TUNE"},
	{"BASS", "MONO · SLIDE + ACCENT", 0xFF3F6A,
		[4]param{cont("v1", "ACCENT"), msParam("v2", "SLIDE", 0.005, 0.405), cont("v3", "SNAP"), cont("v4", "DRIVE")}, 2,
		[]oscLayer{
			{"OSC + FILTER", [3]param{shapeP("o1"), cont("o2", "CUTOFF"), cont("o3", "RESONANCE")}, nil, 0},
			{"SUB", [3]param{cont("x10", "LEVEL"), {key: "x11", label: "SHAPE", max: 1, show: func(v float64) string {
				switch {
				case v < 0.05:
					return "SQUARE"
				case v > 0.95:
					return "SINE"
				}
				return "SQUARE>SINE"
			}}, {key: "x12", label: "OCTAVE", max: 1, show: func(v float64) string {
				switch {
				case v < 0.05:
					return "-1 OCT"
				case v > 0.95:
					return "-2 OCT"
				}
				return fmt.Sprintf("-1 > -2  %d%%", int(v*100+0.5))
			}}}, nil, 0},
		},
		"SHIFT + K3  DRIVE  ·  HARD HITS ACCENT  ·  HELD NOTES SLIDE", "GAIN + COMP (NEXT PAGE) MAKES IT LOUD"},
	{"NOISE", "TUNED NOISE · HATS, SNARES, FIELD", 0xC8C8C0,
		[4]param{cont("v1", "COLOUR"), cont("v2", "PITCH"), cont("v3", "SNAP"), cont("v4", "CRUSH")}, 2,
		[]oscLayer{
			{"BAND", [3]param{cont("o1", "RESONANCE"), cont("o2", "BODY"), cont("o3", "HIGHPASS")}, nil, 0},
			{"TEXTURE", [3]param{cont("x10", "FIELD"), cont("x11", "STATIC"), cont("x12", "DIST")}, nil, 0},
		},
		"SHIFT + K3  CRUSH  ·  THE NOTE MOVES THE PITCH", "FIELD: WIND + RAIN  ·  STATIC: CRACKLE  ·  DIST: FUZZ"},
	{"GRANULAR", "GRAIN CLOUDS · TEXTURES", 0xB07CFF,
		[4]param{msParam("v1", "SIZE", 0.008, 0.32), {key: "v2", label: "DENSITY", max: 1, show: func(v float64) string { return fmt.Sprintf("%d/S", int(3*math.Pow(50, v)+0.5)) }},
			cont("v3", "SPRAY"), {key: "v4", label: "SCATTER", max: 1, show: func(v float64) string { return fmt.Sprintf("%.1f ST", v*12) }}}, 2,
		[]oscLayer{
			{"SOURCE", [3]param{granSourceP("o1"), cont("o2", "OCTAVES"), centsParam("o3", "DETUNE", 25)}, nil, 0},
			{"MOTION", [3]param{cont("x10", "WANDER"), cont("x11", "REVERSE"), {key: "x12", label: "WINDOW", max: 1, show: func(v float64) string {
				switch {
				case v < 0.1:
					return "SOFT"
				case v > 0.9:
					return "HARD"
				}
				return pct(v)
			}}}, nil, 0},
		},
		"SHIFT + K3  PITCH SCATTER", "WANDER: EACH GRAIN ITS OWN WAVE  ·  REVERSE: BACKWARD GRAINS"},
	{"MONO SYNTH", "3 OSC + LADDER · LEADS", 0xD6F55C,
		[4]param{msParam("v1", "GLIDE", 0.002, 1.0), cont("v2", "OSC 3 MOD"), cont("v3", "DRIVE"), stepParam("v4", "LEGATO", 2, []string{"OFF", "ON"})}, 2,
		oscs3("OSC 1", "OSC 2", "OSC 3"),
		"SHIFT + K3  LEGATO  ·  THE FILTER: SUB + FILTER", "SHIFT + K3  FINE  ·  OSC 3 ALSO BENDS 1 + 2 (VOICE K2)"},
	{"FM SYNTH", "4 OPERATORS · KEYS, BELLS, BASS", 0x20E8E0,
		[4]param{stepParam("v1", "ALGORITHM", 8, []string{"1", "2", "3", "4", "5", "6", "7", "8"}), cont("v2", "VEL > BRIGHT"), cont("v3", "INDEX"), cont("v4", "FEEDBACK")}, 2,
		func() []oscLayer {
			var ls []oscLayer
			for i := 0; i < 4; i++ {
				k := func(j int) string { return sound.LayerKey(i, j) }
				ls = append(ls, oscLayer{fmt.Sprintf("OP %d", i+1), [3]param{ratioP(k(0)), cont(k(1), "LEVEL"), opDecayP(k(2))},
					ptr(param{key: k(3), label: "DETUNE", max: 1, show: func(v float64) string { return fmt.Sprintf("%+d C", int(math.Round((v-0.5)*24))) }}), 2})
			}
			return ls
		}(),
		"SHIFT + K3  FEEDBACK (OP 4)", "SHIFT + K3  DETUNE  ·  RATIO RESTS ON THE HALVES"},
	{"WAVETABLE", "SWEEPING WAVES · MODERN", 0xFF3FA4,
		[4]param{cont("v1", "POSITION"), cont("v2", "WARP"), {key: "v3", label: "UNISON", max: 1, show: func(v float64) string {
			n := 1 + 6*v
			if math.Abs(n-math.Round(n)) < 0.05 {
				return fmt.Sprintf("%d", int(math.Round(n)))
			}
			return fmt.Sprintf("%.1f", n)
		}}, cont("v4", "SWEEP")}, 2,
		[]oscLayer{
			{"UNISON", [3]param{centsParam("o1", "SPREAD", 34), cont("o2", "SUB"), cont("o3", "TONE")}, ptr(param{key: "o4", label: "STACK", max: 1, show: func(v float64) string {
				if v < 0.01 {
					return "OFF"
				}
				up := tuneSemis(0.5+v*0.5, 12)
				return fmt.Sprintf("+%.1f ST", up)
			}}), 2},
		},
		"SHIFT + K3  SWEEP (POSITION FOLLOWS EACH NOTE)", "SHIFT + K3  STACK: THE EXTRA VOICES SLIDE UP THROUGH THE INTERVALS"},
}

var instWaveNames = granWaveNames

var (
	pInstr = param{key: "engine", label: "INSTRUMENT", choices: []float64{24, 25, 26, 27, 28, 29, 30, 31},
		show: func(v float64) string { return fmt.Sprint(int(v) - sound.InstBase + 1) }}
	pISound = param{key: "_isound", label: "SOUND", max: 2, steps: 3, show: func(v float64) string { return fmt.Sprint(int(v) + 1) }}
	// 0.9.40 LFO page (was WOBBLE); 0.9.41: SHAPE is smooth
	pLfoShape  = param{key: "lfo_shape", label: "SHAPE", max: 1, show: lfoShapeName}
	pLfoTarget = param{key: "lfo_target", label: "TARGET", max: 4, steps: 5, show: func(v float64) string { return lfoTargets[int(v)] }}
	lfoShapes  = []string{"SINE", "TRI", "SAW", "SQUARE", "S&H"}
	lfoTargets = []string{"CUTOFF", "PITCH", "VOICE K1", "LEVEL", "PAN"}
	// 0.9.41 GAIN + COMP: the start of a track's chain
	pGain = param{key: "gain", label: "GAIN", max: 1, show: func(v float64) string { return fmt.Sprintf("+%.1f DB", 24*v) }}
	pComp = param{key: "comp", label: "COMP", max: 1, show: func(v float64) string {
		if v < 0.001 {
			return "OFF"
		}
		return pct(v)
	}}
	pCompAtk = msParam("comp_attack", "ATTACK", 0.0005, 0.03)
	pCompRel = msParam("comp_release", "RELEASE", 0.03, 0.6)
)

func lfoShapeName(v float64) string {
	s := math.Max(0, math.Min(1, v)) * 4
	i := min(3, int(s))
	f := s - float64(i)
	switch {
	case f < 0.06:
		return lfoShapes[i]
	case f > 0.94:
		return lfoShapes[i+1]
	}
	return lfoShapes[i] + ">" + lfoShapes[i+1]
}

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

// oscSel: the OSCILLATOR layer showing on this track (0.9.41)
func (a *app) oscSel() int {
	k := a.instKind()
	if k < 0 {
		return 0
	}
	n := len(instDefs[k].osc)
	t := a.proj.Track
	if a.oscLayerSel[t] >= n {
		a.oscLayerSel[t] = 0
	}
	return a.oscLayerSel[t]
}

// oscNext: the middle screen button on the OSCILLATOR page. false: the
// instrument has a single layer (the button does its usual thing).
func (a *app) oscNext() bool {
	k := a.instKind()
	if k < 0 || len(instDefs[k].osc) < 2 {
		return false
	}
	t := a.proj.Track
	a.oscLayerSel[t] = (a.oscSel() + 1) % len(instDefs[k].osc)
	a.accum = [3]float64{}
	a.syncPages()
	a.say(fmt.Sprintf("%s  ·  %d / %d", instDefs[k].osc[a.oscLayerSel[t]].name, a.oscLayerSel[t]+1, len(instDefs[k].osc)))
	a.dirty = true
	return true
}

// syncPages points the INSTRUMENT, VOICE and OSCILLATOR pages at the current instrument.
func (a *app) syncPages() {
	if a.preset == nil {
		return
	}
	if li := pageIndex("LFO"); pages[li].name == "LFO" { // 0.9.43: the middle button's filter side
		if a.lfoFilter {
			pages[li].title = "LFO > CUTOFF"
			pages[li].p = [3]param{cont("cutoff", "CUTOFF"), cont("resonance", "RESONANCE"), cont("wobble_depth", "DEPTH")}
		} else {
			pages[li].title = ""
			pages[li].p = [3]param{pLfoShape, pWobDiv, cont("wobble_depth", "DEPTH")}
		}
	}
	vi, oi, ii := pageIndex("VOICE"), pageIndex("OSCILLATOR"), pageIndex("INSTRUMENT")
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
	if pages[ii].name == "INSTRUMENT" {
		n := len(sound.InstSounds[k])
		pages[ii].p[1] = param{key: "_isound", label: "SOUND", max: float64(n - 1), steps: n, show: func(v float64) string { return fmt.Sprint(int(v) + 1) }}
	}
	pages[vi].title = d.name
	pages[vi].p = [3]param{d.v[0], d.v[1], d.v[2]}
	pages[vi].alt = [3]*param{}
	pages[vi].alt[d.vAlt] = &instDefs[k].v[3]
	l := a.oscSel()
	ly := &d.osc[l]
	pages[oi].title = ly.name
	if len(d.osc) == 1 {
		pages[oi].title = "OSCILLATOR"
	}
	pages[oi].p = ly.p
	pages[oi].alt = [3]*param{}
	if ly.alt != nil {
		pages[oi].alt[ly.altK] = ly.alt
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
			if len(instDefs[k].osc) > 1 {
				return "MIDDLE BUTTON  NEXT " + layerWord(k) + "  ·  " + instDefs[k].oHint
			}
			return instDefs[k].oHint
		}
		return "K1  ANY OF THE 24 CLASSIC MODELS"
	case "INSTRUMENT":
		return "K1  THE SYNTH  ·  K2  ITS SOUNDS  ·  K3  VOICES"
	case "LFO":
		return "MIDDLE: CUTOFF  ·  SHIFT + K3  TARGET  ·  " + lfoTargets[int(a.val("lfo_target"))]
	case "GAIN + COMP":
		return "SHIFT + K3  RELEASE  ·  COMP BRINGS ITS OWN MAKE-UP"
	}
	return pageHints[pg.name]
}

func layerWord(k int) string {
	switch k {
	case 6:
		return "OPERATOR"
	case 0, 2, 3, 4:
		return "LAYER"
	}
	return "OSC"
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
	// 0.9.41: the flag was not kept in 0.9.40 (not a character key), so this
	// ran on every start; a session that already has instruments is done.
	for t := 0; t < 8; t++ {
		if sound.IsInst(a.proj.Tracks[t].Sound.P["engine"]) {
			a.saveCharacter()
			return
		}
	}
	defer a.saveCharacter()
	a.keepSession("before_0.9.40")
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

// migrate0941 (once): the session's sounds were already brought to the new
// knobs when it loaded (sound.Complete); the file as 0.9.40 left it is kept.
// The sends go back to dub delay (A) and reverb (B): the RACK no longer picks
// their effects. MASTER LEVEL starts at -6 dB (sampling the MIX was too hot);
// the master comp and limiter stay as they were (off unless switched on).
func init() {
	charDefaults["inst_0940"] = 0 // the migrations' flags, kept in character.json (0.9.41)
	charDefaults["inst_0941"] = 0
	charDefaults["groove_0943"] = 0
}

// migrate0943 (once): SWING and REC QUANT start off (they were 59 % / on).
func (a *app) migrate0943() {
	if a.char["groove_0943"] != 0 {
		return
	}
	a.char["groove_0943"] = 1
	for _, k := range []string{"swing", "rec_quant"} {
		a.proj.G[k] = 0
		a.dsp.set(k, 0)
	}
	a.saveCharacter()
	a.sq.projDirty = true
	a.log("MIGRATED_0943 swing=off rec_quant=off")
}

func (a *app) migrate0941() {
	if a.char["inst_0941"] != 0 {
		return
	}
	a.char["inst_0941"] = 1
	a.keepSession("before_0.9.41")
	for k, v := range map[string]float64{"rack_a": 0, "rack_b": 0.2, "bus_level": 0.6} {
		a.char[k] = v
		a.dsp.set(k, v)
	}
	a.saveCharacter()
	a.sq.projDirty = true
	a.log("MIGRATED_0941 sends=delay,reverb bus_level_db=-6 comp=%v limiter=%v", a.char["mc_on"] > 0.5, a.char["lim_on"] > 0.5)
}

// keepSession: a copy of the session file in user/<name> (once per name).
func (a *app) keepSession(name string) {
	b, err := os.ReadFile(a.projectPath())
	if err != nil {
		return
	}
	keep := filepath.Join(filepath.Dir(a.projectPath()), name)
	if _, err := os.Stat(filepath.Join(keep, filepath.Base(a.projectPath()))); err == nil {
		return
	}
	os.MkdirAll(keep, 0755)
	os.WriteFile(filepath.Join(keep, filepath.Base(a.projectPath())), b, 0644)
	a.log("SESSION_KEPT %s", keep)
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

func (a *app) layerVals() (X [4][4]float64) {
	for l := 0; l < 4; l++ {
		for j := 0; j < 4; j++ {
			X[l][j] = a.val(sound.LayerKey(l, j))
		}
	}
	return
}

func (a *app) graphVoice(c *gfx.Canvas) {
	k := a.instKind()
	if k < 0 {
		a.graphSound(c, tcol(a.proj.Track))
		return
	}
	col := instDefs[k].col
	v := [4]float64{a.val("v1"), a.val("v2"), a.val("v3"), a.val("v4")}
	X := a.layerVals()
	switch k {
	case 0:
		drawAdditiveLive(c, col, v, X)
	case 1:
		drawSubtractiveLive(c, col, v, X)
	case 2:
		drawBassLive(c, col, v)
	case 3:
		drawNoiseLive(c, col, v, X[0], gy0)
	case 4:
		drawGranularLive(c, col, v)
	case 5:
		drawMonoLive(c, col, v, X)
	case 6:
		drawFMLive(c, col, v, X)
	case 7:
		drawWavetableLive(c, col, v, X)
	}
}

func drawAdditiveLive(c *gfx.Canvas, col uint32, v [4]float64, X [4][4]float64) {
	npf := 4 + 12*X[0][0]
	np := int(math.Ceil(npf - 1e-4))
	top := npf - float64(np-1)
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
		if i == np-1 && i > 0 {
			lv *= top
		}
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
	c.Text(gx1-4, gy0+6, fmt.Sprintf("%.1f PARTIALS", npf), gfx.Small, uDim, gfx.Right|gfx.Mid)
	if v[3] > 0.02 {
		c.Text(gx0+4, gy0+6, "STRETCHED", gfx.Small, uOrange, gfx.Left|gfx.Mid)
	}
}

// harmonics: the first n harmonic levels (0..1) of a wave, by a small DFT.
func harmonics(f func(p float64) float64, n int) []float64 {
	const N = 256
	out := make([]float64, n)
	mx := 1e-9
	for h := 1; h <= n; h++ {
		var re, im float64
		for i := 0; i < N; i++ {
			p := float64(i) / N
			x := f(p)
			re += x * math.Cos(2*math.Pi*float64(h)*p)
			im += x * math.Sin(2*math.Pi*float64(h)*p)
		}
		out[h-1] = math.Hypot(re, im)
		mx = math.Max(mx, out[h-1])
	}
	for i := range out {
		out[i] /= mx
	}
	return out
}

func drawSubtractiveLive(c *gfx.Canvas, col uint32, v [4]float64, X [4][4]float64) {
	mix := func(p float64) float64 { return shapeAt(X[0][0], p)*X[0][2] + shapeAt(X[1][0], p)*X[1][2]*0.8 }
	hs := harmonics(mix, 40)
	for i, h := range hs {
		x := gx0 + 4 + float64(i)*7.2
		c.Line(x, gy1, x, gy1-2-44*math.Sqrt(h), 2, uText, 0.22)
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

func drawNoiseLive(c *gfx.Canvas, col uint32, v, o [4]float64, top float64) {
	r := rand.New(rand.NewSource(3))
	pos := math.Max(0.02, math.Min(0.98, 0.15+0.75*v[1]))
	q := o[0]
	for x := gx0 + 2; x < gx1-2; x += 2 {
		f := (x - gx0) / (gx1 - gx0)
		band := math.Exp(-(f-pos)*(f-pos)/(0.0005+0.01*(1-q))) * 40 * (0.3 + q)
		tilt := 1 - f*v[0]
		h := 6 + 20*tilt + r.Float64()*10*tilt + band
		c.Line(x, gy1, x, math.Max(top+8, gy1-h), 1.6, col, 0.2+0.6*math.Min(1, band/40))
	}
	px := gx0 + pos*(gx1-gx0)
	c.Line(px, top+10, px, gy1, 1, uText, 0.5)
	if pos > 0.7 {
		c.Text(px-5, top+20, "PITCH", gfx.Small, uText, gfx.Right|gfx.Mid)
	} else {
		c.Text(px+5, top+20, "PITCH", gfx.Small, uText, gfx.Left|gfx.Mid)
	}
	names := []string{"WHITE", "PINK", "BROWN"}
	c.Text(gx1-4, top+6, names[int(math.Round(v[0]*2))], gfx.Small, uDim, gfx.Right|gfx.Mid)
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

func drawMonoLive(c *gfx.Canvas, col uint32, v [4]float64, X [4][4]float64) {
	for i := 0; i < 3; i++ {
		y := gy0 + 18 + float64(i)*26
		lv := X[i][2]
		var xs, ys []float64
		r := math.Pow(2, tuneSemis(X[i][1], 24)/12)
		for x := 0.0; x < 110; x++ {
			xs = append(xs, gx0+6+x)
			ys = append(ys, y-8*shapeAt(X[i][0], x/36*math.Min(4, r)+float64(i)*0.1))
		}
		c.Polyline(xs, ys, 1.4, col, 0.25+0.75*math.Min(1, lv*1.6))
		c.Text(gx0+124, y, fmt.Sprintf("OSC %d  %s", i+1, shapeName(X[i][0])), gfx.Small, uDim, gfx.Left|gfx.Mid)
		c.Line(gx0+212, y, gx0+234, gy0+44, 1, col, 0.2+0.6*math.Min(1, lv*1.6))
	}
	c.RoundRect(gx0+234, gy0+28, 54, 32, 6, col, 0.6+0.4*v[2])
	c.Text(gx0+261, gy0+44, "LADDER", gfx.Small, uBG, gfx.Center|gfx.Mid)
	if v[1] > 0.02 {
		c.Text(gx0+261, gy0+70, "OSC 3 BENDS 1+2", gfx.Label, uDim, gfx.Center|gfx.Mid)
	}
}

var fmMod = [8][4]int{{-1, 0, 1, 2}, {-1, 0, 0, 2}, {-1, 0, 1, 1}, {-1, -1, 1, 2}, {-1, 0, -1, 2}, {-1, 0, 0, 0}, {-1, -1, -1, 0}, {-1, -1, -1, -1}}
var fmCar = []int{1, 1, 1, 3, 5, 7, 7, 15}

func drawFMLive(c *gfx.Canvas, col uint32, v [4]float64, X [4][4]float64) {
	alg := int(math.Round(v[0] * 7))
	mod := fmMod[alg]
	car := fmCar[alg]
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
			c.Line(px[op]+15, py[op]+22, px[t]+15, py[t], 0.6+1.6*X[op][1], uText, 0.25+0.5*X[op][1])
		}
	}
	for op := 0; op < 4; op++ {
		carrier := car&(1<<op) != 0
		al := 0.15 + 0.2*X[op][1]
		if carrier {
			al = 0.4 + 0.55*X[op][1]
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
	rs := ""
	for op := 0; op < 4; op++ {
		if op > 0 {
			rs += " : "
		}
		rs += ratioP("").show(X[op][0])
	}
	c.Text(gx1-4, gy0+20, "RATIO "+rs, gfx.Small, uDim, gfx.Right|gfx.Mid)
}

func drawWavetableLive(c *gfx.Canvas, col uint32, v [4]float64, X [4][4]float64) {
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
	// the unison voices: a dot each, the one fading in part-lit
	n := 1 + 6*v[2]
	for u := 0; u < 7; u++ {
		al := math.Max(0, math.Min(1, n-float64(u)))
		x := gx1 - 60 + float64(u)*8
		c.Circle(x, gy0+20, 2.6, col, 0.15+0.85*al)
	}
	c.Text(gx1-66, gy0+20, "UNISON "+instDefs[7].v[2].show(v[2]), gfx.Small, uDim, gfx.Right|gfx.Mid)
}

// granWave: the 8 wavetable waves (as the engine builds them), for pictures.
var granTables = func() (t [8][128]float64) {
	for w := 0; w < 8; w++ {
		pk := 1e-9
		for i := 0; i < 128; i++ {
			p := float64(i) / 128
			s := 0.0
			for k := 1; k <= 24; k++ {
				fk := float64(k)
				a := 0.0
				switch w {
				case 0:
					if k == 1 {
						a = 1
					}
				case 1:
					if k&1 == 1 {
						a = 1 / (fk * fk)
						if ((k-1)/2)&1 == 1 {
							a = -a
						}
					}
				case 2:
					a = 1 / fk
				case 3:
					if k&1 == 1 {
						a = 1 / fk
					}
				case 4:
					a = math.Sin(math.Pi*fk*0.25) / fk
				case 5:
					a = math.Exp(-(fk-3)*(fk-3)/2) + 0.7*math.Exp(-(fk-8)*(fk-8)/3) + 0.2/fk
				case 6:
					if k == 1 || k == 2 || k == 3 || k == 4 || k == 6 || k == 8 {
						a = 1 / math.Sqrt(fk)
					}
				case 7:
					if (k-1)%4 == 0 {
						a = 1 / math.Sqrt(fk)
					}
				}
				s += a * math.Sin(2*math.Pi*fk*p)
			}
			t[w][i] = s
			pk = math.Max(pk, math.Abs(s))
		}
		for i := range t[w] {
			t[w][i] /= pk
		}
	}
	return
}()

func granWave(pos, ph float64) float64 {
	s := math.Max(0, math.Min(1, pos)) * 7
	wa := min(6, int(s))
	f := s - float64(wa)
	i := int((ph - math.Floor(ph)) * 128)
	return granTables[wa][i&127]*(1-f) + granTables[wa+1][i&127]*f
}

// graphOsc (0.9.41): the OSCILLATOR page. One tab per layer at the top (the
// middle button steps through them), the layer showing drawn large from its
// own knobs, the others faint behind it.
func (a *app) graphOsc(c *gfx.Canvas) {
	k := a.instKind()
	if k < 0 {
		a.graphModel(c, tcol(a.proj.Track))
		return
	}
	d := &instDefs[k]
	col := d.col
	X := a.layerVals()
	v := [4]float64{a.val("v1"), a.val("v2"), a.val("v3"), a.val("v4")}
	sel := a.oscSel()
	n := len(d.osc)
	if n > 1 {
		w := math.Min(70, (gx1-gx0-8)/float64(n))
		for i, ly := range d.osc {
			x := gx0 + 4 + float64(i)*(w+2)
			if i == sel {
				c.RoundRect(x, gy0, w, 13, 6.5, col, 0.95)
				c.Text(x+w/2, gy0+6.5, ly.name, gfx.Small, uBG, gfx.Center|gfx.Mid)
			} else {
				c.RoundRectLine(x, gy0, w, 13, 6.5, 1, uFaint, 1)
				c.Text(x+w/2, gy0+6.5, ly.name, gfx.Small, uDim, gfx.Center|gfx.Mid)
			}
		}
	}
	top, bot := gy0+18, gy1-2
	mid := (top + bot) / 2
	amp := (bot - top) / 2
	L := X[sel]
	wave := func(f func(p float64) float64, cycles, a, w float64, cc uint32, al float64) {
		var xs, ys []float64
		W := gx1 - gx0 - 8
		for x := 0.0; x <= W; x++ {
			xs = append(xs, gx0+4+x)
			ys = append(ys, mid-amp*a*f(x/W*cycles))
		}
		c.Polyline(xs, ys, w, cc, al)
	}
	info := func(s string) {
		y := gy0 + 6
		if n > 1 {
			y = gy0 + 22
		}
		c.Text(gx1-4, y, s, gfx.Small, uDim, gfx.Right|gfx.Mid)
	}
	_ = v
	switch k {
	case 1, 5: // SUBTRACTIVE / MONO: shapeable oscillators
		for i := 0; i < n; i++ {
			if i == sel {
				continue
			}
			r := math.Pow(2, tuneSemis(X[i][1], 24)/12)
			wave(func(p float64) float64 { return shapeAt(X[i][0], p) }, 2*math.Min(6, r), 0.85*math.Max(0.1, X[i][2]), 1, col, 0.22)
		}
		r := math.Pow(2, tuneSemis(L[1], 24)/12)
		wave(func(p float64) float64 { return shapeAt(L[0], p) }, 2*math.Min(6, r), 0.92*math.Max(0.06, L[2]), 2, col, 1)
		info(shapeName(L[0]) + "  ·  " + tuneP("").show(L[1]))
	case 2:
		main := func(p float64) float64 { return shapeAt(X[0][0], p) }
		subw := func(p float64) float64 {
			a := map[bool]float64{true: 1, false: -1}[math.Mod(p/2, 1) < 0.5]
			b := map[bool]float64{true: 1, false: -1}[math.Mod(p/4, 1) < 0.5]
			a += (math.Sin(2*math.Pi*p/2) - a) * X[1][1]
			b += (math.Sin(2*math.Pi*p/4) - b) * X[1][1]
			return a + (b-a)*X[1][2]
		}
		if sel == 0 {
			wave(subw, 4, 0.7*math.Max(0.08, X[1][0]), 1, col, 0.25)
			wave(main, 4, 0.9, 2, col, 1)
			// where the filter sits, and its peak
			fx := gx0 + 4 + (gx1-gx0-8)*X[0][1]
			c.Line(fx, top+4, fx, bot, 1, uText, 0.35)
			c.Circle(fx, top+4, 2+5*X[0][2], uText, 0.25+0.5*X[0][2])
			info(shapeName(X[0][0]) + "  ·  CUTOFF " + pct(X[0][1]))
		} else {
			wave(main, 4, 0.5, 1, col, 0.22)
			wave(subw, 4, 0.9*math.Max(0.06, X[1][0]), 2, col, 1)
			info(instDefs[2].osc[1].p[2].show(X[1][2]))
		}
	case 0:
		if sel == 0 {
			npf := 4 + 12*X[0][0]
			np := int(math.Ceil(npf - 1e-4))
			add := func(p float64) float64 {
				s := 0.0
				for h := 1; h <= np; h++ {
					a := 1 / float64(h)
					if h == np && h > 1 {
						a *= npf - float64(np-1)
					}
					s += math.Sin(2*math.Pi*p*float64(h)) * a
				}
				return s*0.55 + X[0][2]*0.4*math.Sin(math.Pi*p)
			}
			wave(add, 2, 0.95, 2, col, 1)
			info(fmt.Sprintf("%.1f PARTIALS", npf))
		} else {
			grit, br, sh := X[1][0], X[1][1], X[1][2]
			gd := 1 + grit*grit*14
			r := rand.New(rand.NewSource(11))
			f := func(p float64) float64 {
				s := (math.Sin(2*math.Pi*p) + 0.4*math.Sin(4*math.Pi*p) + 0.2*math.Sin(6*math.Pi*p)) * 0.6
				g := (math.Tanh(s*gd+0.35*grit) - math.Tanh(0.35*grit)) / math.Tanh(gd*0.8+0.35*grit) * 0.8
				s += (g - s) * math.Min(1, grit*1.6)
				return s + br*0.25*(r.Float64()*2-1)
			}
			wave(f, 2, 0.95, 1.8, col, 1)
			for i := 0; i < 12; i++ { // shimmer: the partials' flicker
				x := gx0 + 8 + float64(i)*10
				h := 6 + 10*(1-sh*0.85*(0.5+0.5*math.Sin(float64(time.Now().UnixMilli())/1000*(0.6+0.47*float64(i))*2*math.Pi)))
				c.RoundRect(x, bot-h, 6, h, 2, col, 0.2+0.3*sh)
			}
			if sh > 0.01 {
				a.animate(time.Now().Add(80 * time.Millisecond))
			}
			info(fmt.Sprintf("GRIT %s  ·  BREATH %s", pct(grit), pct(br)))
		}
	case 3:
		if sel == 0 {
			drawNoiseLive(c, col, v, X[0], top)
		} else {
			field, st, dist := X[1][0], X[1][1], X[1][2]
			r := rand.New(rand.NewSource(int64(time.Now().UnixMilli() / 120)))
			W := gx1 - gx0 - 8
			var xs, ys []float64
			dg := 1 + dist*dist*40
			for x := 0.0; x <= W; x++ {
				p := x / W
				gust := 1 - field*0.75*(0.5+0.5*math.Sin(2*math.Pi*p*1.3)*math.Sin(2*math.Pi*p*2.9+1))
				s := (r.Float64()*2 - 1) * 0.55 * gust
				if st > 0 && r.Float64() < st*st*0.08 {
					s += (r.Float64()*2 - 1) * (1 + st)
				}
				if dist > 0 {
					d := math.Tanh(s*dg) * (0.55 + 0.45/math.Sqrt(dg))
					s += (d - s) * math.Min(1, dist*3)
				}
				xs = append(xs, gx0+4+x)
				ys = append(ys, mid-amp*0.9*math.Max(-1, math.Min(1, s)))
			}
			c.Polyline(xs, ys, 1, col, 0.9)
			if field > 0.01 { // the gusts' outline
				var gxs, gys []float64
				for x := 0.0; x <= W; x += 3 {
					p := x / W
					g := 1 - field*0.75*(0.5+0.5*math.Sin(2*math.Pi*p*1.3)*math.Sin(2*math.Pi*p*2.9+1))
					gxs = append(gxs, gx0+4+x)
					gys = append(gys, mid-amp*0.55*g-3)
				}
				c.Polyline(gxs, gys, 1.2, uText, 0.45)
			}
			a.animate(time.Now().Add(120 * time.Millisecond))
			names := []string{}
			for i, nm := range []string{"FIELD", "STATIC", "DIST"} {
				if X[1][i] > 0.02 {
					names = append(names, nm)
				}
			}
			if len(names) == 0 {
				names = []string{"CLEAN"}
			}
			info(strings.Join(names, " + "))
		}
	case 4:
		if sel == 0 {
			wave(func(p float64) float64 { return granWave(X[0][0], p) }, 2, 0.9, 2, col, 1)
			if X[0][1] > 0.02 {
				wave(func(p float64) float64 { return granWave(X[0][0], p) }, 4, 0.5*X[0][1], 1, col, 0.35)
			}
			info(granSourceP("").show(X[0][0]))
		} else {
			r := rand.New(rand.NewSource(9))
			for g := 0; g < 9; g++ {
				x0 := gx0 + 8 + float64(g)*31
				w := 26.0
				pos := X[0][0] + (r.Float64()*2-1)*X[1][0]*0.5
				rev := r.Float64() < X[1][1]
				var xs, ys []float64
				for x := 0.0; x <= w; x++ {
					t := x / w
					win := math.Pow(math.Sin(math.Pi*t), 2)
					hard := math.Min(1, math.Min(t, 1-t)*40)
					win += (hard - win) * X[1][2]
					if rev {
						win *= 0.3 + 0.7*t
					}
					xs = append(xs, x0+x)
					ys = append(ys, mid-amp*0.85*win*granWave(pos, t*3))
				}
				c.Polyline(xs, ys, 1.3, col, 0.5+0.5*map[bool]float64{true: 1, false: 0.4}[rev])
				if rev {
					c.Text(x0+w/2, bot-3, "<", gfx.Small, uText, gfx.Center|gfx.Mid)
				}
			}
			info(fmt.Sprintf("WANDER %s  ·  REVERSE %s", pct(X[1][0]), pct(X[1][1])))
		}
	case 6:
		car := fmCar[int(math.Round(v[0]*7))]
		for i := 0; i < 4; i++ {
			if i == sel {
				continue
			}
			wave(func(p float64) float64 { return math.Sin(2 * math.Pi * p) }, 2*math.Min(8, fmRatio(X[i][0])), 0.8*math.Max(0.05, X[i][1]), 1, col, 0.15)
		}
		wave(func(p float64) float64 { return math.Sin(2 * math.Pi * p) }, 2*math.Min(12, fmRatio(L[0])), 0.92*math.Max(0.05, L[1]), 2, col, 1)
		// its envelope over ~3 s
		var xs, ys []float64
		W := gx1 - gx0 - 8
		dec := 0.03 * math.Pow(100, L[2])
		for x := 0.0; x <= W; x += 2 {
			e := 1.0
			if L[2] <= 0.97 {
				e = math.Exp(-(x / W * 3) / dec)
			}
			xs = append(xs, gx0+4+x)
			ys = append(ys, bot-(bot-top)*e*math.Max(0.05, L[1]))
		}
		c.Polyline(xs, ys, 1.2, uText, 0.55)
		role := "MODULATOR"
		if car&(1<<sel) != 0 {
			role = "CARRIER (HEARD)"
		}
		info("RATIO " + ratioP("").show(L[0]) + "  ·  " + role)
	case 7:
		cnt := 1 + 6*v[2]
		offs := []float64{0, 1, -1, 0.5, -0.5, 0.75, -0.75}
		for u := 6; u >= 0; u-- {
			al := math.Max(0, math.Min(1, cnt-float64(u)))
			if al <= 0 {
				continue
			}
			r := 1 + offs[u]*(4+X[0][0]*30)/1200*8 // the spread, exaggerated so it shows
			if u > 0 && X[0][3] > 0.01 {
				q := 0.2917
				if u&1 == 1 {
					q = 0.5
				}
				r *= math.Pow(2, tuneSemis(0.5+X[0][3]*q, 12)/12)
			}
			w := 1.0
			if u == 0 {
				w = 2
			}
			wave(func(p float64) float64 { return granWave(v[0], p) }, 2*r, 0.85, w, col, 0.25+0.75*al*map[bool]float64{true: 1, false: 0.5}[u == 0])
		}
		if X[0][1] > 0.02 {
			wave(func(p float64) float64 { return math.Sin(math.Pi * p) }, 2, 0.5*X[0][1], 1, uText, 0.4)
		}
		info(fmt.Sprintf("%s VOICES  ·  SPREAD %s", instDefs[7].v[2].show(v[2]), centsParam("", "", 34).show(X[0][0])))
	}
}

func (a *app) graphLFO(c *gfx.Canvas, col uint32) {
	shape := math.Max(0, math.Min(1, a.val("lfo_shape"))) * 4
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
	s0 := min(3, int(shape))
	sx := shape - float64(s0)
	for i := 0; i < 140; i++ {
		x := float64(i) / 139
		ph := math.Mod(x*cycles, 1)
		if nn := int(x * cycles); nn != last {
			last, sh = nn, r.Float64()*2-1
		}
		at := func(k int) float64 {
			switch k {
			case 1:
				q := math.Mod(ph+0.25, 1)
				return 1 - 4*math.Abs(q-0.5)
			case 2:
				q := math.Mod(ph+0.75, 1)
				return 1 - 2*q
			case 3:
				if ph >= 0.5 {
					return -1
				}
				return 1
			case 4:
				return sh
			}
			return math.Cos(2 * math.Pi * ph)
		}
		b := at(s0)
		if sx > 1e-4 {
			b += (at(s0+1) - b) * sx
		}
		xs = append(xs, gx0+4+x*w)
		ys = append(ys, mid-(gy1-gy0-22)/2*math.Max(0.04, depth)*b)
	}
	if a.lfoFilter { // 0.9.43: the cutoff it moves around, and how far
		cut := a.val("cutoff")
		cy := gy1 - 4 - (gy1-gy0-18)*cut
		span := (gy1 - gy0 - 22) / 2 * depth
		for i := range ys {
			ys[i] = math.Max(gy0+14, math.Min(gy1-2, cy-(mid-ys[i])/math.Max(1e-6, (gy1-gy0-22)/2*math.Max(0.04, depth))*span))
		}
		c.Line(gx0+4, cy, gx0+4+w, cy, 1, uText, 0.45)
		c.Text(gx0+8, gy1-8, fmt.Sprintf("CUTOFF %s  ·  RES %s", pct(cut), pct(a.val("resonance"))), gfx.Label, uDim, gfx.Left|gfx.Mid)
		if a.val("resonance") > 0.02 {
			c.Circle(gx0+4+w, cy, 2+5*a.val("resonance"), col, 0.3+0.6*a.val("resonance"))
		}
	}
	c.FillUnder(xs, ys, gy1, col, 0.2)
	c.Polyline(xs, ys, 1.8, col, 1)
	tgt := lfoTargets[int(a.val("lfo_target"))]
	tw := gfx.Small.Width(tgt) + 14
	c.Line(gx0+4+w, mid, gx1-tw-2, mid, 1.4, col, 1)
	c.RoundRect(gx1-tw, mid-11, tw, 22, 11, col, 0.9)
	c.Text(gx1-tw/2, mid, tgt, gfx.Small, uBG, gfx.Center|gfx.Mid)
	c.Text(gx0+4, gy0+6, lfoShapeName(a.val("lfo_shape"))+" · "+div+" · SYNCED", gfx.Small, uDim, gfx.Left|gfx.Mid)
}

// graphGainComp (0.9.41): what goes in against what comes out: the gain
// lifts the line, the compressor bends it over its threshold, the ceiling
// rounds it at the top.
func (a *app) graphGainComp(c *gfx.Canvas, col uint32) {
	if k := a.instKind(); k >= 0 {
		col = instDefs[k].col
	}
	gain, comp := a.val("gain"), a.val("comp")
	x0, x1, y0, y1 := gx0+30, gx0+150, gy0+4, gy1-4
	c.RoundRectLine(x0, y0, x1-x0, y1-y0, 4, 1, uFaint, 1)
	c.Line(x0, y1, x1, y0, 0.8, uFaint, 1) // unity
	var xs, ys []float64
	thr := -6 - 24*comp
	ratio := 1.5 + 8.5*comp
	for i := 0; i <= 60; i++ {
		in := -36 + 36*float64(i)/60 // dB
		g := in + 24*gain
		if comp > 0.001 {
			over := math.Max(0, g-thr)
			g = g - over*(1-1/ratio) + (-thr)*(1-1/ratio)
		}
		lin := math.Pow(10, g/20)
		if lin > 0.7 {
			lin = 0.7 + 0.3*math.Tanh((lin-0.7)/0.3)
		}
		out := 20 * math.Log10(math.Max(1e-4, lin))
		xs = append(xs, x0+(x1-x0)*float64(i)/60)
		ys = append(ys, y1-(y1-y0)*math.Max(0, math.Min(1, (out+36)/36)))
	}
	c.FillUnder(xs, ys, y1, col, 0.2)
	c.Polyline(xs, ys, 2, col, 1)
	if comp > 0.001 {
		tx := x0 + (x1-x0)*math.Max(0, math.Min(1, (thr-24*gain+36)/36))
		c.Line(tx, y0+2, tx, y1, 1, uText, 0.35)
		c.Text(tx, y1-6, "THRESH", gfx.Label, uDim, gfx.Center|gfx.Mid)
	}
	c.Text(x0-4, y0+6, "OUT", gfx.Label, uFaint, gfx.Right|gfx.Mid)
	c.Text(x1, y1+8, "IN", gfx.Label, uFaint, gfx.Right|gfx.Mid)
	// a bar per stage: how much each adds
	lab := func(y float64, name, val string, n float64) {
		c.Text(x1+18, y, name, gfx.Small, uDim, gfx.Left|gfx.Mid)
		c.RoundRect(x1+70, y-3, 60, 6, 3, uPanel2, 1)
		c.RoundRect(x1+70, y-3, math.Max(6, 60*n), 6, 3, col, 0.3+0.7*n)
		c.Text(gx1-4, y, val, gfx.Small, uText, gfx.Right|gfx.Mid)
	}
	lab(gy0+14, "GAIN", pGain.show(gain), gain)
	lab(gy0+34, "COMP", pComp.show(comp), comp)
	lab(gy0+54, "ATTACK", pCompAtk.show(a.val("comp_attack")), a.val("comp_attack"))
	lab(gy0+74, "RELEASE", pCompRel.show(a.val("comp_release")), a.val("comp_release"))
}
