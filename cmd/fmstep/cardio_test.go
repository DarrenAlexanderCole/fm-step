package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// settle lets the card goroutines answer (the UI loop would on later frames):
// the browser's folder, and the selected file's length.
func settle(a *app) {
	for i := 0; i < 400; i++ {
		a.puiTick()
		if e, ok := a.browseSel(); ok && !e.dir && !e.kit {
			cio.Seconds(e.path)
		}
		if cio.idle() && !a.pui.bwait && a.pui.bpend == "" && cio.Pending() == 0 {
			if e, ok := a.browseSel(); !ok || e.dir || e.kit {
				return
			} else if _, known := cio.Seconds(e.path); known {
				return
			}
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func TestCardIOAsync(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.wav")
	writeTestWav(t, p, 48000)
	if _, ok := cio.Seconds(p); ok {
		t.Fatal("known before it was read")
	}
	for i := 0; i < 500; i++ {
		if v, ok := cio.Seconds(p); ok {
			if v < 0.99 || v > 1.01 {
				t.Fatalf("secs %.3f", v)
			}
			break
		}
		time.Sleep(2 * time.Millisecond)
	}
	if _, ok := cio.Seconds(p); !ok {
		t.Fatal("never read")
	}
	var pk []float64
	for i := 0; i < 500 && pk == nil; i++ {
		pk = cio.Peaks(p, 0, 0, 32)
		time.Sleep(2 * time.Millisecond)
	}
	if len(pk) != 32 {
		t.Fatalf("peaks %d", len(pk))
	}
	// writes: newest wins, Flush waits, the cache forgets the old length
	q := filepath.Join(dir, "x.json")
	cio.Write(q, []byte("1"), false, nil)
	cio.Write(q, []byte("2"), true, nil)
	if !cio.Flush(2*time.Second, nil) {
		t.Fatal("flush timed out")
	}
	if b, _ := os.ReadFile(q); string(b) != "2" {
		t.Fatalf("wrote %q", b)
	}
	if _, err := os.Stat(q + ".tmp"); err == nil {
		t.Fatal("tmp left behind")
	}
}

// cardQuiet waits until the card goroutines have nothing left to do.
func cardQuiet() {
	cio.Flush(2*time.Second, nil)
	for i := 0; i < 500 && !cio.idle(); i++ {
		time.Sleep(2 * time.Millisecond)
	}
}
