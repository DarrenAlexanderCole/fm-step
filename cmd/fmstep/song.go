package main

import (
	"fmt"
	"math"
	"strings"
	"time"

	"fmstep/internal/gfx"
	"fmstep/internal/seq"
)

// SONG (0.9.57): SEQ's third face, the arranger. The song is a row of
// sections, each a pattern played a number of times; the engine plays them
// in order and stops at the end (so a whole song records to the MIXTAPE in
// one take).
//
//	pads        drop the bank's pattern in after the picked section
//	PAD BANK    the next pattern bank (A-H)
//	DATA        pick a section
//	K1 / K2     the picked section's PATTERN / REPEATS
//	K3          MOVE the picked section earlier / later
//	ERASE       take the picked section out
//	PLAY        the song, from the picked section (PLAY elsewhere: patterns as before)

type songUI struct {
	sel      int  // the picked section
	on       bool // the engine is playing the song
	sec, rep int  // where it is (-1: not in the song)
	ended    bool // the song came to its end
}

func (a *app) songFace() bool { return a.mode == modeStep && a.sq.face == faceSong }

func (a *app) songSend() {
	for _, l := range a.proj.SongCmds() {
		a.dsp.send("%s", l)
	}
	a.sq.projDirty = true
	a.dirty = true
}

func (a *app) songClampSel() {
	a.sng.sel = max(0, min(len(a.proj.Song)-1, a.sng.sel))
}

// sectBars: a section's length in bars (a bar = 16 steps; at least one)
func (a *app) sectBars(s seq.Section) float64 {
	return math.Max(1.0/16, float64(a.proj.Pat[s.Pat].Len)/16) * float64(s.Reps)
}

func (a *app) songPad(idx int) {
	if len(a.proj.Song) >= seq.SongMax {
		a.say(fmt.Sprintf("THE SONG IS FULL (%d SECTIONS)", seq.SongMax))
		return
	}
	pat := a.sq.patBank*seq.PatBank + idx
	at := 0
	if len(a.proj.Song) > 0 {
		a.songClampSel()
		at = a.sng.sel + 1
	}
	song := append([]seq.Section{}, a.proj.Song[:at]...)
	song = append(song, seq.Section{Pat: pat, Reps: 1})
	a.proj.Song = append(song, a.proj.Song[at:]...)
	a.sng.sel = at
	a.songSend()
	empty := ""
	if !a.proj.Pat[pat].HasNotes() {
		empty = "  (EMPTY PATTERN)"
	}
	a.say(fmt.Sprintf("SECTION %d: %s%s  ·  K2: REPEATS  ·  ERASE: TAKE OUT", at+1, patName(pat), empty))
	a.paintPads()
}

func (a *app) songErase() {
	if len(a.proj.Song) == 0 {
		a.say("THE SONG IS EMPTY  ·  PADS: DROP PATTERNS IN")
		return
	}
	a.songClampSel()
	gone := a.proj.Song[a.sng.sel]
	a.proj.Song = append(a.proj.Song[:a.sng.sel:a.sng.sel], a.proj.Song[a.sng.sel+1:]...)
	a.songClampSel()
	a.songSend()
	a.say(fmt.Sprintf("TOOK OUT %s X%d  ·  %d SECTIONS LEFT", patName(gone.Pat), gone.Reps, len(a.proj.Song)))
	a.paintPads()
}

func (a *app) songData(dir int) {
	if len(a.proj.Song) == 0 {
		return
	}
	a.sng.sel = max(0, min(len(a.proj.Song)-1, a.sng.sel+dir))
	s := a.proj.Song[a.sng.sel]
	a.say(fmt.Sprintf("SECTION %d OF %d: %s X%d", a.sng.sel+1, len(a.proj.Song), patName(s.Pat), s.Reps))
	a.dirty = true
}

