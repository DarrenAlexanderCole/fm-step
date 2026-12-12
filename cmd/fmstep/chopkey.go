package main

// chopkey.go (0.9.49): KEY, a CHOP page after TUNE. The picked pad's sound
// goes across the 16 pads as keys: pad 1 is the sound as it is, the others
// step up (chromatic, or the project's KEY / SCALE). Several at once make a
// chord. K1 OCTAVE, K2 SCALE (CHROMATIC / KEY), K3 ROOT (what note the
// sound is, so the names are right). The key pressed lights on a keyboard
// with sparks coming off it, and its name, interval and pad show in text.

import (
	"fmt"
	"math"
	"time"

	"fmstep/internal/gfx"
)

func init() {
	charDefaults["pkey_oct"] = 0
	charDefaults["pkey_scale"] = 0 // 0 chromatic, 1 the project's KEY
	charDefaults["pkey_root"] = 0  // the sound's own note: C
}

type keyHit struct {
	semi float64
	pad  int
	at   time.Time
	vel  float64
}

// keySemis: pad idx -> semitones from the sound as it is
func (a *app) keySemis(idx int) float64 {
	oct := 12 * math.Round(a.char["pkey_oct"])
	sc := a.scale()
	if a.char["pkey_scale"] < 0.5 || sc.iv == nil {
		return float64(idx) + oct
	}
	n := len(sc.iv)
	// the scale from the project's key, moved so pad 1 is the nearest scale note to the sound itself
	root := int(math.Round(a.proj.G["key_root"]))
	off := ((root-int(math.Round(a.char["pkey_root"])))%12 + 12) % 12
	if off > 6 {
		off -= 12
	}
	return float64(off+sc.iv[idx%n]+12*(idx/n)) + oct
}

func (a *app) keyNoteName(semi float64) string {
	n := 60 + int(math.Round(a.char["pkey_root"])) + int(semi)
	return noteName(max(0, min(127, n)))
}

// keyNote (0.9.52): the sample track's note for a key: 64 + semitones
// (the engine plays its notes 52-127 as the track's key pad, pitched)
func keyNote(semi float64) int { return max(52, min(127, 64+int(math.Round(semi)))) }

// keyPlay (0.9.52): a key down / up on sample track 8+b, through the sequencer
// path, so SEQ RECORD records it and the pattern plays it back
func (a *app) keyPlay(b, idx int, vel float64, on bool) {
	t := 8 + b
	note := keyNote(a.keySemis(idx))
	rec := a.sq.recArm && a.sq.playing
	cur := a.proj.Track
	switch {
	case on && rec:
		a.dsp.lines([]string{fmt.Sprintf("U %d", t), fmt.Sprintf("R %d %.3f", note, vel), fmt.Sprintf("U %d", cur)})
	case on:
		a.dsp.send("N %d %.3f %d", note, vel, t)
	case rec:
		a.dsp.lines([]string{fmt.Sprintf("U %d", t), fmt.Sprintf("r %d", note), fmt.Sprintf("U %d", cur)})
	default:
		a.dsp.lines([]string{fmt.Sprintf("U %d", t), fmt.Sprintf("O %d", note), fmt.Sprintf("U %d", cur)})
	}
	if on {
		a.addHit(t, note, vel, max(0, a.sq.posStep), 16)
	}
}

