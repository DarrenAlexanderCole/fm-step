package main

// FM-STEP 0.9.59: the visualizer (16 LEVELS) as TERRAIN + MIX READINGS.
//
// The spectrum of the last ~1.5 s is a wireframe landscape: the front ridge
// is now, older moments recede toward the horizon, so a kick is a ridge that
// rolls away and a held pad is a mountain range. Beside it, live readings of
// the mix: loudness (LUFS, ITU-R BS.1770: short-term 3 s, momentary 0.4 s),
// peak, punch (peak over RMS: how much the hits stand out), stereo
// correlation and width, and the low / mid / high balance.

import (
	"fmt"
	"math"
	"time"

	"fmstep/internal/gfx"
)

const (
	terRows = 26 // history rows (front = now)
	terCols = 40 // points per ridge
	terStep = 65 * time.Millisecond
)

// terrain: the history of ridges, newest first.
type terrain struct {
	rows [terRows][terCols]float64 // 0..1 height
	at   time.Time
}

const terTeal = 0x3CC8B4

// terPush adds a ridge from the current spectrum when it is time.
func (a *app) terPush(now time.Time) {
	t := &a.ui.ter
	if !t.at.IsZero() && now.Sub(t.at) < terStep {
		return
	}
	n := 1
	if !t.at.IsZero() {
		n = int(now.Sub(t.at) / terStep)
		if n > terRows {
			n = terRows
		}
		if n < 1 {
			n = 1
		}
	}
	t.at = now
	var row [terCols]float64
	sp := &a.ui.spec
	for i := 0; i < terCols; i++ {
		// column i sits at a log frequency 35 Hz .. 16 kHz; read the bands there
		fb := float64(i) / (terCols - 1) * (specBands - 1)
		b0 := int(fb)
		b1 := b0 + 1
		if b1 >= specBands {
			b1 = specBands - 1
		}
		fr := fb - float64(b0)
		db := sp.show[b0]*(1-fr) + sp.show[b1]*fr
		v := (db + 66) / 60
		row[i] = math.Max(0, math.Min(1, v))
	}
	// soften across neighbours so the ridge reads as a landform
	var sm [terCols]float64
	for i := range row {
		l, r := row[max(0, i-1)], row[min(terCols-1, i+1)]
		sm[i] = 0.25*l + 0.5*row[i] + 0.25*r
	}
	for k := 0; k < n; k++ {
		copy(t.rows[1:], t.rows[:terRows-1])
		t.rows[0] = sm
	}
}

// terProject: column i, row r, height v -> screen, inside the panel.
func terProject(i, r int, v, x0, x1, yFront, yHorizon, h float64) (float64, float64) {
	d := float64(r) / (terRows - 1)
	s := 1 / (1 + 2.3*d)
	vx := (x0 + x1) / 2
	w := x1 - x0
	f := 35 * math.Pow(16000.0/35, float64(i)/(terCols-1))
	u := logX(f, 0, 1)
	yb := yHorizon + (yFront-yHorizon)*s
	return vx + (u-0.5)*w*s, yb - v*h*s
}

// mixStats: the readings over their windows.
type mixStats struct {
	live                 bool
	lufsS, lufsM         float64 // dB LUFS
	peak, rms, punch     float64 // dB FS, dB
	corr, width          float64 // -1..+1, 0..1
	low, mid, high       float64 // share of energy, 0..1
	lowDB, midDB, highDB float64
}

func (a *app) mixReadings() mixStats {
	var m mixStats
	if a.dsp == nil {
		return m
	}
	now := time.Now()
	a.dsp.specMu.Lock()
	s := a.dsp.mix
	var kS, kM, nS, nM, ll, rr, lr, ll1, rr1, n1, pk float64
	for _, x := range s {
		age := now.Sub(x.at)
		if age > 3*time.Second {
			continue
		}
		kS += x.kms
		nS++
		if age <= 400*time.Millisecond {
			kM += x.kms
			nM++
		}
		if age <= 500*time.Millisecond {
			ll += x.ll
			rr += x.rr
			lr += x.lr
		}
		if age <= time.Second {
			ll1 += x.ll
			rr1 += x.rr
			n1++
			pk = math.Max(pk, x.pk)
		}
	}
	a.dsp.specMu.Unlock()
	if nM == 0 || now.Sub(a.ui.spec.data) > 400*time.Millisecond {
		return m
	}
	lufs := func(sum, n float64) float64 { return -0.691 + 10*math.Log10(sum/n+1e-12) }
	m.lufsS, m.lufsM = lufs(kS, nS), lufs(kM, nM)
	m.peak = 20 * math.Log10(pk+1e-9)
	m.rms = 10 * math.Log10((ll1+rr1)/(2*math.Max(1, n1))+1e-12)
	m.punch = math.Max(0, m.peak-m.rms)
	m.live = m.lufsM > -70
	if ll > 0 && rr > 0 {
		m.corr = math.Max(-1, math.Min(1, lr/math.Sqrt(ll*rr)))
	} else {
		m.corr = 1
	}
	mid, side := ll+rr+2*lr, ll+rr-2*lr
	if mid+side > 0 {
		m.width = math.Max(0, math.Min(1, side/(mid+side)))
	}
	// balance from the spectrum the screen shows
	sp := &a.ui.spec
	var e [3]float64
	for b := 0; b < specBands; b++ {
		f := specFreq(float64(b))
		z := 1
		if f < 250 {
			z = 0
		} else if f >= 4000 {
			z = 2
		}
		e[z] += math.Pow(10, (sp.show[b]+0.5*aWeight(f))/10) // half an A-weighting: closer to how it sounds than raw energy, without hiding the sub
	}
	tot := e[0] + e[1] + e[2]
	if tot > 0 {
		m.low, m.mid, m.high = e[0]/tot, e[1]/tot, e[2]/tot
	}
	m.lowDB, m.midDB, m.highDB = 10*math.Log10(e[0]+1e-12), 10*math.Log10(e[1]+1e-12), 10*math.Log10(e[2]+1e-12)
	return m
}

