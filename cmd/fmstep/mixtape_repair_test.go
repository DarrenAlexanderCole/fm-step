package main

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

// a take cut off by a crash: header says 1 s, the file holds 1.5 s
func TestRepairWav(t *testing.T) {
	p := filepath.Join(t.TempDir(), "take 001.wav")
	h := make([]byte, 44)
	copy(h, "RIFF")
	copy(h[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(h[16:], 16)
	binary.LittleEndian.PutUint16(h[20:], 1)
	binary.LittleEndian.PutUint16(h[22:], 2)
	binary.LittleEndian.PutUint32(h[24:], 48000)
	binary.LittleEndian.PutUint32(h[28:], 48000*4)
	binary.LittleEndian.PutUint16(h[32:], 4)
	binary.LittleEndian.PutUint16(h[34:], 16)
	copy(h[36:], "data")
	binary.LittleEndian.PutUint32(h[40:], 48000*4)
	binary.LittleEndian.PutUint32(h[4:], 36+48000*4)
	audio := make([]byte, 72000*4+2) // 1.5 s + half a frame
	os.WriteFile(p, append(h, audio...), 0644)
	if got := wavTotal(p); got < 0.99 || got > 1.01 {
		t.Fatalf("before: %.3f s, want 1", got)
	}
	was, now, ok := repairWav(p)
	if !ok || was != 48000*4 || now != 72000*4 {
		t.Fatalf("repair = %d %d %v", was, now, ok)
	}
	if got := wavTotal(p); got < 1.49 || got > 1.51 {
		t.Fatalf("after: %.3f s, want 1.5", got)
	}
	b, _ := os.ReadFile(p)
	if r := binary.LittleEndian.Uint32(b[4:]); r != uint32(36+72000*4) {
		t.Fatalf("RIFF size %d", r)
	}
	if _, _, ok := repairWav(p); ok {
		t.Fatal("second repair changed it again")
	}
}
