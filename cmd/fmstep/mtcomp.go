package main

// TAPE FX (0.9.27): the take's own chain, never the mix you hear (unless
// MONITOR is on) and never the other tracks' busses. The recorder's right
// button opens it (SHIFT + pad 5 COMPRESSOR too).
//
//   DATA       pick the stage: COMP · EQ · DRIVE · WIDTH · SEND A · SUPAGLU
//   PUSH       that stage on / off (SUPAGLU: OFF, LIGHT, MID, HEAVY)
//   COMP       K1 THRESH · K2 RATIO · K3 MAKEUP  (SHIFT: K1 ATTACK · K3 RELEASE)
//   EQ         K1 LOW · K2 MID · K3 HIGH, SHIFT: their frequencies: the
//              instruments' EQ, as on SAMPLE IN (0.12.6; TAPE is gone)
//   DRIVE      K1 DRIVE · WIDTH K1 WIDTH · SEND A K1 how much (PUSH: on / off)
//
// The engine's chain: EQ, COMP, DRIVE, WIDTH, SUPAGLU, then a clean peak
// limiter at -1 dBFS.
//
// The recording page's K3 COMP (OFF, GLUE, PUNCH, LIMIT) sets the COMP stage.

import (
	"fmt"
	"math"
	"time"

	"fmstep/internal/gfx"
)

var mtStages = []string{"COMP", "EQ", "DRIVE", "WIDTH", "SEND A", "SUPAGLU"}

const (
	stComp = iota
	stEQ
	stDrive
	stWidth
	stSendA
	stGlue
)

var glueNames = []string{"OFF", "LIGHT", "MID", "HEAVY"}

func init() {
	for k, v := range map[string]float64{
		"mtfx_comp_on": 0, "mtfx_thresh": 0.65, "mtfx_ratio": 0.222, "mtfx_attack": 0.1, "mtfx_release": 0.133, "mtfx_makeup": 0.167,
		"mtfx_eq_on": 0, "mtfx_lowcut": 0.135, "mtfx_mid": 0.5, "mtfx_air": 0.5,
		"mtfx_drive_on": 0, "mtfx_drive": 0.3, "mtfx_width_on": 0, "mtfx_width": 0.5,
		"mtfx_glue": 0, "mt_senda_on": 1, // 0.12.3
		// 0.12.6: the instruments' EQ (0.5 = flat), and MONITOR on
		"mt_eq_low": 0.5, "mt_eq_mid": 0.5, "mt_eq_high": 0.5, "mt_eq_low_freq": 0.574, "mt_eq_mid_freq": 0.5, "mt_eq_high_freq": 0.5283,
		"mt_mon": 1,
	} {
		charDefaults[k] = v
	}
}

// engine values from the knob positions
func mtThreshDb(n float64) float64 { return -40 + 40*n }
func mtRatio(n float64) float64    { return 1 + 19*n*n }
func mtAtkMs(n float64) float64    { return 0.1 + 99.9*n }
func mtRelMs(n float64) float64    { return 20 + 980*n }
func mtMakeup(n float64) float64   { return 18 * n }
func mtLowCut(n float64) float64   { return 20 * math.Pow(20, n) }
func mtEqDb(n float64) float64     { return -12 + 24*n }

func (a *app) mtFxSend() {
	if a.dsp == nil || a.char == nil {
		return
	}
	c := a.char
	vals := []float64{c["mtfx_comp_on"], mtThreshDb(c["mtfx_thresh"]), mtRatio(c["mtfx_ratio"]), mtAtkMs(c["mtfx_attack"]), mtRelMs(c["mtfx_release"]), mtMakeup(c["mtfx_makeup"]),
		c["mtfx_eq_on"], mtLowCut(c["mtfx_lowcut"]), mtEqDb(c["mtfx_mid"]), mtEqDb(c["mtfx_air"]),
		c["mtfx_drive_on"], c["mtfx_drive"], c["mtfx_width_on"], 2 * c["mtfx_width"],
		0, 0, 0, 0, 0, math.Round(c["mtfx_glue"])} // 14-18: the old LOW and TAPE, off (0.12.6)
	var lines []string
	for i, v := range vals {
		lines = append(lines, fmt.Sprintf("MTFX %d %.4f", i, v))
	}
	lines = append(lines, fmt.Sprintf("MTEQ %.4f %.4f %.4f %.4f %.4f %.4f", c["mt_eq_low"], c["mt_eq_mid"], c["mt_eq_high"], c["mt_eq_low_freq"], c["mt_eq_mid_freq"], c["mt_eq_high_freq"]))
	a.dsp.lines(lines)
}

