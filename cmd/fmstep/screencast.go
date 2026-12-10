package main

// 0.12.0 SCREEN TO USB (GLOBAL): the MPC's USB-C port already offers a small
// network link (the gadget's NCM function, usb0) next to its audio and MIDI.
// With this on, FM-STEP gives usb0 a link-local address and serves the
// screen over it: a computer on the cable opens http://169.254.77.1 and sees
// the screen live (for Zoom: share that window, or use it as an OBS browser
// source and OBS's virtual camera). The sound goes over the same cable as
// always (the MPC is a USB audio device). Off by default; nothing is sent
// unless a page is open, and only frames that changed are encoded.

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

const (
	castIP   = "169.254.77.1"
	castMask = "255.255.0.0"
)

var pScreenUsb = param{key: "screen_usb", label: "USB LINK", max: 1, steps: 2, show: func(v float64) string {
	if v < 0.5 {
		return "OFF"
	}
	if castShow != "" {
		return castShow
	}
	return "STARTING"
}}

// castShow: what the GLOBAL row says while it's on (the address, or why not).
var castShow string

func init() { charDefaults["screen_usb"] = 0 }

type caster struct {
	mu      sync.Mutex
	pix     []uint32
	w, h    int
	seq     uint64
	ch      chan struct{} // closed and replaced on each new frame
	pngSeq  uint64
	png     []byte
	clients atomic.Int32
	frames  atomic.Int64
	srv     *http.Server
	ln      net.Listener
	iface   string
	ownIP   bool // we gave usb0 its address (and take it back when stopping)
	URL     string
	logf    func(string, ...any)
	wait    time.Duration // how long a page waits for a new frame (then 204)
	minGap  time.Duration // at most ~30 frames a second per page
	seen    map[string]bool
	dev     *devlink // 0.12.1: logs, update, restart
}

// netUp / netDown are variables so tests run without root or a usb0.
var (
	castNetUp   = usbNetUp
	castNetDown = usbNetDown
	castListen  = func() (net.Listener, error) {
		if ln, err := net.Listen("tcp", ":80"); err == nil {
			return ln, nil
		}
		return net.Listen("tcp", ":8080")
	}
)

func newCaster(logf func(string, ...any)) *caster {
	return &caster{ch: make(chan struct{}), logf: logf, wait: 1500 * time.Millisecond, minGap: 30 * time.Millisecond, seen: map[string]bool{}}
}

// tap takes a copy of each changed frame (panel.Screen.Tap).
func (c *caster) tap(pix []uint32, w, h int) {
	c.mu.Lock()
	if len(c.pix) != len(pix) {
		c.pix = make([]uint32, len(pix))
	}
	copy(c.pix, pix)
	c.w, c.h = w, h
	c.seq++
	close(c.ch)
	c.ch = make(chan struct{})
	c.mu.Unlock()
}

func (c *caster) start() error {
	iface, own, err := castNetUp()
	if err != nil {
		c.logf("SCREEN_USB_NET_ERR %v", err)
		// still serve: the link may come up with its own address
	}
	c.iface, c.ownIP = iface, own
	ln, lerr := castListen()
	if lerr != nil {
		if own {
			castNetDown(iface)
		}
		return fmt.Errorf("NO PORT: %v", lerr)
	}
	c.ln = ln
	port := ln.Addr().(*net.TCPAddr).Port
	host := castIP
	if !own {
		if ip := ifaceIPv4(iface); ip != "" {
			host = ip
		}
	}
	c.URL = "http://" + host
	if port != 80 {
		c.URL += ":" + strconv.Itoa(port)
	}
	c.srv = &http.Server{Handler: c.handler(), ReadHeaderTimeout: 5 * time.Second}
	go c.srv.Serve(ln)
	c.logf("SCREEN_USB_ON url=%s iface=%s own_ip=%t net_err=%v", c.URL, iface, own, err)
	if err != nil {
		return err
	}
	return nil
}

func (c *caster) stop() {
	if c.srv != nil {
		c.srv.Close()
		c.srv = nil
	}
	if c.ownIP {
		castNetDown(c.iface)
		c.ownIP = false
	}
	c.logf("SCREEN_USB_OFF frames=%d", c.frames.Load())
}

func (c *caster) handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		c.mu.Lock()
		if host, _, _ := net.SplitHostPort(r.RemoteAddr); !c.seen[host] {
			c.seen[host] = true
			c.mu.Unlock()
			c.logf("SCREEN_USB_PAGE from=%s ua=%q", host, r.UserAgent())
		} else {
			c.mu.Unlock()
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write([]byte(strings.Replace(castPage, "<body>", "<body>"+clockJS, 1)))
	})
	m.HandleFunc("/frame", c.serveFrame)
	if c.dev != nil {
		c.dev.routes(m)
	}
	return m
}

