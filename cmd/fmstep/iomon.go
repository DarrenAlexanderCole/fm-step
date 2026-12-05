package main

// iomon.go (0.9.30): the output check's ears.
//
// On the MPC Sample the stock software turns the speaker off when something is
// plugged in. FM-STEP stops the stock software, so nothing does that yet, and
// how the MPC reports its jacks is not documented. This watches everything
// that could carry it and writes it to app.log, read-only:
//   - input devices that report switches (headphone / line-out insert),
//   - the sound cards' mixer controls (names, values, and every change),
//   - extcon devices (another way Linux reports cables).
// Nothing here changes a setting; 0.9.31 will use what this finds.

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	evSW  = 0x05
	evKEY = 0x01
)

var swNames = map[uint16]string{
	0x00: "LID", 0x02: "HEADPHONE_INSERT", 0x04: "MICROPHONE_INSERT", 0x05: "DOCK",
	0x06: "LINEOUT_INSERT", 0x07: "JACK_PHYSICAL_INSERT", 0x08: "VIDEOOUT_INSERT",
	0x0d: "LINEIN_INSERT", 0x0e: "MUTE_DEVICE",
}

func swName(c uint16) string {
	if n, ok := swNames[c]; ok {
		return n
	}
	return fmt.Sprintf("SW_%#x", c)
}

// ioMonitor starts the watchers (goroutines; logf must be goroutine-safe).
func ioMonitor(logf func(string, ...any)) {
	go func() {
		if b, err := os.ReadFile("/proc/asound/cards"); err == nil {
			for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
				logf("IO_CARD %s", strings.TrimSpace(l))
			}
		}
		ioInputs(logf)
		go ioMixerWatch(logf)
		go ioExtconWatch(logf)
		go func() { time.Sleep(6 * time.Second); ioSched(logf) }()
	}()
}

// ioSched (0.9.36): the kernel, the USB link speed and every real-time thread
// with its priority, to check that FM-STEP's threads sit under the interrupt
// threads (the USB-C clicks came every audio period).
func ioSched(logf func(string, ...any)) {
	rel := readTrim("/proc/sys/kernel/osrelease")
	ver := readTrim("/proc/sys/kernel/version")
	logf("IO_KERNEL release=%q version=%q realtime=%q", rel, ver, readTrim("/sys/kernel/realtime"))
	udcs, _ := filepath.Glob("/sys/class/udc/*")
	for _, u := range udcs {
		logf("IO_UDC %s speed=%q state=%q max=%q", filepath.Base(u), readTrim(filepath.Join(u, "current_speed")),
			readTrim(filepath.Join(u, "state")), readTrim(filepath.Join(u, "maximum_speed")))
	}
	if b, err := os.ReadFile("/proc/interrupts"); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			if ll := strings.ToLower(l); strings.Contains(ll, "usb") || strings.Contains(ll, "dwc") || strings.Contains(ll, "otg") || strings.Contains(ll, "i2s") {
				logf("IO_IRQ %s", strings.Join(strings.Fields(l), " "))
			}
		}
	}
	tasks, _ := filepath.Glob("/proc/[0-9]*/task/[0-9]*/stat")
	var rt []string
	for _, t := range tasks {
		b, err := os.ReadFile(t)
		if err != nil {
			continue
		}
		st := string(b)
		i, j := strings.IndexByte(st, '('), strings.LastIndexByte(st, ')')
		if i < 0 || j < i {
			continue
		}
		f := strings.Fields(st[j+1:])
		// after "comm)": rt_priority (field 40) is f[37], policy (41) f[38]
		if len(f) < 39 || f[38] == "0" {
			continue
		}
		rt = append(rt, fmt.Sprintf("%s=%s", st[i+1:j], f[37])) // name=FIFO/RR priority
	}
	sort.Strings(rt)
	logf("IO_RT_THREADS n=%d %s", len(rt), strings.Join(rt, " "))
}

// ---------------------------------------------------------------- input devices

func ioInputs(logf func(string, ...any)) {
	ents, _ := filepath.Glob("/sys/class/input/event*")
	sort.Strings(ents)
	for _, e := range ents {
		ev := filepath.Base(e)
		name := readTrim(filepath.Join(e, "device", "name"))
		sw := readTrim(filepath.Join(e, "device", "capabilities", "sw"))
		key := readTrim(filepath.Join(e, "device", "capabilities", "key"))
		logf("IO_INPUT %s name=%q sw=%s key_bits=%d", ev, name, sw, bitCount(key))
		ln := strings.ToLower(name)
		hasSW := sw != "" && sw != "0"
		jacky := strings.Contains(ln, "jack") || strings.Contains(ln, "headphone") || strings.Contains(ln, "hp") ||
			strings.Contains(ln, "gpio") || strings.Contains(ln, "det") || strings.Contains(ln, "line")
		if hasSW || jacky {
			go ioWatchInput("/dev/input/"+ev, name, hasSW, logf)
		}
	}
}

