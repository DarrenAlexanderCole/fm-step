package main

// Design round: the eight instruments (after the 0.9.39 test).
// Tracks 1-8 become eight real synths, each with its own engine and its own
// VOICE page; MODEL is replaced by INSTRUMENT, and OSCILLATOR and LFO pages.
// FMSTEP_MOCK=dir go test ./cmd/fmstep -run TestMockInstruments

import (
	"fmt"
	"math"
	"math/rand"
	"path/filepath"
	"testing"
	"time"

	"fmstep/internal/gfx"
)

type mockInst struct {
	name, style string
	col         uint32
	knobs       [3]string
	vals        [3]float64
	shift       string
	draw        func(c *gfx.Canvas, col uint32)
}

var instMock = []mockInst{
	{"ADDITIVE", "SINE PARTIALS · ORGANS, BELLS", 0x7FE0FF,
		[3]string{"BRIGHT", "ODD/EVEN", "PARTIAL DECAY"}, [3]float64{0.62, 0.35, 0.45}, "SHIFT+K1 STRETCH", drawAdditive},
	{"SUBTRACTIVE", "2 OSC + FILTER · PADS, CHORDS", 0xFFA040,
		[3]string{"CUTOFF", "RESONANCE", "FILTER ENV"}, [3]float64{0.48, 0.55, 0.7}, "SHIFT+K3 KEY TRACK", drawSubtractive},
	{"BASS", "MONO · SLIDE + ACCENT", 0xFF3F6A,
		[3]string{"ACCENT", "SLIDE", "SNAP"}, [3]float64{0.7, 0.4, 0.62}, "SHIFT+K3 DRIVE", drawBass},
	{"NOISE", "TUNED NOISE · HATS, SNARES, WIND", 0xC8C8C0,
		[3]string{"COLOUR", "PITCH", "SNAP"}, [3]float64{0.55, 0.38, 0.8}, "SHIFT+K1 CRUSH", drawNoise},
	{"GRANULAR", "GRAIN CLOUDS · TEXTURES", 0xB07CFF,
		[3]string{"SIZE", "DENSITY", "SPRAY"}, [3]float64{0.42, 0.66, 0.5}, "SHIFT+K3 PITCH SCATTER", drawGranular},
	{"MONO SYNTH", "3 OSC + LADDER · LEADS", 0xD6F55C,
		[3]string{"GLIDE", "OSC 3 MOD", "DRIVE"}, [3]float64{0.35, 0.5, 0.4}, "SHIFT+K1 LEGATO", drawMono},
	{"FM SYNTH", "4 OPERATORS · KEYS, BELLS, BASS", 0x20E8E0,
		[3]string{"ALGORITHM", "RATIO", "INDEX"}, [3]float64{0.3, 0.5, 0.58}, "SHIFT+K3 FEEDBACK", drawFM},
	{"WAVETABLE", "SWEEPING WAVES · MODERN", 0xFF3FA4,
		[3]string{"POSITION", "WARP", "UNISON"}, [3]float64{0.55, 0.3, 0.45}, "SHIFT+K1 SWEEP", drawWavetable},
}

// frame: title, the card, three knobs and the hint line, like every sound page
func mockFrame(a *app, c *gfx.Canvas, title, sub string, col uint32, knobs [3]string, vals [3]float64, valTxt [3]string, hint string) {
	c.Text(10, 31, title, gfx.Big, uText, gfx.Left|gfx.Mid)
	c.Text(12+gfx.Big.Width(title), 33, sub, gfx.Small, uDim, gfx.Left|gfx.Mid)
	c.RoundRect(8, 40, 304, 98, 10, uPanel, 1)
	for k := 0; k < 3; k++ {
		v := valTxt[k]
		if v == "" {
			v = pct(vals[k])
		}
		uiKnob(c, 62+float64(k)*98, 169, 18.5, vals[k], -1, knobs[k], v, knobCols[k], k == 1, false)
		c.RoundRect(62+float64(k)*98-7, 204, 14, 2.6, 1.3, knobCols[k], 0.8)
	}
	a.uiBottom(c, hint)
}

