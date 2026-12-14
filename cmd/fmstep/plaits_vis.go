package main

// 0.19.1 PLAITS pictures. Every Plaits model has the same three knobs, but each
// model gives them its own job, so every PLAITS picture shares one frame:
//
//   - the top line: the model's name and what it is, and on the right a map of
//     the 24 models (three banks of 8, as on the module) with this one lit;
//   - the bottom line: over each knob, what that knob does on this model, in
//     words and with its value (the knob being turned lights up);
//   - in between, the model's own picture, its parts tagged H, T and M in the
//     knob colours where those knobs move them.
//
// A model without a picture of its own yet keeps the old dot field.

import (
	"fmt"
	"math"
	"time"

	"fmstep/internal/gfx"
)

// plV: what a PLAITS picture draws from
type plV struct {
	eng      int
	H, T, M  float64 // HARMONICS, TIMBRE, MORPH, 0..1
	col      uint32
	live, t  float64 // the track's level (0 when quiet) and the clock
	dt       float64 // seconds since the last frame, only while the track sounds
	turnK    int     // the knob being turned (-1: none) and how much it shows
	turnE    float64
	top, bot float64 // the picture's own band, between the frame's two lines
}

// hi: how lit knob k's parts are, 0..1 (1 while it turns)
func (p *plV) hi(k int) float64 {
	if p.turnK == k {
		return p.turnE
	}
	return 0
}

// plModel: a model's tagline, its legends and its picture
type plModel struct {
	tag  string
	leg  func(H, T, M float64) [3]string
	draw func(c *gfx.Canvas, p *plV)
}

var plModels = map[int]*plModel{}

var plLastT float64

// the knobs' centres along the screen, so each legend sits over its knob
var plKnobX = [3]float64{62, 160, 258}

func (a *app) graphPlaits(c *gfx.Canvas, col uint32) {
	eng := int(a.val("engine"))
	p := &plV{eng: eng, H: a.val("harmonics"), T: a.val("timbre"), M: a.val("morph"), col: col}
	p.live = a.voiceLevel()
	if p.live < 0.01 {
		p.live = 0
	}
	p.t = time.Since(liveT0).Seconds()
	if p.live > 0 {
		p.dt = math.Max(0, math.Min(0.2, p.t-plLastT))
		a.animate(time.Now().Add(120 * time.Millisecond))
	}
	plLastT = p.t
	p.turnK, p.turnE = a.turning()
	p.top, p.bot = gy0+15, gy1-13
	m := plModels[eng]

	// top line: the name, what it is; the 24-model map on the right
	x := gx0 + 4 + c.Text(gx0+4, gy0+5, engineNames[eng], gfx.Small, col, gfx.Left|gfx.Mid)
	if m != nil && m.tag != "" {
		c.Text(x+6, gy0+5, m.tag, gfx.Small, uDim, gfx.Left|gfx.Mid)
	}
	mx0 := gx1 - 4 - 7*5.0
	for i := 0; i < 24; i++ {
		dx, dy := mx0+float64(i%8)*5, gy0+1.5+float64(i/8)*3.5
		if i == eng {
			c.Glow(dx, dy, 4, col, 0.6)
			c.Circle(dx, dy, 1.5, col, 1)
		} else {
			c.Circle(dx, dy, 1, uFaint, 1)
		}
	}

	// the picture
	if m != nil && m.draw != nil {
		m.draw(c, p)
	} else {
		plDotField(c, p)
	}

	// bottom line: what each knob does here
	var leg [3]string
	if m != nil && m.leg != nil {
		leg = m.leg(p.H, p.T, p.M)
	} else {
		leg = [3]string{fmt.Sprintf("HARMONICS %d", plPct(p.H)), fmt.Sprintf("TIMBRE %d", plPct(p.T)), fmt.Sprintf("MORPH %d", plPct(p.M))}
	}
	y := gy1 - 4
	for k := 0; k < 3; k++ {
		e := p.hi(k)
		w := gfx.Small.Width(leg[k])
		lx := math.Max(gx0+10, math.Min(gx1-4-w, plKnobX[k]-w/2+4))
		if e > 0 {
			c.Glow(lx-6, y, 6, knobCols[k], 0.6*e)
		}
		c.Circle(lx-6, y, 2, knobCols[k], 0.75+0.25*e)
		c.Text(lx, y, leg[k], gfx.Small, gfx.Mix(uDim, uText, e), gfx.Left|gfx.Mid)
	}
}

func plPct(v float64) int { return int(math.Round(v * 99)) }

// plTag: a small H / T / M tag in knob k's colour, marking what that knob moves
func plTag(c *gfx.Canvas, p *plV, x, y float64, k int) {
	e := p.hi(k)
	if e > 0 {
		c.Glow(x, y, 7, knobCols[k], 0.5*e)
	}
	c.Circle(x, y, 4, uBG, 0.85)
	c.Ring(x, y, 4, 1, knobCols[k], 0.6+0.4*e)
	c.Text(x+0.5, y, string("HTM"[k]), gfx.Small, gfx.Mix(knobCols[k], uText, e), gfx.Center|gfx.Mid)
}