func ioWatchInput(dev, name string, hasSW bool, logf func(string, ...any)) {
	f, err := os.Open(dev)
	if err != nil {
		logf("IO_INPUT_OPEN_FAILED %s %v", dev, err)
		return
	}
	defer f.Close()
	if hasSW { // the switches' state right now (EVIOCGSW)
		var st [8]byte
		req := uintptr(2<<30 | len(st)<<16 | 'E'<<8 | 0x1b)
		if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), req, uintptr(unsafe.Pointer(&st[0]))); e == 0 {
			var on []string
			for c := uint16(0); c < 64; c++ {
				if st[c/8]&(1<<(c%8)) != 0 {
					on = append(on, swName(c))
				}
			}
			logf("IO_SWITCH_STATE %s %q on=[%s]", dev, name, strings.Join(on, " "))
		}
	}
	buf := make([]byte, 24*16) // struct input_event on arm64: 16 time + type, code, value
	keys := 0
	for {
		n, err := f.Read(buf)
		if err != nil {
			logf("IO_INPUT_END %s %v", dev, err)
			return
		}
		for i := 0; i+24 <= n; i += 24 {
			typ := binary.LittleEndian.Uint16(buf[i+16:])
			code := binary.LittleEndian.Uint16(buf[i+18:])
			val := int32(binary.LittleEndian.Uint32(buf[i+20:]))
			switch typ {
			case evSW:
				logf("IO_SWITCH %s %q %s=%d", dev, name, swName(code), val)
			case evKEY:
				if keys < 200 { // a jack can show up as a key; don't flood the log
					keys++
					logf("IO_KEY %s %q code=%d value=%d", dev, name, code, val)
				}
			}
		}
	}
}

func readTrim(p string) string {
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func bitCount(hex string) int {
	n := 0
	for _, w := range strings.Fields(hex) {
		v, _ := strconv.ParseUint(w, 16, 64)
		for ; v != 0; v &= v - 1 {
			n++
		}
	}
	return n
}

// ---------------------------------------------------------------- mixer controls

// ALSA control ioctls, arm64 struct sizes: snd_ctl_elem_list 80,
// snd_ctl_elem_info 272, snd_ctl_elem_value 1224 (id 64 bytes each).
const (
	ctlElemList = 0xC0505510
	ctlElemInfo = 0xC1105511
	ctlElemRead = 0xC4C85512
)

type mixCtl struct {
	numid uint32
	name  string
	typ   int32
	count uint32
	enum  []string
}

func ioctlBuf(fd uintptr, req uintptr, b []byte) error {
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, req, uintptr(unsafe.Pointer(&b[0]))); e != 0 {
		return e
	}
	return nil
}

func cString(b []byte) string {
	if i := bytes.IndexByte(b, 0); i >= 0 {
		b = b[:i]
	}
	return string(b)
}

func mixList(f *os.File) ([]mixCtl, error) {
	fd := f.Fd()
	lst := make([]byte, 80)
	if err := ioctlBuf(fd, ctlElemList, lst); err != nil {
		return nil, err
	}
	count := binary.LittleEndian.Uint32(lst[12:])
	if count == 0 || count > 2048 {
		return nil, fmt.Errorf("count %d", count)
	}
	ids := make([]byte, int(count)*64)
	binary.LittleEndian.PutUint32(lst[0:], 0)     // offset
	binary.LittleEndian.PutUint32(lst[4:], count) // space
	binary.LittleEndian.PutUint64(lst[16:], uint64(uintptr(unsafe.Pointer(&ids[0]))))
	err := ioctlBuf(fd, ctlElemList, lst)
	if err != nil {
		return nil, err
	}
	used := binary.LittleEndian.Uint32(lst[8:])
	var out []mixCtl
	for k := 0; k < int(used) && k < int(count); k++ {
		id := ids[k*64 : k*64+64]
		c := mixCtl{numid: binary.LittleEndian.Uint32(id[0:]), name: cString(id[16:60])}
		info := make([]byte, 272)
		binary.LittleEndian.PutUint32(info[0:], c.numid)
		if ioctlBuf(fd, ctlElemInfo, info) == nil {
			c.typ = int32(binary.LittleEndian.Uint32(info[64:]))
			c.count = binary.LittleEndian.Uint32(info[72:])
			if c.typ == 3 { // ENUMERATED: item names
				items := binary.LittleEndian.Uint32(info[80:])
				for it := uint32(0); it < items && it < 64; it++ {
					ii := make([]byte, 272)
					binary.LittleEndian.PutUint32(ii[0:], c.numid)
					binary.LittleEndian.PutUint32(ii[84:], it)
					if ioctlBuf(fd, ctlElemInfo, ii) == nil {
						c.enum = append(c.enum, cString(ii[88:152]))
					}
				}
			}
		}
		out = append(out, c)
	}
	return out, nil
}

