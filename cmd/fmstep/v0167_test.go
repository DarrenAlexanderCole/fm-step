package main

// 0.16.7: the INSTRUMENT page's families. K1 runs through the family's
// engines; SHIFT + K1 picks PLAITS, REDUX or OGFM.
// FMSTEP_SHOTS=dir go test ./cmd/fmstep -run TestFamilies saves the pages.

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"

	"fmstep/internal/panel"
	"fmstep/internal/seq"
	"fmstep/internal/sound"
)

func famApp(t *testing.T) *app {
	a := &app{scr: panel.NewMemScreen(320, 240), held: map[int]int{}, user: t.TempDir(), dsp: &dsp{in: nopWC{io.Discard}}}
	a.proj = seq.Default()
	a.preset = &a.proj.Tracks[0].Sound
	a.char = map[string]float64{}
	for k, v := range charDefaults {
		a.char[k] = v
	}
	a.tourDone = true
	for i, ft := range faderTargets {
		a.fxNow[i], a.fxGoal[i] = ft.neutral, ft.neutral
	}
	a.pageIdx = pageIndex("INSTRUMENT")
	a.instLoad(0, 0)
	return a
}

func famShot(t *testing.T, a *app, name string) {
	dir := os.Getenv("FMSTEP_SHOTS")
	a.dirty = true
	a.draw()
	if dir == "" {
		return
	}
	img := image.NewRGBA(image.Rect(0, 0, 320, 240))
	for y := 0; y < 240; y++ {
		for x := 0; x < 320; x++ {
			v := a.scr.RGB(x, y)
			img.Set(x, y, color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255})
		}
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	png.Encode(f, img)
	f.Close()
}

// turn a knob from one end to the other, a click at a time
func sweep(a *app, k int, up bool) {
	from, to, d := 0, 127, 1
	if !up {
		from, to, d = 127, 0, -1
	}
	a.onKnob(k, from)
	for v := from; v != to+d; v += d {
		a.onKnob(k, v)
	}
}

func TestFamilies(t *testing.T) {
	a := famApp(t)
	if f := a.instFam(); f != sound.FamRedux {
		t.Fatalf("NERD is in family %d, want REDUX", f)
	}
	famShot(t, a, "1-redux-nerd")

	// K1 runs through REDUX only: the top is its last instrument, never a Plaits model
	sweep(a, 0, true)
	redux := sound.FamEngines(sound.FamRedux)
	if e := a.preset.P["engine"]; e != redux[len(redux)-1] {
		t.Fatalf("K1 to the top: engine %v, want %v", e, redux[len(redux)-1])
	}
	famShot(t, a, "2-redux-june")
	sweep(a, 0, false)
	if e := a.preset.P["engine"]; e != 24 {
		t.Fatalf("K1 to the bottom: engine %v, want 24 (NERD)", e)
	}

	// SHIFT + K1 down: PLAITS, a fresh sound on ANALOG, the mixer kept
	a.preset.P["level"] = 0.33
	a.shift = true
	sweep(a, 0, false)
	a.shift = false
	if e := a.preset.P["engine"]; e != 8 || a.instFam() != sound.FamPlaits {
		t.Fatalf("PLAITS: engine %v family %d, want 8 / PLAITS", e, a.instFam())
	}
	if a.preset.P["level"] != 0.33 {
		t.Fatalf("level %v, want the track's 0.33 kept", a.preset.P["level"])
	}
	famShot(t, a, "3-plaits-analog")

	// K1 now runs through all 24 Plaits models (picked up at ANALOG on the way)
	seen := map[float64]bool{}
	for _, up := range []bool{true, false} {
		from, to, d := 0, 127, 1
		if !up {
			from, to, d = 127, 0, -1
		}
		for v := from; v != to+d; v += d {
			a.onKnob(0, v)
			seen[a.preset.P["engine"]] = true
		}
		if up {
			if a.preset.P["engine"] != 23 {
				t.Fatalf("K1 to the top on PLAITS: engine %v, want 23", a.preset.P["engine"])
			}
			famShot(t, a, "4-plaits-hihat")
		}
	}
	if len(seen) != 24 || a.preset.P["engine"] != 0 {
		t.Fatalf("K1 on PLAITS reached %d models, ending on %v; want 24, ending on 0", len(seen), a.preset.P["engine"])
	}
	famShot(t, a, "5-plaits-va")

	// SHIFT + K1 up: through REDUX (NERD loads on the way) to OGFM, which has
	// no engine yet, so it only shows; the REDUX sound stays
	a.shift = true
	sweep(a, 0, true)
	a.shift = false
	if a.instFam() != sound.FamOGFM || a.preset.P["engine"] != 24 {
		t.Fatalf("OGFM: family %d engine %v, want OGFM shown and NERD kept", a.instFam(), a.preset.P["engine"])
	}
	if p := a.cur(0); p.key != "_none" {
		t.Fatalf("K1 on an empty OGFM is %q, want nothing", p.key)
	}
	famShot(t, a, "6-ogfm-coming")

	// SHIFT + K1 back to the middle: REDUX, NERD with its first sound
	a.shift = true
	a.onKnob(0, 64)
	a.shift = false
	if a.instFam() != sound.FamRedux || a.preset.P["engine"] != 24 || a.famView[0] != 0 {
		t.Fatalf("back to REDUX: family %d engine %v view %d", a.instFam(), a.preset.P["engine"], a.famView[0])
	}
}

