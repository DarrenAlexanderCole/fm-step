package main

// 0.11.0: each sample track (9-16) holds 8 banks of 16 pads (128 pads,
// 1024 in all). PAD BANK pages A-H on the track; the track stays. Mute
// groups, pad mutes and solos cover the track's 128 pads.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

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
