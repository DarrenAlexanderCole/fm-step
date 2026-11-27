package main

// mixtape_repair.go (0.9.30): close MIXTAPE takes a crash left open.
//
// The recorder rewrites a take's WAV header every second, so a take cut off
// by a crash or restart plays, but its header can be up to a second short of
// the audio on the card (takes 029 and 038 on 0.9.29). At start, in the
// background, every take whose header disagrees with the file's size gets
// its RIFF and data sizes set to what is really there.

import (
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (a *app) mtRepairTakes() {
	time.Sleep(3 * time.Second) // after the startup loads
	dir := a.mixtapeDir()
	ents, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range ents {
		n := e.Name()
		if e.IsDir() || strings.HasPrefix(n, ".") || !strings.EqualFold(filepath.Ext(n), ".wav") {
			continue
		}
		p := filepath.Join(dir, n)
		if a.mt.rec && p == a.mt.path {
			continue
		}
		if was, now, ok := repairWav(p); ok {
			cio.Invalidate(p)
			a.log("MIXTAPE_REPAIRED %s data_bytes=%d->%d", n, was, now)
		}
	}
}

// repairWav sets the RIFF and data chunk sizes of a WAV whose data chunk is
// last in the file to match the file. Returns the old and new data sizes and
// whether it changed anything.
func repairWav(path string) (int64, int64, bool) {
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return 0, 0, false
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return 0, 0, false
	}
	size := st.Size()
	var hdr [12]byte
	if _, err := io.ReadFull(f, hdr[:]); err != nil || string(hdr[:4]) != "RIFF" || string(hdr[8:]) != "WAVE" {
		return 0, 0, false
	}
	pos, align := int64(12), int64(4)
	for i := 0; i < 64 && pos+8 <= size; i++ {
		var c [8]byte
		if _, err := f.ReadAt(c[:], pos); err != nil {
			return 0, 0, false
		}
		sz := int64(binary.LittleEndian.Uint32(c[4:]))
		switch string(c[:4]) {
		case "fmt ":
			var b [16]byte
			if _, err := f.ReadAt(b[:], pos+8); err == nil {
				if ba := int64(binary.LittleEndian.Uint16(b[12:])); ba > 0 {
					align = ba
				}
			}
		case "data":
			dataAt := pos + 8
			real := (size - dataAt) / align * align
			if real <= 0 || real == sz {
				return sz, sz, false
			}
			var b [4]byte
			binary.LittleEndian.PutUint32(b[:], uint32(real))
			if _, err := f.WriteAt(b[:], pos+4); err != nil {
				return sz, sz, false
			}
			binary.LittleEndian.PutUint32(b[:], uint32(dataAt+real-8))
			if _, err := f.WriteAt(b[:], 4); err != nil {
				return sz, sz, false
			}
			f.Sync()
			return sz, real, true
		}
		pos += 8 + sz + sz&1
	}
	return 0, 0, false
}
