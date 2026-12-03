package main

import (
	"bytes"
	"image/png"
	"io"
	"net"
	"net/http"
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