// mixRead: a control's value(s) as text ("" when unreadable or not a number).
func mixRead(f *os.File, c mixCtl) string {
	if c.typ < 1 || c.typ > 3 && c.typ != 6 {
		return ""
	}
	v := make([]byte, 1224)
	binary.LittleEndian.PutUint32(v[0:], c.numid)
	if ioctlBuf(f.Fd(), ctlElemRead, v) != nil {
		return "?"
	}
	n := int(min(c.count, 8))
	parts := make([]string, 0, n)
	for i := 0; i < n; i++ {
		switch c.typ {
		case 1: // BOOLEAN
			parts = append(parts, map[bool]string{true: "on", false: "off"}[binary.LittleEndian.Uint64(v[72+8*i:]) != 0])
		case 2, 6: // INTEGER, INTEGER64
			parts = append(parts, strconv.FormatInt(int64(binary.LittleEndian.Uint64(v[72+8*i:])), 10))
		case 3: // ENUMERATED
			it := binary.LittleEndian.Uint32(v[72+4*i:])
			if int(it) < len(c.enum) {
				parts = append(parts, strconv.Quote(c.enum[it]))
			} else {
				parts = append(parts, strconv.Itoa(int(it)))
			}
		}
	}
	return strings.Join(parts, ",")
}

// ioMixerWatch logs every card's controls once, then any change (polled).
func ioMixerWatch(logf func(string, ...any)) {
	devs, _ := filepath.Glob("/dev/snd/controlC*")
	sort.Strings(devs)
	type card struct {
		f    *os.File
		dev  string
		ctls []mixCtl
		last map[uint32]string
	}
	var cards []*card
	for _, d := range devs {
		f, err := os.Open(d)
		if err != nil {
			logf("IO_MIXER_OPEN_FAILED %s %v", d, err)
			continue
		}
		ctls, err := mixList(f)
		if err != nil {
			logf("IO_MIXER_LIST_FAILED %s %v", d, err)
			f.Close()
			continue
		}
		c := &card{f: f, dev: filepath.Base(d), ctls: ctls, last: map[uint32]string{}}
		for _, m := range ctls {
			val := mixRead(f, m)
			c.last[m.numid] = val
			extra := ""
			if len(m.enum) > 0 {
				extra = " items=" + strings.Join(m.enum, "|")
			}
			logf("IO_CTL %s #%d %q type=%d = %s%s", c.dev, m.numid, m.name, m.typ, val, extra)
		}
		cards = append(cards, c)
	}
	if len(cards) == 0 {
		return
	}
	for range time.Tick(500 * time.Millisecond) {
		for _, c := range cards {
			for _, m := range c.ctls {
				val := mixRead(c.f, m)
				if val != c.last[m.numid] {
					logf("IO_CTL_CHANGE %s #%d %q %s -> %s", c.dev, m.numid, m.name, c.last[m.numid], val)
					c.last[m.numid] = val
				}
			}
		}
	}
}

// ---------------------------------------------------------------- extcon

// ioUsbRoles (0.13.0): can the USB-C port be a host (a USB keyboard plugged
// straight in)? Read only: the device tree's dr_mode, role switches, the
// controller's mode. Logged once, for the next step.
func ioUsbRoles(logf func(string, ...any)) {
	var pats = []string{"/proc/device-tree/*usb*/dr_mode", "/proc/device-tree/*usb*/*usb*/dr_mode", "/proc/device-tree/*/*usb*/dr_mode",
		"/sys/class/usb_role/*/role", "/sys/kernel/debug/usb/*/mode", "/sys/bus/platform/devices/*usb*/mode", "/sys/devices/platform/*usb*/*/mode"}
	n := 0
	for _, p := range pats {
		fs, _ := filepath.Glob(p)
		for _, f := range fs {
			logf("IO_USB_ROLE %s = %q", f, strings.Trim(readTrim(f), "\x00"))
			n++
		}
	}
	hosts, _ := filepath.Glob("/sys/bus/usb/devices/usb*")
	logf("IO_USB_ROLE found=%d host_buses=%d", n, len(hosts))
}

func ioExtconWatch(logf func(string, ...any)) {
	ioUsbRoles(logf)
	ents, _ := filepath.Glob("/sys/class/extcon/*")
	if len(ents) == 0 {
		logf("IO_EXTCON none")
		return
	}
	last := map[string]string{}
	for _, e := range ents {
		st := readTrim(filepath.Join(e, "state"))
		last[e] = st
		logf("IO_EXTCON %s name=%q state=%q", filepath.Base(e), readTrim(filepath.Join(e, "name")), strings.ReplaceAll(st, "\n", " "))
	}
	for range time.Tick(500 * time.Millisecond) {
		for _, e := range ents {
			if st := readTrim(filepath.Join(e, "state")); st != last[e] {
				logf("IO_EXTCON_CHANGE %s %q -> %q", filepath.Base(e), strings.ReplaceAll(last[e], "\n", " "), strings.ReplaceAll(st, "\n", " "))
				last[e] = st
			}
		}
	}
}