// keyPad: a pad on the KEY page. true: taken.
// 0.9.52: it plays through the pad's track (SEQ RECORD records it; the track
// then keeps its keys); SHIFT + pad tunes the pad to that key for good.
func (a *app) keyPad(idx int, vel byte, on bool) bool {
	if a.smp.view != smpShaper || a.pui.page != pageKey || a.pui.track || a.smp.ask >= 0 {
		return false
	}
	i := a.padSel()
	if a.pslot(i).empty() {
		return false
	}
	b := a.pads.trk // 0.11.0: KEY is kept per track (any of its 128 pads)
	semi := a.keySemis(idx)
	if on && a.shift { // apply: the pad itself is tuned to this key
		a.util.shiftUsed = true
		s := a.pslot(i)
		s.Pitch = math.Max(-24, math.Min(24, s.Pitch+math.Round(semi)))
		a.padSend(i)
		a.padsChanged()
		a.say(fmt.Sprintf("%s TUNED %+d ST  ·  NOW %+d (TUNE)", slotName(i), int(math.Round(semi)), int(s.Pitch)))
		return true
	}
	if !on {
		if a.pui.keyDown[idx] {
			a.keyPlay(b, idx, 0, false)
		}
		a.pui.keyDown[idx] = false
		a.paintPads()
		return true
	}
	if a.pads.keys[b] != 0 && a.pads.keys[b] != i+1 { // the kept keys follow the pad on this page
		a.pads.keys[b] = i + 1
		a.padsChanged()
	}
	if a.sq.recArm && a.sq.playing && a.pads.keys[b] == 0 { // recorded keys need the track to keep them
		a.pads.keys[b] = i + 1
		a.padsChanged()
		a.say(fmt.Sprintf("RECORDING KEYS  ·  TRACK %d NOW PLAYS %s AS KEYS (PUSH: BACK TO PADS)", 9+b, a.pslot(i).Name))
	}
	a.keySend(b, i)
	v := float64(vel) / 127
	a.keyPlay(b, idx, v, true)
	a.pui.keyDown[idx] = true
	a.pui.keyHits = append(a.pui.keyHits, keyHit{semi, idx, time.Now(), v})
	if len(a.pui.keyHits) > 24 {
		a.pui.keyHits = a.pui.keyHits[len(a.pui.keyHits)-24:]
	}
	a.paintPads()
	a.dirty = true
	return true
}

// keyKeep (0.9.52): PUSH on KEY: the pad's track plays this pad as keys
// everywhere (the play view, SEQ RECORD, the pattern) / back to the pads
func (a *app) keyKeep() {
	b, i := a.pads.trk, a.padSel()
	if a.pads.keys[b] == i+1 {
		a.pads.keys[b] = 0
		a.keySend(b, -1)
		a.say(fmt.Sprintf("TRACK %d: THE PADS ARE PADS AGAIN", 9+b))
	} else {
		a.pads.keys[b] = i + 1
		a.keySend(b, i)
		a.say(fmt.Sprintf("TRACK %d PLAYS %s AS KEYS  ·  PUSH: BACK TO PADS", 9+b, a.pslot(i).Name))
	}
	a.padsChanged()
	a.paintPads()
	a.dirty = true
}

// keyedNote (0.9.52): the play view on a sample track that keeps keys
func (a *app) keyedNote(idx int) (int, bool) {
	t := a.proj.Track
	if t < 8 || t > 15 || a.pads.keys[t-8] == 0 {
		return 0, false
	}
	a.keySend(t-8, a.pads.keys[t-8]-1)
	return keyNote(a.keySemis(idx)), true
}

// keyKnobN: KEY's knob k as 0..1 (K1 OCTAVE -1..3, K2 CHROMATIC / SCALE, K3 ROOT)
func (a *app) keyKnobN(k int) float64 {
	switch k {
	case 0:
		return (math.Round(a.char["pkey_oct"]) + 1) / 4
	case 1:
		return math.Round(a.char["pkey_scale"])
	}
	return math.Round(a.char["pkey_root"]) / 11
}

// keyKnob: 0.16.3: pick-up (a step every 6 clicks stalled at the knob's stops)
func (a *app) keyKnob(k, delta int) {
	v, ok := a.knobPick(k, delta, fmt.Sprintf("pkey:%d", k), a.keyKnobN(k))
	if !ok {
		return
	}
	switch k {
	case 0:
		o := math.Round(v*4) - 1
		if o == math.Round(a.char["pkey_oct"]) {
			return
		}
		a.char["pkey_oct"] = o
		a.say(fmt.Sprintf("KEY  ·  OCTAVE %+d", int(o)))
	case 1:
		sc := math.Round(v)
		if sc == math.Round(a.char["pkey_scale"]) {
			return
		}
		a.char["pkey_scale"] = sc
		if sc > 0.5 {
			a.say("KEY  ·  THE PADS PLAY " + a.keyName())
		} else {
			a.say("KEY  ·  CHROMATIC: A SEMITONE A PAD")
		}
	case 2:
		r := math.Round(v * 11)
		if r == math.Round(a.char["pkey_root"]) {
			return
		}
		a.char["pkey_root"] = r
		a.say("KEY  ·  THE SOUND IS A " + noteNames12[int(r)])
	}
	a.saveCharacter()
	a.paintPads()
	a.dirty = true
}

