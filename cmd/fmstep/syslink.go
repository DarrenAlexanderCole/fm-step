package main

// 0.14.6 USB LINK /sys: what the MPC's processor is doing, read only, as plain
// text (no shell on the MPC). The same as cat /proc/cpuinfo, the online cores,
// /proc/stat over one second (each core's load) and top -H (each thread's share,
// its core, its policy and priority), plus the clock governors and where the
// interrupts land. ?ms= sets the window (100 .. 5000, 1000 by default).
// 0.14.7: the engine's last DSP STATS, and ?par=0 / ?par=1 switches the voices
// between the audio thread alone and the cores, to compare.

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

func (d *devlink) serveSys(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	ms, _ := strconv.Atoi(r.URL.Query().Get("ms"))
	if ms < 100 || ms > 5000 {
		ms = 1000
	}
	var b strings.Builder
	sysFile := func(title, p string) {
		s, err := os.ReadFile(p)
		if err != nil {
			fmt.Fprintf(&b, "== %s: %v\n\n", title, err)
			return
		}
		fmt.Fprintf(&b, "== %s\n%s\n", title, strings.TrimRight(string(s), "\n")+"\n")
	}
	fmt.Fprintf(&b, "FM-STEP %s  /sys  window %d ms\n\n", d.version, ms)
	// 0.14.7: ?par=0 renders every voice on the audio thread, ?par=1 over the cores (until restart)
	if par := r.URL.Query().Get("par"); (par == "0" || par == "1") && d.dspSend != nil {
		d.dspSend("PAR " + par)
		fmt.Fprintf(&b, "== PAR %s sent to the engine (the next DSP STATS show it)\n\n", par)
	}
	// 0.15.0: ?os=0 runs the instruments' filters and drives at 1x, ?os=1 at 4x (until restart)
	if os := r.URL.Query().Get("os"); (os == "0" || os == "1") && d.dspSend != nil {
		d.dspSend("OS " + os)
		fmt.Fprintf(&b, "== OS %s sent to the engine (the next DSP STATS show it)\n\n", os)
	}
	if lg, err := os.ReadFile(filepath.Join(d.logDir, "app.log")); err == nil {
		var st []string
		for _, ln := range strings.Split(string(tailLines(lg, 400)), "\n") {
			if strings.Contains(ln, "DSP STATS") {
				st = append(st, ln)
			}
		}
		if len(st) > 6 {
			st = st[len(st)-6:]
		}
		fmt.Fprintf(&b, "== the engine's last DSP STATS (every 10 s)\n%s\n\n", strings.Join(st, "\n"))
	}
	sysFile("cpu online", "/sys/devices/system/cpu/online")
	sysFile("loadavg", "/proc/loadavg")

	// the clocks: governor, now, range per core
	b.WriteString("== cpufreq\n")
	cpus, _ := filepath.Glob("/sys/devices/system/cpu/cpu[0-9]*")
	sort.Strings(cpus)
	rd := func(p string) string {
		s, err := os.ReadFile(p)
		if err != nil {
			return "-"
		}
		return strings.TrimSpace(string(s))
	}
	for _, c := range cpus {
		f := filepath.Join(c, "cpufreq")
		fmt.Fprintf(&b, "%s online=%s gov=%s cur=%s min=%s max=%s avail=[%s]\n", filepath.Base(c), rd(filepath.Join(c, "online")),
			rd(filepath.Join(f, "scaling_governor")), rd(filepath.Join(f, "scaling_cur_freq")), rd(filepath.Join(f, "scaling_min_freq")),
			rd(filepath.Join(f, "scaling_max_freq")), rd(filepath.Join(f, "scaling_available_frequencies")))
	}
	b.WriteString("\n")

	// two samples, ms apart: each core's busy share and each thread's
	stat0, tasks0 := sysCPUStat(), sysTasks()
	time.Sleep(time.Duration(ms) * time.Millisecond)
	stat1, tasks1 := sysCPUStat(), sysTasks()
	b.WriteString("== /proc/stat over the window (busy %, of which irq+softirq %)\n")
	for _, k := range sysSortedKeys(stat1) {
		a, z := stat0[k], stat1[k]
		if len(a) < 8 || len(z) < 8 {
			continue
		}
		var tot, idle, irq float64
		for i := range z {
			if i < len(a) {
				tot += float64(z[i] - a[i])
			}
		}
		idle = float64(z[3]-a[3]) + float64(z[4]-a[4])
		irq = float64(z[5]-a[5]) + float64(z[6]-a[6])
		if tot > 0 {
			fmt.Fprintf(&b, "%-5s busy %5.1f%%  irq %4.1f%%\n", k, 100*(tot-idle)/tot, 100*irq/tot)
		}
	}
	b.WriteString("\n")

	hz := 100.0 // USER_HZ
	type row struct {
		pct               float64
		pid, tid, comm    string
		cpu, policy, prio string
		allowed, procName string
	}
	var rows []row
	for id, t1 := range tasks1 {
		t0, ok := tasks0[id]
		if !ok {
			continue
		}
		pct := 100 * float64(t1.ticks-t0.ticks) / hz / (float64(ms) / 1000)
		rows = append(rows, row{pct, t1.pid, t1.tid, t1.comm, t1.cpu, t1.policy, t1.prio, t1.allowed, t1.proc})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].pct > rows[j].pct })
	b.WriteString("== threads (top -H): %CPU of one core over the window\n")
	fmt.Fprintf(&b, "%6s %6s %6s %-18s %-20s %3s %-5s %4s %s\n", "%CPU", "PID", "TID", "PROCESS", "THREAD", "CPU", "POL", "PRIO", "ALLOWED")
	for i, x := range rows {
		if i >= 40 || (x.pct < 0.05 && !strings.HasPrefix(x.procName, "fmstep")) {
			continue
		}
		fmt.Fprintf(&b, "%6.1f %6s %6s %-18s %-20s %3s %-5s %4s %s\n", x.pct, x.pid, x.tid, x.procName, x.comm, x.cpu, x.policy, x.prio, x.allowed)
	}
	b.WriteString("\n")
	sysFile("interrupts", "/proc/interrupts")
	sysFile("meminfo", "/proc/meminfo")
	sysFile("cpuinfo", "/proc/cpuinfo")
	w.Write([]byte(b.String()))
}