// plDotField: the old SOUND picture, in the frame's band (models still to come)
func plDotField(c *gfx.Canvas, p *plV) {
	x0, x1, y0, y1 := gx0+10, gx1-10, p.top+2, p.bot-2
	px := x0 + p.T*(x1-x0)
	py := y1 - p.M*(y1-y0)
	for j := 0; j < 5; j++ {
		for i := 0; i < 24; i++ {
			x := x0 + float64(i)*(x1-x0)/23
			y := y1 - float64(j)*(y1-y0)/4
			d := math.Hypot((x-px)/(x1-x0), (y-py)/(y1-y0)*1.6)
			k := math.Exp(-d * d / (0.01 + 0.06*p.H))
			c.Circle(x, y, 1.2+3*k, gfx.Mix(uFaint, p.col, k), 1)
		}
	}
	c.Circle(px, py, 3, uText, 1)
}

// plWave: f over one or more cycles as a polyline across x0..x1, centred on mid
func plWave(c *gfx.Canvas, f func(ph float64) float64, x0, x1, mid, amp, cycles, phase float64, n int, w float64, col uint32, al float64) ([]float64, []float64) {
	xs, ys := make([]float64, n+1), make([]float64, n+1)
	for i := 0; i <= n; i++ {
		u := float64(i) / float64(n)
		ph := u*cycles + phase
		ph -= math.Floor(ph)
		xs[i] = x0 + u*(x1-x0)
		ys[i] = mid - amp*math.Max(-1.2, math.Min(1.2, f(ph)))
	}
	c.Polyline(xs, ys, w, col, al)
	return xs, ys
}

func fr(x float64) float64 { return x - math.Floor(x) }

func clampf(x, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, x)) }

// the legends of the models still to get a picture: what each knob does there
func init() {
	plain := func(tag, h, t, m string) *plModel {
		return &plModel{tag: tag, leg: func(H, T, M float64) [3]string {
			return [3]string{fmt.Sprintf("%s %d", h, plPct(H)), fmt.Sprintf("%s %d", t, plPct(T)), fmt.Sprintf("%s %d", m, plPct(M))}
		}}
	}
	plModels[1] = plain("CASIO-STYLE PHASE DISTORTION", "DIST FREQ", "AMOUNT", "ASYMMETRY")
	for i, b := range []string{"A", "B", "C"} {
		e := 2 + i
		plModels[e] = &plModel{tag: "DX7 BANK " + b + " · 32 PATCHES", leg: func(H, T, M float64) [3]string {
			return [3]string{harmonicsName(e, H), fmt.Sprintf("MOD LEVEL %d", plPct(T)), fmt.Sprintf("ENV STRETCH %d", plPct(M))}
		}}
	}
	plModels[5] = &plModel{tag: "A PATH ACROSS A TERRAIN", leg: func(H, T, M float64) [3]string {
		return [3]string{fmt.Sprintf("TERRAIN %d / 8", 1+int(math.Min(H*1.05, 1)*7.999)), fmt.Sprintf("RADIUS %d", plPct(T)), fmt.Sprintf("OFFSET %+d", plPct(1.9*M-1))}
	}}
	plModels[6] = &plModel{tag: "STRING MACHINE + CHORUS", leg: func(H, T, M float64) [3]string {
		return [3]string{plChord(H), fmt.Sprintf("CHORUS + FILTER %d", plPct(T)), fmt.Sprintf("REGISTER %d", plPct(M))}
	}}
	plModels[7] = &plModel{tag: "8-BIT ARPEGGIATED CHORDS", leg: func(H, T, M float64) [3]string {
		return [3]string{plChord(H), fmt.Sprintf("ARPEGGIO %d", plPct(T)), fmt.Sprintf("PULSE WIDTH %d", plPct(M))}
	}}
	plModels[11] = plain("FORMANTS FROM GRAINS", "FORMANT RATIO", "FORMANT", "WIDTH")
	plModels[12] = plain("24 SINE HARMONICS", "BUMPS", "PEAK", "BUMP SHAPE")
	plModels[15] = &plModel{tag: "VOWELS, SAM AND WORDS", leg: func(H, T, M float64) [3]string {
		return [3]string{[]string{"FORMANT VOWELS", "SAM VOICE", "LPC VOWELS", "WORD BANKS"}[min(3, int(H*4))], fmt.Sprintf("SPECIES %+d", plPct(2*T-1)), fmt.Sprintf("PHONEME %d", plPct(M))}
	}}
	plModels[16] = plain("8 SAWTOOTHS IN A SWARM", "SPREAD", "DENSITY", "GRAIN")
	plModels[18] = plain("DUST THROUGH RESONATORS", "RANDOM", "DENSITY", "REVERB > RESO")
	plModels[19] = plain("A PLUCKED, STIFF STRING", "INHARMONIC", "BRIGHTNESS", "DECAY")
	plModels[21] = plain("ANALOG KICK", "PUNCH + DRIVE", "BRIGHTNESS", "DECAY")
	plModels[22] = plain("ANALOG SNARE", "NOISE", "DRUM MODES", "DECAY")
	plModels[23] = plain("METAL + NOISE HAT", "METAL > NOISE", "HIGH PASS", "DECAY")
}

// plChord: the chord HARMONICS picks (Plaits' chord bank)
func plChord(H float64) string { return chordNames[plChordIdx(H)] }

func plChordIdx(H float64) int { return min(10, int(H*11)) }