// ------------------------------------------------------------ the VOICE pages

func drawAdditive(c *gfx.Canvas, col uint32) {
	// 16 drawbars: partial levels, brighter ones taller; odd ones a shade lighter
	for i := 0; i < 16; i++ {
		n := float64(i + 1)
		lv := math.Pow(n, -0.55) * (1 - 0.35*float64(i%2))
		h := 78 * lv
		x := 22 + float64(i)*17.5
		c.RoundRect(x, 128-h, 11, h, 3, col, 0.25+0.6*lv)
		c.RoundRect(x, 128-h, 11, 3, 1.5, uText, 0.8)
		if i < 9 {
			c.Text(x+5.5, 133, fmt.Sprint(i+1), gfx.Label, uFaint, gfx.Center|gfx.Mid)
		}
	}
	c.Text(300, 52, "16 PARTIALS", gfx.Small, uDim, gfx.Right|gfx.Mid)
}

func drawSubtractive(c *gfx.Canvas, col uint32) {
	// two saws (one detuned) into a resonant low-pass: the curve over the spectrum
	var xs, ys []float64
	for x := 16.0; x < 304; x++ {
		f := (x - 16) / 288
		fc := 0.48
		d := f - fc
		y := 70.0
		if d > 0 {
			y += d * 180
		}
		y -= 26 * math.Exp(-d*d/0.0012)
		xs = append(xs, x)
		ys = append(ys, math.Min(128, y))
	}
	for i := 0; i < 40; i++ {
		x := 18 + float64(i)*7.2
		h := 50 * math.Pow(float64(i+1), -0.7)
		c.Line(x, 128, x, 128-h, 2, uText, 0.25)
		c.Line(x+2.6, 128, x+2.6, 128-h*0.9, 1.4, uText, 0.15)
	}
	c.FillUnder(xs, ys, 128, col, 0.35)
	c.Polyline(xs, ys, 1.8, col, 1)
	c.Text(24, 52, "SAW + SAW", gfx.Small, uDim, gfx.Left|gfx.Mid)
	c.Text(300, 52, "24 dB LOW-PASS", gfx.Small, uDim, gfx.Right|gfx.Mid)
}

func drawBass(c *gfx.Canvas, col uint32) {
	// a 16-step bass line: notes as bars, slides as ramps, accents bright
	notes := []int{0, 0, 12, -1, 3, 3, 5, -1, 0, 7, 7, 10, -1, 12, 3, 0}
	slide := map[int]bool{1: true, 5: true, 10: true, 14: true}
	acc := map[int]bool{0: true, 4: true, 9: true, 13: true}
	for s, n := range notes {
		x := 18 + float64(s)*18
		if n < 0 {
			c.RoundRect(x, 118, 14, 3, 1.5, uFaint, 1)
			continue
		}
		y := 118 - float64(n)*5.2
		al := 0.55
		if acc[s] {
			al = 1
			c.Glow(x+7, y, 10, col, 0.35)
		}
		c.RoundRect(x, y-3, 14, 6, 3, col, al)
		if slide[s] && s+1 < len(notes) && notes[s+1] >= 0 {
			y2 := 118 - float64(notes[s+1])*5.2
			c.Line(x+14, y, x+18, y2, 1.5, uText, 0.7)
		}
	}
	c.Text(24, 52, "SLIDE", gfx.Small, uText, gfx.Left|gfx.Mid)
	c.Text(64, 52, "ACCENT", gfx.Small, col, gfx.Left|gfx.Mid)
}

