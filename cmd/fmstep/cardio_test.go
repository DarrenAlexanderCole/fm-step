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
	// up to 5 s (it was 0.8 s, short of a busy CI runner: TestMixtape's PUSH
	// came before the take was read, and its load waited); it returns as soon
	// as the card reader is done
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); {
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

// 0.9.33: TRIM's audio in memory: the same height at every zoom.
func TestPadAudioPeaks(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.wav")
	writeTestWav(t, p, 48000)
	b, _ := os.ReadFile(p)
	for i := 44; i+1 < len(b); i += 2 { // a ramp, loudest at the end
		v := int16((i - 44) * 32000 / (len(b) - 44))
		b[i], b[i+1] = byte(v), byte(v>>8)
	}
	os.WriteFile(p, b, 0644)
	var pa *padAudio
	for i := 0; i < 500 && pa == nil; i++ {
		pa = cio.Audio(p, 0, 1)
		time.Sleep(2 * time.Millisecond)
	}
	if pa == nil || len(pa.sig) != 48000 {
		t.Fatalf("audio not read")
	}
	_, all, _, _, _ := pa.span(0, 1, 100)
	_, zoom, _, _, _ := pa.span(0.98, 0.02, 100)
	if all[99] < 0.95 || zoom[99] < 0.95 || zoom[0] > all[99] {
		t.Fatalf("heights: all end %.2f, zoom end %.2f start %.2f", all[99], zoom[99], zoom[0])
	}
	if _, mid, _, _, _ := pa.span(0.4, 0.2, 10); mid[5] > 0.6 { // zoomed into the middle: stays at its real height
		t.Fatalf("zoom rescaled the middle to %.2f", mid[5])
	}
	// 0.9.56: zoomed past a sample per column: the samples themselves, in order
	_, _, line, pos, vals := pa.span(0.5, 0.0005, 100)
	if !line || len(vals) < 20 || vals[len(vals)-1] <= vals[0] || pos[1] <= pos[0] {
		t.Fatalf("close up: line %t, %d samples", line, len(vals))
	}
}
