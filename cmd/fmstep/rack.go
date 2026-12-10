package main

// The RACK (0.9.25, PAD FX). 0.9.41: MASTER (the bus) and GLOBAL (the project).
//
//   DATA turn        pick a slot: A, B, MASTER
//   K1               A / B: which effect (DUB DELAY, REVERB, SPACE ECHO) · MASTER: TAPE DRIVE
//   K2 · K3          that effect's settings
//   PAD FX / middle  back to play
//
// On the mixer, K3 sets the send that is showing (A or B); DATA push flips it.

import (
	"fmt"
	"math"
	"strings"
	"time"

	"fmstep/internal/gfx"
	"fmstep/internal/seq"
)

var rackFx = []string{"DUB DELAY", "REVERB", "SPACE ECHO", "CHORUS", "PHASER", "CRUSH"}

func init() {
	// 0.9.26: six effects, index/5 (0.9.25's send_a_fx / send_b_fx are migrated)
	charDefaults["rack_a"] = 0   // A: dub delay
	charDefaults["rack_b"] = 0.2 // B: reverb
	charDefaults["space_amt"] = 0.55
	charDefaults["rack_chorus_rate"] = 0.35
	charDefaults["rack_chorus_depth"] = 0.6
	charDefaults["rack_phaser_rate"] = 0.3
	charDefaults["rack_phaser_fb"] = 0.5
	charDefaults["rack_crush_bits"] = 0.4
	charDefaults["rack_crush_rate"] = 0.4
	// 0.9.27 MASTER: bus compressor and limiter (off until switched on)
	for k, v := range map[string]float64{"mc_on": 0, "mc_thresh": 0.6, "mc_ratio": 0.12, "mc_attack": 0.3, "mc_release": 0.2, "mc_makeup": 0.2,
		"lim_on": 0, "lim_ceiling": 0.95, "lim_release": 0.15} {
		charDefaults[k] = v
	}
}

func fxIdx(v float64) int { return max(0, min(len(rackFx)-1, int(math.Round(v*5)))) }

// migrateRack: a 0.9.25 character.json (send_a_fx / send_b_fx: 0, 0.5, 1)
func migrateRack(m map[string]float64) {
	for old, nw := range map[string]string{"send_a_fx": "rack_a", "send_b_fx": "rack_b"} {
		if v, ok := m[old]; ok {
			if _, has := m[nw]; !has {
				m[nw] = float64(max(0, min(2, int(math.Round(v*2))))) / 5
			}
		}
	}
}

var (
	pSendAFx = param{key: "rack_a", label: "EFFECT", max: 1, steps: 6, show: func(v float64) string { return rackFx[fxIdx(v)] }}
	pSendBFx = param{key: "rack_b", label: "EFFECT", max: 1, steps: 6, show: func(v float64) string { return rackFx[fxIdx(v)] }}
	pChRate  = cont("rack_chorus_rate", "RATE")
	pChDepth = cont("rack_chorus_depth", "DEPTH")
	pPhRate  = cont("rack_phaser_rate", "RATE")
	pPhFb    = cont("rack_phaser_fb", "RESONANCE")
	pCrBits  = cont("rack_crush_bits", "CRUSH")
	pCrRate  = cont("rack_crush_rate", "DOWNSAMPLE")
	pSpace   = cont("space_amt", "AMOUNT")
	pRvSize  = cont("reverb_size", "SIZE")
	pRvTone  = cont("reverb_tone", "TONE")
	pTDrive  = cont("tape_drive", "TAPE DRIVE")
	pGlue    = cont("glue", "GLUE")
	pTAge    = cont("tape_age", "AGE")
	pNone    = param{key: "", label: "", max: 1, show: func(float64) string { return "" }}
	pMcThr   = param{key: "mc_thresh", label: "THRESH", max: 1, show: func(v float64) string { return fmt.Sprintf("%.0f DB", -30+30*v) }}
	pMcRatio = param{key: "mc_ratio", label: "RATIO", max: 1, show: func(v float64) string { return fmt.Sprintf("%.1f:1", 1.5+8.5*v) }}
	pMcAtk   = param{key: "mc_attack", label: "ATTACK", max: 1, show: func(v float64) string { return fmt.Sprintf("%.0f MS", 1+99*v) }}
	pMcRel   = param{key: "mc_release", label: "RELEASE", max: 1, show: func(v float64) string { return fmt.Sprintf("%.0f MS", 30+970*v) }}
	pMcMk    = param{key: "mc_makeup", label: "MAKEUP", max: 1, show: func(v float64) string { return fmt.Sprintf("+%.1f DB", 12*v) }}
	pLimCeil = param{key: "lim_ceiling", label: "CEILING", max: 1, show: func(v float64) string { return fmt.Sprintf("%.1f DB", -6+6*v) }}
	pLimRel  = param{key: "lim_release", label: "RELEASE", max: 1, show: func(v float64) string { return fmt.Sprintf("%.0f MS", 10+490*v) }}
)