// mtCompPreset: the recording page's K3 COMP sets the COMP stage
func (a *app) mtCompPreset(p int) {
	c := a.char
	switch p {
	case 0:
		c["mtfx_comp_on"] = 0
		return
	case 1: // GLUE: -18 dB, 2:1, 10 ms, 300 ms, +3
		c["mtfx_thresh"], c["mtfx_ratio"], c["mtfx_attack"], c["mtfx_release"], c["mtfx_makeup"] = 0.55, 0.229, 0.099, 0.286, 0.167
	case 2: // PUNCH: -14 dB, 4:1, 25 ms, 150 ms, +5
		c["mtfx_thresh"], c["mtfx_ratio"], c["mtfx_attack"], c["mtfx_release"], c["mtfx_makeup"] = 0.65, 0.397, 0.25, 0.133, 0.278
	case 3: // LIMIT: -3 dB, 20:1, 1 ms, 100 ms, 0
		c["mtfx_thresh"], c["mtfx_ratio"], c["mtfx_attack"], c["mtfx_release"], c["mtfx_makeup"] = 0.925, 1, 0.009, 0.082, 0
	}
	c["mtfx_comp_on"] = 1
}

// mtFxParam: what knob k sets on the picked stage
func (a *app) mtFxParam(k int) string {
	t := [][3]string{
		stComp:  {"mtfx_thresh", "mtfx_ratio", "mtfx_makeup"},
		stEQ:    {"mt_eq_low", "mt_eq_mid", "mt_eq_high"},
		stDrive: {"mtfx_drive", "", ""},
		stWidth: {"mtfx_width", "", ""},
		stSendA: {"mt_senda", "", ""},
		stGlue:  {"", "", ""},
	}
	if a.mt.fxStage == stComp && a.shift {
		return [3]string{"mtfx_attack", "", "mtfx_release"}[k]
	}
	if a.mt.fxStage == stEQ && a.shift { // 0.12.6: the frequencies
		return [3]string{"mt_eq_low_freq", "mt_eq_mid_freq", "mt_eq_high_freq"}[k]
	}
	return t[a.mt.fxStage][k]
}

func (a *app) mtStageOn(i int) bool {
	switch i {
	case stComp:
		return a.char["mtfx_comp_on"] > 0.5
	case stEQ:
		return a.char["mtfx_eq_on"] > 0.5
	case stDrive:
		return a.char["mtfx_drive_on"] > 0.5
	case stWidth:
		return a.char["mtfx_width_on"] > 0.5
	case stGlue:
		return a.char["mtfx_glue"] > 0.5
	}
	return a.char["mt_senda_on"] > 0.5 && a.char["mt_senda"] > 0.005
}

func (a *app) mtFxToggle() {
	if a.mt.fxStage == stGlue { // OFF, LIGHT, MID, HEAVY
		g := (int(math.Round(a.char["mtfx_glue"])) + 1) % 4
		a.char["mtfx_glue"] = float64(g)
		a.mtSendRec()
		a.saveCharacter()
		a.say("SUPAGLU " + glueNames[g])
		a.dirty = true
		return
	}
	key := []string{stComp: "mtfx_comp_on", stEQ: "mtfx_eq_on", stDrive: "mtfx_drive_on", stWidth: "mtfx_width_on", stSendA: "mt_senda_on"}[a.mt.fxStage]
	a.char[key] = 1 - math.Round(a.char[key])
	if key == "mt_senda_on" && a.char[key] > 0.5 && a.char["mt_senda"] < 0.005 {
		a.char["mt_senda"] = 0.5 // on with nothing set: a usable amount
	}
	if key == "mtfx_comp_on" && a.char[key] < 0.5 {
		a.char["mt_comp"] = 0
	}
	a.mtSendRec()
	a.saveCharacter()
	a.say(mtStages[a.mt.fxStage] + map[bool]string{true: " ON", false: " OFF"}[a.char[key] > 0.5])
	a.dirty = true
}

