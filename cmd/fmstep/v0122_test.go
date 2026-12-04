package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// drumTake writes a stereo 16-bit 48 kHz WAV of a beat (kick, snare, hats,
// a bass line) and its overview, like a real mixtape take.
func drumTake(t *testing.T, path string, secs float64) {
	t.Helper()
	n := int(secs * 48000)
	l := make([]float64, n)
	r := rand.New(rand.NewSource(3))
	beat := 60.0 / 92 * 48000
	for b := 0; float64(b)*beat < float64(n); b++ {
		at := int(float64(b) * beat)
		for i := 0; i < 24000 && at+i < n; i++ { // kick
			e := math.Exp(-float64(i) / 4000)
			l[at+i] += 0.85 * e * math.Sin(2*math.Pi*(50+90*math.Exp(-float64(i)/900))*float64(i)/48000)
		}
		if b%2 == 1 {
			for i := 0; i < 14000 && at+i < n; i++ { // snare
				e := math.Exp(-float64(i) / 2600)
				l[at+i] += 0.55 * e * (r.Float64()*2 - 1)
			}
		}
		for h := 0; h < 2; h++ { // hats
			hat := at + h*int(beat/2)
			for i := 0; i < 2400 && hat+i < n; i++ {
				l[hat+i] += 0.18 * math.Exp(-float64(i)/400) * (r.Float64()*2 - 1)
			}
		}
	}
	for i := range l { // bass
		l[i] += 0.12 * math.Sin(2*math.Pi*55*float64(i)/48000) * (0.6 + 0.4*math.Sin(float64(i)/48000))
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	h := make([]byte, 44)
	copy(h, "RIFF")
	binary.LittleEndian.PutUint32(h[4:], uint32(36+n*4))
	copy(h[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(h[16:], 16)
	binary.LittleEndian.PutUint16(h[20:], 1)
	binary.LittleEndian.PutUint16(h[22:], 2)
	binary.LittleEndian.PutUint32(h[24:], 48000)
	binary.LittleEndian.PutUint32(h[28:], 48000*4)
	binary.LittleEndian.PutUint16(h[32:], 4)
	binary.LittleEndian.PutUint16(h[34:], 16)
	copy(h[36:], "data")
	binary.LittleEndian.PutUint32(h[40:], uint32(n*4))
	f.Write(h)
	buf := make([]byte, n*4)
	var pk []byte
	peak := 0.0
	for i, v := range l {
		v = math.Max(-1, math.Min(1, v))
		s := int16(v * 32000)
		binary.LittleEndian.PutUint16(buf[i*4:], uint16(s))
		binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(s))
		peak = math.Max(peak, math.Abs(v))
		if i%4800 == 4799 {
			pk = append(pk, levelByte(peak))
			peak = 0
		}
	}
	f.Write(buf)
	f.Close()
	os.MkdirAll(filepath.Dir(peaksPath(path)), 0755)
	os.WriteFile(peaksPath(path), pk, 0644)
}

func TestMixtapeWaveShots(t *testing.T) {
	sd := t.TempDir()
	t.Setenv("FMSTEP_SD", sd)
	a := newTestApp(t)
	tk := filepath.Join(sd, "take 012.wav")
	drumTake(t, tk, 40)
	a.mt = mtState{view: true, name: "TAKE 012", frames: 40 * 48000, limit: 20 * 60 * 48000, free: 100 << 30, path: tk,
		playing: true, playPos: 12 * 48000, playTotal: 40 * 48000, playPath: tk, started: time.Now()}
	a.statusAt = time.Time{}
	shotPNG(t, a, "v0122-mixtape-listen")
	a.mt.playing = false
	shotPNG(t, a, "v0122-mixtape-stopped")
	if a.mt.wc.cols == nil || len(a.mt.wc.cols) < recCols {
		t.Fatalf("columns not cached: %d", len(a.mt.wc.cols))
	}
	// scrolling 0.1 s on reads only the new columns
	before := len(a.mt.wc.cols)
	a.mt.playing, a.mt.playPos = true, 12*48000+4800
	a.draw()
	if grown := len(a.mt.wc.cols) - before; grown < 1 || grown > 8 {
		t.Fatalf("scrolling 0.1 s added %d columns", grown)
	}
	// the take before keep: whole take, then zoomed to 2 s with IN / OUT
	a.mt.playing, a.mt.ask, a.mt.trimIn, a.mt.trimOut = false, true, 10, 30
	a.mt.knobAt = time.Now()
	shotPNG(t, a, "v0122-mixtape-trim")
	a.mt.zoom = 2
	shotPNG(t, a, "v0122-mixtape-trim-zoom")
	// a quiet take still fills the card
	if n := a.mtNorm(tk); n < 0.5 || n > 1.01 {
		t.Fatalf("norm %v", n)
	}
}

// 0.12.3 TAPE FX: seven stages, what each knob sets, the engine values
func TestTapeFxStages(t *testing.T) {
	a := newTestApp(t)
	var buf bytes.Buffer
	a.dsp = &dsp{in: nopWC{&buf}}
	a.mt = mtState{view: true, compPage: true}
	want := map[int]string{stComp: "mtfx_thresh", stEQ: "mt_eq_low", stDrive: "mtfx_drive", stWidth: "mtfx_width", stSendA: "mt_senda", stGlue: ""}
	for st, p := range want {
		a.mt.fxStage = st
		if got := a.mtFxParam(0); got != p {
			t.Fatalf("stage %s K1 = %q, want %q", mtStages[st], got, p)
		}
		shotPNG(t, a, "v0126-fx-"+strings.ReplaceAll(strings.ToLower(mtStages[st]), " ", ""))
	}
	// 0.12.6: no TAPE; the EQ is the instruments' (SHIFT: frequencies)
	for _, n := range mtStages {
		if n == "TAPE" {
			t.Fatal("TAPE is still a stage")
		}
	}
	a.mt.fxStage = stEQ
	a.shift = true
	if a.mtFxParam(1) != "mt_eq_mid_freq" {
		t.Fatal("SHIFT on EQ: frequencies")
	}
	a.char["mtfx_eq_on"], a.char["mt_eq_low"], a.char["mt_eq_high_freq"] = 1, 0.667, 0.3
	shotPNG(t, a, "v0126-fx-eq-shift")
	a.shift = false
	shotPNG(t, a, "v0126-fx-eq-on")
	a.mt.fxStage = stGlue
	for i, w := range []string{"LIGHT", "MID", "HEAVY", "OFF"} {
		a.mtFxToggle()
		if g := int(a.char["mtfx_glue"]); glueNames[g] != w {
			t.Fatalf("press %d: %s", i, glueNames[g])
		}
		if i == 2 {
			shotPNG(t, a, "v0123-tapefx-supaglu-heavy")
		}
	}
	a.char["mt_senda"], a.char["mt_senda_on"] = 0.6, 1
	a.mt.fxStage = stSendA
	a.mtFxToggle()
	if a.mtStageOn(stSendA) {
		t.Fatal("send a still on")
	}
	buf.Reset()
	a.char["mtfx_glue"] = 2
	a.mtFxSend()
	joined := buf.String()
	a.char["mtfx_tape_on"] = 1 // left over in an old character.json: never reaches the engine
	buf.Reset()
	a.mtFxSend()
	joined = buf.String()
	for _, w := range []string{"MTFX 15 0.0000", "MTFX 19 2.0000", "MTFX 14 0.0000", "MTEQ 0.6670 0.5000 0.5000 0.5740 0.5000 0.3000"} {
		if !strings.Contains(joined, w) {
			t.Fatalf("engine lines lack %q:\n%s", w, joined)
		}
	}
}

// 0.12.3: takes carry the date and time, the library lists them newest first
func TestDatedTakes(t *testing.T) {
	sd := t.TempDir()
	t.Setenv("FMSTEP_SD", sd)
	sOff, sTZ, sSet, sPath := wall.Offset, wall.TZ, wall.Set, wall.path
	defer func() { wall.Offset, wall.TZ, wall.Set, wall.path = sOff, sTZ, sSet, sPath }()
	wall.path = filepath.Join(sd, "clock.json")
	// the computer says it is 8 hours later than the MPC thinks, in New York
	off := wall.learn(time.Now().Add(8*time.Hour).UnixMilli(), -300)
	if off < 8*3600-5 || off > 8*3600+5 || wall.TZ != -300 {
		t.Fatalf("offset %v tz %d", off, wall.TZ)
	}
	if b, err := os.ReadFile(wall.path); err != nil || !strings.Contains(string(b), "tz_minutes") {
		t.Fatalf("clock not kept: %v", err)
	}
	a := newTestApp(t)
	dir := a.mixtapeDir()
	os.MkdirAll(dir, 0755)
	// two old takes (no date in the name) and two new ones
	old := func(name string, ago time.Duration) {
		p := filepath.Join(dir, name)
		writeTestWav(t, p, 48000)
		mt := time.Now().Add(-ago)
		os.Chtimes(p, mt, mt)
	}
	old("take 011.wav", 50*time.Hour)
	old("take 012.wav", 26*time.Hour)
	p13, n := nextTake(dir)
	if n != 13 || !strings.HasPrefix(filepath.Base(p13), "take 013 ") {
		t.Fatalf("next take %s %d", p13, n)
	}
	writeTestWav(t, p13, 48000)
	when := wall.now().Add(-3 * time.Hour)
	p14 := filepath.Join(dir, takeFileName(14, when))
	writeTestWav(t, p14, 48000)
	if _, n := nextTake(dir); n != 15 {
		t.Fatalf("numbering after dated names: %d", n)
	}
	// p14 says it was 3 hours ago but has a newer number; the list goes by time
	a.smp.view = smpTape
	a.smpScan()
	var got []string
	for _, e := range a.smp.files {
		if e.take {
			got = append(got, e.name)
		}
	}
	if len(got) != 4 || !strings.HasPrefix(got[0], "TAKE 013 · TODAY") || !strings.HasPrefix(got[1], "TAKE 014 · ") ||
		!strings.HasPrefix(got[2], "TAKE 012 · YESTERDAY") || !strings.HasPrefix(got[3], "TAKE 011 · ") {
		t.Fatalf("order / names: %q", got)
	}
	// SAMPLE SELECT's folder browser, in FMSTEP/MIXTAPE
	a.pui.bdir = dir
	for i := 0; i < 50 && (a.pui.bents == nil || a.pui.bwait); i++ {
		a.browseScan()
		time.Sleep(10 * time.Millisecond)
	}
	var br []string
	for _, e := range a.pui.bents {
		if e.take {
			br = append(br, filepath.Base(e.path))
		}
	}
	if len(br) != 4 || !strings.HasPrefix(br[0], "take 013") || br[3] != "take 011.wav" {
		t.Fatalf("browser order: %q", br)
	}
	a.pui.bidx = 1
	shotPNG(t, a, "v0123-browser-dated")
	// the clock over the USB link
	d := &devlink{logf: t.Logf}
	m := http.NewServeMux()
	d.routes(m)
	srv := httptest.NewServer(m)
	defer srv.Close()
	r, err := http.Post(srv.URL+"/clock", "application/json", strings.NewReader(fmt.Sprintf(`{"ms":%d,"tz":60}`, time.Now().UnixMilli())))
	if err != nil || r.StatusCode != 200 || wall.TZ != 60 || math.Abs(wall.Offset) > 5 {
		t.Fatalf("clock over the link: %v %v tz=%d off=%v", err, r, wall.TZ, wall.Offset)
	}
}