// serveFrame: /frame?after=N waits (up to c.wait) for a frame newer than N
// and sends it as a PNG with its number in X-Seq; 204 if none came.
func (c *caster) serveFrame(w http.ResponseWriter, r *http.Request) {
	c.clients.Add(1)
	defer c.clients.Add(-1)
	after, _ := strconv.ParseUint(r.URL.Query().Get("after"), 10, 64)
	t0 := time.Now()
	deadline := time.NewTimer(c.wait)
	defer deadline.Stop()
	for {
		c.mu.Lock()
		seq, ch := c.seq, c.ch
		c.mu.Unlock()
		if seq > after && seq > 0 {
			break
		}
		select {
		case <-ch:
		case <-deadline.C:
			w.Header().Set("Cache-Control", "no-store")
			w.WriteHeader(http.StatusNoContent)
			return
		case <-r.Context().Done():
			return
		}
	}
	if d := c.minGap - time.Since(t0); d > 0 && after > 0 {
		time.Sleep(d) // keeps a fast page from re-encoding every 5 ms frame
	}
	b, seq := c.encode()
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Seq", strconv.FormatUint(seq, 10))
	w.Header().Set("Access-Control-Expose-Headers", "X-Seq")
	w.Write(b)
	c.frames.Add(1)
}

// encode returns the newest frame as a PNG (encoded once per frame).
func (c *caster) encode() ([]byte, uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.pngSeq == c.seq && c.png != nil {
		return c.png, c.seq
	}
	img := image.NewNRGBA(image.Rect(0, 0, c.w, c.h))
	for i, v := range c.pix {
		o := i * 4
		img.Pix[o], img.Pix[o+1], img.Pix[o+2], img.Pix[o+3] = uint8(v>>16), uint8(v>>8), uint8(v), 255
	}
	var buf bytes.Buffer
	(&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&buf, img)
	c.png, c.pngSeq = buf.Bytes(), c.seq
	return c.png, c.seq
}

// castTick (UI loop): starts / stops with the GLOBAL row.
func (a *app) castTick() {
	want := a.char != nil && a.char["screen_usb"] > 0.5
	if want == (a.cast != nil) {
		return
	}
	if !want {
		a.castStop()
		a.say("USB LINK OFF")
		return
	}
	c := newCaster(a.log)
	sd := os.Getenv("FMSTEP_SD")
	c.dev = &devlink{logDir: filepath.Join(sd, "FMSTEP", "logs"), cardRoot: cardRootOf(sd), version: appVersion, logf: a.log,
		restart: func() { a.linkRestart.Store(true) }, dspSend: func(l string) { a.dsp.send("%s", l) }}
	if err := c.start(); err != nil && c.srv == nil {
		castShow = "NOT AVAILABLE"
		a.say("USB LINK: " + err.Error())
		a.char["screen_usb"] = 0
		return
	} else if err != nil {
		castShow = c.URL[len("http://"):] + " (CHECK CABLE)"
	} else {
		castShow = c.URL[len("http://"):]
	}
	a.cast = c
	if a.scr != nil {
		a.scr.Tap = c.tap
		a.scr.Invalidate() // the next flush sends a whole frame
	}
	a.say("USB LINK ON  ·  OPEN " + c.URL + " ON YOUR COMPUTER")
	a.dirty = true
}

func (a *app) castStop() {
	if a.cast == nil {
		return
	}
	if a.scr != nil {
		a.scr.Tap = nil
	}
	a.cast.stop()
	a.cast = nil
	castShow = ""
}

// castToggle: PUSH on the SCREEN TO USB row.
func (a *app) castToggle() {
	a.setVal("screen_usb", 1-a.val("screen_usb"))
	a.castTick()
	a.dirty = true
}

// ---- usb0: a link-local IPv4 address, set with ioctls (no tools needed) ----

const (
	siocgifflags   = 0x8913
	siocsifflags   = 0x8914
	siocgifaddr    = 0x8915
	siocsifaddr    = 0x8916
	siocsifnetmask = 0x891c
	iffUp          = 0x1
	iffRunning     = 0x40
)

type ifreqAddr struct { // struct ifreq with a sockaddr_in, 40 bytes
	Name   [16]byte
	Family uint16
	Port   uint16
	Addr   [4]byte
	_      [8]byte
	_      [8]byte
}

type ifreqFlags struct {
	Name  [16]byte
	Flags uint16
	_     [22]byte
}

// usbIface: the gadget's network interface (usb0 on the MPC).
func usbIface() string {
	ifs, _ := net.Interfaces()
	for _, want := range []string{"usb0", "usb", "ncm"} {
		for _, i := range ifs {
			if i.Name == want || (len(want) < 4 && len(i.Name) > len(want) && i.Name[:len(want)] == want) {
				return i.Name
			}
		}
	}
	return ""
}

func ifaceIPv4(name string) string {
	i, err := net.InterfaceByName(name)
	if err != nil {
		return ""
	}
	as, _ := i.Addrs()
	for _, a := range as {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil {
			return n.IP.String()
		}
	}
	return ""
}