func drawNoise(c *gfx.Canvas, col uint32) {
	// noise spectrum with a tuned resonant band
	r := rand.New(rand.NewSource(3))
	for x := 16.0; x < 304; x += 2 {
		f := (x - 16) / 288
		band := math.Exp(-(f-0.38)*(f-0.38)/0.004) * 40
		h := 10 + 18*(1-f*0.5) + r.Float64()*12 + band
		c.Line(x, 128, x, 128-h, 1.6, col, 0.25+0.6*band/40)
	}
	c.Line(16+0.38*288, 50, 16+0.38*288, 128, 1, uText, 0.5)
	c.Text(16+0.38*288+6, 54, "PITCH", gfx.Small, uText, gfx.Left|gfx.Mid)
	c.Text(300, 52, "WHITE TO PINK", gfx.Small, uDim, gfx.Right|gfx.Mid)
}

func drawGranular(c *gfx.Canvas, col uint32) {
	// a cloud of grains: each a small window, scattered in time and pitch
	r := rand.New(rand.NewSource(7))
	for i := 0; i < 70; i++ {
		x := 20 + r.Float64()*280
		y := 90 + r.NormFloat64()*14
		w := 6 + r.Float64()*14
		var xs, ys []float64
		for k := 0.0; k <= w; k++ {
			env := math.Sin(math.Pi * k / w)
			xs = append(xs, x+k)
			ys = append(ys, y-env*6*math.Sin(k*1.4))
		}
		c.Polyline(xs, ys, 1, col, 0.35+0.5*r.Float64())
	}
	c.Text(24, 52, "70 GRAINS / S", gfx.Small, uDim, gfx.Left|gfx.Mid)
	c.Text(300, 52, "SOURCE: OWN WAVE", gfx.Small, uDim, gfx.Right|gfx.Mid)
}

func drawMono(c *gfx.Canvas, col uint32) {
	// three oscillators stacked into one ladder filter
	shapes := []func(p float64) float64{
		func(p float64) float64 { return 2*p - 1 },
		func(p float64) float64 {
			if p < 0.5 {
				return 1
			}
			return -1
		},
		func(p float64) float64 { return math.Sin(2 * math.Pi * p) },
	}
	names := []string{"OSC 1  SAW", "OSC 2  SQUARE", "OSC 3  SINE (MOD)"}
	for i, f := range shapes {
		y := 62 + float64(i)*26
		var xs, ys []float64
		for x := 0.0; x < 110; x++ {
			p := math.Mod(x/36+float64(i)*0.1, 1)
			xs = append(xs, 20+x)
			ys = append(ys, y-8*f(p))
		}
		c.Polyline(xs, ys, 1.4, col, 0.9-0.2*float64(i))
		c.Text(136, y, names[i], gfx.Small, uDim, gfx.Left|gfx.Mid)
		c.Line(220, y, 248, 88, 1, col, 0.4)
	}
	c.RoundRect(248, 72, 54, 32, 6, col, 0.9)
	c.Text(275, 88, "LADDER", gfx.Small, uBG, gfx.Center|gfx.Mid)
}

func drawFM(c *gfx.Canvas, col uint32) {
	// algorithm 3 of 8: 4 → 3 → 2 → 1 with feedback on 4, as boxes
	box := func(x, y float64, n int, carrier bool) {
		al := 0.25
		if carrier {
			al = 0.9
		}
		c.RoundRect(x, y, 30, 22, 5, col, al)
		tc := uint32(uText)
		if carrier {
			tc = uBG
		}
		c.Text(x+15, y+11, fmt.Sprint(n), gfx.Value, tc, gfx.Center|gfx.Mid)
	}
	box(40, 56, 4, false)
	box(96, 56, 3, false)
	box(152, 56, 2, false)
	box(208, 98, 1, true)
	c.Line(70, 67, 96, 67, 1.4, uText, 0.6)
	c.Line(126, 67, 152, 67, 1.4, uText, 0.6)
	c.Line(182, 67, 223, 98, 1.4, uText, 0.6)
	c.RoundRectLine(34, 50, 42, 34, 8, 1, uText, 0.4) // feedback loop
	c.Text(40, 94, "FEEDBACK", gfx.Label, uDim, gfx.Left|gfx.Mid)
	c.Text(300, 52, "ALGORITHM 3 / 8", gfx.Small, uDim, gfx.Right|gfx.Mid)
	for i, r := range []string{"X1", "X2", "X3.5", "X1"} {
		c.Text(55+float64(i)*56, 88, r, gfx.Small, uDim, gfx.Center|gfx.Mid)
		if i == 3 {
			break
		}
	}
	c.Text(260, 109, "CARRIER", gfx.Small, uDim, gfx.Left|gfx.Mid)
}

