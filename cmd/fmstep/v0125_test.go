package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fmstep/internal/controls"
)

// 0.12.5: SAVE keeps the project and its samples; NAME PROJECT names it;
// NEW PROJECT · CLEAR SAMPLES empties the pads; loading brings them back.
func TestProjectWithSamples(t *testing.T) {
	sd := t.TempDir()
	t.Setenv("FMSTEP_SD", sd)
	a := newTestApp(t)
	var out bytes.Buffer
	a.dsp = &dsp{in: nopWC{&out}}
	os.MkdirAll(a.projectsDir(), 0755)
	a.padsInit()
	take := filepath.Join(sd, "FMSTEP", "MIXTAPE", "take 004 2026-12-04 0230.wav")
	os.MkdirAll(filepath.Dir(take), 0755)
	writeTestWav(t, take, 48000)
	for i, st := range []float64{0, 0.25, 0.5} { // three chops of one take
		s := a.pslot(bankSlot(8, 0, i))
		s.Path, s.Start, s.Len = take, st, 0.25
	}
	a.proj.Pat[0].S[8][0].On = true // a hit on track 9
	a.pads.dirty = true

	menu := func(label string) {
		for i, it := range projectMenu {
			if strings.HasPrefix(it.label, label) {
				a.util.menu, a.util.menuIdx = true, i
				a.utilMenuPush()
				if it.ask {
					a.utilMenuPush()
				}
				return
			}
		}
		t.Fatalf("no menu item %s", label)
	}
	// name it with the encoder: D, U, B
	menu("NAME PROJECT")
	if !a.util.name.on {
		t.Fatal("name editor")
	}
	a.util.name.buf, a.util.name.cur = []byte{'A'}, 0
	a.nameData(3) // A > D
	a.nameButton(controls.BtnDataPush)
	a.nameData(20) // A > U
	a.nameButton(controls.BtnDataPush)
	a.nameData(1) // B
	shotPNG(t, a, "v0125-name")
	a.nameButton(controls.BtnScreenRight)
	if a.proj.Name != "DUB" {
		t.Fatalf("name %q", a.proj.Name)
	}
	menu("SAVE")
	if a.sq.projSlot != 1 {
		t.Fatalf("slot %d", a.sq.projSlot)
	}
	// 0.20.0: in the project's folder, the take copied in
	projWait(t)
	f, err := projReadFile(projFileIn(filepath.Join(sd, "FMSTEP", "PROJECTS", "DUB")))
	if err != nil || !strings.Contains(string(f.Kit), "mixtape/take 004") || strings.Count(string(f.Kit), `"path"`) != 3 {
		t.Fatalf("project's samples: %v %+v", err, f)
	}
	// clear for a new one
	out.Reset()
	a.samplerOpen(smpBanks) // 0.12.7: cleared from the sampler: lands on the sequencer
	menu("NEW PROJECT  ·  CLEAR")
	if a.smp.view != smpOff || a.mode != modeStep {
		t.Fatalf("after the clear: sampler view %d mode %d", a.smp.view, a.mode)
	}
	if a.padsUsed() != 0 || a.sq.projSlot != 0 || a.proj.Pat[0].S[8][0].On {
		t.Fatalf("not cleared: pads %d slot %d", a.padsUsed(), a.sq.projSlot)
	}
	if !strings.Contains(out.String(), fmt.Sprintf("PCLR %d", bankSlot(8, 0, 2))) {
		t.Fatal("engine pads not cleared")
	}
	cardQuiet()
	if _, err := os.Stat(kitSide(filepath.Join(a.projectsDir(), "before_new.json"))); err != nil {
		t.Fatal("no safety copy of the pads")
	}
	// an unnamed project is named for when it was saved, in the next free slot
	menu("SAVE")
	if a.sq.projSlot != 2 || a.proj.Name == "" || strings.HasPrefix(a.proj.Name, "PROJECT") {
		t.Fatalf("second save: slot %d %q", a.sq.projSlot, a.proj.Name)
	}
	// load DUB again: samples come back
	a.onProjectPad(0)
	if a.proj.Name != "DUB" || a.padsUsed() != 3 || a.pslot(bankSlot(8, 0, 1)).Start != 0.25 {
		t.Fatalf("load: %q pads %d", a.proj.Name, a.padsUsed())
	}
	// the menu scrolls to its last item
	a.util.menu, a.util.menuIdx = true, len(projectMenu)-1
	a.draw()
	if a.util.menuTop == 0 {
		t.Fatal("menu didn't scroll")
	}
	a.util.menuIdx = 0
	shotPNG(t, a, "v0125-menu")
}