func ifIoctl(fd int, req uintptr, p unsafe.Pointer) error {
	_, _, e := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), req, uintptr(p))
	if e != 0 {
		return e
	}
	return nil
}

func ipv4(s string) [4]byte {
	var b [4]byte
	copy(b[:], net.ParseIP(s).To4())
	return b
}

// usbNetUp gives usb0 169.254.77.1/16 unless it already has an address, and
// brings it up. own is true when the address is ours.
func usbNetUp() (iface string, own bool, err error) {
	iface = usbIface()
	if iface == "" {
		return "", false, fmt.Errorf("no usb0")
	}
	if ifaceIPv4(iface) != "" {
		return iface, false, nil
	}
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM, 0)
	if err != nil {
		return iface, false, err
	}
	defer syscall.Close(fd)
	var ra ifreqAddr
	copy(ra.Name[:], iface)
	ra.Family = syscall.AF_INET
	ra.Addr = ipv4(castIP)
	if err := ifIoctl(fd, siocsifaddr, unsafe.Pointer(&ra)); err != nil {
		return iface, false, fmt.Errorf("set address: %v", err)
	}
	ra.Addr = ipv4(castMask)
	if err := ifIoctl(fd, siocsifnetmask, unsafe.Pointer(&ra)); err != nil {
		return iface, true, fmt.Errorf("set netmask: %v", err)
	}
	var rf ifreqFlags
	copy(rf.Name[:], iface)
	if err := ifIoctl(fd, siocgifflags, unsafe.Pointer(&rf)); err != nil {
		return iface, true, fmt.Errorf("get flags: %v", err)
	}
	rf.Flags |= iffUp | iffRunning
	if err := ifIoctl(fd, siocsifflags, unsafe.Pointer(&rf)); err != nil {
		return iface, true, fmt.Errorf("up: %v", err)
	}
	return iface, true, nil
}

// usbNetDown takes our address off again (the link itself stays as it was).
func usbNetDown(iface string) {
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM, 0)
	if err != nil {
		return
	}
	defer syscall.Close(fd)
	var ra ifreqAddr
	copy(ra.Name[:], iface)
	ra.Family = syscall.AF_INET
	ifIoctl(fd, siocsifaddr, unsafe.Pointer(&ra)) // 0.0.0.0 removes it
}

const castPage = `<!doctype html>
<html><head><meta charset="utf-8"><title>FM-STEP screen</title>
<meta name="viewport" content="width=device-width,initial-scale=1">
<style>
html,body{margin:0;height:100%;background:#000;overflow:hidden}
canvas{position:absolute;left:50%;top:50%;transform:translate(-50%,-50%)}
#s{position:fixed;left:10px;bottom:8px;font:12px ui-monospace,monospace;color:#666}
#nav{position:fixed;right:12px;top:8px;font:12px ui-monospace,monospace}#nav a{color:#777;margin-left:12px}
</style></head>
<body><canvas id="c"></canvas><div id="s">connecting…</div><div id="nav"><a href="/files">files</a><a href="/logs">logs</a><a href="/update">update</a></div>
<script>
const c=document.getElementById('c'),x=c.getContext('2d'),s=document.getElementById('s');
const bare=/bare/.test(location.search);
if(bare){s.style.display='none';document.getElementById('nav').style.display='none';}
// 0.12.1: draw at the display's own pixels, each MPC pixel a solid block, so it stays sharp at any size
let W=320,H=240,last=null;
function fit(){const d=window.devicePixelRatio||1,k=Math.min(innerWidth/W,innerHeight/H);
 const cw=Math.floor(W*k),ch=Math.floor(H*k);c.style.width=cw+'px';c.style.height=ch+'px';
 c.width=Math.round(cw*d);c.height=Math.round(ch*d);draw();}
function draw(){if(!last)return;x.imageSmoothingEnabled=false;x.drawImage(last,0,0,c.width,c.height);}
addEventListener('resize',fit);fit();
let seq=0,n=0,t=performance.now();
async function loop(){
 for(;;){
  try{
   const r=await fetch('/frame?after='+seq,{cache:'no-store'});
   if(r.status===200){
    seq=+r.headers.get('X-Seq')||seq;
    const b=await createImageBitmap(await r.blob());
    if(last)last.close();last=b;
    if(b.width!==W||b.height!==H){W=b.width;H=b.height;fit();}else draw();n++;
   }
  }catch(e){s.textContent='waiting for FM-STEP (GLOBAL › USB LINK)…';await new Promise(r=>setTimeout(r,1000));continue;}
  const now=performance.now();
  if(now-t>1000){s.textContent='FM-STEP  '+n+' fps  ·  add ?bare to hide this';n=0;t=now;}
 }
}
loop();
</script></body></html>`

func sizeofIfreqs() [2]uintptr {
	return [2]uintptr{unsafe.Sizeof(ifreqAddr{}), unsafe.Sizeof(ifreqFlags{})}
}
