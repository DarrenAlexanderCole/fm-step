package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"
	"time"

	"fmstep/internal/controls"
	"fmstep/internal/gfx"
	"fmstep/internal/sound"
)

// 0.9.41: oscillator layers on the middle button, smooth shapes, GAIN + COMP,
// the RACK's MASTER / GLOBAL sides, KEY + SCALE, no SHIFT sheet.
func TestOscLayersMiddleButton(t *testing.T) {
	a := newTestApp(t)
	a.tourDone = true
	a.setMode(modePlay)
	a.ui.scope = 0
	a.selectTrack(5)
	a.instLoad(5, 0) // MOD26 (0.14.0; was MONO SYNTH)
	a.pageIdx = pageIndex("OSCILLATOR")
	if a.cur(0).key != "o1" || pages[a.pageIdx].title != "VCO 1" {
		t.Fatalf("osc 1: %q %q", a.cur(0).key, pages[a.pageIdx].title)
	}
	a.onButton(controls.BtnScreenMiddle, true)
	if a.cur(0).key != "x10" || a.cur(2).label != "LEVEL" || pages[a.pageIdx].title != "VCO 2" {
		t.Fatalf("osc 2: %q", a.cur(0).key)
	}
	before := a.preset.P["x10"]
	a.onKnob(0, 10)
	a.onKnob(0, 120)
	if a.preset.P["x10"] == before {
		t.Fatal("K1 did not shape OSC 2")
	}
	a.onButton(controls.BtnScreenMiddle, true)
	a.onButton(controls.BtnScreenMiddle, true)
	a.onButton(controls.BtnScreenMiddle, true) // MOD26 has 4 layers: VCO 1-3, MOD
	if a.cur(0).key != "o1" {
		t.Fatal("did not wrap to VCO 1")
	}
	if a.ui.scope != 0 {
		t.Fatal("the middle button turned the scope on")
	}
	// 0.9.43: SHIFT knobs start at K3 (two-hand reach): MOD26's GLIDE on SHIFT + K3
	a.shift = true
	if a.cur(2).label != "GLIDE" {
		t.Fatalf("SHIFT+K3 %q", a.cur(2).label)
	}
	a.shift = false
	// shapes are smooth (no steps) and named in between
	if a.cur(0).steps != 0 || shapeName(0.5) != "SAW" || shapeName(0.6) != "SAW>SQUARE" || shapeName(1) != "PULSE 8%" {
		t.Fatal(shapeName(0.6), shapeName(1))
	}
	// FM: six operators (0.14.5, the DX7's)
	a.instLoad(6, 0)
	a.oscLayerSel[a.proj.Track] = 0
	for i := 1; i < 6; i++ {
		a.onButton(controls.BtnScreenMiddle, true)
	}
	if pages[a.pageIdx].title != "OP 6" || a.cur(0).label != "RATIO" {
		t.Fatalf("FM %q", pages[a.pageIdx].title)
	}
	// WAVY: six layers too, the last its filter envelope
	a.instLoad(7, 0)
	a.oscLayerSel[a.proj.Track] = 0
	for i := 1; i < 6; i++ {
		a.onButton(controls.BtnScreenMiddle, true)
	}
	if pages[a.pageIdx].title != "FILT EG" || a.ui.scope != 0 {
		t.Fatalf("WAVY %q", pages[a.pageIdx].title)
	}
	// INSTRUMENT K2 steps through as many sounds as the synth has
	a.instLoad(0, 0)
	a.pageIdx = pageIndex("INSTRUMENT")
	a.syncPages()
	if n := a.cur(1).count(); n != len(sound.InstSounds[0]) || n < 6 {
		t.Fatalf("NERD sounds %d", n)
	}
}

func TestISoundDebounce(t *testing.T) {
	a := newTestApp(t)
	a.tourDone = true
	a.selectTrack(2)
	a.instLoad(2, 0)
	a.preset.P["v1"] = 0.123 // a tweak a reload would throw away
	for i := 0; i < 20; i++ {
		a.setVal("_isound", 0)
	}
	if a.preset.P["v1"] != 0.123 {
		t.Fatal("the same sound was loaded again")
	}
	a.setVal("_isound", 1)
	if a.isound[2] != 1 || a.preset.Name != sound.InstSounds[2][1].Name {
		t.Fatalf("sound 2 not loaded: %q", a.preset.Name)
	}
}

