package main

// 0.11.0: each sample track (9-16) holds 8 banks of 16 pads (128 pads,
// 1024 in all). PAD BANK pages A-H on the track; the track stays. Mute
// groups, pad mutes and solos cover the track's 128 pads.

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fmstep/internal/controls"
	"fmstep/internal/seq"
)

func TestPadNotes(t *testing.T) {
	seen := map[int]bool{}
	for p := 0; p < seq.TrackPads; p++ {
		n := seq.PadNote(p)
		if seen[n] || seq.NotePad(n) != p || n > seq.MaxPadNote {
			t.Fatalf("pad %d: note %d back %d", p, n, seq.NotePad(n))
		}
		if n >= 52 && n < 128 {
			t.Fatalf("pad %d on a KEY note %d", p, n)
		}
		seen[n] = true
	}
	if seq.PadNote(0) != 36 || seq.PadNote(15) != 51 || seq.PadNote(16) != 144 {
		t.Fatal("bank A stays on 36-51; bank B starts at 144")
	}
	for n := 52; n < 128; n++ {
		if seq.NotePad(n) != -1 {
			t.Fatalf("note %d is a key, not a pad", n)
		}
	}
}

func TestPadBitsJSON(t *testing.T) {
	var b seq.PadBits
	if json.Unmarshal([]byte("8"), &b) != nil || !b.Get(3) || b.Count() != 1 {
		t.Fatal("the old number (bank A) reads")
	}
	b.Set(100, true)
	j, _ := json.Marshal(b)
	var c seq.PadBits
	if json.Unmarshal(j, &c) != nil || c != b || !c.Get(100) {
		t.Fatalf("round trip %s", j)
	}
	small, _ := json.Marshal(seq.PadBits{5, 0})
	if string(small) != "5" {
		t.Fatalf("bank A alone stays a number: %s", small)
	}
	// a project with pad mutes on bank D of track 11
	p := seq.Default()
	p.Tracks[10].PadMute.Set(3*16+2, true)
	pj, _ := json.Marshal(p)
	var q seq.Project
	if err := json.Unmarshal(pj, &q); err != nil || !q.Tracks[10].PadMute.Get(50) {
		t.Fatal("project keeps a bank D pad mute")
	}
	if !sliceHas(q.Commands(), "PMUTECLR 2") || !sliceHas(q.Commands(), fmt.Sprintf("PMUTE %d 1", 2*128+50)) {
		t.Fatal("pad mute commands")
	}
}

func sliceHas(ls []string, s string) bool {
	for _, l := range ls {
		if l == s {
			return true
		}
	}
	return false
}

// the slot model: names, tracks, banks
func TestSlotModel(t *testing.T) {
	i := bankSlot(10, 3, 4) // track 11, bank D, pad 5
	if i != 2*128+3*16+4 || slotTrack(i) != 10 || slotBank(i) != 3 || slotName(i) != "T11 D05" || padName(i) != "D05" {
		t.Fatalf("slot %d %s", i, slotName(i))
	}
	if kitSlot("T11 D05") != i || kitSlot("C05") != bankSlot(10, 0, 4) || kitSlot("X1") != -1 {
		t.Fatal("kit keys")
	}
	if padNote(i) != 128+3*16+4 || padNote(bankSlot(9, 0, 0)) != 36 {
		t.Fatal("pad notes")
	}
}

// PAD BANK pages the selected track's banks; each track keeps its own
func TestPadBankPagesTrack(t *testing.T) {
	a, w := chopApp(t)
	a.selectTrack(9)
	a.onButton(controls.BtnPadBank, true) // the banks view
	a.onButton(controls.BtnPadBank, true) // B
	a.onButton(controls.BtnPadBank, true) // C
	if a.proj.Track != 9 || a.pads.bank != 2 || a.slotIdx(0) != bankSlot(9, 2, 0) {
		t.Fatalf("track %d bank %d", a.proj.Track+1, a.pads.bank)
	}
	fakePad(a, bankSlot(9, 2, 4), "C VOX")
	fakePad(a, bankSlot(9, 7, 15), "H STAB")
	shotPNG(t, a, "v0110-banks-track10")
	a.smpLeave()
	a.selectTrack(12)
	if a.sampleTrack() != 12 || a.pads.bank != 0 {
		t.Fatalf("track 13 starts on A: %d %d", a.sampleTrack()+1, a.pads.bank)
	}
	a.selectTrack(9)
	if a.pads.bank != 2 {
		t.Fatal("track 10 kept bank C")
	}
	// the play view on a sample track: PAD BANK pages, the pads play the bank's notes
	a.setMode(modePlay)
	a.onButton(controls.BtnPadBank, true) // D
	if a.pads.bank != 3 {
		t.Fatalf("play view PAD BANK: %d", a.pads.bank)
	}
	fakePad(a, bankSlot(9, 3, 0), "D KICK")
	shotPNG(t, a, "v0110-play-track10-bankD")
	w.Reset()
	a.onPad(0, 100, true)
	a.onPad(0, 0, false)
	if !sentHas(w, fmt.Sprintf("N %d ", 128+48)) {
		t.Fatalf("bank D pad 1 note: %q", w.String())
	}
	if a.proj.Tracks[9].Note != 176 || stepNoteName(9, 176) != "D01" {
		t.Fatal("new steps get the bank D pad")
	}
	a.shift = true
	a.onButton(controls.BtnPadBank, true)
	a.shift = false
	if a.pads.bank != 2 {
		t.Fatal("SHIFT + PAD BANK: back a bank")
	}
}