func drawWavetable(c *gfx.Canvas, col uint32) {
	// a stack of frames in perspective, the current position lit
	for f := 11; f >= 0; f-- {
		t := float64(f) / 11
		x0 := 40 + float64(f)*8
		y0 := 118 - float64(f)*5
		var xs, ys []float64
		for x := 0.0; x <= 170; x++ {
			p := x / 170 * 2 * math.Pi
			v := (1-t)*math.Sin(p) + t*(math.Sin(p)+0.5*math.Sin(3*p)+0.33*math.Sin(5*p)+0.25*math.Sin(7*p))
			xs = append(xs, x0+x)
			ys = append(ys, y0-v*16)
		}
		al, w := 0.22, 1.0
		if f == 6 {
			al, w = 1, 1.8
		}
		c.Polyline(xs, ys, w, col, al)
	}
	c.Text(24, 52, "64 FRAMES", gfx.Small, uDim, gfx.Left|gfx.Mid)
	c.Text(300, 52, "POSITION 34", gfx.Small, uText, gfx.Right|gfx.Mid)
}

// ------------------------------------------------------------ shared pages

func mockInstrumentPage(a *app, c *gfx.Canvas, sel int) {
	m := instMock[sel]
	a.proj.Track = sel
	mockFrame(a, c, "INSTRUMENT", "1/14", m.col, [3]string{"INSTRUMENT", "SOUND", "LEVEL"},
		[3]float64{float64(sel) / 7, 0.3, 0.8}, [3]string{fmt.Sprint(sel + 1), "3", ""},
		"K1 PICKS THE SYNTH  ·  K2 ITS SOUNDS  ·  OLD SOUNDS: CLASSIC")
	c.Text(gx0+4, gy0+12, m.name, gfx.Big, uText, gfx.Left|gfx.Mid)
	c.Text(gx0+10+gfx.Big.Width(m.name), gy0+13, m.style, gfx.Small, uDim, gfx.Left|gfx.Mid)
	for i, im := range instMock {
		w := (gx1 - gx0 - 8 - 3*6) / 4
		x := gx0 + 4 + float64(i%4)*(w+6)
		y := gy0 + 32.0 + float64(i/4)*24
		if i == sel {
			c.RoundRect(x, y, w, 19, 9.5, im.col, 0.95)
			c.Text(x+w/2, y+9.5, im.name, gfx.Small, uBG, gfx.Center|gfx.Mid)
		} else {
			c.RoundRectLine(x, y, w, 19, 9.5, 1, uFaint, 1)
			c.Circle(x+8, y+9.5, 2.5, im.col, 0.8)
			c.Text(x+w/2+3, y+9.5, im.name, gfx.Small, uDim, gfx.Center|gfx.Mid)
		}
	}
}

func mockVoicePage(a *app, c *gfx.Canvas, i int) {
	m := instMock[i]
	a.proj.Track = i
	mockFrame(a, c, m.name, "2/14", m.col, m.knobs, m.vals, [3]string{}, m.shift)
	m.draw(c, m.col)
}

