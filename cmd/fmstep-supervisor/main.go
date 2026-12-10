// fmstep-supervisor: runs the FM-STEP application in place of the stock
// MPC Sample software and guarantees a return to stock.
//
// It is started by the SD launcher as a transient systemd unit:
//
//	systemd-run --unit=fmstep-supervisor -p KillMode=control-group \
//	  -p WatchdogSec=10s -p NotifyAccess=main \
//	  -p ExecStopPost="/bin/sh /run/fmstep/bin/restore-stock.sh" ...
//
// If this process crashes or hangs, systemd kills the whole unit (including
// the application) and runs restore-stock.sh, which starts the stock unit.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"fmstep/internal/config"
	"fmstep/internal/link"
	"fmstep/internal/logx"
	"fmstep/internal/panel"
	"fmstep/internal/state"
	"fmstep/internal/stock"
)

type kind int

const (
	kExitStock kind = iota
	kReboot
	kFailedLaunch // died/froze before reaching "healthy"
	kRuntimeCrash // died/froze after reaching "healthy"
	kSDRemoved
	kSignal
	kPowerOff // 0.14.3
)

func (k kind) String() string {
	return [...]string{"exit_to_stock", "reboot_requested", "failed_launch", "runtime_crash", "sd_removed", "supervisor_signal", "power_off"}[k]
}

type result struct {
	kind   kind
	reason string
}

type sup struct {
	cfg          config.Config
	log          *logx.Logger
	st           state.Store
	stock        *stock.Controller
	sigs         chan os.Signal
	before       []string
	stockStopped bool
}