// PAD MUTES / SOLOS: PAD BANK pages the track's banks (MUTE stays on)
func TestPadMutesAcrossBanks(t *testing.T) {
	a, w := chopApp(t)
	a.smpLeave()
	a.selectTrack(9)
	fakePad(a, bankSlot(9, 1, 2), "B HAT")
	a.onButton(controls.BtnMute, true)
	a.onButton(controls.BtnMute, true)
	a.onButton(controls.BtnMute, true) // PAD MUTES
	if a.sq.muteMode != mutePads {
		t.Fatalf("mute mode %d", a.sq.muteMode)
	}
	a.onButton(controls.BtnPadBank, true)
	if a.sq.muteMode != mutePads || a.pads.bank != 1 {
		t.Fatalf("PAD BANK in PAD MUTES: mode %d bank %d", a.sq.muteMode, a.pads.bank)
	}
	w.Reset()
	a.onPad(2, 100, true)
	if !a.proj.Tracks[9].PadMute.Get(18) || !sentHas(w, fmt.Sprintf("PMUTE %d 1", 128+18)) {
		t.Fatalf("bank B pad 3 mute: %q", w.String())
	}
	shotPNG(t, a, "v0110-pad-mutes-bankB")
	a.onButton(controls.BtnMute, true) // PAD SOLOS
	w.Reset()
	a.onPad(2, 100, true)
	if !a.sq.padSolo[9].Get(18) || !sentHas(w, fmt.Sprintf("PSOLO %d 1", 128+18)) {
		t.Fatalf("bank B pad 3 solo: %q", w.String())
	}
}

// MUTE GROUPS: PUSH on THIS TRACK moves all 128 pads of the track
func TestMuteGroupsWholeTrack(t *testing.T) {
	a, _ := chopApp(t)
	a.selectTrack(9)
	fakePad(a, bankSlot(9, 0, 0), "A")
	fakePad(a, bankSlot(9, 5, 7), "F")
	fakePad(a, bankSlot(10, 0, 0), "OTHER")
	a.char["pad_group_start"], a.char["pad_group_scope"] = 3, 0
	a.padGroupsMove()
	if a.pslot(bankSlot(9, 0, 0)).Group != 3 || a.pslot(bankSlot(9, 5, 7)).Group != 3 || a.pslot(bankSlot(10, 0, 0)).Group == 3 {
		t.Fatal("this track's banks move, the next track stays")
	}
}

// kits from before 0.11.0: bank B was track 10, so "B05" is track 10's A05
func TestKitMigration(t *testing.T) {
	a := newTestApp(t)
	a.padsInit()
	old := `{"version":"0.10.3","pads":{"A01":{"path":"/k/kick.wav","in":0,"out":1,"level":0.8,"pan":0.5,"env":{}},
	"B05":{"path":"/k/vox.wav","in":0,"out":1,"level":0.8,"pan":0.5,"env":{},"group":2}},"keys":{"B":"B05"}}`
	if !a.kitApply([]byte(old)) {
		t.Fatal("old kit")
	}
	if a.pslot(bankSlot(8, 0, 0)).Path != "/k/kick.wav" || a.pslot(bankSlot(9, 0, 4)).Path != "/k/vox.wav" || a.pslot(bankSlot(9, 0, 4)).Group != 2 {
		t.Fatal("old pads onto their tracks' bank A")
	}
	if a.pads.keys[1] != bankSlot(9, 0, 4)+1 {
		t.Fatalf("old keys: %v", a.pads.keys)
	}
	// and the new form round-trips
	a.pslot(bankSlot(15, 7, 15)).Path = "/k/last.wav"
	a.pads.keys[7] = bankSlot(15, 7, 15) + 1
	j := a.kitJSON()
	b := newTestApp(t)
	b.padsInit()
	if !b.kitApply(j) || b.pslot(bankSlot(15, 7, 15)).Path != "/k/last.wav" || b.pads.keys != a.pads.keys {
		t.Fatalf("round trip: %s", j)
	}
	dir := filepath.Join(t.TempDir(), "k.json")
	os.WriteFile(dir, j, 0644)
}

