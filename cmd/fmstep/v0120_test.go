package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"image/png"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// 0.12.0 SCREEN TO USB: PUSH on the GLOBAL row serves the screen; a page gets
// the frame as a PNG that matches the display, then waits for the next one.
func TestScreenToUsb(t *testing.T) {
	up, down := 0, 0
	castNetUp = func() (string, bool, error) { up++; return "usb0", true, nil }
	castNetDown = func(string) { down++ }
	castListen = func() (net.Listener, error) { return net.Listen("tcp", "127.0.0.1:0") }
	defer func() { castNetUp, castNetDown = usbNetUp, usbNetDown }()

	a := newTestApp(t)
	a.tourDone = true
	a.setMode(modeRack)
	a.ui.rackFace, a.ui.globSlot = 1, rowScreenUsb
	a.rackPush()
	if a.cast == nil || up != 1 || a.char["screen_usb"] < 0.5 {
		t.Fatalf("not on: cast=%v up=%d", a.cast, up)
	}
	if !strings.HasPrefix(castShow, "169.254.77.1") {
		t.Fatalf("row shows %q", castShow)
	}
	shotPNG(t, a, "v0120-global-screen-usb")

	port := a.cast.ln.Addr().(*net.TCPAddr).Port
	base := "http://127.0.0.1:" + itoa(port)
	r, err := http.Get(base + "/")
	if err != nil {
		t.Fatal(err)
	}
	page, _ := io.ReadAll(r.Body)
	r.Body.Close()
	if !bytes.Contains(page, []byte("/frame?after=")) {
		t.Fatalf("page: %.80s", page)
	}

	a.dirty = true
	a.draw()
	r, err = http.Get(base + "/frame?after=0")
	if err != nil || r.StatusCode != 200 {
		t.Fatalf("frame: %v %v", err, r)
	}
	img, err := png.Decode(r.Body)
	r.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 320 || b.Dy() != 240 {
		t.Fatalf("size %v", b)
	}
	for _, p := range [][2]int{{10, 33}, {160, 120}, {300, 200}} {
		cr, cg, cb, _ := img.At(p[0], p[1]).RGBA()
		got := uint32(cr>>8)<<16 | uint32(cg>>8)<<8 | uint32(cb>>8)
		if want := a.scr.RGB(p[0], p[1]); got != want {
			t.Fatalf("pixel %v: %06x want %06x", p, got, want)
		}
	}
	seq := r.Header.Get("X-Seq")

	// nothing new: the page waits, then gets 204
	a.cast.wait = 50 * time.Millisecond
	r, _ = http.Get(base + "/frame?after=" + seq)
	r.Body.Close()
	if r.StatusCode != http.StatusNoContent {
		t.Fatalf("no new frame: %d", r.StatusCode)
	}
	// a change on screen wakes a waiting page
	a.cast.wait = 2 * time.Second
	done := make(chan int)
	go func() {
		r, _ := http.Get(base + "/frame?after=" + seq)
		r.Body.Close()
		done <- r.StatusCode
	}()
	time.Sleep(30 * time.Millisecond)
	a.ui.globSlot = 0
	a.dirty = true
	a.draw()
	select {
	case code := <-done:
		if code != 200 {
			t.Fatalf("woken: %d", code)
		}
	case <-time.After(time.Second):
		t.Fatal("waiting page not woken by a new frame")
	}

	a.ui.globSlot = rowScreenUsb
	a.rackPush()
	if a.cast != nil || down != 1 || a.scr.Tap != nil {
		t.Fatalf("not off: down=%d", down)
	}
	if _, err := http.Get(base + "/"); err == nil {
		t.Fatal("still serving after OFF")
	}
}