func main() {
	cfgPath := flag.String("config", "/run/fmstep/fmstep.conf", "config file")
	sd := flag.String("sd", "", "SD card root (overrides sd_root)")
	flag.Parse()

	cfg := config.Defaults()
	cfgErr := config.Load(*cfgPath, &cfg)
	if *sd != "" {
		cfg.SDRoot = *sd
	}
	os.MkdirAll(cfg.RunDir, 0755)
	fm := filepath.Join(cfg.SDRoot, "FMSTEP")
	os.MkdirAll(filepath.Join(fm, "logs"), 0755)
	log := logx.New(filepath.Join(fm, "logs", "recovery.log"), filepath.Join(cfg.RunDir, "recovery.log"))
	s := &sup{
		cfg: cfg, log: log, st: state.Store{Root: fm},
		stock: &stock.Controller{Systemctl: cfg.Systemctl, Unit: cfg.StockUnit, Exe: cfg.StockExe, Log: log},
		sigs:  make(chan os.Signal, 4),
	}
	signal.Notify(s.sigs, syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP)
	go s.watchdog()

	log.Event("SUPERVISOR_START", "pid", os.Getpid(), "sd", cfg.SDRoot, "app", cfg.AppPath)
	log.Event("POWER", "at", "start", "state", powerState())
	if cfg.Systemctl == "/usr/bin/systemctl" { // 0.9.38: when does the boot counter get reset?
		out, _ := exec.Command(cfg.Systemctl, "show", "-p", "Unit,TimersMonotonic,NextElapseUSecMonotonic,LastTriggerUSecMonotonic", strings.TrimSuffix(cfg.BootGoodUnit, ".service")+".timer").Output()
		log.Event("BOOT_GOOD_TIMER", "unit", cfg.BootGoodUnit, "show", strings.ReplaceAll(strings.TrimSpace(string(out)), "\n", " | "))
	}
	if cfgErr != nil {
		log.Event("CONFIG_ERROR", "err", cfgErr)
		s.restoreAndExit("config_error")
	}
	if cfg.AppPath == "" || cfg.SDRoot == "" {
		log.Event("CONFIG_INCOMPLETE")
		s.restoreAndExit("config_incomplete")
	}
	s.st.SetLastResult("running")

	// 0. Let the launcher (and the stock autorun runner waiting on it) finish
	// before the stock app is stopped, as am-mod does.
	if b, err := os.ReadFile(filepath.Join(cfg.RunDir, "launcher.pid")); err == nil {
		var lp int
		fmt.Sscanf(string(b), "%d", &lp)
		for i := 0; lp > 1 && i < 100; i++ {
			if syscall.Kill(lp, 0) != nil {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
	}

	// 1. Record which services are active, then stop the stock software.
	before, err := s.stock.ActiveServices()
	if err != nil {
		log.Event("SNAPSHOT_FAILED", "err", err)
	}
	s.before = before
	os.WriteFile(filepath.Join(cfg.RunDir, "services.before"), []byte(strings.Join(before, "\n")+"\n"), 0644)
	log.Event("SERVICES_BEFORE", "count", len(before), "list", strings.Join(before, ","))

	if err := s.stock.Stop(cfg.StockStopTimeout); err != nil {
		log.Event("STOCK_STOP_FAILED", "err", err)
		s.st.ClearPending() // nothing was launched; do not count as a failure
		s.restoreAndExit("stock_stop_failed")
	}
	s.stockStopped = true
	log.Event("STOCK_STOPPED")
	s.waitDevicesFree()

	// 2. Run the application with bounded restarts.
	restarts := 0
	var lastCrash time.Time
	for {
		r := s.runApp(restarts)
		log.Event("APP_ENDED", "outcome", r.kind, "reason", r.reason)
		switch r.kind {
		case kExitStock:
			// A deliberate Exit to Stock shows the app worked, even if it came
			// before the "healthy" mark: never count it as a failed launch.
			if s.sdPresent() {
				s.st.ClearPending()
				s.st.SetConsecutiveFailures(0)
			}
			if s.cfg.ExitMode == "restart" {
				s.exitByRestart()
			}
			s.restoreAndExit("exit_to_stock")
		case kPowerOff:
			if s.sdPresent() {
				s.st.ClearPending()
				s.st.SetConsecutiveFailures(0)
			}
			s.powerOff()
			s.restoreAndExit("power_off_failed") // it could not be asked for: back to the MPC instead
		case kReboot:
			s.st.SetLastResult("reboot_requested")
			s.reboot("user_requested")
		case kFailedLaunch:
			n, tripped, err := s.st.RecordFailedLaunch(cfg.MaxConsecutiveFailures, r.reason)
			log.Event("FAILED_LAUNCH_RECORDED", "consecutive", n, "breaker_tripped", tripped, "err", err)
			s.restoreAndExit("failed_launch:" + r.reason)
		case kRuntimeCrash:
			n, _ := s.st.IncCrashCount()
			now := time.Now()
			if restarts < cfg.MaxRestarts && (lastCrash.IsZero() || now.Sub(lastCrash) > cfg.RestartWindow) {
				restarts++
				lastCrash = now
				log.Event("APP_RESTART", "attempt", restarts, "max", cfg.MaxRestarts, "crash_count", n)
				s.markPending()
				s.waitDevicesFree()
				continue
			}
			log.Event("RESTART_LIMIT_REACHED", "restarts", restarts, "crash_count", n)
			s.restoreAndExit("runtime_crash:" + r.reason)
		case kSDRemoved:
			s.restoreAndExit("sd_removed")
		case kSignal:
			s.restoreAndExit("supervisor_signal")
		}
	}
}

func (s *sup) markPending() {
	p := filepath.Join(s.st.Root, "state", "launch_pending")
	os.WriteFile(p, []byte(time.Now().UTC().Format(time.RFC3339)+"\n"), 0644)
}

// watchdog pings systemd (WatchdogSec) so a hung supervisor is killed and
// ExecStopPost restores stock.
func (s *sup) watchdog() {
	sock := os.Getenv("NOTIFY_SOCKET")
	if sock == "" {
		return
	}
	if strings.HasPrefix(sock, "@") {
		sock = "\x00" + sock[1:]
	}
	addr := &net.UnixAddr{Name: sock, Net: "unixgram"}
	for {
		if c, err := net.DialUnix("unixgram", nil, addr); err == nil {
			c.Write([]byte("WATCHDOG=1"))
			c.Close()
		}
		time.Sleep(s.cfg.WatchdogPing)
	}
}

func (s *sup) sdPresent() bool {
	st, err := os.Stat(filepath.Join(s.cfg.SDRoot, "FMSTEP"))
	return err == nil && st.IsDir()
}

func (s *sup) waitDevicesFree() {
	deadline := time.Now().Add(s.cfg.DeviceFreeTimeout)
	var h []string
	for time.Now().Before(deadline) {
		if h = stock.DeviceHolders(); len(h) == 0 {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	s.log.Event("DEVICES_STILL_HELD", "holders", strings.Join(h, ","))
}

func (s *sup) runApp(attempt int) result {
	cfg := s.cfg
	r, w, err := os.Pipe()
	if err != nil {
		return result{kFailedLaunch, "pipe: " + err.Error()}
	}
	defer r.Close()

	var out io.Writer = io.Discard
	if f, err := os.OpenFile(filepath.Join(cfg.SDRoot, "FMSTEP", "logs", "app.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644); err == nil {
		defer f.Close()
		out = f
	}
	cmd := exec.Command(cfg.AppPath, cfg.AppArgs...)
	cmd.ExtraFiles = []*os.File{w} // becomes fd 3
	cmd.Stdout, cmd.Stderr = out, out
	cmd.Env = append(os.Environ(),
		fmt.Sprintf("FMSTEP_LINK_FD=%d", link.FD),
		"FMSTEP_SD="+cfg.SDRoot,
		"FMSTEP_DATA="+filepath.Join(cfg.SDRoot, "FMSTEP", "user"),
		fmt.Sprintf("FMSTEP_RESTART=%d", attempt),
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGKILL}
	start := time.Now()
	if err := cmd.Start(); err != nil {
		w.Close()
		return result{kFailedLaunch, "start: " + err.Error()}
	}
	w.Close()
	pid := cmd.Process.Pid
	s.log.Event("APP_STARTED", "pid", pid)

	msgs := make(chan byte, 64)
	go func() {
		b := make([]byte, 64)
		for {
			n, err := r.Read(b)
			for _, c := range b[:n] {
				msgs <- c
			}
			if err != nil {
				close(msgs)
				return
			}
		}
	}()
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	var (
		ready, healthy, exitReq, rebootReq bool
		powerReq                           bool
		readyAt, lastBeat, exitAt          time.Time
		killedFor                          string
		exited                             bool
		waitErr                            error
	)
	kill := func(why string) {
		if killedFor != "" || exited {
			return
		}
		killedFor = why
		s.log.Event("APP_KILL", "pid", pid, "why", why)
		syscall.Kill(-pid, syscall.SIGTERM)
		go func() {
			time.Sleep(2 * time.Second)
			syscall.Kill(-pid, syscall.SIGKILL)
		}()
	}
	tick := time.NewTicker(200 * time.Millisecond)
	defer tick.Stop()
	sdCheck := time.Now()
	var signalled, sdGone bool

	for !exited {
		select {
		case c, ok := <-msgs:
			if !ok {
				msgs = nil
				continue
			}
			lastBeat = time.Now()
			switch c {
			case link.Ready:
				if !ready {
					ready, readyAt = true, time.Now()
					s.log.Event("APP_READY", "after_ms", time.Since(start).Milliseconds())
				}
			case link.ExitStock:
				if !exitReq {
					exitReq, exitAt = true, time.Now()
					s.log.Event("EXIT_TO_STOCK_REQUESTED", "mode", s.cfg.ExitMode)
					s.log.Event("POWER", "at", "exit", "state", powerState())
				}
			case link.PowerOff:
				if !exitReq {
					exitReq, powerReq, exitAt = true, true, time.Now()
					s.log.Event("POWER_OFF_REQUESTED")
				}
			case link.Reboot:
				if !rebootReq {
					rebootReq, exitAt = true, time.Now()
					s.log.Event("REBOOT_REQUESTED")
				}
			}
		case waitErr = <-done:
			exited = true
		case sig := <-s.sigs:
			s.log.Event("SUPERVISOR_SIGNAL", "signal", sig)
			signalled = true
			kill("supervisor_signal")
		case now := <-tick.C:
			switch {
			case exitReq || rebootReq:
				if now.Sub(exitAt) > 10*time.Second {
					kill("exit_hung")
				}
			case !ready && now.Sub(start) > cfg.ReadyTimeout:
				kill("ready_timeout")
			case ready && now.Sub(lastBeat) > cfg.HeartbeatTimeout:
				kill("heartbeat_timeout")
			}
			if ready && !healthy && !exitReq && now.Sub(readyAt) >= cfg.HealthyAfter && now.Sub(lastBeat) <= cfg.HeartbeatTimeout {
				healthy = true
				s.st.ClearPending()
				s.st.SetConsecutiveFailures(0)
				s.log.Event("APP_HEALTHY", "launch_counted_as_success", true)
			}
			if now.Sub(sdCheck) >= time.Second {
				sdCheck = now
				if !s.sdPresent() {
					s.log.Event("SD_REMOVED")
					sdGone = true
					kill("sd_removed")
				}
			}
		}
	}
	code := -1
	if cmd.ProcessState != nil {
		code = cmd.ProcessState.ExitCode()
	}
	syscall.Kill(-pid, syscall.SIGKILL) // reap any leftover children of the app
	reason := killedFor
	if reason == "" {
		reason = fmt.Sprintf("exit_code=%d err=%v", code, waitErr)
	}
	s.log.Event("APP_EXIT", "code", code, "reason", reason, "ready", ready, "healthy", healthy)

	switch {
	case signalled:
		return result{kSignal, reason}
	case sdGone:
		return result{kSDRemoved, reason}
	case rebootReq:
		return result{kReboot, reason}
	case powerReq:
		return result{kPowerOff, reason}
	case exitReq:
		return result{kExitStock, reason}
	case code == 0 && healthy:
		s.log.Event("UNEXPECTED_CLEAN_EXIT_TREATED_AS_EXIT")
		return result{kExitStock, "clean_exit_without_X"}
	case !healthy:
		return result{kFailedLaunch, reason}
	default:
		return result{kRuntimeCrash, reason}
	}
}

func (s *sup) shuttingDown() bool {
	out, _ := exec.Command(s.cfg.Systemctl, "is-system-running").Output()
	st := strings.TrimSpace(string(out))
	return st == "stopping"
}

// restoreAndExit returns the device to the stock application and exits.
// It never returns.
func (s *sup) restoreAndExit(why string) {
	if s.shuttingDown() {
		s.log.Event("SYSTEM_STOPPING_SKIP_RESTORE", "why", why)
		os.Exit(0)
	}
	if s.cfg.Systemctl == "/usr/bin/systemctl" && s.sdPresent() {
		s.stock.OnDied = s.dumpJournal // 0.9.36: the black-screen exits died here, before any watch
	}
	for attempt := 1; ; attempt++ {
		if s.stockStopped {
			s.waitDevicesFree()
		}
		pid, err := s.stock.Start(s.cfg.StockStartTimeout, s.cfg.StockStable)
		if err == nil {
			s.log.Event("STOCK_RUNNING", "pid", pid)
			restarted, failed := s.stock.RestoreDependencies(s.before)
			if len(restarted) > 0 {
				s.log.Event("DEPENDENCIES_RESTARTED", "units", strings.Join(restarted, ","), "failed", strings.Join(failed, ","))
				pid, err = s.stock.Verify(s.cfg.StockStartTimeout, s.cfg.StockStable)
			}
		}
		if err == nil {
			s.log.Event("STOCK_RESTORED", "pid", pid, "why", why, "attempt", attempt)
			if s.sdPresent() {
				s.st.SetLastResult(why)
			}
			s.watchAfterRestore(pid, 20*time.Second)
			os.Exit(0)
		}
		s.log.Event("STOCK_RESTORE_FAILED", "attempt", attempt, "err", err)
		if attempt < 2 {
			s.stock.Stop(s.cfg.StockStopTimeout)
			continue
		}
		if s.promptRecovery() {
			attempt = 0 // user chose retry: two more attempts
			continue
		}
		s.reboot("stock_restore_failed")
	}
}

// exitByRestart (0.9.37-0.9.39): Exit to Stock by restarting the MPC. At boot
// the stock "Start FM-STEP?" question lets you pick (0.9.39: no more
// stay-stock flag, which overrode a "Start FM-STEP" answer). Handing back in place ("restore") is
// faster, but sometimes the stock program powers the MPC off ~6 s after it
// starts ("*** delay for 2 s", then poweroff.target): the black screen.
//
// 0.9.38: the MPC's bootloader counts boots and only forgets them when the
// stock oneshot az07-reset-bootcount runs (a timer, some minutes after boot).
// Two quick restarts in a row (0.9.37 test, 62 s and 129 s after boot) left
// the count high and the third boot went into UPDATE MODE. So first run that
// oneshot and check it succeeded; if it cannot, do not restart.
// Returns only if the restart could not be asked for.
func (s *sup) exitByRestart() {
	if !s.sdPresent() || len(s.cfg.RebootCmd) == 0 {
		s.log.Event("EXIT_BY_RESTART_SKIPPED", "sd", s.sdPresent())
		return
	}
	if ok, why := s.markBootGood(); !ok {
		s.log.Event("EXIT_BY_RESTART_SKIPPED", "why", why)
		return
	}
	s.st.SetLastResult("exit_to_stock")
	s.leaveBy("EXIT_BY_RESTART", s.cfg.RebootCmd, "BACK TO THE MPC", "RESTARTING - ABOUT 20 SECONDS")
}

// powerOff (0.14.3): SHIFT + STOP, then PLAY in FM-STEP. Like exitByRestart it
// first runs the boot-count oneshot (quick boots in a row end in UPDATE MODE),
// and if that cannot be done it does not switch off.
// Returns only if the power off could not be asked for.
func (s *sup) powerOff() {
	if !s.sdPresent() || len(s.cfg.PoweroffCmd) == 0 {
		s.log.Event("POWER_OFF_SKIPPED", "sd", s.sdPresent())
		return
	}
	if ok, why := s.markBootGood(); !ok {
		s.log.Event("POWER_OFF_SKIPPED", "why", why)
		return
	}
	s.st.SetLastResult("power_off")
	s.leaveBy("POWER_OFF", s.cfg.PoweroffCmd, "POWERING OFF", "SWITCH ON AGAIN WITH THE POWER BUTTON")
}

// leaveBy shows a last screen and asks systemd to restart or power off (cmd),
// then waits for it to stop this process. tag prefixes the log events.
// Returns only if that could not be asked for or never came.
func (s *sup) leaveBy(tag string, cmd []string, title, sub string) {
	s.log.Event(tag, "power", powerState())
	if scr, err := panel.OpenScreen("/dev/dri/card0"); err == nil {
		scr.Fill(0x00000000)
		scr.Text(8, 90, 2, 0x00FFFFFF, title)
		scr.Text(8, 130, 1, 0x00C0C0C0, sub)
		scr.Flush()
		scr.Close()
	}
	syscall.Sync()
	// 0.9.45: from here the system is restarting and systemd will stop this
	// unit with SIGTERM. Nothing else reads s.sigs now, so the signal sat in
	// the channel and systemd waited out TimeoutStopSec (20 s) before killing
	// us. Leave as soon as it arrives instead.
	go func() {
		for sig := range s.sigs {
			if s.shuttingDown() || sig == syscall.SIGTERM {
				s.log.Event(tag+"_SIGNAL", "sig", sig.String())
				syscall.Sync()
				os.Exit(0)
			}
		}
	}()
	out, err := exec.Command(cmd[0], cmd[1:]...).CombinedOutput()
	if err != nil {
		// "systemctl reboot" (or poweroff) is killed as the system stops this unit
		// ("signal: terminated"). If the system is stopping, it worked.
		if s.shuttingDown() {
			s.log.Event(tag+"_UNDERWAY", "err", err)
			syscall.Sync()
			time.Sleep(60 * time.Second)
			return
		}
		s.log.Event(tag+"_FAILED", "err", err, "out", string(out))
		return
	}
	// systemd is stopping everything (this process included); wait for it.
	// If it never comes, hand back in place instead.
	wait := 60 * time.Second
	if s.cfg.Systemctl != "/usr/bin/systemctl" {
		wait = time.Second // tests: the reboot is a stand-in
	}
	time.Sleep(wait)
	s.log.Event(tag + "_TIMEOUT")
}

// markBootGood (0.9.38) runs the stock "boot is good" oneshot so the
// bootloader's boot counter is reset before a restart.
func (s *sup) markBootGood() (bool, string) {
	u := s.cfg.BootGoodUnit
	if u == "" {
		return false, "no boot_good_unit"
	}
	show := func() map[string]string {
		out, _ := exec.Command(s.cfg.Systemctl, "show", "-p", "LoadState,Result,ExecMainStatus,ExecMainExitTimestampMonotonic", u).Output()
		m := map[string]string{}
		for _, l := range strings.Split(string(out), "\n") {
			if k, v, ok := strings.Cut(strings.TrimSpace(l), "="); ok {
				m[k] = v
			}
		}
		return m
	}
	before := show()
	if before["LoadState"] != "loaded" {
		// the timer names its service; try that
		out, _ := exec.Command(s.cfg.Systemctl, "show", "-p", "Unit", "--value", strings.TrimSuffix(u, ".service")+".timer").Output()
		if alt := strings.TrimSpace(string(out)); alt != "" && alt != u && !strings.Contains(alt, "\n") && strings.HasSuffix(alt, ".service") {
			u = alt
			before = show()
		}
	}
	if before["LoadState"] != "loaded" {
		return false, u + " " + before["LoadState"]
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if out, err := exec.CommandContext(ctx, s.cfg.Systemctl, "start", u).CombinedOutput(); err != nil {
		return false, fmt.Sprintf("start %s: %v %s", u, err, strings.TrimSpace(string(out)))
	}
	after := show()
	ok := after["Result"] == "success" && after["ExecMainStatus"] == "0" &&
		after["ExecMainExitTimestampMonotonic"] != "" && after["ExecMainExitTimestampMonotonic"] != "0"
	s.log.Event("BOOT_MARKED_GOOD", "ok", ok, "unit", u, "ran_before", before["ExecMainExitTimestampMonotonic"] != "0",
		"result", after["Result"], "status", after["ExecMainStatus"])
	if !ok {
		return false, "oneshot did not succeed"
	}
	return true, ""
}

// powerState (0.9.37): battery and supply, one line, for the black-screen hunt.
func powerState() string {
	var parts []string
	ps, _ := filepath.Glob("/sys/class/power_supply/*")
	for _, p := range ps {
		r := func(n string) string {
			b, _ := os.ReadFile(filepath.Join(p, n))
			return strings.TrimSpace(string(b))
		}
		kv := []string{}
		for _, n := range []string{"type", "online", "status", "capacity", "voltage_now", "current_now", "health"} {
			if v := r(n); v != "" {
				kv = append(kv, n+"="+v)
			}
		}
		parts = append(parts, filepath.Base(p)+"{"+strings.Join(kv, ",")+"}")
	}
	if len(parts) == 0 {
		return "none"
	}
	return strings.Join(parts, " ")
}

// watchAfterRestore (0.9.35): since 0.9.30 the MPC often goes black right
// after Exit to Stock: the stock program starts, then quits or the whole
// system starts shutting down within seconds (STOCK_PID_CHANGED now=0,
// RESTORE_SH SYSTEM_STOPPING), and nothing on the card says why. For a while
// after a good restore, watch; if the stock program goes or the system starts
// stopping, save the system journal next to recovery.log (exit-journal-*.txt).
// Real device only (the tests use a stand-in systemctl).
func (s *sup) watchAfterRestore(pid int, d time.Duration) {
	if s.cfg.Systemctl != "/usr/bin/systemctl" || !s.sdPresent() {
		return
	}
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		time.Sleep(250 * time.Millisecond)
		p2, ok := s.stock.StockRunning()
		stopping := s.shuttingDown()
		if ok && p2 == pid && !stopping {
			continue
		}
		s.log.Event("AFTER_RESTORE_TROUBLE", "was", pid, "now", p2, "running", ok, "stopping", stopping)
		s.dumpJournal()
		return
	}
	s.log.Event("AFTER_RESTORE_OK", "pid", pid, "watched_s", int(d.Seconds()))
}

func (s *sup) dumpJournal() {
	name := filepath.Join(s.cfg.SDRoot, "FMSTEP", "logs", "exit-journal-"+time.Now().UTC().Format("20060102-150405")+".txt")
	f, err := os.Create(name)
	if err != nil {
		s.log.Event("JOURNAL_DUMP_FAILED", "err", err)
		return
	}
	run := func(title string, cmd ...string) {
		fmt.Fprintf(f, "==== %s\n", title)
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, cmd[0], cmd[1:]...).CombinedOutput()
		f.Write(out)
		if err != nil {
			fmt.Fprintf(f, "(%v)\n", err)
		}
	}
	fmt.Fprintf(f, "==== power\n%s\n", powerState())
	run("stock unit", s.cfg.Systemctl, "show", s.cfg.StockUnit, "-p", "ActiveState,SubState,Result,ExecMainCode,ExecMainStatus,NRestarts")
	run("jobs", s.cfg.Systemctl, "list-jobs", "--no-pager")
	run("journal", "journalctl", "-b", "--no-pager", "-o", "short-monotonic", "-n", "400")
	run("dmesg", "dmesg")
	f.Close()
	syscall.Sync()
	s.log.Event("JOURNAL_DUMPED", "file", filepath.Base(name))
}

// promptRecovery shows a recovery screen. Returns true to retry, false to reboot.
func (s *sup) promptRecovery() bool {
	deadline := time.Now().Add(s.cfg.RebootPromptTimeout)
	if s.cfg.RecoveryUI != "panel" {
		s.log.Event("RECOVERY_PROMPT_SKIPPED", "ui", s.cfg.RecoveryUI)
		return false
	}
	scr, err := panel.OpenScreen("/dev/dri/card0")
	if err != nil {
		s.log.Event("RECOVERY_SCREEN_FAILED", "err", err)
	} else {
		scr.Fill(0x00200000)
		scr.Text(8, 12, 2, 0x00FFFFFF, "STOCK RESTART FAILED")
		scr.Text(8, 60, 2, 0x00FFFF80, "PAD: REBOOT NOW")
		scr.Text(8, 90, 2, 0x00FFFF80, "PUSH DATA: RETRY")
		scr.Text(8, 140, 1, 0x00C0C0C0, fmt.Sprintf("AUTO REBOOT IN %d SECONDS", int(s.cfg.RebootPromptTimeout.Seconds())))
		scr.Text(8, 160, 1, 0x00C0C0C0, "LOG: FMSTEP/LOGS/RECOVERY.LOG")
		scr.Text(8, 180, 1, 0x00C0C0C0, "IF STUCK: HOLD POWER, REMOVE SD, POWER ON")
		scr.Flush()
		defer scr.Close()
	}
	cs, dev, err := panel.OpenControlSurface(s.cfg.PanelInitSysex)
	if err != nil {
		s.log.Event("RECOVERY_INPUT_FAILED", "err", err)
		time.Sleep(time.Until(deadline))
		return false
	}
	defer cs.Close()
	s.log.Event("RECOVERY_PROMPT", "input", dev)
	switch cs.Wait(deadline) {
	case panel.KeyEncoderPush:
		s.log.Event("RECOVERY_CHOICE", "choice", "retry")
		return true
	case panel.KeyPad:
		s.log.Event("RECOVERY_CHOICE", "choice", "reboot")
	default:
		s.log.Event("RECOVERY_CHOICE", "choice", "timeout_reboot")
	}
	return false
}

func (s *sup) reboot(why string) {
	s.log.Event("REBOOT", "why", why, "cmd", strings.Join(s.cfg.RebootCmd, " "))
	syscall.Sync()
	if len(s.cfg.RebootCmd) > 0 {
		if out, err := exec.Command(s.cfg.RebootCmd[0], s.cfg.RebootCmd[1:]...).CombinedOutput(); err != nil {
			s.log.Event("REBOOT_FAILED", "err", err, "out", string(out))
			os.Exit(3) // unit stops -> ExecStopPost restore-stock.sh tries again
		}
	}
	os.Exit(0)
}