// 0.9.41: the RACK has two sides (the middle screen button flips them):
//
//	MASTER  the master bus: LEVEL, COMP, LIMITER (comp and limiter off until switched on)
//	GLOBAL  the project's settings: GROOVE, KEY, USB, DUB DELAY, REVERB, WARMTH, TAPE
//
// The sends' effects are fixed again (A: dub delay, B: reverb); their own
// settings are on GLOBAL, the tracks' sends on the mixer.
var (
	pBusLevel = param{key: "bus_level", label: "LEVEL", max: 1, show: func(v float64) string { return fmt.Sprintf("%+.1f DB", busDb(v)) }}
	pDlyTone  = cont("delay_tone", "TONE")
	pDrift    = cont("drift", "DRIFT")
	pChorus   = cont("chorus", "CHORUS")
	pSoftness = cont("softness", "SOFTNESS")
	pHiss     = cont("hiss", "HISS")
	pCrackle  = cont("crackle", "CRACKLE")
	pDlyAmt   = amtParam("delay_amt")
	pRvAmt    = amtParam("reverb_amt")
	pWarmAmt  = amtParam("warmth_amt")
	pTapeAmt  = amtParam("tape_amt")
	// 0.15.1 one room: how big, and how much of it reaches the mix (the tracks' places and speakers are on the mixer)
	pRoomSize = param{key: "room_size", label: "SIZE", max: 1, show: func(v float64) string {
		switch {
		case v < 0.3:
			return fmt.Sprintf("BOOTH %d", pct2(v))
		case v < 0.7:
			return fmt.Sprintf("STUDIO %d", pct2(v))
		}
		return fmt.Sprintf("HALL %d", pct2(v))
	}}
	pRoomAmt = amtParam("room_amt")
)

// amtParam (0.9.42): K3 on DUB DELAY, REVERB, WARMTH and TAPE: how much
// reaches the master. 0 is OFF, and that is where they start.
func amtParam(key string) param {
	return param{key: key, label: "AMOUNT", max: 1, show: func(v float64) string {
		if v < 0.005 {
			return "OFF"
		}
		return pct(v)
	}}
}

func busDb(v float64) float64 { return -24 + 30*v }

type rackRow struct {
	tag, name string
	col       uint32
	p         [3]*param
	alt       [3]*param
}

var masterRows = []rackRow{
	{"V", "MASTER LEVEL", uLime, [3]*param{&pBusLevel, &pNone, &pNone}, [3]*param{}},
	{"C", "MASTER COMP", 0x5FE8FF, [3]*param{&pMcThr, &pMcRatio, &pMcAtk}, [3]*param{&pMcRel, nil, &pMcMk}},
	{"L", "LIMITER", uRed, [3]*param{&pLimCeil, &pLimRel, &pNone}, [3]*param{}},
}