func itoa(n int) string {
	var b []byte
	for n > 0 || len(b) == 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

func TestIfreqLayout(t *testing.T) {
	if s := sizeofIfreqs(); s != [2]uintptr{40, 40} {
		t.Fatalf("ifreq sizes %v", s)
	}
}

// 0.12.1 USB LINK: logs and update over the cable.
func fakeRelease(t *testing.T, ver string, bins map[string]string, breakHash bool) []byte {
	t.Helper()
	var payload []string
	for _, n := range []string{"fmstep-app", "fmstep-dsp", "fmstep-supervisor", "restore-stock.sh"} {
		h := sha256hex([]byte(bins[n]))
		if breakHash && n == "fmstep-dsp" {
			h = strings.Repeat("0", 64)
		}
		payload = append(payload, h+" bin/"+n)
	}
	launcher := "#!/bin/sh\n# launcher " + ver + "\nPAYLOAD='" + strings.Join(payload, "\n") + "'\n"
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	add := func(name, body string) {
		w, _ := zw.Create(name)
		w.Write([]byte(body))
	}
	for n, b := range bins {
		add("FMSTEP/bin/"+n, b)
	}
	add("FMSTEP/user/kit.json", "NOT TO BE WRITTEN")
	add("autorun/os/fm-step/os.json", `{"name": "FM-STEP", "version": "`+ver+`", "start": "start.sh"}`)
	add("autorun/os/fm-step/dsb-record.txt", "rec")
	add("autorun/os/fm-step/launch/autorun.sh", launcher)
	zw.Close()
	return buf.Bytes()
}

func TestUsbLinkUpdate(t *testing.T) {
	card := t.TempDir()
	put := func(rel, body string) {
		p := filepath.Join(card, rel)
		os.MkdirAll(filepath.Dir(p), 0755)
		os.WriteFile(p, []byte(body), 0644)
	}
	put("FMSTEP/bin/fmstep-app", "app-old")
	put("FMSTEP/bin/fmstep-dsp", "dsp")
	put("FMSTEP/bin/fmstep-supervisor", "sup-old")
	put("FMSTEP/bin/restore-stock.sh", "rs")
	put("FMSTEP/user/kit.json", "MY KIT")
	put("autorun/os/fm-step/launch/autorun.sh", "old launcher")
	put("autorun/os/fm-step/os.json", "{}")
	put("FMSTEP/logs/app.log", "one\ntwo\nthree\n")
	var logs []string
	d := &devlink{logDir: filepath.Join(card, "FMSTEP", "logs"), cardRoot: card, version: "0.12.0",
		logf: func(f string, x ...any) { logs = append(logs, fmt.Sprintf(f, x...)) }}
	bins := map[string]string{"fmstep-app": "app-new", "fmstep-dsp": "dsp", "fmstep-supervisor": "sup-new", "restore-stock.sh": "rs"}

	// a damaged zip changes nothing
	res := d.install(fakeRelease(t, "0.12.1", bins, true))
	if res.OK || !strings.Contains(res.Error, "fmstep-dsp") {
		t.Fatalf("damaged zip: %+v", res)
	}
	if b, _ := os.ReadFile(filepath.Join(card, "FMSTEP/bin/fmstep-app")); string(b) != "app-old" {
		t.Fatalf("app written from a bad zip: %q", b)
	}
	if _, err := os.Stat(filepath.Join(card, "FMSTEP", "backup")); err == nil {
		t.Fatal("backup made for a refused zip")
	}

	res = d.install(fakeRelease(t, "0.12.1", bins, false))
	if !res.OK || res.Version != "0.12.1" {
		t.Fatalf("install: %+v", res)
	}
	got := strings.Join(res.Changed, ",")
	for _, want := range []string{"fmstep-app", "fmstep-supervisor", "launch/autorun.sh", "os.json", "dsb-record.txt"} {
		if !strings.Contains(got, want) {
			t.Fatalf("changed %q lacks %s", got, want)
		}
	}
	if strings.Contains(got, "fmstep-dsp") || strings.Contains(got, "kit.json") {
		t.Fatalf("changed %q has an unchanged or user file", got)
	}
	if res.Changed[len(res.Changed)-1] != launcherFile {
		t.Fatalf("launcher not written last: %v", res.Changed)
	}
	if b, _ := os.ReadFile(filepath.Join(card, "FMSTEP/bin/fmstep-app")); string(b) != "app-new" {
		t.Fatalf("app not written: %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(card, "FMSTEP/user/kit.json")); string(b) != "MY KIT" {
		t.Fatal("user file touched")
	}
	if b, _ := os.ReadFile(filepath.Join(card, res.Backup, "FMSTEP/bin/fmstep-app")); string(b) != "app-old" {
		t.Fatalf("backup missing the old app: %q", b)
	}
	// again: nothing to do
	res = d.install(fakeRelease(t, "0.12.1", bins, false))
	if !res.OK || len(res.Changed) != 0 {
		t.Fatalf("second install: %+v", res)
	}

	// logs over HTTP
	m := http.NewServeMux()
	d.routes(m)
	srv := httptest.NewServer(m)
	defer srv.Close()
	get := func(path string) (int, string) {
		r, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(r.Body)
		r.Body.Close()
		return r.StatusCode, string(b)
	}
	if code, body := get("/logs/tail?f=app.log&n=2"); code != 200 || body != "two\nthree\n" {
		t.Fatalf("tail: %d %q", code, body)
	}
	if code, _ := get("/logs/file?f=..%2Fuser%2Fkit.json"); code != 404 {
		t.Fatalf("path outside logs served: %d", code)
	}
	if code, body := get("/logs"); code != 200 || !strings.Contains(body, "app.log") {
		t.Fatalf("list: %d", code)
	}
	code, body := get("/logs.zip")
	zr, err := zip.NewReader(strings.NewReader(body), int64(len(body)))
	if code != 200 || err != nil || len(zr.File) != 1 || zr.File[0].Name != "app.log" {
		t.Fatalf("zip: %d %v", code, err)
	}
	// update over HTTP, and restart
	restarted := make(chan bool, 1)
	d.restart = func() { restarted <- true }
	r, _ := http.Post(srv.URL+"/update", "application/zip", bytes.NewReader(fakeRelease(t, "0.12.2", map[string]string{"fmstep-app": "app-3", "fmstep-dsp": "dsp", "fmstep-supervisor": "sup-new", "restore-stock.sh": "rs"}, false)))
	var ur updateResult
	json.NewDecoder(r.Body).Decode(&ur)
	r.Body.Close()
	if !ur.OK || ur.Version != "0.12.2" {
		t.Fatalf("http update: %+v", ur)
	}
	http.Post(srv.URL+"/restart", "text/plain", nil)
	select {
	case <-restarted:
	case <-time.After(2 * time.Second):
		t.Fatal("no restart")
	}
}
