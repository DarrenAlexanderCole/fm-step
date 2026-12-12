package main

// cardio.go (0.9.30): card reads and writes off the UI loop.
//
// 0.9.29 froze 6 times on hardware (Nov 9-27): the supervisor killed the app
// when the UI loop stopped sending heartbeats for more than 3 s. Every freeze
// came right after a card access on the UI loop: SAMPLE SELECT (a scan that
// read the header of every MIXTAPE take), the browser's right button (WAV
// header + peaks), or the 30 s autosave (fsync) while MIXTAPE was writing.
// SD-card reads and fsyncs can stall for seconds when the card is busy.
//
// Now the UI loop only asks: cardIO answers from its cache straight away and
// does the card work on its own goroutines. When an answer arrives, the next
// loop redraws (takeChanged). Writes are queued, the newest version of a file
// wins, and exit flushes the queue before the final synchronous save.

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type cachedSecs struct {
	secs float64
	at   time.Time
}

type cachedDir struct {
	ents []os.DirEntry
	err  error
	at   time.Time
}

type cardJob struct {
	key string
	run func()
}

type cardWrite struct {
	data []byte
	sync bool
	done func(error)
}

type cardIO struct {
	mu      sync.Mutex
	secs    map[string]cachedSecs
	peaks   map[string][]float64
	dirs    map[string]cachedDir
	audio   map[string]*padAudio // 0.9.33: TRIM's audio in memory
	queued  map[string]bool
	jobs    chan cardJob
	changed atomic.Bool

	wmu    sync.Mutex
	wq     map[string]cardWrite
	worder []string
	wbusy  bool
	wkick  chan struct{}
}

const (
	secsTTL = 5 * time.Second // a take that is still growing: re-read its header
	dirTTL  = 4 * time.Second
)

var cio = newCardIO()

func newCardIO() *cardIO {
	c := &cardIO{
		secs:   map[string]cachedSecs{},
		peaks:  map[string][]float64{},
		dirs:   map[string]cachedDir{},
		queued: map[string]bool{},
		jobs:   make(chan cardJob, 512),
		wq:     map[string]cardWrite{},
		wkick:  make(chan struct{}, 1),
	}
	go c.readLoop()
	go c.writeLoop()
	return c
}

func (c *cardIO) readLoop() {
	for j := range c.jobs {
		j.run()
		c.mu.Lock()
		delete(c.queued, j.key)
		c.mu.Unlock()
		c.changed.Store(true)
	}
}

// queue runs fn on the card goroutine once per key (call with c.mu held).
func (c *cardIO) queue(key string, fn func()) {
	if c.queued[key] {
		return
	}
	select {
	case c.jobs <- cardJob{key, fn}:
		c.queued[key] = true
	default: // full: asked again on a later frame
	}
}

// idle: no read waiting or running.
func (c *cardIO) idle() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.queued) == 0
}

// takeChanged: an answer arrived since the last call (the UI loop redraws).
func (c *cardIO) takeChanged() bool { return c.changed.Swap(false) }

// wavTotal reads a WAV's header: its length in seconds (0 if not a WAV).
func wavTotal(path string) float64 {
	f, err := os.Open(path)
	if err != nil {
		return 0
	}
	defer f.Close()
	h, ok := readWavHdr(f)
	if !ok || h.frames <= 0 || h.rate <= 0 {
		return 0
	}
	return float64(h.frames) / h.rate
}