// songKnobAt: what knob k sets on the picked section (its pick-up key) and
// where that is, 0..1: K1 PATTERN, K2 REPEATS 1..16, K3 its place in the song
func (a *app) songKnobAt(k int) (string, float64) {
	s := a.proj.Song[a.sng.sel]
	switch k {
	case 0:
		return fmt.Sprintf("song%d:pat", a.sng.sel), float64(s.Pat) / float64(seq.Patterns-1)
	case 1:
		return fmt.Sprintf("song%d:reps", a.sng.sel), float64(s.Reps-1) / 15
	}
	return "song:move", float64(a.sng.sel) / math.Max(1, float64(len(a.proj.Song)-1))
}

// songKnob: 0.16.3: pick-up (a step every few clicks stalled at the knob's stops)
func (a *app) songKnob(k, delta int) {
	if len(a.proj.Song) == 0 {
		a.say("PADS: DROP PATTERNS IN FIRST")
		return
	}
	a.songClampSel()
	key, n0 := a.songKnobAt(k)
	v, ok := a.knobPick(k, delta, key, n0)
	if !ok {
		return
	}
	s := &a.proj.Song[a.sng.sel]
	switch k {
	case 0:
		p := int(math.Round(v * float64(seq.Patterns-1)))
		if p == s.Pat {
			return
		}
		s.Pat = p
		a.say(fmt.Sprintf("SECTION %d: %s", a.sng.sel+1, patName(s.Pat)))
	case 1:
		r := 1 + int(math.Round(v*15))
		if r == s.Reps {
			return
		}
		s.Reps = r
		a.say(fmt.Sprintf("SECTION %d: %s X%d", a.sng.sel+1, patName(s.Pat), s.Reps))
	case 2:
		to := int(math.Round(v * float64(len(a.proj.Song)-1)))
		if to == a.sng.sel {
			return
		}
		sec := a.proj.Song[a.sng.sel]
		song := append(a.proj.Song[:a.sng.sel:a.sng.sel], a.proj.Song[a.sng.sel+1:]...)
		song = append(song[:to:to], append([]seq.Section{sec}, song[to:]...)...)
		a.proj.Song, a.sng.sel = song, to
		a.say(fmt.Sprintf("MOVED %s TO %d OF %d", patName(sec.Pat), to+1, len(song)))
	}
	a.songSend()
}

// songPlay: PLAY in SONG plays the song from the picked section
func (a *app) songPlay() bool {
	if !a.songFace() {
		if a.sng.on {
			a.dsp.send("SONGON 0")
			a.sng.on = false
		}
		return false
	}
	if len(a.proj.Song) == 0 {
		a.say("THE SONG IS EMPTY  ·  PADS: DROP PATTERNS IN")
		return true
	}
	a.songClampSel()
	a.songSend()
	a.dsp.send("SONGON 1 %d", a.sng.sel)
	a.dsp.send("PLAY")
	a.sng.on, a.sng.ended, a.sng.sec, a.sng.rep = true, false, a.sng.sel, 0
	a.sq.playing, a.sq.posPat = true, -1
	a.sq.tPlayed = true
	from := ""
	if a.sng.sel > 0 {
		from = fmt.Sprintf(" FROM SECTION %d", a.sng.sel+1)
	}
	a.say("PLAYING THE SONG" + from + "  ·  IT STOPS AT THE END")
	return true
}

func (a *app) songLine(l string) bool {
	switch {
	case strings.HasPrefix(l, "SONGPOS "):
		fmt.Sscanf(l, "SONGPOS %d %d", &a.sng.sec, &a.sng.rep)
		a.dirty = true
		return true
	case l == "SONGEND":
		a.sng.ended = true
		a.say("END OF THE SONG")
		a.dirty = true
		return true
	}
	return false
}