func mockOscPage(a *app, c *gfx.Canvas) {
	m := instMock[1]
	mockFrame(a, c, "OSCILLATOR", "3/14", m.col, [3]string{"WAVE", "DETUNE", "OSC 2 MIX"},
		[3]float64{0.25, 0.2, 0.55}, [3]string{"SAW", "+8 C", ""}, "SHIFT+K1 OCTAVE  ·  SHIFT+K2 PULSE WIDTH")
	for o := 0; o < 2; o++ {
		var xs, ys []float64
		for x := 0.0; x < 280; x++ {
			p := math.Mod(x/(70*(1-0.03*float64(o)))+0.1*float64(o), 1)
			xs = append(xs, 20+x)
			ys = append(ys, 90-26*(2*p-1)*(1-0.4*float64(o)))
		}
		al := 1.0
		if o == 1 {
			al = 0.45
		}
		c.Polyline(xs, ys, 1.6, m.col, al)
	}
	c.Text(24, 52, "OSC 1  SAW", gfx.Small, uText, gfx.Left|gfx.Mid)
	c.Text(300, 52, "OSC 2  SAW  +8 CENTS", gfx.Small, uDim, gfx.Right|gfx.Mid)
}

func mockLFOPage(a *app, c *gfx.Canvas) {
	m := instMock[1]
	mockFrame(a, c, "LFO", "4/14", m.col, [3]string{"SHAPE", "RATE", "DEPTH"},
		[3]float64{0.2, 0.55, 0.6}, [3]string{"TRI", "1/8", ""}, "SHIFT+K1 TARGET  ·  SHIFT+K2 FREE / SYNC")
	var xs, ys []float64
	for x := 0.0; x < 230; x++ {
		p := math.Mod(x/57.5, 1)
		v := 4*math.Abs(p-0.5) - 1
		xs = append(xs, 20+x)
		ys = append(ys, 92-v*28)
	}
	c.Polyline(xs, ys, 1.8, m.col, 1)
	for b := 0; b < 4; b++ {
		c.Line(20+float64(b)*57.5, 56, 20+float64(b)*57.5, 128, 0.6, uText, 0.12)
	}
	c.RoundRect(256, 80, 48, 22, 11, m.col, 0.9)
	c.Text(280, 91, "CUTOFF", gfx.Small, uBG, gfx.Center|gfx.Mid)
	c.Line(250, 92, 256, 92, 1.4, m.col, 1)
	c.Text(24, 52, "TRIANGLE · 1/8 · SYNCED", gfx.Small, uDim, gfx.Left|gfx.Mid)
}

func TestMockInstruments(t *testing.T) {
	dir := mockDir(t)
	a := newTestApp(t)
	for i, m := range instMock {
		a.proj.Tracks[i].Sound.Name = m.name
	}
	shots := []struct {
		name string
		f    func(*gfx.Canvas)
	}{
		{"00 TRACKS", func(c *gfx.Canvas) {
			for i, m := range instMock {
				a.proj.Tracks[i].Sound.Name = m.name
			}
			a.drawTrackNotes(c)
		}},
		{"01 INSTRUMENT", func(c *gfx.Canvas) { mockInstrumentPage(a, c, 1) }},
		{"03 OSCILLATOR", func(c *gfx.Canvas) { mockOscPage(a, c) }},
		{"04 LFO", func(c *gfx.Canvas) { mockLFOPage(a, c) }},
	}
	for i := range instMock {
		i := i
		shots = append(shots, struct {
			name string
			f    func(*gfx.Canvas)
		}{fmt.Sprintf("1%d %s", i, instMock[i].name), func(c *gfx.Canvas) { mockVoicePage(a, c, i) }})
	}
	for _, s := range shots {
		a.proj.Track = 1
		c := a.scr.C
		c.Clear(uBG)
		a.statusAt = time.Time{}
		s.f(c) // sets the track first
		a.preset.Name = instMock[a.proj.Track].name
		c.Clear(uBG)
		a.uiHeader(c)
		s.f(c)
		savePNG(a, filepath.Join(dir, s.name+".png"))
	}
}