func (a *app) drawScopeV2(c *gfx.Canvas) {
	a.updateSpec()
	now := time.Now()
	a.terPush(now)
	sp := &a.ui.spec
	m := a.mixReadings()

	c.Text(10, 31, "VISUALIZER", gfx.Big, uText, gfx.Left|gfx.Mid)
	info := fmt.Sprintf("%d BPM", int(math.Round(a.proj.G["tempo"])))
	if a.sq.playing && a.sq.posPat >= 0 {
		info = fmt.Sprintf("%s  ·  BAR %d  ·  %s", patName(a.sq.posPat), a.sq.posStep/16+1, info)
	}
	c.Text(310, 32, info, gfx.Label, uDim, gfx.Right|gfx.Mid)

	// ---- terrain -------------------------------------------------------
	const px0, py0, pw, ph = 6.0, 40.0, 232.0, 138.0
	c.RoundRect(px0, py0, pw, ph, 10, uPanel, 1)
	const x0, x1, yFront, yHorizon, hgt = 12.0, 232.0, 166.0, 54.0, 92.0
	t := &a.ui.ter
	kk, env := a.turning()
	mesh := uint32(terTeal)
	if kk >= 0 {
		mesh = gfx.Mix(terTeal, knobCols[kk], 0.6*env)
	}
	var prevX, prevY [terCols]float64
	for r := terRows - 1; r >= 0; r-- {
		d := float64(r) / (terRows - 1)
		var xs, ys [terCols]float64
		for i := 0; i < terCols; i++ {
			xs[i], ys[i] = terProject(i, r, t.rows[r][i], x0, x1, yFront, yHorizon, hgt)
		}
		fade := 1 - 0.78*d
		// the lines running back in time, behind this ridge
		if r < terRows-1 {
			for i := 0; i < terCols; i++ {
				hairLine(c, prevX[i], prevY[i], xs[i], ys[i], mesh, 0.30*fade)
			}
		}
		// this ridge hides what is behind it
		_, base := terProject(0, r, 0, x0, x1, yFront, yHorizon, hgt)
		solidUnder(c, xs[:], ys[:], base+0.5, uPanel)
		if r == 0 {
			c.FillBetween(xs[:], ys[:], base, mesh, 0.07)
			c.Polyline(xs[:], ys[:], 3, mesh, 0.25)
			c.Polyline(xs[:], ys[:], 1.4, uText, 1)
		} else {
			for i := 0; i+1 < terCols; i++ {
				hairLine(c, xs[i], ys[i], xs[i+1], ys[i+1], mesh, 0.9*fade)
			}
		}
		prevX, prevY = xs, ys
	}
	for _, l := range []struct {
		f float64
		t string
	}{{50, "50"}, {200, "200"}, {1000, "1K"}, {5000, "5K"}, {12000, "12K"}} {
		c.Text(x0+logX(l.f, 0, 1)*(x1-x0), 172, l.t, gfx.Small, uFaint, gfx.Center|gfx.Mid)
	}
	a.knobFlag(c, x0, py0+4, x1, yFront)
	// the newest frame's peak: a small marker over the loudest band
	if m.live {
		bi, bv := 0, -1.0
		for i, v := range t.rows[0] {
			if v > bv {
				bi, bv = i, v
			}
		}
		mx, my := terProject(bi, 0, bv, x0, x1, yFront, yHorizon, hgt)
		c.Circle(mx, my, 2, uText, 1)
		f := 35 * math.Pow(16000.0/35, float64(bi)/(terCols-1))
		lab := fmt.Sprintf("%.0f HZ", f)
		if f >= 1000 {
			lab = fmt.Sprintf("%.1fK", f/1000)
		}
		c.Text(math.Max(x0+14, math.Min(x1-14, mx)), my-8, lab, gfx.Small, uText, gfx.Center|gfx.Mid)
	}

	// ---- readings ------------------------------------------------------
	const rx, rw = 242.0, 72.0
	dash := func(v float64, f string) string {
		if !m.live {
			return "-"
		}
		return fmt.Sprintf(f, v)
	}
	// LOUDNESS: short-term big, momentary as a bar
	c.RoundRect(rx, py0, rw, 46, 8, uPanel, 1)
	c.Text(rx+7, py0+9, "LOUD", gfx.Small, uDim, gfx.Left|gfx.Mid)
	c.Text(rx+rw-7, py0+9, "LUFS", gfx.Small, uFaint, gfx.Right|gfx.Mid)
	lc := uint32(uText)
	if m.live && m.lufsS > -9 {
		lc = uOrange
	}
	c.Text(rx+7, py0+25, dash(m.lufsS, "%.1f"), gfx.Title, lc, gfx.Left|gfx.Mid)
	// momentary bar: -36 .. 0 LUFS, a tick at -14 (a streaming level)
	bx, by, bw := rx+7, py0+38, rw-14
	c.RoundRect(bx, by, bw, 3, 1.5, uBG, 1)
	if m.live {
		fr := math.Max(0, math.Min(1, (m.lufsM+36)/36))
		c.RoundRect(bx, by, bw*fr, 3, 1.5, terTeal, 1)
	}
	c.Line(bx+bw*(22.0/36), by-2, bx+bw*(22.0/36), by+5, 1, uFaint, 1)

	// PEAK + PUNCH
	y := py0 + 50
	c.RoundRect(rx, y, rw, 34, 8, uPanel, 1)
	c.Text(rx+7, y+9, "PEAK", gfx.Small, uDim, gfx.Left|gfx.Mid)
	pc := uint32(uText)
	if m.live && m.peak > -1 {
		pc = uRed
	} else if m.live && m.peak > -6 {
		pc = uOrange
	}
	c.Text(rx+rw-7, y+9, dash(m.peak, "%.1f"), gfx.Label, pc, gfx.Right|gfx.Mid)
	c.Text(rx+7, y+24, "PUNCH", gfx.Small, uDim, gfx.Left|gfx.Mid)
	c.Text(rx+rw-7, y+24, dash(m.punch, "%.0f DB"), gfx.Label, uText, gfx.Right|gfx.Mid)

	// STEREO: correlation dial (-1 left .. +1 right) and width
	y += 38
	c.RoundRect(rx, y, rw, 50, 8, uPanel, 1)
	c.Text(rx+7, y+9, "STEREO", gfx.Small, uDim, gfx.Left|gfx.Mid)
	cx, cy, cr := rx+rw/2, y+38, 20.0
	c.Arc(cx, cy, cr, 3, 180, 360, uBG, 1)
	c.Arc(cx, cy, cr, 3, 180, 270, 0x5A2E2A, 1) // out of phase side
	for _, v := range []float64{-1, 0, 1} {
		ang := math.Pi * (1.5 + v*0.5)
		c.Line(cx+math.Cos(ang)*(cr-5), cy+math.Sin(ang)*(cr-5), cx+math.Cos(ang)*(cr+2), cy+math.Sin(ang)*(cr+2), 1, uFaint, 1)
	}
	if m.live {
		ang := math.Pi * (1.5 + m.corr*0.5)
		nc := uint32(terTeal)
		if m.corr < 0 {
			nc = uRed
		}
		c.Line(cx, cy, cx+math.Cos(ang)*(cr-1), cy+math.Sin(ang)*(cr-1), 1.6, nc, 1)
		c.Circle(cx, cy, 2, nc, 1)
	}
	c.Text(rx+rw-7, y+9, dash(m.width*100, "W %.0f%%"), gfx.Small, uText, gfx.Right|gfx.Mid)

	// ---- balance + key / tempo ------------------------------------------
	by = 185.0
	segs := []struct {
		v   float64
		col uint32
	}{{m.low, knobCols[0]}, {m.mid, knobCols[1]}, {m.high, knobCols[2]}}
	bx, bw = 8.0, 108.0
	c.RoundRect(bx, by-3, bw, 6, 3, uPanel, 1)
	if m.live {
		xx := bx
		for _, s := range segs {
			w := bw * s.v
			if w > 1.5 {
				c.RoundRect(xx, by-3, w-1, 6, 3, s.col, 0.9)
			}
			xx += w
		}
		x := bx + bw + 8
		for i, s := range []string{"L", "M", "H"} {
			x += c.Text(x, by, s, gfx.Small, knobCols[i], gfx.Left|gfx.Mid) + 2
			x += c.Text(x, by, fmt.Sprintf("%.0f", 100*segs[i].v), gfx.Small, uText, gfx.Left|gfx.Mid) + 7
		}
	} else {
		c.Text(bx+bw+8, by, "BALANCE", gfx.Small, uFaint, gfx.Left|gfx.Mid)
	}
	a.terKeyTempo(c, 314, by)

	if a.sq.playing || now.Sub(sp.data) < 300*time.Millisecond || m.live {
		a.animate(now.Add(40 * time.Millisecond))
	}
	a.knobBars(c, 199)
	a.uiBottom(c, "16 LEVELS: BACK TO THE PAGES  ·  LOUDNESS, PUNCH, STEREO OF THE MIX")
}