func TestRackMasterGlobal(t *testing.T) {
	a := newTestApp(t)
	a.tourDone = true
	a.setMode(modePlay)
	a.shift = true
	a.onButton(controls.BtnPadFX, true)
	a.shift = false
	if a.mode != modeRack || a.ui.rackFace != 0 {
		t.Fatalf("mode %d face %d", a.mode, a.ui.rackFace)
	}
	if a.knobParam(0).key != "bus_level" {
		t.Fatalf("MASTER K1 %q", a.knobParam(0).key)
	}
	if a.char["mc_on"] != 0 || a.char["lim_on"] != 0 {
		t.Fatal("comp / limiter should start off")
	}
	shotPNG(t, a, "v0941-rack-master")
	a.onButton(controls.BtnScreenMiddle, true)
	if a.mode != modeRack || a.ui.rackFace != 1 || a.knobParam(0).key != "tempo" {
		t.Fatalf("GLOBAL: mode %d face %d k1 %q", a.mode, a.ui.rackFace, a.knobParam(0).key)
	}
	tempo := a.proj.G["tempo"]
	a.onKnob(0, 10)
	a.onKnob(0, 120)
	if a.proj.G["tempo"] == tempo {
		t.Fatal("GLOBAL K1 did not set the tempo")
	}
	shotPNG(t, a, "v0941-rack-global")
	a.rackData(1) // KEY
	a.onKnob(1, 0)
	a.onKnob(1, 1)
	a.onKnob(1, 60)
	if a.proj.G["key_scale"] == 0 {
		t.Fatal("K2 did not pick a scale")
	}
	shotPNG(t, a, "v0941-rack-key")
	for i := 0; i < 5; i++ {
		a.rackData(1)
	}
	if a.knobParam(0).key != "tape_drive" {
		t.Fatalf("TAPE row %q", a.knobParam(0).key)
	}
	shotPNG(t, a, "v0941-rack-tape")
	a.rackData(1) // 0.15.1: ROOM
	if a.knobParam(0).key != "room_size" {
		t.Fatalf("ROOM row %q", a.knobParam(0).key)
	}
	a.rackData(1) // 0.10.3: MUTE GROUPS
	if a.knobParam(0).key != "pad_group_start" {
		t.Fatalf("mute groups row %q", a.knobParam(0).key)
	}
	a.rackData(1) // 0.12.0: USB LINK (0.13.0: then MIDI IN, the last row)
	if a.knobParam(0).key != "screen_usb" {
		t.Fatalf("last row %q", a.knobParam(0).key)
	}
	a.onButton(controls.BtnScreenMiddle, true)
	a.rackData(1)
	a.onButton(controls.BtnDataPush, true)
	if a.char["mc_on"] != 1 {
		t.Fatal("DATA push did not switch the comp on")
	}
}

func TestKeyScalePads(t *testing.T) {
	a := newTestApp(t)
	a.octave = 0
	if a.padNote(0) != 36 || a.padNote(15) != 51 {
		t.Fatal("chromatic changed")
	}
	a.proj.G["key_root"], a.proj.G["key_scale"] = 9, 2 // A MINOR
	want := []int{45, 47, 48, 50, 52, 53, 55, 57}
	for i, w := range want {
		if n := a.padNote(i); n != w {
			t.Fatalf("pad %d: %d, want %d", i+1, n, w)
		}
	}
	if a.keyName() != "A MINOR" || !a.padIsRoot(7) {
		t.Fatal(a.keyName())
	}
}

func TestNoShiftSheet(t *testing.T) {
	a := newTestApp(t)
	a.tourDone = true
	a.onButton(controls.BtnShift, true)
	a.util.shiftAt = time.Now().Add(-2 * time.Second)
	if a.utilShown() {
		t.Fatal("holding SHIFT shows the sheet")
	}
	a.onButton(controls.BtnShift, false)
}

func TestShots0941(t *testing.T) {
	a := newTestApp(t)
	a.tourDone = true
	a.setMode(modePlay)
	a.ui.scope = 0
	for k := 0; k < 8; k++ {
		a.selectTrack(k)
		a.instLoad(k, 0)
		a.pageIdx = pageIndex("OSCILLATOR")
		for l := range instDefs[k].osc {
			a.oscLayerSel[k] = l
			shotPNG(t, a, fmt.Sprintf("v0941-%d-osc%d", k+1, l+1))
		}
		a.pageIdx = pageIndex("VOICE")
		shotPNG(t, a, fmt.Sprintf("v0941-%d-voice", k+1))
	}
	a.selectTrack(2)
	a.instLoad(2, 3) // BIG SUB
	a.pageIdx = pageIndex("GAIN + COMP")
	shotPNG(t, a, "v0941-gaincomp")
	a.preset.P["lfo_shape"] = 0.62
	a.pageIdx = pageIndex("LFO")
	shotPNG(t, a, "v0941-lfo")
	a.selectTrack(3)
	a.instLoad(3, 5) // RADIO STATIC
	a.oscLayerSel[3] = 1
	a.pageIdx = pageIndex("OSCILLATOR")
	shotPNG(t, a, "v0941-noise-static")
}