var globalRows = []rackRow{
	{"G", "GROOVE", uLime, [3]*param{&pTempo, &pSwing, &pQuant}, [3]*param{}},
	{"K", "KEY", pLilac, [3]*param{&pKeyRoot, &pKeyScale, &pNone}, [3]*param{}},
	{"U", "USB LEVEL", pBlue, [3]*param{&pUsbLevel, &pNone, &pNone}, [3]*param{}},
	{"D", "DUB DELAY", knobCols[1], [3]*param{&pDlyDiv, &pFeedback, &pDlyAmt}, [3]*param{&pDlyTone, nil, nil}},
	{"R", "REVERB", knobCols[2], [3]*param{&pRvSize, &pRvTone, &pRvAmt}, [3]*param{}},
	{"W", "WARMTH", uOrange, [3]*param{&pDrift, &pChorus, &pWarmAmt}, [3]*param{&pSoftness, nil, nil}},
	{"T", "TAPE", pYellow, [3]*param{&pTDrive, &pTAge, &pTapeAmt}, [3]*param{&pGlue, &pHiss, &pCrackle}},
	{"O", "ROOM", pBlue, [3]*param{&pRoomSize, &pSpeaker, &pRoomAmt}, [3]*param{nil, &pRoomPos}}, // 0.15.1; 0.15.3: K2 the selected track's SPEAKER, SHIFT: where it stands
	{"M", "MUTE GROUPS", uOrange, [3]*param{&pGrpStart, &pGrpScope, &pNone}, [3]*param{}},        // 0.10.3
	{"S", "USB LINK", pBlue, [3]*param{&pScreenUsb, &pNone, &pNone}, [3]*param{}},                // 0.12.0
	{"I", "MIDI IN", pLilac, [3]*param{&pNone, &pNone, &pNone}, [3]*param{}},                     // 0.13.0
}

// 0.10.3 MUTE GROUPS (GLOBAL): the group a new pad sound starts in (the pads
// of a group on a track cut each other, so a track's sounds don't pile up),
// and PUSH moves the pads already there into it, on this track or on all.
const rowRoom = 7 // 0.15.1

const rowMuteGroups = 8

const rowScreenUsb = 9 // 0.12.0
const rowMidiIn = 10   // 0.13.0

var (
	pGrpStart = param{key: "pad_group_start", label: "START IN", max: 8, steps: 9, show: func(v float64) string {
		if v < 0.5 {
			return "OFF"
		}
		return fmt.Sprintf("GROUP %d", int(math.Round(v)))
	}}
	pGrpScope = param{key: "pad_group_scope", label: "PUSH MOVES", max: 1, steps: 2, show: func(v float64) string {
		if v > 0.5 {
			return "ALL TRACKS"
		}
		return "THIS TRACK"
	}}
)

func init() {
	charDefaults["pad_group_start"] = 1 // sample pads start in group 1: one sound at a time per track
	charDefaults["pad_group_scope"] = 0
}

func (a *app) padGroupStart() int {
	if a.char == nil {
		return 0
	}
	return max(0, min(8, int(math.Round(a.char["pad_group_start"]))))
}

// padGroupsMove: PUSH on MUTE GROUPS: every pad with a sound, on this sample
// track (or all eight), into the START IN group
func (a *app) padGroupsMove() {
	a.padsInit()
	g := a.padGroupStart()
	all := a.char["pad_group_scope"] > 0.5
	lo, hi := trackSlot(a.sampleTrack(), 0), trackSlot(a.sampleTrack(), trackPads) // 0.11.0: all 8 banks of the track
	if all {
		lo, hi = 0, padSlots
	}
	n := 0
	for i := lo; i < hi; i++ {
		s := a.pslot(i)
		if s.empty() {
			continue
		}
		s.Group = g
		a.padSend(i)
		n++
	}
	a.padsChanged()
	where := fmt.Sprintf("TRACK %d", a.sampleTrack()+1)
	if all {
		where = "ALL SAMPLE TRACKS"
	}
	if g == 0 {
		a.say(fmt.Sprintf("MUTE GROUPS OFF  ·  %d PADS ON %s PLAY TOGETHER", n, where))
	} else {
		a.say(fmt.Sprintf("%d PADS ON %s MOVED TO GROUP %d  ·  THEY CUT EACH OTHER", n, where, g))
	}
	a.log("PAD_GROUPS_MOVE group=%d all=%t pads=%d", g, all, n)
	a.dirty = true
}

func (a *app) rackRows() []rackRow {
	if a.ui.rackFace == 1 {
		return globalRows
	}
	return masterRows
}

