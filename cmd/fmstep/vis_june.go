package main

// 0.18.1 JUNE's VOICE picture: the Juno-60's slider bank (LFO, the DCO's PWM / SUB / NOISE, the
// VCF's FREQ / RES / ENV / KYBD) in its cap colours, over a band of chorus ripples that flow while
// notes play with CHORUS I (slow, shallow) or II (faster, deeper), flat when it's off.

import (
	"math"

	"fmstep/internal/gfx"
)

func init() { instVoiceDraw[8] = drawJuneSig }

// juneSigPh: the ripples' phase, moved on only while the track sounds (still when it's quiet)
var juneSigPh, juneSigLastT float64

func drawJuneSig(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	top, bot := gy0+16, gy1-4
	type slider struct {
		name string
		val  float64
		cap  uint32
	}
	const (
		capLFO = 0xF29A38 // orange
		capDCO = 0xF2D35A // yellow
		capVCF = 0xE8503A // red
	)
	sl := []slider{{"LFO", X[2][0], capLFO},
		{"PWM", X[1][0], capDCO}, {"SUB", X[0][1], capDCO}, {"NOISE", X[0][2], capDCO},
		{"FREQ", v[0], capVCF}, {"RES", v[1], capVCF}, {"ENV", v[2], capVCF}, {"KYBD", X[3][1], capVCF}}
	gap := []float64{0, 0.7, 0.7, 0.7, 1.4, 1.4, 1.4, 1.4} // the panel's sections
	slot := (gx1 - gx0 - 8) / (8 + 1.4)
	tTop, tBot := top+3, top+33
	lfoHz := 0.3 * math.Pow(20/0.3, X[2][0])
	for i, s := range sl {
		x := gx0 + 4 + (float64(i)+gap[i]+0.5)*slot
		val := math.Max(0, math.Min(1, s.val))
		c.Line(x, tTop, x, tBot, 2, uBG, 1)
		c.Line(x, tTop, x, tBot, 1, uFaint, 1)
		for k := 0; k <= 10; k += 5 { // the panel's 0 / 5 / 10 marks
			y := tBot - (tBot-tTop)*float64(k)/10
			c.Line(x-9, y, x-6, y, 1, uFaint, 1)
		}
		y := tBot - (tBot-tTop)*val
		c.Line(x, y, x, tBot, 1, s.cap, 0.35)
		c.RoundRect(x-6, y-3, 12, 6, 1.5, s.cap, 0.4+0.6*math.Max(0.25, val))
		c.Line(x-5, y, x+5, y, 1, uBG, 0.55) // the cap's line
		c.Text(x, tBot+7, s.name, gfx.Small, uDim, gfx.Center|gfx.Mid)
		if i == 0 { // the LFO's lamp, blinking at RATE while it sounds
			on := 0.25
			if voiceLive.Level > 0.01 && math.Sin(2*math.Pi*lfoHz*voiceLive.T) > 0 {
				on = 1
			}
			c.Circle(x+10, tTop+1, 1.8, uRed, on)
		}
	}
	// the chorus
	ch := int(math.Round(math.Max(0, math.Min(1, v[3])) * 2))
	cy := bot - 6
	dt := math.Max(0, math.Min(0.2, voiceLive.T-juneSigLastT))
	juneSigLastT = voiceLive.T
	speed := []float64{0, 18, 42}[ch]
	juneSigPh += dt * speed * math.Min(1, voiceLive.Level*3)
	x0, x1 := gx0+4, gx1-4
	if ch == 0 {
		c.Line(x0, cy, x1, cy, 1, uFaint, 1)
	} else {
		amp := []float64{0, 2.2, 4.4}[ch] * (0.7 + 0.3*voiceLive.Level)
		wl := []float64{0, 46, 30}[ch]
		lines := ch + 1
		for l := 0; l < lines; l++ {
			var xs, ys []float64
			off := float64(l) * wl / float64(lines) * 1.37
			for x := x0; x <= x1; x += 3 {
				ph := 2 * math.Pi * (x - juneSigPh*(1+0.25*float64(l)) + off) / wl
				ys = append(ys, cy+amp*math.Sin(ph))
				xs = append(xs, x)
			}
			c.Polyline(xs, ys, []float64{1.6, 1, 1}[l], col, []float64{0.95, 0.5, 0.3}[l])
		}
	}
	c.Text(gx0+4, gy0+6, "FREQ "+juneFreqP("").show(v[0])+"  ·  RES "+june10("", "").show(v[1]), gfx.Small, uText, gfx.Left|gfx.Mid)
	src := juneWaveNames[int(math.Round(math.Max(0, math.Min(1, X[0][0]))*3))]
	c.Text(gx1-4, gy0+6, src+"  ·  CHORUS "+juneChorusNames[ch], gfx.Small, col, gfx.Right|gfx.Mid)
}