// GRID on a sample track: its rows are the 128 pads (banks A-H)
func TestGridAllBanks(t *testing.T) {
	a, _ := chopApp(t)
	a.smpLeave()
	a.selectTrack(8)
	a.setPadBank(1)
	fakePad(a, bankSlot(8, 1, 0), "B KICK")
	fakePad(a, bankSlot(8, 1, 1), "B SNARE")
	a.setMode(modeStep)
	a.setFace(faceGrid)
	if a.grid.row != 16 || a.gridRowNote() != 144 {
		t.Fatalf("grid starts on the bank: row %d note %d", a.grid.row, a.gridRowNote())
	}
	a.gridPad(0, 100, true)
	a.gridPad(0, 0, false)
	if st := a.pat().S[8][0]; !st.On || st.Note != 144 {
		t.Fatalf("step 1: %+v", st)
	}
	a.gridData(1)
	a.gridPad(4, 100, true)
	a.gridPad(4, 0, false)
	shotPNG(t, a, "v0110-grid-bankB")
	if a.pat().S[8][4].Note != 145 {
		t.Fatal("step 5: bank B pad 2")
	}
}

// 0.11.1: K3 SNAP puts RTS taps on the beat grid; STOP ends the take
func TestRtsSnapAndStop(t *testing.T) {
	if got := rtsSnapTo(0.61, 60.0/94/4); math.Abs(got-0.6383) > 0.001 {
		t.Fatalf("1/16 at 94: %.4f", got)
	}
	if rtsSnapTo(0.61, 0) != 0.61 {
		t.Fatal("OFF")
	}
	a, w := chopApp(t)
	t.Setenv("FMSTEP_SD", t.TempDir())
	a.proj.G["tempo"] = 120
	a.smpEnter(smpRecIn)
	a.onButton(controls.BtnScreenLeft, true) // RTS
	a.char["cut_snap"] = 5                   // 1/8 at 120: 0.25 s
	a.onPad(0, 100, true)
	a.pads.recStart = time.Now().Add(-1100 * time.Millisecond)
	a.onPad(1, 100, true)
	if n := len(a.in.rtsMarks); n != 2 || math.Abs(a.in.rtsMarks[1].secs-1.0) > 1e-9 {
		t.Fatalf("snapped mark: %+v", a.in.rtsMarks)
	}
	shotPNG(t, a, "v0111-rts-snap")
	w.Reset()
	a.onButton(controls.BtnStop, true)
	if !a.pads.recStop || !sentHas(w, "PRECSTOP") {
		t.Fatalf("STOP did not end the take: %q", w.String())
	}
}

// 0.11.1: RTS on a pad's own sound: TRIM's left arms it, taps cut, LEFT ends
func TestPadRts(t *testing.T) {
	a, w := chopApp(t)
	a.proj.G["tempo"] = 120
	src := a.slotIdx(4) // BREAK 1
	s := a.pslot(src)
	s.Start, s.Len, s.frames = 2, 8, 8*48000
	a.smp.sel = 4
	a.pui.page = pageTrim
	a.onButton(controls.BtnScreenLeft, true)
	if !a.in.prts || a.in.prtsSrc != src {
		t.Fatal("left on TRIM arms RTS on the pad")
	}
	shotPNG(t, a, "v0111-pad-rts-armed")
	a.char["cut_snap"] = 4 // 1/4 at 120: 0.5 s
	w.Reset()
	a.onPad(8, 100, true)
	if !a.in.prtsTake || !sentHas(w, fmt.Sprintf("PN %d 1", src)) {
		t.Fatalf("first tap plays the pad: %q", w.String())
	}
	a.in.prtsStart = time.Now().Add(-1400 * time.Millisecond)
	a.onPad(9, 100, true) // 1.4 s -> 1.5
	a.onButton(controls.BtnPadBank, true)
	if a.pads.bank != 1 || !a.in.prtsTake {
		t.Fatal("PAD BANK pages while it plays")
	}
	a.in.prtsStart = time.Now().Add(-3 * time.Second)
	a.onPad(0, 100, true) // bank B pad 1 at 3.0
	shotPNG(t, a, "v0111-pad-rts-cutting")
	a.onButton(controls.BtnScreenLeft, true) // done (0.11.3: the view stays, with the slices kept)
	if !a.in.prts || a.in.prtsTake {
		t.Fatal("left ends the cut")
	}
	tr := a.sampleTrack()
	p1, p2, p3 := a.pslot(bankSlot(tr, 0, 8)), a.pslot(bankSlot(tr, 0, 9)), a.pslot(bankSlot(tr, 1, 0))
	if p1.Path != s.Path || math.Abs(p1.Start-2) > 1e-6 || math.Abs(p1.Len-1.5) > 1e-6 {
		t.Fatalf("slice 1: %+v", *p1)
	}
	if math.Abs(p2.Start-3.5) > 0.011 || math.Abs(p3.Start-5) > 0.011 || math.Abs(p3.Start+p3.Len-10) > 1e-6 {
		t.Fatalf("slices 2/3: %.3f %.3f+%.3f", p2.Start, p3.Start, p3.Len)
	}
}