func (a *app) paintKeyPads() {
	c := trackColours[a.sampleTrack()]
	sc := a.scale()
	for i := 0; i < 16; i++ {
		semi := int(math.Round(a.keySemis(i)))
		rootish := ((semi%12)+12)%12 == 0
		if a.char["pkey_scale"] > 0.5 && sc.iv != nil {
			rootish = i%len(sc.iv) == 0
		}
		switch {
		case a.pui.keyDown[i]:
			a.padColour(i, 127, 127, 127)
		case rootish:
			r, g, b := scale7(c, 0.9)
			a.padColour(i, r, g, b)
		default:
			r, g, b := scale7(c, 0.22)
			a.padColour(i, r, g, b)
		}
	}
}

func (a *app) drawKeyPage(c *gfx.Canvas) {
	i := a.padSel()
	s := a.pslot(i)
	col := tcol(a.sampleTrack())
	btnLegend(c, [3]string{"TUNE", "TRACK", "EQ"}, -1)
	a.padTitle(c, i)
	for k := 0; k < 3; k++ { // 0.16.3: the pick-up shows on the knob bars
		cutShow(k, fmt.Sprintf("pkey:%d", k), a.keyKnobN(k), nil)
	}
	glass(c, 8, 58, 304, 116, 10, col)
	// the sound, faint, behind
	wave := a.padWave(i, 288)
	for k, v := range wave {
		x := 16 + float64(k)
		c.Line(x, 80-v*12, x, 80+v*12, 1, col, 0.12)
	}
	// the keyboard: two octaves from the lowest pad's C
	lo := a.keySemis(0)
	base := int(math.Floor((lo+a.char["pkey_root"])/12))*12 - int(a.char["pkey_root"]) // semis of the C at or below pad 1
	const kx0, kx1, ky0, ky1 = 20.0, 300.0, 118.0, 168.0
	white := []int{0, 2, 4, 5, 7, 9, 11}
	ww := (kx1 - kx0) / 14
	keyX := map[int]float64{} // semi -> centre x
	isBlack := map[int]bool{}
	for o := 0; o < 2; o++ {
		for wi, pc := range white {
			x := kx0 + float64(o*7+wi)*ww
			keyX[base+o*12+pc] = x + ww/2
		}
		for _, pc := range []int{1, 3, 6, 8, 10} {
			keyX[base+o*12+pc] = kx0 + float64(o*7)*ww + []float64{1, 2, 0, 4, 5, 0, 6}[map[int]int{1: 0, 3: 1, 6: 3, 8: 4, 10: 5}[pc]]*ww
			isBlack[base+o*12+pc] = true
		}
	}
	down := map[int]bool{}
	padOn := map[int]bool{}
	for p := 0; p < 16; p++ {
		semi := int(math.Round(a.keySemis(p)))
		padOn[semi] = true
		if a.pui.keyDown[p] {
			down[semi] = true
		}
	}
	for o := 0; o < 2; o++ {
		for wi, pc := range white {
			semi := base + o*12 + pc
			x := kx0 + float64(o*7+wi)*ww
			fill, al := uint32(uText), 0.14
			if padOn[semi] {
				al = 0.32
			}
			if down[semi] {
				fill, al = col, 1
			}
			c.RoundRect(x+0.8, ky0, ww-1.6, ky1-ky0, 2, fill, al)
			if (pc == 0) && !down[semi] {
				c.Text(x+ww/2, ky1-6, noteName(max(0, 60+int(a.char["pkey_root"])+semi)), gfx.Small, uDim, gfx.Center|gfx.Mid)
			}
		}
	}
	for semi, b := range isBlack {
		if !b {
			continue
		}
		x := keyX[semi]
		fill, al := uint32(uBG), 1.0
		if down[semi] {
			fill = col
		}
		c.RoundRect(x-ww*0.32, ky0, ww*0.64, (ky1-ky0)*0.6, 1.5, fill, al)
		bc := uint32(uFaint)
		if padOn[semi] {
			bc = uDim
		}
		c.RoundRectLine(x-ww*0.32, ky0, ww*0.64, (ky1-ky0)*0.6, 1.5, 0.8, bc, 1)
	}
	// sparks: each hit throws particles up out of its key, fading over 0.8 s
	now := time.Now()
	var last *keyHit
	for k := range a.pui.keyHits {
		h := &a.pui.keyHits[k]
		age := now.Sub(h.at).Seconds()
		if age > 0.9 {
			continue
		}
		last = h
		x, ok := keyX[int(math.Round(h.semi))]
		if !ok {
			x = kx0 + (kx1-kx0)*math.Max(0, math.Min(1, (h.semi-float64(base))/24))
		}
		f := age / 0.9
		for p := 0; p < 9; p++ {
			ang := -math.Pi/2 + (float64(p)-4)*0.28 + 0.15*math.Sin(float64(h.pad*7+p))
			r := 6 + f*(34+18*h.vel)*(0.6+0.4*math.Abs(math.Sin(float64(p*3+h.pad))))
			px, py := x+math.Cos(ang)*r, ky0-2+math.Sin(ang)*r
			c.Circle(px, py, 1.8*(1-f)+0.4, col, (1-f)*0.95)
			if p%3 == 0 {
				c.Line(x, ky0-2, px, py, 0.6, col, (1-f)*0.25)
			}
		}
		c.Glow(x, ky0, 10+8*(1-f), col, 0.35*(1-f))
	}
	if last == nil && len(a.pui.keyHits) > 0 {
		last = &a.pui.keyHits[len(a.pui.keyHits)-1]
	}
	// the text: the note, the interval, the pad
	if last != nil {
		c.Text(18, 72, a.keyNoteName(last.semi), gfx.Title, uText, gfx.Left|gfx.Mid)
		held := []string{}
		for p := 0; p < 16; p++ {
			if a.pui.keyDown[p] {
				held = append(held, a.keyNoteName(a.keySemis(p)))
			}
		}
		info := fmt.Sprintf("%+d ST  ·  PAD %d  ·  VEL %d", int(math.Round(last.semi)), last.pad+1, int(last.vel*127+0.5))
		if len(held) > 1 {
			info = fmt.Sprintf("CHORD  %v", held)
		}
		c.Text(18, 92, info, gfx.Small, uDim, gfx.Left|gfx.Mid)
	} else {
		c.Text(160, 78, "PLAY THE PADS: "+s.Name+" ACROSS THE KEYS", gfx.Small, uDim, gfx.Center|gfx.Mid)
	}
	mode := "CHROMATIC"
	if a.char["pkey_scale"] > 0.5 {
		mode = a.keyName()
	}
	c.Text(302, 72, mode, gfx.Small, uDim, gfx.Right|gfx.Mid)
	c.Text(302, 84, "SOUND IS "+noteNames12[int(a.char["pkey_root"])], gfx.Small, uFaint, gfx.Right|gfx.Mid)
	if !now.Add(-900 * time.Millisecond).After(a.lastKeyHit()) {
		a.animate(now.Add(40 * time.Millisecond))
	}
	mockKnobs(c, [3]string{"OCTAVE", "SCALE", "ROOT"},
		[3]string{fmt.Sprintf("%+d", int(a.char["pkey_oct"])), map[bool]string{true: "KEY", false: "CHROMATIC"}[a.char["pkey_scale"] > 0.5], noteNames12[int(a.char["pkey_root"])]},
		[3]float64{(a.char["pkey_oct"] + 1) / 4, a.char["pkey_scale"], (a.char["pkey_root"] + 1) / 12}, a.smpHot())
	if a.pads.keys[a.pads.trk] == i+1 {
		c.RoundRect(18, 100, 96, 13, 6.5, col, 0.9)
		c.Text(66, 106.5, fmt.Sprintf("KEPT ON TRACK %d", a.sampleTrack()+1), gfx.Small, uBG, gfx.Center|gfx.Mid)
	}
	a.uiBottom(c, "PUSH: KEEP AS KEYS  ·  SHIFT + PAD: TUNE THE PAD TO IT  ·  SEQ REC: RECORD")
}

func (a *app) lastKeyHit() time.Time {
	if n := len(a.pui.keyHits); n > 0 {
		return a.pui.keyHits[n-1].at
	}
	return time.Time{}
}