func (a *app) paintSongPads() {
	for pad := 0; pad < seq.PatBank; pad++ {
		i := a.sq.patBank*seq.PatBank + pad
		inSong, picked := false, false
		for k, s := range a.proj.Song {
			inSong = inSong || s.Pat == i
			picked = picked || (k == a.sng.sel && s.Pat == i)
		}
		switch {
		case a.sq.playing && a.sq.posPat == i:
			a.padColour(pad, 0, 127, 0)
		case picked:
			a.padColour(pad, 110, 110, 110)
		case inSong:
			a.padColour(pad, 127, 60, 0)
		case a.proj.Pat[i].HasNotes():
			a.padColour(pad, 40, 22, 6)
		default:
			a.padColour(pad, 4, 4, 4)
		}
	}
}

func (a *app) drawSong(c *gfx.Canvas) {
	song := a.proj.Song
	bankCol := func(p int) uint32 {
		return []uint32{uOrange, pLilac, pBlue, pYellow, uLime, 0xF28AB0, 0x5FE8FF, 0xFF8A5C}[p/seq.PatBank%8]
	}
	const ax0, ax1 = 36.0, 312.0
	if len(song) == 0 {
		glass(c, 8, 46, 304, 132, 10, uOrange)
		c.Text(160, 84, "SONG", gfx.Big, uText, gfx.Center|gfx.Mid)
		c.Text(160, 106, "PADS DROP THIS BANK'S PATTERNS IN, IN THE ORDER", gfx.Small, uDim, gfx.Center|gfx.Mid)
		c.Text(160, 118, "THEY PLAY  ·  PAD BANK: BANK "+bankName(a.sq.patBank), gfx.Small, uDim, gfx.Center|gfx.Mid)
		c.Text(160, 140, "PLAY HERE PLAYS THE SONG AND STOPS AT THE END:", gfx.Small, uFaint, gfx.Center|gfx.Mid)
		c.Text(160, 152, "ARM THE MIXTAPE TO RECORD IT IN ONE TAKE", gfx.Small, uFaint, gfx.Center|gfx.Mid)
		a.uiBottom(c, "PADS: DROP A PATTERN IN  ·  PAD BANK: BANK  ·  LEFT: STEPS")
		return
	}
	a.songClampSel()
	total := 0.0
	starts := make([]float64, len(song))
	for i, s := range song {
		starts[i] = total
		total += a.sectBars(s)
	}
	bw := (ax1 - ax0) / total
	// ruler: a tick a bar, numbers every 4 (fewer when the song is long)
	every := 4
	for float64(every)*bw < 18 {
		every *= 2
	}
	for b := 0; float64(b) <= total; b++ {
		x := ax0 + float64(b)*bw
		h := 2.0
		if b%every == 0 {
			h = 4
			if float64(b) < total {
				c.Text(x+1.5, 44, fmt.Sprint(b+1), gfx.Small, uFaint, gfx.Left|gfx.Mid)
			}
		}
		if bw >= 2 || b%every == 0 {
			c.Line(x, 50-h, x, 50, 0.6, uDim, 0.6)
		}
	}
	// the sections
	for i, s := range song {
		x, w := ax0+starts[i]*bw, a.sectBars(s)*bw
		bc := bankCol(s.Pat)
		c.RoundRect(x+0.7, 54, math.Max(1, w-1.4), 26, 4, bc, 0.22)
		one := a.sectBars(seq.Section{Pat: s.Pat, Reps: 1}) * bw
		for r := 1; r < s.Reps; r++ { // repeats: notches
			rx := x + float64(r)*one
			c.Line(rx, 58, rx, 76, 0.8, bc, 0.6)
		}
		if w >= 16 {
			c.Dots(x+4, 57, patName(s.Pat), dotGlyph, 1.1, bc, 0)
		}
		if s.Reps > 1 && w >= 30 {
			c.Text(x+w-4, 73, fmt.Sprintf("X%d", s.Reps), gfx.Small, bc, gfx.Right|gfx.Mid)
		}
		if !a.proj.Pat[s.Pat].HasNotes() && w >= 30 {
			c.Text(x+4, 73, "EMPTY", gfx.Small, uFaint, gfx.Left|gfx.Mid)
		}
		if i == a.sng.sel {
			c.RoundRectLine(x+0.2, 53.5, math.Max(2, w-0.4), 27, 4.5, 1.4, uLime, 1)
		}
	}
	c.Text(8, 67, "SONG", gfx.Small, uDim, gfx.Left|gfx.Mid)
	// track lanes: what each section plays (how full each track is in its pattern)
	for tr := 0; tr < seq.Tracks; tr++ {
		y := 86 + float64(tr)*5.4
		c.Circle(12, y+2, 1.8, tcol(tr), 1)
		if tr == 0 || tr == 8 {
			c.Text(18, y+2.2, map[bool]string{true: "1-8", false: "A-H"}[tr == 0], gfx.Small, uFaint, gfx.Left|gfx.Mid)
		}
		for i, s := range song {
			p := &a.proj.Pat[s.Pat]
			n := 0
			for st := 0; st < p.Len; st++ {
				if p.S[tr][st].On {
					n++
				}
			}
			if n == 0 {
				continue
			}
			d := math.Min(1, float64(n)/math.Max(1, float64(p.Len)/4))
			al := 0.25 + 0.6*d
			if a.proj.Tracks[tr].Muted {
				al = 0.12
			}
			x, w := ax0+starts[i]*bw, a.sectBars(s)*bw
			c.RoundRect(x+0.7, y, math.Max(1, w-1.4), 4, 1.5, tcol(tr), al)
		}
	}
	// the playhead
	play := -1.0
	if a.sng.on && a.sq.playing && a.sng.sec >= 0 && a.sng.sec < len(song) {
		s := song[a.sng.sec]
		one := a.sectBars(seq.Section{Pat: s.Pat, Reps: 1})
		play = starts[a.sng.sec] + float64(a.sng.rep)*one + float64(max(0, a.sq.posStep))/16
		ppx := ax0 + play*bw
		c.Line(ppx, 50, ppx, 174, 1.2, uLime, 0.95)
		c.Poly([]float64{ppx - 3.5, ppx + 3.5, ppx}, []float64{50, 50, 55}, uLime, 1)
		a.animate(time.Now().Add(60 * time.Millisecond))
	}
	secs := func(bars float64) string {
		v := bars * 4 * 60 / math.Max(1, a.proj.G["tempo"])
		return fmt.Sprintf("%d:%02d", int(v)/60, int(v)%60)
	}
	left := fmt.Sprintf("%.0f BARS", total)
	if play >= 0 {
		left = fmt.Sprintf("BAR %.0f / %.0f", math.Floor(play)+1, total)
	} else if a.sng.ended {
		left = "END  ·  " + left
	}
	c.Text(8, 181, left, gfx.Small, uDim, gfx.Left|gfx.Mid)
	pl := math.Max(0, play)
	c.Text(ax1, 181, fmt.Sprintf("%s / %s  ·  %d SECTIONS", secs(pl), secs(total), len(song)), gfx.Small, uDim, gfx.Right|gfx.Mid)
	for k := 0; k < 3; k++ { // 0.16.3: the pick-up shows on the knob bars
		key, n := a.songKnobAt(k)
		cutShow(k, key, n, nil)
	}
	s := song[a.sng.sel]
	mockKnobs(c, [3]string{"PATTERN", "REPEATS", "MOVE"},
		[3]string{patName(s.Pat), fmt.Sprintf("X%d", s.Reps), fmt.Sprintf("%d OF %d", a.sng.sel+1, len(song))},
		[3]float64{float64(s.Pat) / float64(seq.Patterns-1), float64(s.Reps-1) / 15, float64(a.sng.sel) / math.Max(1, float64(len(song)-1))}, -1)
	a.uiBottom(c, "PADS: DROP IN (BANK "+bankName(a.sq.patBank)+")  ·  ERASE: TAKE OUT  ·  PLAY: FROM HERE")
}