func (a *app) drawMtComp(c *gfx.Canvas) {
	ch := a.char
	c.Text(10, 50, "MIXTAPE FX", gfx.Big, uText, gfx.Left|gfx.Mid)
	c.Text(118, 51, map[bool]string{true: "YOU HEAR IT (MONITOR ON)", false: "ON THE TAKE ONLY (MONITOR OFF)"}[a.char["mt_mon"] > 0.5], gfx.Small, uDim, gfx.Left|gfx.Mid)
	if a.mt.rec {
		blink := int(time.Since(a.mt.started).Seconds()*2)%2 == 0
		c.RoundRect(244, 44, 68, 13, 6, uBG, 0.9)
		if blink {
			c.Circle(252, 50.5, 3, 0xFF3B30, 1)
		}
		c.Text(306, 50.5, "REC "+clock(float64(a.mt.frames)/48000), gfx.Small, uText, gfx.Right|gfx.Mid)
	}
	cols := []uint32{stComp: knobCols[2], stEQ: knobCols[0], stDrive: knobCols[1], stWidth: pLilac, stSendA: pYellow, stGlue: pBlue}
	const cw, cp = 46.0, 50.8 // 0.12.6: six stages
	for i, name := range mtStages {
		x := 8 + float64(i)*cp
		glass(c, x, 60, cw, 30, 6, cols[i])
		if i == a.mt.fxStage {
			c.RoundRectLine(x-2, 58, cw+4, 34, 7, 1.2, uText, 0.85)
		}
		c.Text(x+cw/2, 70, name, gfx.Small, uText, gfx.Center|gfx.Mid)
		al := 0.25
		if a.mtStageOn(i) {
			al = 1
		}
		if i == stGlue && a.char["mtfx_glue"] > 0.5 { // the setting, in place of the dot
			c.Text(x+cw/2, 82, glueNames[int(math.Round(a.char["mtfx_glue"]))], gfx.Small, cols[i], gfx.Center|gfx.Mid)
		} else {
			c.Circle(x+cw/2, 82, 2.5, cols[i], al)
		}
	}
	col := cols[a.mt.fxStage]
	glass(c, 8, 96, 304, 86, 8, col)
	x0, y0, w, h := 16.0, 102.0, 288.0, 74.0
	var labels, vals [3]string
	var norms [3]float64
	switch a.mt.fxStage {
	case stComp: // the curve, and gain reduction
		thr, ratio, mk := mtThreshDb(ch["mtfx_thresh"]), mtRatio(ch["mtfx_ratio"]), mtMakeup(ch["mtfx_makeup"])
		var xs, ys []float64
		for k := 0; k <= 64; k++ {
			in := -48 + 48*float64(k)/64
			o := in
			if in > thr {
				o = thr + (in-thr)/ratio
			}
			o = math.Min(0, o+mk)
			xs = append(xs, x0+170*float64(k)/64)
			ys = append(ys, y0+h*(-o/48))
		}
		c.Line(x0, y0+h, x0+170, y0, 0.8, uDim, 0.5)
		c.Polyline(xs, ys, 1.6, col, 0.95)
		d := &a.dsp.mt
		d.mu.Lock()
		gr, at := d.gr, d.grAt
		d.mu.Unlock()
		db := 0.0
		if time.Since(at) < 300*time.Millisecond && gr > 0 {
			db = math.Min(0, 20*math.Log10(gr))
		}
		c.Text(200, y0+8, "GAIN REDUCTION", gfx.Small, uDim, gfx.Left|gfx.Mid)
		for i := 0; i < 12; i++ {
			on := float64(i) < -db/12*12
			cc, al := uint32(uFaint), 0.6
			if on {
				cc, al = col, 1
			}
			c.RoundRect(200+float64(i)*8, y0+20, 6, 14, 1.5, cc, al)
		}
		c.Text(200, y0+48, fmt.Sprintf("%.1f DB", db), gfx.Small, uText, gfx.Left|gfx.Mid)
		c.Text(200, y0+62, fmt.Sprintf("ATK %.0f MS · REL %.0f MS", mtAtkMs(ch["mtfx_attack"]), mtRelMs(ch["mtfx_release"])), gfx.Small, uDim, gfx.Left|gfx.Mid)
		labels = [3]string{"THRESH", "RATIO", "MAKEUP"}
		vals = [3]string{fmt.Sprintf("%.0f DB", thr), fmt.Sprintf("%.1f:1", ratio), fmt.Sprintf("+%.1f DB", mk)}
		norms = [3]float64{ch["mtfx_thresh"], ch["mtfx_ratio"], ch["mtfx_makeup"]}
		if a.shift {
			labels = [3]string{"ATTACK", "", "RELEASE"}
			vals = [3]string{fmt.Sprintf("%.0f MS", mtAtkMs(ch["mtfx_attack"])), "", fmt.Sprintf("%.0f MS", mtRelMs(ch["mtfx_release"]))}
			norms = [3]float64{ch["mtfx_attack"], 0, ch["mtfx_release"]}
		}
	case stEQ: // 0.12.6: the instruments' EQ: LOW shelf, MID bell, HIGH shelf, SHIFT: their frequencies
		gl, gm, gh := eqDb(ch["mt_eq_low"]), eqDb(ch["mt_eq_mid"]), eqDb(ch["mt_eq_high"])
		fl, fm, fh := eqLowHz(ch["mt_eq_low_freq"]), eqMidHz(ch["mt_eq_mid_freq"]), eqHighHz(ch["mt_eq_high_freq"])
		var xs, ys []float64
		for k := 0; k <= 120; k++ {
			f := 20 * math.Pow(1000, float64(k)/120)
			g := gl/(1+math.Pow(f/fl, 2)) + gm*math.Exp(-math.Pow(math.Log2(f/fm)/1.1, 2)) + gh/(1+math.Pow(fh/f, 2))
			xs = append(xs, x0+w*float64(k)/120)
			ys = append(ys, y0+h/2-math.Max(-h/2, math.Min(h/2, g*1.4)))
		}
		c.Line(x0, y0+h/2, x0+w, y0+h/2, 0.6, uDim, 0.4)
		for i, bf := range []float64{fl, fm, fh} {
			bx := x0 + w*math.Log(bf/20)/math.Log(1000)
			c.Line(bx, y0+4, bx, y0+h-12, 0.6, knobCols[i], 0.5)
			c.Text(bx, y0+h-4, []string{"LOW", "MID", "HIGH"}[i], gfx.Small, uDim, gfx.Center|gfx.Mid)
		}
		c.Polyline(xs, ys, 1.6, col, 0.95)
		labels = [3]string{"LOW", "MID", "HIGH"}
		vals = [3]string{dbShow(ch["mt_eq_low"]), dbShow(ch["mt_eq_mid"]), dbShow(ch["mt_eq_high"])}
		norms = [3]float64{ch["mt_eq_low"], ch["mt_eq_mid"], ch["mt_eq_high"]}
		if a.shift {
			labels = [3]string{"LOW FREQ", "MID FREQ", "HIGH FREQ"}
			vals = [3]string{hzShow(fl), hzShow(fm), hzShow(fh)}
			norms = [3]float64{ch["mt_eq_low_freq"], ch["mt_eq_mid_freq"], ch["mt_eq_high_freq"]}
		}
	case stDrive: // the drive curve
		dr := 1 + 8*ch["mtfx_drive"]
		var xs, ys []float64
		for k := 0; k <= 80; k++ {
			x := -1 + 2*float64(k)/80
			y := math.Tanh(x*dr) / math.Tanh(dr)
			xs = append(xs, 160+x*70)
			ys = append(ys, y0+h/2-y*h*0.45)
		}
		c.Polyline(xs, ys, 1.6, col, 0.95)
		labels, vals, norms = [3]string{"DRIVE", "", ""}, [3]string{fmt.Sprint(int(ch["mtfx_drive"]*99 + 0.5)), "", ""}, [3]float64{ch["mtfx_drive"], 0, 0}
	case stWidth: // width: the stereo image as two dots apart
		wd := 2 * ch["mtfx_width"]
		c.Circle(160-60*wd, y0+h/2, 6, col, 0.9)
		c.Circle(160+60*wd, y0+h/2, 6, col, 0.9)
		c.Line(160-60*wd, y0+h/2, 160+60*wd, y0+h/2, 1, col, 0.4)
		labels, vals, norms = [3]string{"WIDTH", "", ""}, [3]string{fmt.Sprintf("%.0f%%", wd*100), "", ""}, [3]float64{ch["mtfx_width"], 0, 0}
	case stGlue: // 0.12.3 SUPAGLU: OFF / LIGHT / MID / HEAVY and its gain reduction
		g := int(math.Round(ch["mtfx_glue"]))
		for i := 1; i <= 3; i++ {
			bx := x0 + 4 + float64(i-1)*62
			on := i == g
			if on {
				c.RoundRect(bx, y0+6, 56, 22, 6, col, 0.95)
				c.Text(bx+28, y0+17, glueNames[i], gfx.Small, uBG, gfx.Center|gfx.Mid)
			} else {
				c.RoundRectLine(bx, y0+6, 56, 22, 6, 1, col, 0.6)
				c.Text(bx+28, y0+17, glueNames[i], gfx.Small, uText, gfx.Center|gfx.Mid)
			}
		}
		c.Text(x0+4, y0+42, []string{"PUSH: LIGHT", "-14 DB · 1.5:1 · SLOW ATTACK", "-18 DB · 2:1", "-22 DB · 3:1 · FAST"}[g], gfx.Small, uDim, gfx.Left|gfx.Mid)
		d := &a.dsp.mt
		d.mu.Lock()
		gr, at := d.ggr, d.ggrAt
		d.mu.Unlock()
		db := 0.0
		if g > 0 && time.Since(at) < 300*time.Millisecond && gr > 0 {
			db = math.Min(0, 20*math.Log10(gr))
		}
		c.Text(214, y0+8, "GLUE", gfx.Small, uDim, gfx.Left|gfx.Mid)
		for i := 0; i < 11; i++ {
			cc, al := uint32(uFaint), 0.6
			if float64(i) < -db {
				cc, al = col, 1
			}
			c.RoundRect(214+float64(i)*8, y0+20, 6, 14, 1.5, cc, al)
		}
		c.Text(214, y0+48, fmt.Sprintf("%.1f DB", db), gfx.Small, uText, gfx.Left|gfx.Mid)
		labels, vals, norms = [3]string{"", "", ""}, [3]string{"", "", ""}, [3]float64{}
	case stSendA:
		sa := ch["mt_senda"]
		c.Text(x0+4, y0+16, "THE MIX INTO RACK A: "+a.sendFx(0), gfx.Label, uText, gfx.Left|gfx.Mid)
		c.Text(x0+4, y0+32, "WHILE THIS PAGE IS UP OR A TAKE RECORDS", gfx.Small, uDim, gfx.Left|gfx.Mid)
		c.RoundRect(x0+4, y0+50, 270, 5, 2.5, uFaint, 0.8)
		c.RoundRect(x0+4, y0+50, 270*sa, 5, 2.5, col, 1)
		labels, vals, norms = [3]string{"SEND A", "", ""}, [3]string{fmt.Sprint(int(sa*99 + 0.5)), "", ""}, [3]float64{sa, 0, 0}
	}
	if !a.mtStageOn(a.mt.fxStage) && a.mt.fxStage != stGlue {
		c.Text(304, 108, "OFF · PUSH", gfx.Small, uDim, gfx.Right|gfx.Mid)
	}
	act := -1
	if time.Since(a.mt.knobAt) < 2*time.Second {
		act = a.mt.knobK
	}
	mockKnobs(c, labels, vals, norms, act)
	a.animate(time.Now().Add(150 * time.Millisecond))
	a.uiBottom(c, "DATA: STAGE  ·  PUSH: ON / OFF  ·  RIGHT: BACK TO THE TAPE")
}