// Seconds: a WAV's length from the cache; ok is false until it has been read.
// A known value older than secsTTL is returned and refreshed in the background.
func (c *cardIO) Seconds(path string) (float64, bool) {
	if path == "" {
		return 0, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.secs[path]
	if !ok || time.Since(e.at) > secsTTL {
		c.queue("s|"+path, func() {
			v := wavTotal(path)
			c.mu.Lock()
			c.secs[path] = cachedSecs{v, time.Now()}
			c.mu.Unlock()
		})
	}
	return e.secs, ok
}

// Peaks: wavPeaks from the cache; nil until it has been read.
func (c *cardIO) Peaks(path string, start, length float64, cols int) []float64 {
	if path == "" || cols <= 0 {
		return nil
	}
	key := fmt.Sprintf("%s|%.4f|%.4f|%d", path, start, length, cols)
	c.mu.Lock()
	defer c.mu.Unlock()
	if p, ok := c.peaks[key]; ok {
		return p
	}
	c.queue("p|"+key, func() {
		p, _ := wavPeaks(path, start, length, cols)
		if p == nil {
			p = []float64{} // known: nothing to draw (asked again after Invalidate)
		}
		c.mu.Lock()
		if len(c.peaks) > 512 {
			c.peaks = map[string][]float64{}
		}
		c.peaks[key] = p
		c.mu.Unlock()
	})
	return nil
}

// Dir: a folder's entries from the cache; ok is false until it has been read.
func (c *cardIO) Dir(path string) ([]os.DirEntry, error, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.dirs[path]
	if !ok || time.Since(e.at) > dirTTL {
		c.queue("d|"+path, func() {
			ents, err := os.ReadDir(path)
			c.mu.Lock()
			c.dirs[path] = cachedDir{ents, err, time.Now()}
			c.mu.Unlock()
		})
	}
	return e.ents, e.err, ok
}

// Invalidate forgets what is known about a file (it was written or deleted).
func (c *cardIO) Invalidate(path string) {
	c.mu.Lock()
	delete(c.secs, path)
	for k := range c.peaks {
		if strings.HasPrefix(k, path+"|") {
			delete(c.peaks, k)
		}
	}
	delete(c.dirs, filepath.Dir(path))
	c.mu.Unlock()
	wavCache.Lock()
	for k := range wavCache.m {
		if strings.HasPrefix(k, path+"|") {
			delete(wavCache.m, k)
		}
	}
	wavCache.Unlock()
}

// Write queues a file write (tmp + rename; fsync when sync). A newer write
// to the same path replaces one still waiting. done runs on the writer.
func (c *cardIO) Write(path string, data []byte, sync bool, done func(error)) {
	c.wmu.Lock()
	if _, ok := c.wq[path]; !ok {
		c.worder = append(c.worder, path)
	}
	c.wq[path] = cardWrite{data, sync, done}
	c.wmu.Unlock()
	select {
	case c.wkick <- struct{}{}:
	default:
	}
}

func (c *cardIO) writeLoop() {
	for range c.wkick {
		for {
			c.wmu.Lock()
			if len(c.worder) == 0 {
				c.wmu.Unlock()
				break
			}
			path := c.worder[0]
			c.worder = c.worder[1:]
			w := c.wq[path]
			delete(c.wq, path)
			c.wbusy = true
			c.wmu.Unlock()
			err := writeAtomic(path, w.data, w.sync)
			c.Invalidate(path)
			if w.done != nil {
				w.done(err)
			}
			c.wmu.Lock()
			c.wbusy = false
			c.wmu.Unlock()
		}
	}
}

// Pending: writes waiting or in flight.
func (c *cardIO) Pending() int {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	n := len(c.worder)
	if c.wbusy {
		n++
	}
	return n
}

// Flush waits until every queued write is on the card (or the timeout).
// tick runs while waiting (exit keeps the supervisor's heartbeat going).
func (c *cardIO) Flush(timeout time.Duration, tick func()) bool {
	for t0 := time.Now(); c.Pending() > 0; time.Sleep(20 * time.Millisecond) {
		if time.Since(t0) > timeout {
			return false
		}
		if tick != nil {
			tick()
		}
	}
	return true
}

// writeAtomic: tmp, (fsync), rename, so a crash never leaves half a file.
func writeAtomic(path string, data []byte, sync bool) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil && sync {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}

// ---------------------------------------------------------------- 0.9.33: a pad's audio in memory

// padAudio: a stretch of a WAV as one signed value per frame ((L+R)/2),
// for drawing TRIM at any zoom without reading the card. 0.9.56: signed
// (it was the level only, so close up TRIM could draw blocks, not the wave).
type padAudio struct {
	rate float64
	sig  []int16
	peak uint16 // the largest |value|
}

// Audio: the stretch [start, start+length) s of a WAV, read in the background;
// nil until it is in memory. 0.15.4: the whole pad, as the engine plays it (up
// to padMaxSecs): it was cut at 30 s and then stretched over the pad's width,
// so on a 300 s pad the picture was 10x off the IN / OUT markers.
func (c *cardIO) Audio(path string, start, length float64) *padAudio {
	if path == "" || length <= 0 {
		return nil
	}
	length = math.Min(length, padMaxSecs)
	key := fmt.Sprintf("%s|%.4f|%.4f", path, start, length)
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.audio == nil {
		c.audio = map[string]*padAudio{}
	}
	if p, ok := c.audio[key]; ok {
		return p
	}
	c.queue("a|"+key, func() {
		p := readPadAudio(path, start, length)
		c.mu.Lock()
		held := len(p.sig)
		for _, q := range c.audio {
			held += len(q.sig)
		}
		if len(c.audio) > 6 || held > 40_000_000 { // a few pads' worth (a 300 s pad is 29 MB)
			c.audio = map[string]*padAudio{}
		}
		c.audio[key] = p
		c.mu.Unlock()
	})
	return nil
}

func readPadAudio(path string, start, length float64) *padAudio {
	f, err := os.Open(path)
	if err != nil {
		return &padAudio{}
	}
	defer f.Close()
	h, ok := readWavHdr(f)
	if !ok || h.frames <= 0 || h.rate <= 0 {
		return &padAudio{}
	}
	a0 := int64(math.Max(0, start) * h.rate)
	n := min(h.frames-a0, int64(length*h.rate))
	if n <= 0 {
		return &padAudio{rate: h.rate}
	}
	fb := int64(h.ch * h.bits / 8)
	p := &padAudio{rate: h.rate, sig: make([]int16, n)}
	buf := make([]byte, 8192*fb)
	for at := int64(0); at < n; {
		want := min(int64(8192), n-at)
		got, _ := f.ReadAt(buf[:want*fb], h.dataAt+(a0+at)*fb)
		fr := int64(got) / fb
		if fr <= 0 {
			break
		}
		for i := int64(0); i < fr; i++ {
			m := math.Max(-1, math.Min(1, h.sample(buf, int(i))/2)) // (L+R)/2
			v := int16(math.Round(m * 32767))
			p.sig[at+i] = v
			p.peak = max(p.peak, uint16(math.Abs(float64(v))))
		}
		at += fr
	}
	return p
}

// span (0.9.56): what to draw for the view [v0, v0+z) of the stretch (0..1)
// in cols columns, scaled by the whole stretch's peak (zooming never changes
// the height): each column's lowest and highest value; or, zoomed in past a
// sample per column, the samples themselves (line true: vals, at positions
// pos 0..1 of the stretch).
func (p *padAudio) span(v0, z float64, cols int) (lo, hi []float64, line bool, pos, vals []float64) {
	n := len(p.sig)
	if n == 0 || cols <= 0 {
		return
	}
	pk := math.Max(1, float64(p.peak))
	if z*float64(n) < float64(cols)*1.2 {
		a := max(0, int(v0*float64(n))-1)
		b := min(n-1, int((v0+z)*float64(n))+1)
		for i := a; i <= b; i++ {
			pos = append(pos, (float64(i)+0.5)/float64(n))
			vals = append(vals, float64(p.sig[i])/pk)
		}
		return nil, nil, true, pos, vals
	}
	lo, hi = make([]float64, cols), make([]float64, cols)
	for c := 0; c < cols; c++ {
		a := int((v0 + z*float64(c)/float64(cols)) * float64(n))
		b := int((v0 + z*float64(c+1)/float64(cols)) * float64(n))
		a, b = max(0, min(n-1, a)), max(0, min(n, b))
		if b <= a {
			b = a + 1
		}
		mn, mx := int16(32767), int16(-32768)
		step := max(1, (b-a)/2048) // 0.11.9: up to 2048 looks per column (every sample under ~6 s at 284 px): transients aren't skipped
		for i := a; i < b; i += step {
			mn, mx = min(mn, p.sig[i]), max(mx, p.sig[i])
		}
		lo[c], hi[c] = float64(mn)/pk, float64(mx)/pk
	}
	return lo, hi, false, nil, nil
}

// envSpan (0.13.5): the ENV view's picture of [f0, f1) of the stretch (0..1)
// in cols columns, scaled by the whole stretch's peak: per column the lowest
// and highest value and the RMS (the body of the sound); or, zoomed in past
// about a sample per column, the samples themselves (line: vals at pos 0..1).
func (p *padAudio) envSpan(f0, f1 float64, cols int) (lo, hi, rms []float64, line bool, pos, vals []float64) {
	n := len(p.sig)
	if n == 0 || cols <= 0 || f1 <= f0 {
		return
	}
	pk := math.Max(1, float64(p.peak))
	if (f1-f0)*float64(n) < float64(cols)*1.2 {
		a := max(0, int(f0*float64(n))-1)
		b := min(n-1, int(f1*float64(n))+1)
		for i := a; i <= b; i++ {
			pos = append(pos, (float64(i)+0.5)/float64(n))
			vals = append(vals, float64(p.sig[i])/pk)
		}
		return nil, nil, nil, true, pos, vals
	}
	lo, hi, rms = make([]float64, cols), make([]float64, cols), make([]float64, cols)
	for c := 0; c < cols; c++ {
		a := int((f0 + (f1-f0)*float64(c)/float64(cols)) * float64(n))
		b := int((f0 + (f1-f0)*float64(c+1)/float64(cols)) * float64(n))
		a, b = max(0, min(n-1, a)), max(0, min(n, b))
		if b <= a {
			b = a + 1
		}
		mn, mx := int16(32767), int16(-32768)
		step := max(1, (b-a)/2048)
		sq, k := 0.0, 0
		for i := a; i < b; i += step {
			v := p.sig[i]
			mn, mx = min(mn, v), max(mx, v)
			sq += float64(v) * float64(v)
			k++
		}
		lo[c], hi[c] = float64(mn)/pk, float64(mx)/pk
		rms[c] = math.Sqrt(sq/float64(max(1, k))) / pk
	}
	return lo, hi, rms, false, nil, nil
}