// terKeyTempo: the KEY and BPM the engine hears, right-aligned at (xr, y).
func (a *app) terKeyTempo(c *gfx.Canvas, xr, y float64) {
	var ina inaData
	if a.dsp != nil {
		a.dsp.inMu.Lock()
		ina = a.dsp.ina
		a.dsp.inMu.Unlock()
	}
	live := time.Since(ina.at) < 1500*time.Millisecond
	kt, bt := "KEY -", "BPM -"
	kc, bc := uint32(uFaint), uint32(uFaint)
	if live && ina.key >= 0 {
		kt = keyText(ina.key)
		if ina.keyConf >= 40 {
			kc = uText
		} else {
			kc = uDim
		}
	}
	if live && ina.bpm > 0 {
		bt = fmt.Sprintf("%.0f BPM", ina.bpm)
		if ina.bpmConf >= 25 {
			bc = uText
		} else {
			bc = uDim
		}
	}
	w := c.Text(xr, y, bt, gfx.Label, bc, gfx.Right|gfx.Mid)
	c.Text(xr-w-10, y, kt, gfx.Label, kc, gfx.Right|gfx.Mid)
}

// hairLine: a cheap 1-pixel line with fractional coverage across its minor
// axis (the mesh draws ~1000 of these a frame).
func hairLine(c *gfx.Canvas, x0, y0, x1, y1 float64, col uint32, a float64) {
	dx, dy := x1-x0, y1-y0
	if math.Abs(dx) >= math.Abs(dy) {
		if x1 < x0 {
			x0, x1, y0, y1 = x1, x0, y1, y0
		}
		if x1-x0 < 0.5 {
			c.Blend(int(x0), int(y0), col, a)
			return
		}
		k := (y1 - y0) / (x1 - x0)
		for x := math.Floor(x0); x <= x1; x++ {
			y := y0 + (x+0.5-x0)*k - 0.5
			fy := math.Floor(y)
			f := y - fy
			c.Blend(int(x), int(fy), col, a*(1-f))
			c.Blend(int(x), int(fy)+1, col, a*f)
		}
		return
	}
	if y1 < y0 {
		x0, x1, y0, y1 = x1, x0, y1, y0
	}
	k := (x1 - x0) / (y1 - y0)
	for y := math.Floor(y0); y <= y1; y++ {
		x := x0 + (y+0.5-y0)*k - 0.5
		fx := math.Floor(x)
		f := x - fx
		c.Blend(int(fx), int(y), col, a*(1-f))
		c.Blend(int(fx)+1, int(y), col, a*f)
	}
}