// 0.11.2: tempo to the hundredth: TAP TEMPO + SHIFT + DATA
func TestFineTempo(t *testing.T) {
	if bpmText(120) != "120" || bpmText(120.84) != "120.84" || bpmText(120.5) != "120.5" || bpmText(94.0000001) != "94" {
		t.Fatal("bpmText")
	}
	a, _ := chopApp(t)
	a.smpLeave()
	a.setVal("tempo", 120)
	a.tapHeld = true
	a.tapData(1) // +1
	a.shift = true
	for i := 0; i < 84; i++ {
		a.tapFineAt = time.Time{} // slow clicks: 0.01 each
		a.tapData(1)
	}
	a.shift = false
	if g := a.proj.G["tempo"]; math.Abs(g-121.84) > 1e-9 {
		t.Fatalf("tempo %.4f", g)
	}
	a.tapData(127)
	if bpmText(a.proj.G["tempo"]) != "120.84" {
		t.Fatalf("whole click keeps the hundredths: %s", bpmText(a.proj.G["tempo"]))
	}
	shotPNG(t, a, "v0112-tempo-120.84") // tapTurned: the panel shows
	a.tapHeld = false
	a.setMode(modeRack)
	shotPNG(t, a, "v0112-rack-tempo")
}

// 0.11.3: RTS on a pad keeps its points; DATA picks, SHIFT + MIDDLE sends
// one, SHIFT + RIGHT sends all, ERASE + pad empties one
func TestPadRtsKept(t *testing.T) {
	a, _ := chopApp(t)
	a.proj.G["tempo"] = 120
	a.char["cut_snap"] = 4 // 1/4: 0.5 s
	src := a.slotIdx(4)
	s := a.pslot(src)
	s.Start, s.Len, s.frames = 2, 8, 8*48000
	a.smp.sel, a.pui.page = 4, pageTrim
	a.onButton(controls.BtnScreenLeft, true)
	a.onPad(8, 100, true)
	a.in.prtsStart = time.Now().Add(-1400 * time.Millisecond)
	a.onPad(9, 100, true)
	a.in.prtsStart = time.Now().Add(-3 * time.Second)
	a.onPad(10, 100, true)
	a.onButton(controls.BtnScreenLeft, true) // done
	if len(s.Slices) != 3 || s.Slices[1].T != 1.5 || s.Slices[2].Slot != a.slotIdx(10) {
		t.Fatalf("points kept on the pad: %+v", s.Slices)
	}
	// they survive the kit
	b := newTestApp(t)
	b.padsInit()
	if !b.kitApply(a.kitJSON()) || len(b.pslot(src).Slices) != 3 {
		t.Fatal("kit keeps the points")
	}
	// off, then back to them
	a.onButton(controls.BtnScreenLeft, true)
	a.onButton(controls.BtnScreenLeft, true)
	if !a.in.prts || len(a.in.prtsMarks) != 3 {
		t.Fatalf("re-armed with %d marks", len(a.in.prtsMarks))
	}
	a.prtsPick(1) // slice 2 (0.11.5: SHIFT + DATA; DATA zooms)
	a.shift = true
	a.onButton(controls.BtnScreenMiddle, true) // SEND
	a.shift = false
	a.onButton(controls.BtnPadBank, true) // bank B
	a.onPad(3, 100, true)
	dst := a.slotIdx(3)
	// 0.11.7: SEND copies the picked slice; the map keeps it on its own pad
	if d := a.pslot(dst); d.Path != s.Path || math.Abs(d.Start-3.5) > 0.011 || s.Slices[1].Slot != a.slotIdx(9)-16 {
		t.Fatalf("send one: %+v %+v", *a.pslot(dst), s.Slices)
	}
	shotPNG(t, a, "v0113-pad-rts-kept")
	// ERASE + the copy: it empties; the map is untouched
	a.sq.eraseHeld = true
	a.onPad(3, 100, true)
	a.sq.eraseHeld = false
	if !a.pslot(dst).empty() || len(s.Slices) != 3 {
		t.Fatalf("erase a copy: %+v", s.Slices)
	}
	// ERASE + slice 2's own pad (bank A): its point goes
	a.setPadBank(0)
	a.sq.eraseHeld = true
	a.onPad(9, 100, true)
	a.sq.eraseHeld = false
	if !a.pslot(a.slotIdx(9)).empty() || len(s.Slices) != 2 || s.Slices[1].T != 3 {
		t.Fatalf("erase a slice's pad: %+v", s.Slices)
	}
	// SHIFT + RIGHT: copies of all, from pad 1 of bank B
	a.setPadBank(1)
	a.shift = true
	a.onButton(controls.BtnScreenRight, true)
	a.shift = false
	tr := a.sampleTrack()
	for k, st := range []float64{2, 5} {
		if d := a.pslot(bankSlot(tr, 1, k)); d.Path != s.Path || math.Abs(d.Start-st) > 0.011 {
			t.Fatalf("send all %d: %+v", k, *d)
		}
	}
	if s.Slices[0].Slot != a.slotIdx(8)-16 || s.Slices[1].Slot != a.slotIdx(10)-16 {
		t.Fatalf("send all keeps the map: %+v", s.Slices)
	}
	a.shift = true
	shotPNG(t, a, "v0113-pad-rts-shift")
	a.shift = false
}