// 0.9.42: DUB DELAY, REVERB, WARMTH, TAPE: K3 AMOUNT to the master, off at the start
func TestGlobalAmounts(t *testing.T) {
	a := newTestApp(t)
	a.tourDone = true
	for _, k := range []string{"delay_amt", "reverb_amt", "warmth_amt", "tape_amt"} {
		if a.char[k] != 0 {
			t.Fatalf("%s starts at %v", k, a.char[k])
		}
	}
	a.setMode(modeRack)
	a.ui.rackFace = 1
	for row, key := range map[int]string{3: "delay_amt", 4: "reverb_amt", 5: "warmth_amt", 6: "tape_amt"} {
		a.ui.globSlot = row
		if a.knobParam(2).key != key || a.knobParam(2).show(0) != "OFF" {
			t.Fatalf("row %d K3 %q", row, a.knobParam(2).key)
		}
	}
	a.ui.globSlot = 4
	a.onKnob(2, 0)
	a.onKnob(2, 1)
	a.onKnob(2, 80)
	if a.char["reverb_amt"] < 0.5 {
		t.Fatalf("K3 did not turn the reverb up: %v", a.char["reverb_amt"])
	}
	shotPNG(t, a, "v0942-global-reverb")
}

// 0.9.43: FM-STEP's picture in SampleBoot's menu (tools/sampleboot.png).
// FMSTEP_SAMPLEBOOT_PNG=path go test ./cmd/fmstep -run SampleBootPicture
func TestSampleBootPicture(t *testing.T) {
	out := os.Getenv("FMSTEP_SAMPLEBOOT_PNG")
	if out == "" {
		t.Skip("set FMSTEP_SAMPLEBOOT_PNG")
	}
	c := gfx.NewCanvas(320, 240)
	drawIntro(c, 3.0, 0, appVersion)
	img := image.NewRGBA(image.Rect(0, 0, 320, 240))
	for y := 0; y < 240; y++ {
		for x := 0; x < 320; x++ {
			v := c.Pix[y*320+x]
			img.Set(x, y, color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255})
		}
	}
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	png.Encode(f, img)
	f.Close()
}

// 0.9.43
func TestLfoFilterSide(t *testing.T) {
	a := newTestApp(t)
	a.tourDone = true
	a.setMode(modePlay)
	a.ui.scope = 0
	a.selectTrack(1)
	a.instLoad(1, 0)
	a.pageIdx = pageIndex("LFO")
	a.onButton(controls.BtnScreenMiddle, true)
	if a.cur(0).key != "cutoff" || a.cur(1).key != "resonance" || a.cur(2).key != "wobble_depth" || a.ui.scope != 0 {
		t.Fatalf("LFO filter side: %q %q", a.cur(0).key, a.cur(1).key)
	}
	shotPNG(t, a, "v0943-lfo-cutoff")
	a.onButton(controls.BtnScreenMiddle, true)
	if a.cur(0).key != "lfo_shape" {
		t.Fatal("did not flip back")
	}
	a.shift = true
	if a.cur(2).key != "lfo_target" {
		t.Fatal("TARGET not on SHIFT + K3")
	}
	a.shift = false
	// every instrument's SHIFT knob is K3
	for k, d := range instDefs {
		if d.vAlt != 2 {
			t.Errorf("%s VOICE alt on K%d", d.name, d.vAlt+1)
		}
		for _, l := range d.osc {
			if l.alt != nil && l.altK != 2 {
				t.Errorf("%d %s alt on K%d", k, l.name, l.altK+1)
			}
		}
	}
}

func TestGrooveStartsOff(t *testing.T) {
	a := newTestApp(t)
	if a.proj.G["swing"] != 0 || a.proj.G["rec_quant"] != 0 {
		t.Fatalf("swing %v quant %v", a.proj.G["swing"], a.proj.G["rec_quant"])
	}
	if pSwing.show(0) != "OFF" || pQuant.show(0) != "OFF" {
		t.Fatal(pSwing.show(0), pQuant.show(0))
	}
	a.setMode(modeRack)
	a.ui.rackFace = 1
	a.ui.globSlot = 2
	shotPNG(t, a, "v0943-global-usb")
}

func TestPadMuteGroup(t *testing.T) {
	a := newTestApp(t)
	a.tourDone = true
	s := a.pslot(0)
	if s.Group != 0 || groupName(0) != "OFF" {
		t.Fatal("a new pad has a group")
	}
	s.Group = 1
	b, _ := json.Marshal(s)
	var back padSlot
	json.Unmarshal(b, &back)
	if back.Group != 1 {
		t.Fatal("group not saved")
	}
}