func (a *app) rackSel() *int {
	if a.ui.rackFace == 1 {
		return &a.ui.globSlot
	}
	return &a.ui.rackSlot
}

// rackParams: what K1-K3 do on the picked row.
func (a *app) rackParams() [3]*param {
	rows := a.rackRows()
	sel := a.rackSel()
	*sel = max(0, min(len(rows)-1, *sel))
	r := rows[*sel]
	ps := r.p
	if r.p[1] == &pSpeaker && seq.IsSample(a.proj.Track) { // 0.15.3: a sample track has no speaker
		ps[1] = &pNone
	}
	if a.shift {
		for k := 0; k < 3; k++ {
			if r.alt[k] != nil {
				ps[k] = r.alt[k]
			}
		}
	}
	return ps
}

func (a *app) rackData(d int) {
	sel := a.rackSel()
	*sel = max(0, min(len(a.rackRows())-1, *sel+d))
	a.accum = [3]float64{}
	a.dirty = true
}

// rackFlip: the middle button: MASTER <-> GLOBAL
func (a *app) rackFlip() {
	a.ui.rackFace = 1 - a.ui.rackFace
	a.accum = [3]float64{}
	a.say(map[int]string{0: "MASTER  ·  LEVEL, COMP, LIMITER", 1: "GLOBAL  ·  GROOVE, KEY, EFFECTS"}[a.ui.rackFace])
	a.dirty = true
}

// sendFx: the effect a send feeds (0 A, 1 B), for the mixer.
func (a *app) sendFx(s int) string {
	if s == 0 {
		return rackFx[fxIdx(a.val("rack_a"))]
	}
	return rackFx[fxIdx(a.val("rack_b"))]
}

func (a *app) rowInfo(r rackRow) string {
	if r.tag == "I" && a.mi != nil { // 0.13.0
		a.mi.mu.Lock()
		np := len(a.mi.ports)
		a.mi.mu.Unlock()
		s := "NOTHING IN"
		if np > 0 {
			s = fmt.Sprintf("%d IN", np)
		}
		if a.mi.learn {
			s = "LEARNING"
		}
		return fmt.Sprintf("%s  ·  %d LEARNED", s, len(a.mi.links))
	}
	if r.p[2] != nil && r.p[2].label == "AMOUNT" && a.val(r.p[2].key) < 0.005 {
		return "OFF  ·  K3 TO TURN UP"
	}
	var parts []string
	for k := 0; k < 3; k++ {
		if r.p[k].key == "" {
			continue
		}
		v := a.val(r.p[k].key)
		parts = append(parts, r.p[k].show(v))
	}
	return strings.Join(parts, "  ·  ")
}