// 0.11.4: the playing slice's pad retriggers it; K1 / K3 move the picked
// slice's start / end, linked to its neighbours
func TestPadRtsRetriggerAndEdit(t *testing.T) {
	a, w := chopApp(t)
	a.char["cut_snap"] = 0
	src := a.slotIdx(4)
	s := a.pslot(src)
	s.Start, s.Len, s.frames = 2, 8, 8*48000
	a.smp.sel, a.pui.page = 4, pageTrim
	a.onButton(controls.BtnScreenLeft, true)
	a.onPad(8, 100, true) // slice 1 at 0
	a.in.prtsStart = time.Now().Add(-2 * time.Second)
	a.onPad(9, 100, true) // slice 2 at 2.0
	a.in.prtsStart = time.Now().Add(-1 * time.Second)
	w.Reset()
	a.onPad(9, 100, true) // again: retrigger slice 2 (no new point)
	if len(a.in.prtsMarks) != 2 || !sentHas(w, fmt.Sprintf("PN %d 1 2.0000", src)) || math.Abs(a.in.prtsBase-2) > 1e-3 {
		t.Fatalf("retrigger: %v %q base %.2f", a.in.prtsMarks, w.String(), a.in.prtsBase)
	}
	if n := a.prtsNow(); n < 1.99 || n > 2.1 {
		t.Fatalf("the playhead went back to slice 2: %.3f", n)
	}
	a.in.prtsStart = time.Now().Add(-1500 * time.Millisecond) // 2.0 + 1.5
	a.onPad(10, 100, true)                                    // slice 3 at 3.5
	a.onButton(controls.BtnScreenLeft, true)                  // done
	if len(s.Slices) != 3 || math.Abs(s.Slices[2].T-3.5) > 0.05 {
		t.Fatalf("slices %+v", s.Slices)
	}
	// 0.11.5: a kept slice's pad plays the sound from it (and picks it)
	w.Reset()
	a.onPad(9, 100, true)
	if a.in.prtsSel != 1 || !a.in.prtsTake || !sentHas(w, fmt.Sprintf("PN %d 1 2.0000", src)) {
		t.Fatalf("pad plays from slice 2: sel %d take %t %q", a.in.prtsSel, a.in.prtsTake, w.String())
	}
	a.onButton(controls.BtnStop, true) // stop: the slices stay
	if a.in.prtsTake || !a.in.prts || len(s.Slices) != 3 {
		t.Fatalf("stop: take %t prts %t %+v", a.in.prtsTake, a.in.prts, s.Slices)
	}
	a.in.prtsSel = 1
	// K1: slice 2 starts later; slice 1 ends there too
	step := 8.0 / 2000 // 0.11.8: K1 / K3 are the fine moves
	a.prtsKnob(0, 10)
	a.prtsTick()
	a.in.prtsEditAt = time.Now().Add(-time.Second)
	a.prtsTick()
	want := 2 + 10*step
	p1, p2 := a.pslot(a.slotIdx(8)), a.pslot(a.slotIdx(9))
	if math.Abs(s.Slices[1].T-want) > 1e-4 || math.Abs(p1.Start+p1.Len-(2+want)) > 0.011 || math.Abs(p2.Start-(2+want)) > 0.011 {
		t.Fatalf("K1 linked: %+v  p1 %.3f+%.3f p2 %.3f", s.Slices, p1.Start, p1.Len, p2.Start)
	}
	// K3 on the last slice: its end
	a.in.prtsCur = a.slotIdx(10) // 0.11.7: the pick follows the pad hit last
	a.prtsKnob(2, -30)
	a.in.prtsEditAt = time.Now().Add(-time.Second)
	a.prtsTick()
	p3 := a.pslot(a.slotIdx(10))
	if s.SliceEnd <= 0 || math.Abs(p3.Start+p3.Len-(2+s.SliceEnd)) > 1e-6 || s.SliceEnd > 8-29*step {
		t.Fatalf("K3 last end %.3f, p3 %.3f+%.3f", s.SliceEnd, p3.Start, p3.Len)
	}
	shotPNG(t, a, "v0114-pad-rts-edit")
}

