package main

// GRID (piano roll) and SONG (arranger) design mockups, 0.9.48 exploration.
// FMSTEP_MOCK=dir go test -run TestMockGridSong renders them.

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"testing"

	"fmstep/internal/gfx"
)

func mockShot(t *testing.T, a *app, dir, name string) {
	if dir == "" {
		return
	}
	img := image.NewRGBA(image.Rect(0, 0, 320, 240))
	for y := 0; y < 240; y++ {
		for x := 0; x < 320; x++ {
			c := a.scr.RGB(x, y)
			img.Set(x, y, color.RGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), 255})
		}
	}
	f, _ := os.Create(dir + "/" + name + ".png")
	png.Encode(f, img)
	f.Close()
}

type mNote struct {
	step, len, note int
	vel             float64
}

func TestMockGridSong(t *testing.T) {
	dir := os.Getenv("FMSTEP_MOCK")
	a := newTestApp(t)
	a.proj.G["tempo"] = 94
	a.sq.playing, a.sq.posPat, a.sq.posStep = true, 0, 11
	c := a.scr.C

	// ---------------------------------------------------------------- GRID: notes
	a.proj.Track = 4
	a.preset = &a.proj.Tracks[4].Sound
	c.Clear(uBG)
	a.uiHeader(c)
	btnLegend(c, [3]string{"STEPS", "GRID", "SONG"}, 1)
	notes := []mNote{{0, 3, 50, 0.9}, {4, 2, 53, 0.7}, {6, 2, 57, 0.8}, {8, 4, 55, 1}, {12, 2, 53, 0.6}, {14, 2, 50, 0.7},
		{16, 3, 50, 0.9}, {20, 2, 53, 0.65}, {22, 1, 57, 0.8}, {23, 1, 58, 0.5}, {24, 6, 60, 1}, {30, 2, 57, 0.6},
		{8, 4, 59, 0.55}, {24, 6, 64, 0.55}}
	sel := 3
	const kx, gx0, gx1, gy0, gy1 = 8.0, 36.0, 312.0, 46.0, 170.0
	lo, hi := 48, 65 // rows shown
	rows := hi - lo + 1
	rh := (gy1 - gy0) / float64(rows)
	sw := (gx1 - gx0) / 32
	inKey := map[int]bool{0: true, 2: true, 3: true, 5: true, 7: true, 8: true, 10: true} // D minor from D: relative
	ry := func(n int) float64 { return gy1 - float64(n-lo+1)*rh }
	for n := lo; n <= hi; n++ {
		y := ry(n)
		pc := (n - 2 + 12) % 12 // D minor
		black := map[int]bool{1: true, 3: true, 6: true, 8: true, 10: true}[n%12]
		if inKey[pc] {
			c.Rect(gx0, y, gx1-gx0, rh, 0xFFFFFF, 0.035)
		}
		if black {
			c.RoundRect(kx, y+1, 15, rh-2, 1.5, uFaint, 0.9)
		} else {
			c.RoundRect(kx, y+0.5, 24, rh-1, 1.5, uText, 0.22)
		}
		if n%12 == 2 {
			c.Text(kx+22, y+rh/2, fmt.Sprintf("D%d", n/12-1), gfx.Small, uText, gfx.Right|gfx.Mid)
		}
		c.Line(gx0, y, gx1, y, 0.5, 0xFFFFFF, 0.05)
	}
	for s := 0; s <= 32; s++ {
		x := gx0 + float64(s)*sw
		al := 0.06
		if s%4 == 0 {
			al = 0.14
		}
		if s%16 == 0 {
			al = 0.3
		}
		c.Line(x, gy0, x, gy1, 0.6, 0xFFFFFF, al)
	}
	c.Text(gx0+2, gy0-4, "1", gfx.Small, uFaint, gfx.Left|gfx.Mid)
	c.Text(gx0+16*sw+2, gy0-4, "2", gfx.Small, uFaint, gfx.Left|gfx.Mid)
	col := tcol(4)
	for i, n := range notes {
		x, y := gx0+float64(n.step)*sw+0.5, ry(n.note)+0.5
		w := float64(n.len)*sw - 1
		c.RoundRect(x, y, w, rh-1, 2, col, 0.35+0.6*n.vel)
		c.Rect(x+1, y+rh-2.5, (w-2)*n.vel, 1, uBG, 0.6) // velocity sliver
		if i == sel {
			c.RoundRectLine(x-1, y-1, w+2, rh+1, 2.5, 1.4, uLime, 1)
		}
	}
	px := gx0 + float64(a.sq.posStep)*sw
	c.Line(px, gy0, px, gy1, 1, uLime, 0.9)
	// the picked note's tag
	sn := notes[sel]
	tx, ty := gx0+float64(sn.step)*sw, ry(sn.note)+rh+6
	tag := fmt.Sprintf("%s  ·  VEL %d  ·  1/4", noteName(sn.note), int(sn.vel*127))
	tw := gfx.Small.Width(tag) + 10
	c.RoundRect(tx, ty-5, tw, 10, 5, uLime, 1)
	c.Text(tx+5, ty, tag, gfx.Small, uBG, gfx.Left|gfx.Mid)
	// overview: the whole 4-bar pattern, the window on bars 1-2
	oy := 176.0
	c.RoundRect(gx0, oy, gx1-gx0, 8, 2, uPanel2, 1)
	for _, n := range notes {
		x := gx0 + float64(n.step)/64*(gx1-gx0)
		c.Rect(x, oy+7-float64(n.note-lo)/float64(rows)*6, math.Max(1, float64(n.len)/64*(gx1-gx0)), 1, col, 0.8)
		c.Rect(x+(gx1-gx0)/2, oy+7-float64(n.note-lo)/float64(rows)*6, math.Max(1, float64(n.len)/64*(gx1-gx0)), 1, col, 0.5)
	}
	c.RoundRectLine(gx0, oy, (gx1-gx0)/2, 8, 2, 1, uText, 0.7)
	c.Text(kx+12, oy+4, "1-2", gfx.Small, uDim, gfx.Center|gfx.Mid)
	mockKnobs(c, [3]string{"NOTE", "VELOCITY", "LENGTH"}, [3]string{noteName(sn.note), fmt.Sprint(int(sn.vel * 127)), "4 STEPS"},
		[3]float64{float64(sn.note-lo) / float64(rows), sn.vel, 4.0 / 16}, 0)
	a.uiBottom(c, "PADS: STEPS OF THE BAR  ·  DATA: PICK NOTE  ·  SHIFT+DATA: SCROLL")
	mockShot(t, a, dir, "mock-grid-notes")

	// ---------------------------------------------------------------- GRID: pads (a sample track)
	a.proj.Track = 8
	a.preset = &a.proj.Tracks[8].Sound
	c.Clear(uBG)
	a.uiHeader(c)
	btnLegend(c, [3]string{"STEPS", "GRID", "SONG"}, 1)
	names := []string{"KICK", "SNARE", "HAT", "OPEN HAT", "CLAP", "RIM", "BREAK 1", "VOX"}
	hits := map[int][]int{
		0: {0, 7, 10, 16, 23, 26}, 1: {4, 12, 20, 28}, 2: {0, 2, 4, 6, 8, 10, 12, 14, 16, 18, 20, 22, 24, 26, 28, 30},
		3: {6, 14, 22, 30}, 4: {12, 28}, 5: {3, 19, 27}, 6: {0, 16}, 7: {24},
	}
	const lx, ggx0, ggy0, ggy1 = 8.0, 62.0, 46.0, 170.0
	rh2 := (ggy1 - ggy0) / 8
	sw2 := (gx1 - ggx0) / 32
	pc := tcol(8)
	for r := 0; r < 8; r++ {
		y := ggy0 + float64(r)*rh2
		if r%2 == 0 {
			c.Rect(ggx0, y, gx1-ggx0, rh2, 0xFFFFFF, 0.025)
		}
		c.RoundRect(lx, y+1, 50, rh2-2, 3, uPanel2, 1)
		c.Text(lx+4, y+rh2/2, fmt.Sprintf("%02d", r+1), gfx.Small, uFaint, gfx.Left|gfx.Mid)
		c.Text(lx+17, y+rh2/2, names[r], gfx.Small, uDim, gfx.Left|gfx.Mid)
		for _, s := range hits[r] {
			v := 0.55 + 0.45*math.Abs(math.Sin(float64(s*7+r)))
			micro := 0.0
			if s%2 == 1 {
				micro = 0.28 // swing / DILLA drift shows as a nudge
			}
			x := ggx0 + (float64(s)+micro)*sw2
			hh := (rh2 - 4) * v
			c.RoundRect(x+0.8, y+rh2-2-hh, sw2-1.6, hh, 1.5, pc, 0.5+0.5*v)
		}
	}
	for s := 0; s <= 32; s++ {
		x := ggx0 + float64(s)*sw2
		al := 0.05
		if s%4 == 0 {
			al = 0.14
		}
		if s%16 == 0 {
			al = 0.3
		}
		c.Line(x, ggy0, x, ggy1, 0.6, 0xFFFFFF, al)
	}
	c.Line(ggx0+11*sw2, ggy0, ggx0+11*sw2, ggy1, 1, uLime, 0.9)
	// picked hit
	sx, sy := ggx0+7*sw2, ggy0
	c.RoundRectLine(sx, sy+1, sw2, rh2-2, 2, 1.4, uLime, 1)
	tag = "KICK  ·  STEP 8  ·  +28% LATE"
	c.RoundRect(lx, 174, gfx.Small.Width(tag)+10, 10, 5, uLime, 1)
	c.Text(lx+5, 179, tag, gfx.Small, uBG, gfx.Left|gfx.Mid)
	c.Text(gx1, 179, "BARS 1-2 OF 4", gfx.Small, uFaint, gfx.Right|gfx.Mid)
	mockKnobs(c, [3]string{"VELOCITY", "TIMING", "LENGTH"}, [3]string{"112", "+28%", "1 STEP"}, [3]float64{0.88, 0.78, 1.0 / 16}, 1)
	a.uiBottom(c, "PADS: HIT TO ADD ON THE ROW  ·  DATA: ROW  ·  PAD BANK: 9-16")
	mockShot(t, a, dir, "mock-grid-pads")

	// ---------------------------------------------------------------- SONG (arranger)
	a.proj.Track = 4
	a.preset = &a.proj.Tracks[4].Sound
	c.Clear(uBG)
	a.uiHeader(c)
	btnLegend(c, [3]string{"STEPS", "GRID", "SONG"}, 2)
	type sect struct {
		pat, bars, reps int
		name            string
	}
	song := []sect{{0, 2, 2, "INTRO"}, {1, 4, 2, "VERSE"}, {16, 4, 1, "HOOK"}, {1, 4, 1, "VERSE"}, {17, 2, 2, "BREAK"}, {16, 4, 2, "HOOK"}, {2, 2, 1, "OUTRO"}}
	total := 0
	for _, s := range song {
		total += s.bars * s.reps
	}
	const ax0, ax1 = 36.0, 312.0
	bw := (ax1 - ax0) / float64(total)
	bankCol := func(p int) uint32 { return []uint32{uOrange, pLilac, pBlue, pYellow}[p/16%4] }
	// ruler
	for b := 0; b <= total; b++ {
		x := ax0 + float64(b)*bw
		h := 2.0
		if b%4 == 0 {
			h = 4
			if b < total {
				c.Text(x+1.5, 44, fmt.Sprint(b+1), gfx.Small, uFaint, gfx.Left|gfx.Mid)
			}
		}
		c.Line(x, 50-h, x, 50, 0.6, uDim, 0.6)
	}
	// sections lane
	x := ax0
	selS, playBar := 2, 13.4
	for i, s := range song {
		w := float64(s.bars*s.reps) * bw
		bc := bankCol(s.pat)
		c.RoundRect(x+0.7, 54, w-1.4, 26, 4, bc, 0.22)
		for r := 1; r < s.reps; r++ { // repeats: notches
			rx := x + float64(r*s.bars)*bw
			c.Line(rx, 58, rx, 76, 0.8, bc, 0.6)
		}
		c.Dots(x+4, 57, patName(s.pat), dotGlyph, 1.1, bc, 0)
		if s.reps > 1 {
			c.Text(x+w-4, 61, fmt.Sprintf("X%d", s.reps), gfx.Small, bc, gfx.Right|gfx.Mid)
		}
		if w > 30 {
			c.Text(x+4, 73, s.name, gfx.Small, uDim, gfx.Left|gfx.Mid)
		}
		if i == selS {
			c.RoundRectLine(x+0.2, 53.5, w-0.4, 27, 4.5, 1.4, uLime, 1)
		}
		x += w
	}
	c.Text(8, 67, "SONG", gfx.Small, uDim, gfx.Left|gfx.Mid)
	// track lanes: what plays in each section (density from the pattern)
	for tr := 0; tr < 16; tr++ {
		y := 86 + float64(tr)*5.4
		c.Circle(12, y+2, 1.8, tcol(tr), 1)
		if tr == 0 || tr == 8 {
			c.Text(18, y+2.2, map[bool]string{true: "1-8", false: "A-H"}[tr == 0], gfx.Small, uFaint, gfx.Left|gfx.Mid)
		}
		x = ax0
		for si, s := range song {
			w := float64(s.bars*s.reps) * bw
			on := (tr*7+s.pat*3+si)%5 != 0 && !(s.name == "INTRO" && tr < 6) && !(s.name == "BREAK" && tr >= 8 && tr != 14)
			if on {
				d := 0.35 + 0.6*math.Abs(math.Sin(float64(tr*13+s.pat)))
				muted := s.name == "OUTRO" && tr%3 == 0
				al := 0.25 + 0.6*d
				if muted {
					al = 0.12
				}
				c.RoundRect(x+0.7, y, w-1.4, 4, 1.5, tcol(tr), al)
			}
			x += w
		}
	}
	ppx := ax0 + playBar*bw
	c.Line(ppx, 50, ppx, 174, 1.2, uLime, 0.95)
	c.Poly([]float64{ppx - 3.5, ppx + 3.5, ppx}, []float64{50, 50, 55}, uLime, 1)
	secs := func(bars float64) string {
		v := bars * 4 * 60 / a.proj.G["tempo"]
		return fmt.Sprintf("%d:%02d", int(v)/60, int(v)%60)
	}
	c.Text(8, 181, fmt.Sprintf("BAR %.0f / %d", math.Floor(playBar)+1, total), gfx.Small, uDim, gfx.Left|gfx.Mid)
	c.Text(ax1, 181, secs(playBar)+" / "+secs(float64(total))+"  ·  7 SECTIONS", gfx.Small, uDim, gfx.Right|gfx.Mid)
	mockKnobs(c, [3]string{"PATTERN", "REPEATS", "MOVE"}, [3]string{"B1  HOOK", "X1", "3 OF 7"}, [3]float64{17.0 / 128, 1.0 / 8, 3.0 / 7}, 0)
	a.uiBottom(c, "PADS: DROP A PATTERN IN  ·  ERASE: REMOVE  ·  PLAY: FROM HERE")
	mockShot(t, a, dir, "mock-song")
}
