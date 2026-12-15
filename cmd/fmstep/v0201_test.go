package main

// 0.20.1: EXPORT · STOCK MPC PROJECT (xpj.go)

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fmstep/internal/seq"
)

// xpjRead: an exported .xpj's header lines and its JSON
func xpjRead(t *testing.T, path string) ([]string, map[string]any) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	br := bufio.NewReader(zr)
	var head []string
	for i := 0; i < 5; i++ {
		l, _ := br.ReadString('\n')
		head = append(head, strings.TrimSuffix(l, "\n"))
	}
	rest, _ := io.ReadAll(br)
	var d map[string]any
	if err := json.Unmarshal(rest, &d); err != nil {
		t.Fatalf("json: %v", err)
	}
	return head, d["data"].(map[string]any)
}

func TestExportMPC(t *testing.T) {
	sd := t.TempDir()
	t.Setenv("FMSTEP_SD", sd)
	a := newTestApp(t)
	a.padsInit()
	a.proj.Name = "NIGHT DRIVE"
	a.proj.G["tempo"] = 93
	lib := filepath.Join(sd, "FMSTEP", "samples")
	os.MkdirAll(lib, 0755)
	take, kick := filepath.Join(lib, "take 001.wav"), filepath.Join(lib, "kick.wav")
	writeTestWav(t, take, 48000)
	writeTestWav(t, kick, 4800)
	// track 9: two chops of one take, and a kick on bank B; track 10: the kick
	a.pads.s[0] = padSlot{Path: take, Start: 0, Len: 0.5, In: 0, Out: 1, Level: 0.8, Pan: 0.5, Pitch: 2, Group: 3}
	a.pads.s[1] = padSlot{Path: take, Start: 0.5, Len: 0.5, In: 0, Out: 0.5, Level: 0.8, Pan: 0.25, Poly: 4}
	a.pads.s[17] = padSlot{Path: kick, Out: 1, Level: 0.4, Pan: 0.5}
	a.pads.s[trackPads] = padSlot{Path: kick, Out: 1, Level: 0.8, Pan: 0.5}
	a.pads.keys[0] = 1 // track 9 plays pad 1 on the keys
	p := &a.proj.Pat[0]
	p.Len = 16
	on := func(t, s, n int, v float64) { st := &p.S[t][s]; st.On, st.Note, st.Vel, st.Gate = true, n, v, 1 }
	on(8, 0, seq.PadNote(0), 1)
	on(8, 4, seq.PadNote(1), 0.5)
	on(8, 8, seq.PadNote(17), 0.8)
	on(8, 12, 64+7, 0.8) // a KEY note: pad 1 up a fifth
	p.S[8][12].Ext = []seq.Note{{N: seq.PadNote(0), V: 0.6}}
	on(9, 2, seq.PadNote(0), 0.9)
	a.proj.Pat[1].Len = 12 // a 3/4 pattern
	a.proj.Pat[1].S[8][3] = seq.Step{On: true, Note: seq.PadNote(0), Vel: 1, Gate: 0.5}
	a.proj.Pat[2].Len = 16 // empty: no sequence

	a.utilExportMPC()
	for i := 0; i < 300 && exportRun.busy.Load(); i++ {
		time.Sleep(10 * time.Millisecond)
	}
	projWait(t)
	dir := filepath.Join(sd, "FMSTEP", "EXPORT", "NIGHT DRIVE MPC")
	if o := os.Getenv("FMSTEP_XPJ_OUT"); o != "" { // a copy to look at
		os.CopyFS(filepath.Join(o, "NIGHT DRIVE MPC"), os.DirFS(dir))
	}
	head, d := xpjRead(t, filepath.Join(dir, "NIGHT DRIVE.xpj"))
	if head[0] != "ACVS" || head[1] != "1.3.0.12" || head[3] != "json" {
		t.Fatalf("header %q", head)
	}
	for _, f := range []string{"take 001.wav", "kick.wav"} {
		if _, err := os.Stat(filepath.Join(dir, "NIGHT DRIVE_[ProjectData]", f)); err != nil {
			t.Fatalf("no %s: %v", f, err)
		}
	}
	if len(d["samples"].([]any)) != 2 || d["masterTempo"].(float64) != 93 {
		t.Fatalf("samples %v tempo %v", d["samples"], d["masterTempo"])
	}
	tracks := d["tracks"].([]any)
	var names []string
	for _, x := range tracks {
		names = append(names, x.(map[string]any)["name"].(string))
	}
	if strings.Join(names, ",") != "Track 09,Track 10,Submix 1,Out 1/2,Out 3/4" {
		t.Fatalf("tracks %q", names)
	}
	ins := tracks[0].(map[string]any)["program"].(map[string]any)["drum"].(map[string]any)["instruments"].([]any)
	layer := func(p int) map[string]any {
		return ins[p].(map[string]any)["layersv"].([]any)[0].(map[string]any)
	}
	slice := func(p int) (float64, float64) {
		si := layer(p)["sliceInfo"].(map[string]any)
		return si["Start"].(float64), si["End"].(float64)
	}
	if s, e := slice(0); s != 0 || e != 24000 || layer(0)["sampleName"] != "take 001" || layer(0)["coarseTune"].(float64) != 2 {
		t.Fatalf("pad 1: %v %v %v", s, e, layer(0))
	}
	if s, e := slice(1); s != 24000 || e != 36000 {
		t.Fatalf("pad 2 (a chop, trimmed): %v-%v", s, e)
	}
	if ins[0].(map[string]any)["whichMuteGroup"].(float64) != 3 || ins[1].(map[string]any)["polyphony"].(float64) != 4 {
		t.Fatal("mute group / voices")
	}
	if layer(17)["sampleName"] != "kick" || layer(2)["sampleName"] != "" {
		t.Fatal("bank B pad 2 is MPC pad 18")
	}
	// the KEY note got the top pad, tuned up 7
	if layer(127)["sampleName"] != "take 001" || layer(127)["coarseTune"].(float64) != 9 {
		t.Fatalf("key pad: %v", layer(127))
	}

	seqs := d["sequences"].([]any)
	if len(seqs) != 2 {
		t.Fatalf("%d sequences, want 2", len(seqs))
	}
	s0 := seqs[0].(map[string]any)["value"].(map[string]any)
	if s0["name"] != "A1" || s0["lengthPulses"].(float64) != 3840 || s0["bpm"].(float64) != 93 {
		t.Fatalf("A1: %v %v", s0["name"], s0["lengthPulses"])
	}
	clips := s0["trackClipMaps"].([]any)[0].([]any)
	c0 := clips[0].(map[string]any)
	if c0["key"] != "Track 09" {
		t.Fatalf("clip 0 %v", c0["key"])
	}
	evs := c0["value"].(map[string]any)["eventList"].(map[string]any)["events"].([]any)
	type got struct{ t, n, l float64 }
	var g []got
	for _, e := range evs {
		e := e.(map[string]any)
		n := e["note"].(map[string]any)
		g = append(g, got{e["time"].(float64), n["note"].(float64), n["length"].(float64)})
	}
	want := []got{{0, 36, 240}, {960, 37, 240}, {1920, 53, 240}, {2880, 163 % 128, 240}, {2880, 36, 240}}
	if len(g) != len(want) {
		t.Fatalf("events %v", g)
	}
	for i := range want {
		if g[i] != want[i] {
			t.Fatalf("event %d: %v, want %v (all %v)", i, g[i], want[i], g)
		}
	}
	if v := evs[1].(map[string]any)["note"].(map[string]any)["velocity"].(float64); v < 0.49 || v > 0.51 {
		t.Fatalf("velocity %v", v)
	}
	s1 := seqs[1].(map[string]any)["value"].(map[string]any)
	ts := s1["timeSignatureTrack"].(map[string]any)["timeSignatures"].([]any)[0].(map[string]any)
	if s1["name"] != "A2" || s1["lengthPulses"].(float64) != 2880 || ts["beatsPerBar"].(float64) != 3 {
		t.Fatalf("A2: %v %v %v", s1["name"], s1["lengthPulses"], ts)
	}
	tm := d["clipPlayerData"].(map[string]any)["trackClipTransportMap"].([]any)
	if len(tm) != 5 || tm[1].(map[string]any)["key"] != "Track 10" {
		t.Fatalf("transport map %v", tm)
	}
}

// the template keeps every key the MPC wrote, in its order
func TestXpjTemplateRoundTrip(t *testing.T) {
	zr, _ := gzip.NewReader(strings.NewReader(string(xpjTemplate)))
	raw, _ := io.ReadAll(zr)
	n, err := jparse(raw)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	n.write(&b)
	if b.String() != string(raw) {
		t.Fatal("the template doesn't come back as it was")
	}
}