// 0.11.5: RTS on a pad is a session: pad 1 plays, the next pads cut; the end
// of the sound only stops it; pad 1 again plays it all and pad 2 re-cuts;
// past pad 16 the next bank follows; K1 works while it plays; DATA zooms
func TestPadRtsSession(t *testing.T) {
	a, w := chopApp(t)
	a.char["cut_snap"] = 0
	src := a.slotIdx(4)
	s := a.pslot(src)
	s.Start, s.Len, s.frames = 2, 8, 8*48000
	a.smp.sel, a.pui.page = 4, pageTrim
	a.onButton(controls.BtnScreenLeft, true)
	tr := a.sampleTrack()
	ago := func(secs float64) { a.in.prtsStart = time.Now().Add(-time.Duration(secs * float64(time.Second))) }
	a.onPad(0, 100, true) // pad 1: plays from IN
	ago(1)
	a.onPad(1, 100, true) // slice 2 at 1
	ago(2)
	a.onPad(2, 100, true) // slice 3 at 2
	ago(9)                // the end of the sound
	a.prtsTick()
	if a.in.prtsTake || !a.in.prts || len(s.Slices) != 3 {
		t.Fatalf("the end stops it, slices kept: take %t %+v", a.in.prtsTake, s.Slices)
	}
	// 0.11.7: stopped, an empty pad doesn't cut (nothing plays to cut) and the slices stay
	a.onPad(7, 100, true)
	if a.in.prtsTake || len(a.in.prtsMarks) != 3 {
		t.Fatalf("an empty pad while stopped: take %t %+v", a.in.prtsTake, a.in.prtsMarks)
	}
	// pad 1 again plays from IN; pad 2 plays slice 2 from its start, the point stays put
	w.Reset()
	a.onPad(0, 100, true)
	if !a.in.prtsTake || !sentHas(w, fmt.Sprintf("PN %d 1", src)) {
		t.Fatalf("pad 1 plays from IN: %q", w.String())
	}
	ago(2.5)
	w.Reset()
	a.onPad(1, 100, true)
	ms := a.prtsOrder()
	if len(ms) != 3 || math.Abs(ms[1].secs-1) > 0.01 || math.Abs(a.in.prtsBase-1) > 0.01 || !sentHas(w, fmt.Sprintf("PN %d 1 1.0000", src)) {
		t.Fatalf("pad 2 jams slice 2, no re-cut: %+v base %.2f %q", ms, a.in.prtsBase, w.String())
	}
	// ERASE + pad 2 while it plays: its point goes; tapped again while playing, it cuts anew
	ago(0.5)
	a.sq.eraseHeld = true
	a.onPad(1, 100, true)
	a.sq.eraseHeld = false
	if len(a.prtsOrder()) != 2 {
		t.Fatalf("erase + pad removes its point: %+v", a.in.prtsMarks)
	}
	ago(0.8)
	a.onPad(1, 100, true)
	ms = a.prtsOrder()
	if len(ms) != 3 || math.Abs(ms[1].secs-1.8) > 0.05 || ms[1].slot != bankSlot(tr, 0, 1) {
		t.Fatalf("cut again after erase: %+v", ms)
	}
	// K1 moves the playing slice's start
	a.prtsKnob(0, -10)
	if ms := a.prtsOrder(); ms[1].secs >= 1.79 {
		t.Fatalf("K1 while playing: %+v", ms)
	}
	// on to pad 16 (pads with no slice cut), then the next bank follows
	for p := 3; p < 16; p++ {
		a.in.prtsBase = 2
		ago(float64(p-2) * 0.35)
		a.onPad(p, 100, true)
	}
	if a.pads.bank != 1 {
		t.Fatalf("past pad 16 the bank follows: bank %d marks %d", a.pads.bank, len(a.in.prtsMarks))
	}
	ago(0.2)
	a.in.prtsBase = 7
	a.onPad(0, 100, true) // bank B pad 1 (0.15.7: pad 5, the source, cut one too: slice 17)
	if a.in.prtsCur != bankSlot(tr, 1, 0) || len(a.in.prtsMarks) != 17 {
		t.Fatalf("slice 16 on bank B: cur %s, %d marks", slotName(a.in.prtsCur), len(a.in.prtsMarks))
	}
	// 0.11.8: SHIFT + DATA zooms riding the playhead (FOLLOW)
	a.in.prtsGrab = 0
	a.shift = true
	a.smpData(1)
	a.smpData(1)
	a.shift = false
	v0, v1 := a.prtsView()
	if a.in.prtsZoom != 4 || !a.in.prtsFollow || math.Abs((v1-v0)-2) > 1e-6 || a.prtsNow() < v0 || a.prtsNow() > v1 {
		t.Fatalf("zoom %.0f view %.2f-%.2f now %.2f", a.in.prtsZoom, v0, v1, a.prtsNow())
	}
	shotPNG(t, a, "v0115-pad-rts-session")
	a.onButton(controls.BtnStop, true)
	if len(s.Slices) != 17 || a.pslot(bankSlot(tr, 1, 0)).Path != s.Path {
		t.Fatalf("stop assigns: %d slices", len(s.Slices))
	}
	// ERASE + LEFT starts over
	a.sq.eraseHeld = true
	a.onButton(controls.BtnScreenLeft, true)
	a.sq.eraseHeld = false
	if len(s.Slices) != 0 || !a.in.prts {
		t.Fatalf("erase + left clears: %+v", s.Slices)
	}
}