// Old projects keep their engine numbers: each engine's family is fixed.
func TestFamilyOfEngines(t *testing.T) {
	for e := 0; e < sound.InstBase+len(sound.InstNames); e++ { // every instrument so far is REDUX
		want := sound.FamPlaits
		if e >= 24 {
			want = sound.FamRedux
		}
		if f := sound.Family(float64(e)); f != want {
			t.Errorf("engine %d: family %d, want %d", e, f, want)
		}
	}
	if n := len(sound.FamEngines(sound.FamPlaits)) + len(sound.FamEngines(sound.FamRedux)) + len(sound.FamEngines(sound.FamOGFM)); n != len(engineNames) {
		t.Errorf("the families hold %d engines, engineNames %d", n, len(engineNames))
	}
}

// The engine and the app agree on how many instruments there are, and each
// has a def, its factory sounds, a name and a family.
func TestInstrumentCountsMatch(t *testing.T) {
	src, err := os.ReadFile("../../dsp/instruments.h")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`kInstCount = (\d+)`).FindSubmatch(src)
	if m == nil {
		t.Fatal("kInstCount not found in dsp/instruments.h")
	}
	n, _ := strconv.Atoi(string(m[1]))
	got := fmt.Sprint(len(sound.InstNames), len(sound.InstOwnName), len(sound.InstSounds), len(instDefs), len(sound.InstFam))
	if want := fmt.Sprint(n, n, n, n, n); got != want {
		t.Fatalf("names, own-name, sounds, defs, families = %s; the engine has %d", got, n)
	}
}

// 0.16.8 JUNE: its pages, and every factory sound loads on K2.
func TestJunePages(t *testing.T) {
	a := famApp(t)
	a.instLoad(8, 0)
	if a.instFam() != sound.FamRedux || a.preset.P["engine"] != 32 {
		t.Fatalf("JUNE: family %d engine %v", a.instFam(), a.preset.P["engine"])
	}
	famShot(t, a, "7-june-instrument")
	a.pageIdx = pageIndex("VOICE")
	if pages[a.pageIdx].title != "JUNE" || a.cur(0).label != "FREQ" {
		t.Fatalf("VOICE: %q %q", pages[a.pageIdx].title, a.cur(0).label)
	}
	famShot(t, a, "8-june-voice")
	a.pageIdx = pageIndex("OSCILLATOR")
	for l, want := range []string{"DCO", "PWM", "LFO", "VCF + VCA"} {
		a.oscLayerSel[a.proj.Track] = l
		a.syncPages()
		if got := pages[a.pageIdx].title; got != want {
			t.Fatalf("layer %d: %q, want %q", l, got, want)
		}
		famShot(t, a, fmt.Sprintf("9-june-osc%d", l+1))
	}
	for i, p := range sound.InstSounds[8] {
		a.instLoad(8, i)
		if a.preset.Name != p.Name {
			t.Fatalf("sound %d: %q", i, a.preset.Name)
		}
	}
}

// 0.17.0: every instrument's every factory sound loads, and its pages draw (VOICE and each
// OSCILLATOR layer) without a panic; drum machines' pieces each get their own def.
func TestEveryInstrumentPage(t *testing.T) {
	a := famApp(t)
	for k := range sound.InstNames {
		for i, p := range sound.InstSounds[k] {
			a.pageIdx = pageIndex("INSTRUMENT")
			a.instLoad(k, i)
			if a.preset.Name != p.Name || a.instKind() != k {
				t.Fatalf("%s sound %d: loaded %q kind %d", sound.InstNames[k], i, a.preset.Name, a.instKind())
			}
			a.dirty = true
			a.draw()
			a.pageIdx = pageIndex("VOICE")
			a.syncPages()
			a.dirty = true
			a.draw()
			a.pageIdx = pageIndex("OSCILLATOR")
			for l := range a.idef(k).osc {
				a.oscLayerSel[a.proj.Track] = l
				a.syncPages()
				a.dirty = true
				a.draw()
			}
			a.oscLayerSel[a.proj.Track] = 0
		}
	}
	a.pageIdx = pageIndex("INSTRUMENT")
	a.instLoad(len(sound.InstNames)-1, 0)
	famShot(t, a, "10-redux-last")
}