func (a *app) drawRack(c *gfx.Canvas) {
	face := a.ui.rackFace
	title := map[int]string{0: "MASTER", 1: "GLOBAL"}[face]
	c.Text(10, 33, title, gfx.Big, uText, gfx.Left|gfx.Mid)
	segTabs(c, 310, 33, []string{"MASTER", "GLOBAL"}, face, uLime)
	rows := a.rackRows()
	sel := *a.rackSel()
	if face == 0 {
		a.dsp.pads.mu.Lock()
		gr, grAt := a.dsp.pads.mgr, a.dsp.pads.mgrAt
		a.dsp.pads.mu.Unlock()
		a.dsp.specMu.Lock()
		pk := math.Max(a.dsp.peakL, a.dsp.peakR)
		a.dsp.specMu.Unlock()
		for i, r := range rows {
			y := 46 + float64(i)*40
			glass(c, 8, y, 304, 34, 6, r.col)
			if i == sel {
				c.RoundRectLine(6, y-1.5, 308, 37, 7, 1.2, uText, 0.85)
			}
			c.RoundRect(14, y+8, 18, 18, 5, r.col, 0.9)
			c.Text(23, y+17, r.tag, gfx.Small, uBG, gfx.Center|gfx.Mid)
			c.Text(40, y+11, r.name, gfx.Small, uText, gfx.Left|gfx.Mid)
			c.Text(40, y+24, a.rowInfo(r), gfx.Small, uDim, gfx.Left|gfx.Mid)
			switch i {
			case 0: // what leaves the bus (SAMPLE IN from MIX takes this)
				db := 20 * math.Log10(math.Max(1e-5, pk))
				for j := 0; j < 16; j++ {
					th := -42 + float64(j)*3
					lit := db >= th
					cc, al := uint32(uFaint), 0.6
					if lit {
						cc, al = uLime, 1
						if th > -6 {
							cc = pYellow
						}
						if th > -3 {
							cc = uRed
						}
					}
					c.RoundRect(196+float64(j)*7, y+12, 5, 10, 1, cc, al)
				}
			default:
				k := i - 1
				key := []string{"mc_on", "lim_on"}[k]
				on := a.val(key) > 0.5
				c.RoundRect(204, y+11, 22, 12, 6, uPanel2, 1)
				if on {
					c.RoundRect(204, y+11, 22, 12, 6, r.col, 0.9)
					c.Circle(220, y+17, 4.5, uBG, 1)
				} else {
					c.Circle(210, y+17, 4.5, uDim, 1)
					c.Text(258, y+17, "OFF", gfx.Small, uFaint, gfx.Center|gfx.Mid)
				}
				db := 0.0
				if on && time.Since(grAt) < 400*time.Millisecond && gr[k] > 0 {
					db = -20 * math.Log10(gr[k])
				}
				for j := 0; j < 10 && on; j++ {
					lit := float64(j) < db*1.5
					cc, al := uint32(uFaint), 0.6
					if lit {
						cc, al = r.col, 1
					}
					c.RoundRect(236+float64(j)*7, y+12, 5, 10, 1, cc, al)
				}
			}
		}
	} else {
		for i, r := range rows {
			y := 42 + float64(i)*13.6 // 0.15.1: eleven rows (0.13.0: 15 for ten)
			if i == sel {
				glass(c, 8, y, 304, 12.4, 5, r.col)
				c.RoundRectLine(7, y-0.5, 306, 13.4, 5.5, 1.1, uText, 0.85)
			} else {
				c.RoundRect(8, y, 304, 12.4, 5, uPanel, 0.8)
			}
			y -= 2.8 // the labels sit on the slimmer row's middle
			c.RoundRect(13, y+3, 14, 12, 4, r.col, 0.9)
			c.Text(20, y+9, r.tag, gfx.Small, uBG, gfx.Center|gfx.Mid)
			c.Text(33, y+9, r.name, gfx.Small, uText, gfx.Left|gfx.Mid)
			c.Text(306, y+9, a.rowInfo(r), gfx.Small, uDim, gfx.Right|gfx.Mid)
			if r.tag == "U" { // 0.9.43: what goes out over USB-C, lights by the label
				pk := 0.0
				if a.dsp != nil {
					pk = math.Float64frombits(a.dsp.usbPeak.Load())
				}
				if pk >= a.usbHold || time.Since(a.usbHoldAt) > 1500*time.Millisecond {
					a.usbHold, a.usbHoldAt = pk, time.Now()
				}
				db := -120.0
				if a.usbHold > 1e-6 {
					db = 20 * math.Log10(a.usbHold)
				}
				for j := 0; j < 12; j++ {
					th := -48 + float64(j)*4
					cc, al := uint32(uFaint), 0.7
					if db >= th {
						cc, al = uLime, 1
						if th >= -12 {
							cc = pYellow
						}
						if th >= -4 {
							cc = uRed
						}
					}
					c.RoundRect(100+float64(j)*6, y+5, 4, 8, 1, cc, al)
				}
			}
		}
	}
	a.animate(time.Now().Add(150 * time.Millisecond))
	ps := a.rackParams()
	var labels, vals [3]string
	var norms [3]float64
	for k := 0; k < 3; k++ {
		if ps[k].key == "" {
			continue
		}
		v := a.val(ps[k].key)
		labels[k], vals[k], norms[k] = ps[k].label, ps[k].show(v), ps[k].norm(v)
	}
	kk, _ := a.turning()
	mockKnobs(c, labels, vals, norms, kk)
	hint := "DATA: ROW  ·  MIDDLE: GLOBAL  ·  SAMPLING THE MIX TAKES THIS LEVEL"
	if face == 1 {
		hint = "DATA: ROW  ·  MIDDLE: MASTER  ·  FOR THE WHOLE PROJECT"
		switch sel {
		case 3:
			hint = "K3 AMOUNT TO THE MASTER  ·  SHIFT + K1  TONE"
		case 4:
			hint = "K3 AMOUNT TO THE MASTER  ·  TRACKS SEND ON THE MIXER"
		case 5:
			hint = "K3 AMOUNT  ·  SHIFT + K1  SOFTNESS"
		case 6:
			hint = "K3 AMOUNT  ·  SHIFT: GLUE · HISS · CRACKLE"
		case rowRoom:
			hint = fmt.Sprintf("K1 SIZE · K2 T%d SPEAKER · SHIFT + K2 T%d IN THE ROOM · K3 AMOUNT", a.proj.Track+1, a.proj.Track+1)
			if seq.IsSample(a.proj.Track) {
				hint = fmt.Sprintf("K1 SIZE · SHIFT + K2 T%d IN THE ROOM · K3 AMOUNT", a.proj.Track+1)
			}
		case rowMuteGroups:
			hint = "K1 NEW PAD SOUNDS START IN  ·  PUSH: MOVE THE PADS THERE"
		case rowMidiIn: // 0.13.0
			if a.mi != nil && a.mi.learn {
				hint = "MIDI LEARN: MOVE A CONTROL, THEN TURN K1-K3 OR PRESS PLAY / STOP / REC  ·  PUSH: DONE"
			} else {
				n := 0
				if a.mi != nil {
					n = len(a.mi.links)
				}
				hint = fmt.Sprintf("%s  ·  PUSH: MIDI LEARN (%d)  ·  SHIFT + PUSH: FORGET", a.midiPortsLine(), n)
			}
		case rowScreenUsb:
			hint = "PUSH: ON / OFF  ·  SCREEN, LOGS AND UPDATES ON A COMPUTER ON USB-C"
			if a.cast != nil {
				hint = "ON YOUR COMPUTER OPEN " + a.cast.URL + "  ·  PUSH: OFF"
			}
		}
	} else if sel > 0 {
		hint = "PUSH: ON / OFF  ·  OFF UNTIL YOU SWITCH IT ON"
		if sel == 1 {
			hint += "  ·  SHIFT: RELEASE · MAKEUP"
		}
	}
	a.uiBottom(c, hint)
}