// 0.11.6: the 3 Dec freeze: 1 BAR SNAP put a cut ahead of the sound and every
// tap after it was dropped; and erased pads left slices nothing could play
func TestPadRtsSnapNeverAheadAndErased(t *testing.T) {
	if got := prtsSnapCut(1.5, 0, 2.2548); got != 0+1.5 {
		t.Fatalf("a bar ahead: cut %.3f, want where tapped (the bar behind is the slice playing)", got)
	}
	if got := prtsSnapCut(2.22, 0, 2.2548); math.Abs(got-2.2548) > 1e-9 {
		t.Fatalf("30 ms early snaps forward: %.3f", got)
	}
	if got := prtsSnapCut(3.0, 0, 2.2548); math.Abs(got-2.2548) > 1e-9 {
		t.Fatalf("past the bar snaps back to it: %.3f", got)
	}
	a, _ := chopApp(t)
	a.proj.G["tempo"] = 106.44
	a.char["cut_snap"] = 2 // 1 BAR
	src := a.slotIdx(4)
	s := a.pslot(src)
	s.Start, s.Len, s.frames = 2, 6, 6*48000
	a.smp.sel, a.pui.page = 4, pageTrim
	a.onButton(controls.BtnScreenLeft, true)
	a.onPad(0, 100, true)
	a.in.prtsStart = time.Now().Add(-1500 * time.Millisecond)
	a.onPad(1, 100, true)
	a.char["cut_snap"] = 0
	a.in.prtsStart = time.Now().Add(-1800 * time.Millisecond)
	a.onPad(2, 100, true)
	ms := a.prtsOrder()
	if len(ms) != 3 || ms[1].secs > 1.51 || ms[2].secs > 1.81 {
		t.Fatalf("no cut ahead of the sound, the taps after it land: %+v", ms)
	}
	a.onButton(controls.BtnStop, true)
	// ERASE + pads 1 and 2, as on 3 Dec: pad 1 still plays (it takes slice 1 back)
	a.sq.eraseHeld = true
	a.onPad(0, 100, true)
	a.onPad(1, 100, true)
	a.sq.eraseHeld = false
	a.onPad(0, 100, true)
	if !a.in.prtsTake || a.in.prtsCur != a.slotIdx(0) || a.in.prtsSel != 0 {
		t.Fatalf("pad 1 after erasing plays slice 1: take %t cur %s", a.in.prtsTake, slotName(a.in.prtsCur))
	}
}

// 0.11.7: a start point stays put: jamming slice pads never re-cuts them, a
// new cut past other points leaves them; SEND copies the slice of the pad
// hit last, while it plays too
func TestPadRtsPointsStayAndSend(t *testing.T) {
	a, _ := chopApp(t)
	a.char["cut_snap"] = 0
	src := a.slotIdx(4)
	s := a.pslot(src)
	s.Start, s.Len, s.frames = 2, 8, 8*48000
	a.smp.sel, a.pui.page = 4, pageTrim
	a.onButton(controls.BtnScreenLeft, true)
	ago := func(secs float64) { a.in.prtsStart = time.Now().Add(-time.Duration(secs * float64(time.Second))) }
	a.onPad(0, 100, true)
	ago(1)
	a.onPad(1, 100, true) // slice 2 at 1
	ago(2)
	a.onPad(2, 100, true) // slice 3 at 2
	// jam: pad 1, pad 2, pad 1, pad 3 ... the points never move
	for _, p := range []int{0, 1, 0, 2, 1} {
		ago(0.3)
		a.onPad(p, 100, true)
	}
	ms := a.prtsOrder()
	if len(ms) != 3 || math.Abs(ms[1].secs-1) > 0.01 || math.Abs(ms[2].secs-2) > 0.01 {
		t.Fatalf("jamming moved points: %+v", ms)
	}
	// pad 1 plays on past slices 2 and 3; an empty pad at 3.5 adds one, the others stay
	a.onPad(0, 100, true)
	ago(3.5)
	a.onPad(3, 100, true)
	ms = a.prtsOrder()
	if len(ms) != 4 || math.Abs(ms[1].secs-1) > 0.01 || math.Abs(ms[2].secs-2) > 0.01 || math.Abs(ms[3].secs-3.5) > 0.05 {
		t.Fatalf("a cut past other points leaves them: %+v", ms)
	}
	// SEND while it plays: the slice of the pad hit last (pad 2 = slice 2) to bank H pad 1
	a.onPad(1, 100, true)
	a.shift = true
	a.onButton(controls.BtnScreenMiddle, true)
	a.shift = false
	a.setPadBank(7)
	a.onPad(0, 100, true)
	if d := a.pslot(a.slotIdx(0)); d.Path != s.Path || math.Abs(d.Start-3) > 0.011 || math.Abs(d.Len-1) > 0.011 {
		t.Fatalf("send copies slice 2 (2+1 s, 1 s long): %+v", *d)
	}
	if len(a.prtsOrder()) != 4 || !a.in.prtsTake {
		t.Fatal("send leaves the map and the sound alone")
	}
}