// sysCPUStat: /proc/stat's cpu lines, name -> the counters
func sysCPUStat() map[string][]uint64 {
	out := map[string][]uint64{}
	s, err := os.ReadFile("/proc/stat")
	if err != nil {
		return out
	}
	for _, ln := range strings.Split(string(s), "\n") {
		f := strings.Fields(ln)
		if len(f) < 9 || !strings.HasPrefix(f[0], "cpu") {
			continue
		}
		var v []uint64
		for _, x := range f[1:] {
			n, _ := strconv.ParseUint(x, 10, 64)
			v = append(v, n)
		}
		out[f[0]] = v
	}
	return out
}

func sysSortedKeys(m map[string][]uint64) []string {
	var k []string
	for x := range m {
		k = append(k, x)
	}
	sort.Slice(k, func(i, j int) bool { // cpu (the total) first, then cpu0, cpu1 ...
		if len(k[i]) != len(k[j]) {
			return len(k[i]) < len(k[j])
		}
		return k[i] < k[j]
	})
	return k
}

type sysTask struct {
	pid, tid, comm, proc string
	cpu, policy, prio    string
	allowed              string
	ticks                uint64
}

var sysPolicies = []string{"OTHER", "FIFO", "RR", "BATCH", "ISO", "IDLE", "DL"}

// sysTasks: every thread of every process, by pid/tid
func sysTasks() map[string]sysTask {
	out := map[string]sysTask{}
	procs, _ := filepath.Glob("/proc/[0-9]*")
	for _, p := range procs {
		pid := filepath.Base(p)
		pname := ""
		if c, err := os.ReadFile(filepath.Join(p, "comm")); err == nil {
			pname = strings.TrimSpace(string(c))
		}
		tasks, _ := filepath.Glob(filepath.Join(p, "task", "[0-9]*"))
		for _, t := range tasks {
			s, err := os.ReadFile(filepath.Join(t, "stat"))
			if err != nil {
				continue
			}
			st := string(s)
			i, j := strings.IndexByte(st, '('), strings.LastIndexByte(st, ')')
			if i < 0 || j < i {
				continue
			}
			f := strings.Fields(st[j+1:]) // f[0] is field 3 (state)
			if len(f) < 39 {
				continue
			}
			ut, _ := strconv.ParseUint(f[11], 10, 64) // 14 utime
			sy, _ := strconv.ParseUint(f[12], 10, 64) // 15 stime
			pol, _ := strconv.Atoi(f[38])             // 41 policy
			polS := strconv.Itoa(pol)
			if pol >= 0 && pol < len(sysPolicies) {
				polS = sysPolicies[pol]
			}
			allowed := ""
			if ss, err := os.ReadFile(filepath.Join(t, "status")); err == nil {
				for _, ln := range strings.Split(string(ss), "\n") {
					if strings.HasPrefix(ln, "Cpus_allowed_list:") {
						allowed = strings.TrimSpace(strings.TrimPrefix(ln, "Cpus_allowed_list:"))
					}
				}
			}
			tid := filepath.Base(t)
			out[pid+"/"+tid] = sysTask{pid: pid, tid: tid, comm: st[i+1 : j], proc: pname,
				cpu: f[36], policy: polS, prio: f[37], allowed: allowed, ticks: ut + sy} // 39 processor, 40 rt_priority
		}
	}
	return out
}