// solidUnder: paint everything between the ridge and its baseline (opaque),
// so ridges in front hide those behind.
func solidUnder(c *gfx.Canvas, xs, ys []float64, base float64, col uint32) {
	for i := 0; i+1 < len(xs); i++ {
		xa, xb := xs[i], xs[i+1]
		for x := int(math.Ceil(xa)); float64(x) < xb; x++ {
			if x < 0 || x >= c.W {
				continue
			}
			t := (float64(x) + 0.5 - xa) / (xb - xa)
			y := ys[i] + (ys[i+1]-ys[i])*t
			for py := int(math.Ceil(y)); float64(py) <= base && py < c.H; py++ {
				if py >= 0 {
					c.Pix[py*c.W+x] = col
				}
			}
		}
	}
}

// aWeight: the A-weighting curve in dB at f Hz (IEC 61672), so the balance
// reads the way the ear hears it rather than by raw energy (which is always
// mostly bass).
func aWeight(f float64) float64 {
	f2 := f * f
	ra := 12194.0 * 12194.0 * f2 * f2 /
		((f2 + 20.6*20.6) * math.Sqrt((f2+107.7*107.7)*(f2+737.9*737.9)) * (f2 + 12194.0*12194.0))
	return 20*math.Log10(ra) + 2.0
}
