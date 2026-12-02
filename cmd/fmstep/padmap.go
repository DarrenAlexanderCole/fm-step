package main

// PAD MAP (0.9.46): SHIFT + LOOP in CHOP shows what is on each pad of the
// bank, laid out as the pads sit on the MPC (pad 1 bottom left, 16 top
// right): its name, its wave, ONE SHOT / GATE / LOOP, the mute group and
// whether it has effects. Pads play and pick; DATA picks too; PUSH or the
// middle button opens the pad in CHOP; left / right change the bank;
// SHIFT + LOOP again goes to PATTERNS (0.9.48: from PATTERNS, SHIFT + LOOP
// opens the PAD MAP of the bank on screen).

import (
	"fmt"
	"math"
	"time"

	"fmstep/internal/gfx"
)

func (a *app) padMapToggle() {
	if a.smp.view == smpMap {
		a.samplerOpen(smpShaper)
		return
	}
	a.smpEnter(smpMap)
	a.say(fmt.Sprintf("PAD MAP  ·  TRACK %d BANK %s  ·  PUSH: OPEN THE PAD  ·  SHIFT + LOOP: PATTERNS", a.sampleTrack()+1, bankName(a.pads.bank)))
}

func (a *app) padMapButton(b int) {
	switch b {
	case 0, 2:
		d := 1
		if b == 0 {
			d = -1
		}
		a.setPadBank(a.pads.bank + d) // 0.11.0: the track's banks A-H
		a.say(fmt.Sprintf("TRACK %d BANK %s", a.sampleTrack()+1, bankName(a.pads.bank)))
		a.paintPads()
	case 1:
		a.samplerOpen(smpShaper)
	}
}

var modeTags = []string{"1 SHOT", "GATE", "LOOP", "1S LOOP"}

func (a *app) drawPadMap(c *gfx.Canvas) {
	btnLegend(c, [3]string{"< BANK", "OPEN", "BANK >"}, -1)
	t := a.chopTrack()
	col := tcol(t)
	full := 0
	for p := 0; p < 16; p++ {
		if !a.pslot(a.slotIdx(p)).empty() {
			full++
		}
	}
	w := c.Text(10, 46, "PAD MAP", gfx.Big, uText, gfx.Left|gfx.Mid)
	info := fmt.Sprintf("TRACK %d  ·  BANK %s  ·  %d PADS", t+1, bankName(a.pads.bank), full)
	if p := a.proj.Tracks[t].Sound.P; p["tfx_mamt"] > 0 || p["tfx_damt"] > 0 || p["tfx_ramt"] > 0 {
		info += "  ·  TRACK FX"
	}
	c.Text(10+w+8, 47, info, gfx.Small, uDim, gfx.Left|gfx.Mid)
	const x0, y0, cw, ch = 8.0, 56.0, 76.0, 37.0
	now := time.Now()
	for p := 0; p < 16; p++ {
		i := a.slotIdx(p)
		s := a.pslot(i)
		cx := x0 + float64(p%4)*cw
		cy := y0 + float64(3-p/4)*ch // pad 1 bottom left, as on the MPC
		bw, bh := cw-4, ch-4
		sel := p == a.smp.sel
		hit := !a.smp.hitAt[p].IsZero() && now.Sub(a.smp.hitAt[p]) < 250*time.Millisecond
		switch {
		case s.empty():
			c.RoundRect(cx, cy, bw, bh, 5, uPanel, 0.6)
		case hit || a.smp.held[p]:
			c.RoundRect(cx, cy, bw, bh, 5, col, 0.55)
		default:
			c.RoundRect(cx, cy, bw, bh, 5, uPanel, 1)
		}
		if sel {
			c.RoundRectLine(cx, cy, bw, bh, 5, 1.4, shLime, 0.95)
		}
		c.Text(cx+5, cy+7, fmt.Sprint(p+1), gfx.Small, uFaint, gfx.Left|gfx.Mid)
		if s.empty() {
			c.Text(cx+bw/2, cy+bh/2+2, "-", gfx.Small, uFaint, gfx.Center|gfx.Mid)
			continue
		}
		name := s.Name
		if len(name) > 9 {
			name = name[:9]
		}
		c.Text(cx+bw-4, cy+7, name, gfx.Small, uText, gfx.Right|gfx.Mid)
		if wave := a.padWave(i, int(bw-10)); wave != nil { // the wave, small
			mid := cy + 19
			for k, v := range wave {
				x := cx + 5 + float64(k)
				c.Line(x, mid-v*6, x, mid+v*5, 1, col, 0.55)
			}
		}
		if p := a.padPlaying(p); p >= 0 {
			x := cx + 5 + p*(bw-10)
			c.Line(x, cy+12, x, cy+25, 1, shLime, 0.9)
		}
		// tags along the bottom: mode, mute group, effects
		tx := cx + 5
		tag := func(s string, tc uint32) {
			c.Text(tx, cy+bh-5, s, gfx.Small, tc, gfx.Left|gfx.Mid)
			tx += gfx.Small.Width(s) + 5
		}
		tag(modeTags[s.Env.Mode], uDim)
		if s.Group > 0 {
			tag("G"+groupName(s.Group), uOrange)
		}
		if s.Fx != nil && s.Fx.on() {
			tag("FX", shPink)
		}
		if s.Pitch != 0 {
			tag(fmt.Sprintf("%+d", int(math.Round(s.Pitch))), uDim)
		}
	}
	a.uiBottom(c, "PADS: PLAY + PICK  ·  PUSH / MIDDLE: OPEN  ·  LEFT / RIGHT: BANK  ·  SHIFT + LOOP: BACK")
}
