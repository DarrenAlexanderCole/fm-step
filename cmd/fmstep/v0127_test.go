package main

import (
	"archive/zip"
	"bytes"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// 0.12.7: FM-STEP DRUMS is written once, 16 sounds, and its kit loads them
func TestDrumKit(t *testing.T) {
	card := t.TempDir()
	if n := drumKitEnsure(card, t.Logf); n != 16 {
		t.Fatalf("wrote %d", n)
	}
	if n := drumKitEnsure(card, t.Logf); n != 0 {
		t.Fatal("wrote again")
	}
	dir := filepath.Join(card, "FMSTEP", "samples", drumKitName)
	ents, _ := os.ReadDir(dir)
	wavs := 0
	for _, e := range ents {
		if !strings.HasSuffix(e.Name(), ".wav") {
			continue
		}
		wavs++
		b, _ := os.ReadFile(filepath.Join(dir, e.Name()))
		pk, sq, n := 0.0, 0.0, 0
		for i := 44; i+1 < len(b); i += 4 {
			v := float64(int16(uint16(b[i])|uint16(b[i+1])<<8)) / 32768
			if math.IsNaN(v) {
				t.Fatal("nan")
			}
			pk = math.Max(pk, math.Abs(v))
			sq += v * v
			n++
		}
		rms := math.Sqrt(sq / float64(n))
		t.Logf("%-18s %5.2f s  peak %.2f  rms %5.1f dB", e.Name(), float64(n)/48000, pk, 20*math.Log10(rms))
		if pk < 0.85 || pk > 0.9 || rms < 0.01 {
			t.Fatalf("%s: peak %.3f rms %.4f", e.Name(), pk, rms)
		}
	}
	if wavs != 16 {
		t.Fatalf("%d wavs", wavs)
	}
	t.Setenv("FMSTEP_SD", card)
	a := newTestApp(t)
	a.padsInit()
	kb, err := os.ReadFile(filepath.Join(card, "FMSTEP", "kits", drumKitName+".json"))
	if err != nil || !a.kitReplace(kb) || a.padsUsed() != 16 || !strings.Contains(a.pslot(bankSlot(8, 0, 0)).Path, "01 KICK") {
		t.Fatalf("kit: %v used %d", err, a.padsUsed())
	}
}

// 0.12.7: FILES: browse, drop a folder in, download a folder, program files stay safe
func TestUsbFiles(t *testing.T) {
	card := t.TempDir()
	os.MkdirAll(filepath.Join(card, "FMSTEP", "samples"), 0755)
	os.MkdirAll(filepath.Join(card, "FMSTEP", "bin"), 0755)
	os.WriteFile(filepath.Join(card, "FMSTEP", "bin", "fmstep-app"), []byte("app"), 0755)
	d := &devlink{cardRoot: card, version: "0.12.7", logf: t.Logf}
	m := http.NewServeMux()
	d.routes(m)
	srv := httptest.NewServer(m)
	defer srv.Close()
	put := func(dir, p, body string) int {
		r, err := http.Post(srv.URL+"/files/put?d="+url.QueryEscape(dir)+"&p="+url.QueryEscape(p), "application/octet-stream", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		return r.StatusCode
	}
	// a dropped folder: "My Pack/kicks/k1.wav", "My Pack/snare.wav"
	if put("FMSTEP/samples", "My Pack/kicks/k1.wav", "KICK") != 200 || put("FMSTEP/samples", "My Pack/snare.wav", "SNARE") != 200 {
		t.Fatal("put")
	}
	if b, _ := os.ReadFile(filepath.Join(card, "FMSTEP", "samples", "My Pack", "kicks", "k1.wav")); string(b) != "KICK" {
		t.Fatal("not on the card")
	}
	// the same name again: kept, the new one is "snare 2.wav"
	put("FMSTEP/samples", "My Pack/snare.wav", "SNARE2")
	if b, _ := os.ReadFile(filepath.Join(card, "FMSTEP", "samples", "My Pack", "snare 2.wav")); string(b) != "SNARE2" {
		t.Fatal("no snare 2")
	}
	// never FM-STEP's program, never out of the card
	for _, c := range [][2]string{{"FMSTEP/bin", "fmstep-app"}, {"autorun", "x.sh"}, {"FMSTEP/samples", "../../x"}, {"", ".hidden"}} {
		if s := put(c[0], c[1], "BAD"); s == 200 {
			t.Fatalf("allowed %v", c)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(card, "FMSTEP", "bin", "fmstep-app")); string(b) != "app" {
		t.Fatal("program changed")
	}
	// the listing, and the folder as a zip
	r, _ := http.Get(srv.URL + "/files?d=FMSTEP%2Fsamples")
	page, _ := io.ReadAll(r.Body)
	r.Body.Close()
	if !strings.Contains(string(page), "My Pack/") || !strings.Contains(string(page), "drop files") {
		t.Fatalf("listing: %s", page)
	}
	r, _ = http.Get(srv.URL + "/files/get?f=" + url.QueryEscape("FMSTEP/samples/My Pack"))
	zb, _ := io.ReadAll(r.Body)
	r.Body.Close()
	zr, err := zip.NewReader(bytes.NewReader(zb), int64(len(zb)))
	if err != nil || len(zr.File) != 3 {
		t.Fatalf("zip: %v %d", err, len(zr.File))
	}
	// a new folder
	r, _ = http.Post(srv.URL+"/files/mkdir?d=FMSTEP%2Fsamples&n=Drums+2", "", nil)
	r.Body.Close()
	if st, err := os.Stat(filepath.Join(card, "FMSTEP", "samples", "Drums 2")); err != nil || !st.IsDir() {
		t.Fatal("mkdir")
	}
}

// 0.12.8: SAMPLE SELECT takes the whole file (it used to stop at 20 s)
func TestSelectWholeFile(t *testing.T) {
	sd, _ := filepath.EvalSymlinks(t.TempDir()) // macOS: /var is a link to /private/var, and the browser lists resolved paths
	t.Setenv("FMSTEP_SD", sd)
	a := newTestApp(t)
	dir := filepath.Join(sd, "FMSTEP", "samples")
	os.MkdirAll(dir, 0755)
	p := filepath.Join(dir, "long loop.wav")
	writeTestWav(t, p, 48000*45) // 45 s
	a.samplerOpen(smpTape)
	a.pui.bdir = dir
	for i := 0; i < 100; i++ {
		a.browseScan()
		if !a.pui.bwait && a.pui.bents != nil {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	for i, e := range a.pui.bents {
		if e.path == p {
			a.pui.bidx = i
		}
	}
	e, _ := a.browseSel()
	var total float64
	for i := 0; i < 100; i++ {
		var ok bool
		if total, ok = a.browseFile(e); ok {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if total < 44.9 || a.pui.bwin < total-0.01 {
		t.Fatalf("total %.2f took %.2f", total, a.pui.bwin)
	}
	shotPNG(t, a, "v0128-whole")
}