// glass: an acrylic panel: see-through fill, a faint tint, a bright top edge.
func glass(c *gfx.Canvas, x, y, w, h, r float64, tint uint32) {
	c.RoundRect(x, y, w, h, r, 0x121411, 0.78)
	c.RoundRect(x, y, w, h, r, tint, 0.06)
	c.RoundRectLine(x, y, w, h, r, 1, tint, 0.45)
	c.Line(x+r, y+1.2, x+w-r, y+1.2, 1, 0xFFFFFF, 0.16)
	c.Line(x+1.2, y+r, x+1.2, y+h*0.45, 1, 0xFFFFFF, 0.08)
}

func pct2(v float64) int { return int(v*99 + 0.5) }

// rackPush: DATA push on MASTER switches the comp / limiter
func (a *app) rackPush() {
	if a.ui.rackFace == 1 && a.ui.globSlot == rowMuteGroups { // 0.10.3
		a.padGroupsMove()
		return
	}
	if a.ui.rackFace == 1 && a.ui.globSlot == rowScreenUsb { // 0.12.0
		a.castToggle()
		return
	}
	if a.ui.rackFace == 1 && a.ui.globSlot == rowMidiIn { // 0.13.0
		a.midiLearnToggle()
		return
	}
	if a.ui.rackFace != 0 {
		return
	}
	key := map[int]string{1: "mc_on", 2: "lim_on"}[a.ui.rackSlot]
	if key == "" {
		return
	}
	v := 1.0
	if a.val(key) > 0.5 {
		v = 0
	}
	a.setVal(key, v)
	a.saveCharacter()
	a.say(map[string]string{"mc_on": "MASTER COMP", "lim_on": "LIMITER"}[key] + map[bool]string{true: " ON", false: " OFF"}[v > 0.5])
	a.dirty = true
}