// 0.11.8: zoom stays where you put it; K1 grabs START, DATA moves it a pixel
// of the view a click, PUSH sets it (the pads follow) and plays the slice
func TestPadRtsGrabMarkWithData(t *testing.T) {
	a, w := chopApp(t)
	a.char["cut_snap"] = 0
	src := a.slotIdx(4)
	s := a.pslot(src)
	s.Start, s.Len, s.frames = 2, 8, 8*48000
	a.smp.sel, a.pui.page = 4, pageTrim
	a.onButton(controls.BtnScreenLeft, true)
	ago := func(secs float64) { a.in.prtsStart = time.Now().Add(-time.Duration(secs * float64(time.Second))) }
	a.onPad(0, 100, true)
	ago(2)
	a.onPad(1, 100, true) // slice 2 at 2
	ago(4)
	a.onPad(2, 100, true) // slice 3 at 4
	a.onButton(controls.BtnStop, true)
	a.onPad(1, 100, true) // pick slice 2 (it plays)
	// zoom: the view stays on slice 2 while it plays, it doesn't ride the playhead
	a.smpData(1)
	a.smpData(1)
	a.smpData(1) // 8x: 1 s
	ago(3)
	v0, v1 := a.prtsView()
	if a.in.prtsFollow || v1-v0 != 1 || v0 > 2 || v1 < 2 {
		t.Fatalf("zoom stays on the slice: %.2f-%.2f follow %t", v0, v1, a.in.prtsFollow)
	}
	// K1 grabs START (a fine move), DATA moves it a pixel a click
	a.smpKnob(0, 1)
	if a.in.prtsGrab != 1 {
		t.Fatal("K1 grabs START")
	}
	t0, _ := a.prtsGrabT()
	a.smpData(1)
	a.smpData(1)
	t1, _ := a.prtsGrabT()
	if d := t1 - t0; math.Abs(d-2.0/284) > 1e-6 {
		t.Fatalf("DATA: a pixel of a 1 s view a click: moved %.5f", d)
	}
	shotPNG(t, a, "v0118-pad-rts-grab")
	// PUSH sets it: the grab ends, the slice plays from its new start
	a.onButton(controls.BtnStop, true)
	w.Reset()
	a.onButton(controls.BtnDataPush, true)
	if a.in.prtsGrab != 0 || !a.in.prtsTake || !sentHas(w, fmt.Sprintf("PN %d 1 %.4f", src, t1)) {
		t.Fatalf("push sets and plays: grab %d %q", a.in.prtsGrab, w.String())
	}
	if p2 := a.pslot(a.slotIdx(1)); math.Abs(p2.Start-(2+t1)) > 0.011 {
		t.Fatalf("the pad follows the set mark: %.4f want %.4f", p2.Start, 2+t1)
	}
}

// 0.11.9: the RTS wave is the real audio (lowest / highest per pixel, close
// in a line through the samples), not the 1024-point overview: transients
// show for slicing
func TestPadRtsRealWave(t *testing.T) {
	a, _ := chopApp(t)
	a.char["cut_snap"] = 0
	path := filepath.Join(t.TempDir(), "drums.wav")
	const n = 96000 // 2 s, 16-bit stereo: a hit every half second
	b := make([]byte, 44+n*4)
	copy(b, "RIFF")
	put32 := func(o, v int) { b[o], b[o+1], b[o+2], b[o+3] = byte(v), byte(v>>8), byte(v>>16), byte(v>>24) }
	put32(4, 36+n*4)
	copy(b[8:], "WAVEfmt ")
	put32(16, 16)
	b[20], b[22] = 1, 2
	put32(24, 48000)
	put32(28, 192000)
	b[32], b[34] = 4, 16
	copy(b[36:], "data")
	put32(40, n*4)
	seed := uint32(7)
	for i := 0; i < n; i++ {
		ph := i % 24000
		env := math.Exp(-float64(ph) / 1500)
		seed = seed*1664525 + 1013904223
		v := env * (0.7*math.Sin(float64(ph)*2*math.Pi*60/48000) + 0.3*(float64(seed>>16)/32768-1))
		q := int16(v * 30000)
		for ch := 0; ch < 2; ch++ {
			b[44+i*4+ch*2], b[45+i*4+ch*2] = byte(q), byte(uint16(q)>>8)
		}
	}
	if err := os.WriteFile(path, b, 0644); err != nil {
		t.Fatal(err)
	}
	src := a.slotIdx(4)
	s := a.pslot(src)
	s.Path, s.Start, s.Len, s.frames, s.peaks = path, 0, 2, n, nil
	a.smp.sel, a.pui.page = 4, pageTrim
	a.onButton(controls.BtnScreenLeft, true)
	for k := 0; k < 200; k++ { // the audio comes in the background
		if pa := cio.Audio(s.Path, s.Start, a.padTaken(src)); pa != nil && len(pa.sig) == n {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if pa := cio.Audio(s.Path, s.Start, a.padTaken(src)); pa == nil || len(pa.sig) != n {
		t.Fatal("the pad's audio never came in")
	}
	a.in.prtsMarks = []rtsMark{{0, a.slotIdx(0)}, {0.5, a.slotIdx(1)}}
	shotPNG(t, a, "v0119-pad-rts-wave")
	a.in.prtsCur = a.slotIdx(1)
	for k := 0; k < 5; k++ {
		a.smpData(1) // 32x on slice 2's start (the hit at 0.5 s)
	}
	a.smpKnob(0, 1)
	shotPNG(t, a, "v0119-pad-rts-wave-32x")
	v0, v1 := a.prtsView()
	if v1-v0 > 0.07 || v0 > 0.5 || v1 < 0.5 {
		t.Fatalf("view %.3f-%.3f", v0, v1)
	}
}
