package main

// 0.12.1 USB LINK: next to the screen (screencast.go), the same little web
// server on the USB-C cable gives the computer at the other end
//
//	/logs            the card's log files, newest first
//	/logs/tail?f=..  the end of one log as plain text (n= lines, 2000 by default)
//	/logs/file?f=..  one whole log
//	/logs.zip        every log in one zip
//	/update          drop a release zip; FM-STEP checks every file's hash
//	                 against the launcher's own list, backs up what it
//	                 replaces to FMSTEP/backup/, writes the new files and
//	                 offers a restart
//	/restart         saves and restarts (the same as SHIFT + STOP, STOP)
//	/sys             the processor: cores, clocks, load, threads (read only)
//
// Only files the release itself owns are written: FMSTEP/bin/* and
// autorun/os/fm-step/*. Projects, kits and samples are never touched. The
// launcher checks the hashes again at the next start, so a bad install still
// falls back to the stock software.

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// releaseFiles: what an update may write, relative to the card's root. The
// launcher script goes last, so a half-finished install leaves the old
// hashes in place and the launcher refuses the mix (stock starts).
var releaseFiles = []string{
	"FMSTEP/bin/fmstep-app",
	"FMSTEP/bin/fmstep-dsp",
	"FMSTEP/bin/fmstep-supervisor",
	"FMSTEP/bin/restore-stock.sh",
	"autorun/os/fm-step/os.json",
	"autorun/os/fm-step/dsb-record.txt",
	"autorun/os/fm-step/start.sh",
	"autorun/os/fm-step/dsb-cover.png",
	"autorun/os/fm-step/launch/autorun.sh",
}

const launcherFile = "autorun/os/fm-step/launch/autorun.sh"

type devlink struct {
	logDir   string // FMSTEP/logs
	cardRoot string // the card itself (FMSTEP's real parent)
	version  string
	logf     func(string, ...any)
	restart  func()       // asks the UI loop to save and restart
	dspSend  func(string) // 0.14.7: a line to the engine (/sys?par=)
	mu       sync.Mutex
	lastOff  float64
}

// cardRootOf: FMSTEP_SD may be HS Boot's RAM folder with FMSTEP linked in, so
// follow the link to find the card.
func cardRootOf(sd string) string {
	fm := filepath.Join(sd, "FMSTEP")
	if r, err := filepath.EvalSymlinks(fm); err == nil {
		return filepath.Dir(r)
	}
	return sd
}

func (d *devlink) routes(m *http.ServeMux) {
	m.HandleFunc("/logs", d.serveLogs)
	m.HandleFunc("/logs/", d.serveLogs)
	m.HandleFunc("/logs.zip", d.serveLogsZip)
	m.HandleFunc("/update", d.serveUpdate)
	m.HandleFunc("/restart", d.serveRestart)
	m.HandleFunc("/clock", d.serveClock) // 0.12.3
	m.HandleFunc("/sys", d.serveSys)     // 0.14.6: the processor (syslink.go)
	d.fileRoutes(m)                      // 0.12.7: FILES
}

type logEntry struct {
	Name string
	Size int64
	Mod  time.Time
}

func (d *devlink) logList() []logEntry {
	ents, _ := os.ReadDir(d.logDir)
	var out []logEntry
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		if fi, err := e.Info(); err == nil {
			out = append(out, logEntry{e.Name(), fi.Size(), fi.ModTime()})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Mod.After(out[j].Mod) })
	return out
}

// logPath: only plain names of files in the log folder.
func (d *devlink) logPath(name string) (string, bool) {
	if name == "" || name != filepath.Base(name) || strings.HasPrefix(name, ".") {
		return "", false
	}
	p := filepath.Join(d.logDir, name)
	fi, err := os.Stat(p)
	return p, err == nil && fi.Mode().IsRegular()
}

func (d *devlink) serveLogs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	switch r.URL.Path {
	case "/logs/tail", "/logs/file":
		p, ok := d.logPath(r.URL.Query().Get("f"))
		if !ok {
			http.NotFound(w, r)
			return
		}
		b, err := os.ReadFile(p)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		if r.URL.Path == "/logs/tail" {
			n, _ := strconv.Atoi(r.URL.Query().Get("n"))
			if n <= 0 {
				n = 2000
			}
			b = tailLines(b, n)
		} else {
			w.Header().Set("Content-Disposition", "attachment; filename="+strconv.Quote(filepath.Base(p)))
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write(b)
		return
	case "/logs", "/logs/":
	default:
		http.NotFound(w, r)
		return
	}
	var sb strings.Builder
	sb.WriteString(pageHead("FM-STEP logs"))
	fmt.Fprintf(&sb, "<h1>FM-STEP %s · logs</h1><p><a class=b href=\"/logs.zip\">Download all (zip)</a> <a href=\"/\">screen</a> · <a href=\"/files\">files</a> · <a href=\"/update\">update</a></p><table>", html.EscapeString(d.version))
	for _, e := range d.logList() {
		q := "f=" + urlq(e.Name)
		fmt.Fprintf(&sb, "<tr><td>%s</td><td class=r>%s</td><td>%s</td><td><a href=\"/logs/tail?%s\">end</a> · <a href=\"/logs/file?%s\">file</a></td></tr>",
			html.EscapeString(e.Name), sizeStr(e.Size), e.Mod.UTC().Format("2006-01-02 15:04 UTC"), q, q)
	}
	sb.WriteString("</table></body></html>")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(sb.String()))
}

func (d *devlink) serveLogsZip(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", "attachment; filename=\"fmstep-logs-"+time.Now().UTC().Format("20060102-1504")+".zip\"")
	zw := zip.NewWriter(w)
	for _, e := range d.logList() {
		p, ok := d.logPath(e.Name)
		if !ok {
			continue
		}
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		hw, err := zw.CreateHeader(&zip.FileHeader{Name: e.Name, Method: zip.Deflate, Modified: e.Mod})
		if err == nil {
			io.Copy(hw, f)
		}
		f.Close()
	}
	zw.Close()
	d.logf("USB_LINK_LOGS_ZIP files=%d", len(d.logList()))
}

func (d *devlink) serveRestart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST to restart", http.StatusMethodNotAllowed)
		return
	}
	d.logf("USB_LINK_RESTART")
	w.Write([]byte("restarting\n"))
	if d.restart != nil {
		go func() { time.Sleep(300 * time.Millisecond); d.restart() }()
	}
}

// serveClock (0.12.3): the page sends the computer's time and time zone, so
// MIXTAPE takes get the real date (the MPC's own clock is not set).
func (d *devlink) serveClock(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST", http.StatusMethodNotAllowed)
		return
	}
	var v struct {
		MS int64 `json:"ms"`
		TZ int   `json:"tz"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&v); err != nil || v.MS < 1.7e12 || v.TZ < -840 || v.TZ > 840 {
		http.Error(w, "bad time", http.StatusBadRequest)
		return
	}
	was := wall.Set
	off := wall.learn(v.MS, v.TZ)
	if !was || math.Abs(off-d.lastOff) > 2 {
		d.logf("CLOCK_SET offset_s=%.0f tz_min=%d now=%s", off, v.TZ, wall.now().Format("2006-01-02 15:04"))
	}
	d.lastOff = off
	w.Write([]byte("ok\n"))
}

const clockJS = `<script>fetch('/clock',{method:'POST',body:JSON.stringify({ms:Date.now(),tz:-new Date().getTimezoneOffset()})}).catch(()=>{})</script>`

type updateResult struct {
	OK      bool     `json:"ok"`
	Version string   `json:"version,omitempty"`
	Changed []string `json:"changed,omitempty"`
	Same    []string `json:"same,omitempty"`
	Backup  string   `json:"backup,omitempty"`
	Error   string   `json:"error,omitempty"`
}

func (d *devlink) serveUpdate(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(pageHead("FM-STEP update") + strings.ReplaceAll(updatePage, "{{VER}}", html.EscapeString(d.version))))
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 128<<20))
	res := updateResult{}
	if err == nil {
		res = d.install(body)
	} else {
		res.Error = err.Error()
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

var payloadRe = regexp.MustCompile(`(?s)\nPAYLOAD='([^']*)'`)
var osVerRe = regexp.MustCompile(`"version"\s*:\s*"([^"]+)"`)

// install checks a release zip and writes the files that changed.
func (d *devlink) install(zipBytes []byte) (res updateResult) {
	d.mu.Lock()
	defer d.mu.Unlock()
	defer func() {
		if res.Error != "" {
			d.logf("USB_LINK_UPDATE_REFUSED %s", res.Error)
		}
	}()
	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil {
		res.Error = "not a zip: " + err.Error()
		return
	}
	// the release may sit inside a folder in the zip
	files := map[string]*zip.File{}
	prefix := ""
	for _, f := range zr.File {
		if strings.HasSuffix(f.Name, "FMSTEP/bin/fmstep-app") {
			prefix = strings.TrimSuffix(f.Name, "FMSTEP/bin/fmstep-app")
		}
	}
	for _, f := range zr.File {
		if strings.HasPrefix(f.Name, prefix) && !f.FileInfo().IsDir() {
			files[strings.TrimPrefix(f.Name, prefix)] = f
		}
	}
	read := func(name string) ([]byte, error) {
		f, ok := files[name]
		if !ok {
			return nil, fmt.Errorf("the zip has no %s", name)
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer rc.Close()
		return io.ReadAll(io.LimitReader(rc, 64<<20))
	}
	launcher, err := read(launcherFile)
	if err != nil {
		res.Error = err.Error() + " (is this an FM-STEP release zip?)"
		return
	}
	m := payloadRe.FindSubmatch(launcher)
	if m == nil {
		res.Error = "the launcher in the zip has no file list"
		return
	}
	// every file the launcher will check must be in the zip, with its hash
	want := map[string]bool{}
	for _, line := range strings.Split(string(m[1]), "\n") {
		parts := strings.Fields(line)
		if len(parts) != 2 {
			continue
		}
		name := "FMSTEP/" + parts[1]
		b, err := read(name)
		if err != nil {
			res.Error = err.Error()
			return
		}
		if got := sha256hex(b); got != parts[0] {
			res.Error = fmt.Sprintf("%s does not match the launcher's hash (zip damaged?)", name)
			return
		}
		want[name] = true
	}
	if len(want) == 0 {
		res.Error = "the launcher's file list is empty"
		return
	}
	if osj, err := read("autorun/os/fm-step/os.json"); err == nil {
		if v := osVerRe.FindSubmatch(osj); v != nil {
			res.Version = string(v[1])
		}
	}
	if _, err := os.Stat(filepath.Join(d.cardRoot, "autorun", "os", "fm-step")); err != nil {
		res.Error = "this card has no autorun/os/fm-step folder; install by copying the card instead"
		return
	}
	// what changes
	type job struct {
		rel  string
		data []byte
	}
	var jobs []job
	for _, rel := range releaseFiles {
		b, err := read(rel)
		if err != nil {
			if want[rel] || rel == launcherFile {
				res.Error = err.Error()
				return
			}
			continue // optional file, not in this release
		}
		cur, _ := os.ReadFile(filepath.Join(d.cardRoot, rel))
		if cur != nil && bytes.Equal(cur, b) {
			res.Same = append(res.Same, rel)
			continue
		}
		jobs = append(jobs, job{rel, b})
	}
	if len(jobs) == 0 {
		res.OK = true
		d.logf("USB_LINK_UPDATE_NOTHING version=%s", res.Version)
		return
	}
	// back up what is replaced
	bdir := filepath.Join(d.cardRoot, "FMSTEP", "backup", time.Now().UTC().Format("20060102-150405")+"-pre-"+safeName(res.Version))
	for _, j := range jobs {
		src := filepath.Join(d.cardRoot, j.rel)
		cur, err := os.ReadFile(src)
		if err != nil {
			continue // a new file: nothing to keep
		}
		dst := filepath.Join(bdir, j.rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0755); err == nil {
			err = os.WriteFile(dst, cur, 0644)
		}
		if err != nil {
			res.Error = "backup failed: " + err.Error()
			return
		}
	}
	res.Backup = strings.TrimPrefix(bdir, d.cardRoot+string(filepath.Separator))
	// write, launcher last (releaseFiles order)
	for _, j := range jobs {
		if err := writeFileSafe(filepath.Join(d.cardRoot, j.rel), j.data); err != nil {
			res.Error = fmt.Sprintf("writing %s: %v (the old files are in %s)", j.rel, err, res.Backup)
			return
		}
		res.Changed = append(res.Changed, j.rel)
	}
	syscall.Sync()
	for _, j := range jobs {
		got, err := os.ReadFile(filepath.Join(d.cardRoot, j.rel))
		if err != nil || !bytes.Equal(got, j.data) {
			res.Error = "read-back check failed for " + j.rel
			return
		}
	}
	pruneBackups(filepath.Join(d.cardRoot, "FMSTEP", "backup"), 5)
	res.OK = true
	d.logf("USB_LINK_UPDATE_INSTALLED version=%s changed=%s backup=%s", res.Version, strings.Join(res.Changed, ","), res.Backup)
	return
}

// writeFileSafe: a new file beside the old one, flushed, then renamed over it.
func writeFileSafe(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	tmp := filepath.Join(filepath.Dir(path), "."+filepath.Base(path)+".new")
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0755)
	if err != nil {
		return err
	}
	if _, err = f.Write(data); err == nil {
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

func pruneBackups(dir string, keep int) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var names []string
	for _, e := range ents {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names) // timestamped, oldest first
	for len(names) > keep {
		os.RemoveAll(filepath.Join(dir, names[0]))
		names = names[1:]
	}
}

func sha256hex(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

func safeName(s string) string {
	s = strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == '.' || r == '-' {
			return r
		}
		return '_'
	}, s)
	if s == "" {
		return "unknown"
	}
	return s
}

func tailLines(b []byte, n int) []byte {
	end := len(b)
	if end > 0 && b[end-1] == '\n' {
		end-- // the last line's own newline
	}
	for i := end - 1; i >= 0; i-- {
		if b[i] == '\n' {
			n--
			if n == 0 {
				return b[i+1:]
			}
		}
	}
	return b
}

func sizeStr(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.0f KB", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%d B", n)
}

func urlq(s string) string {
	var b strings.Builder
	for _, c := range []byte(s) {
		if c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || strings.IndexByte("-_.~", c) >= 0 {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

func pageHead(title string) string {
	return `<!doctype html><html><head><meta charset="utf-8"><title>` + title + `</title>
<meta name="viewport" content="width=device-width,initial-scale=1">
<style>body{background:#111;color:#ddd;font:14px ui-monospace,Menlo,monospace;margin:24px}a{color:#b6f36b}
h1{font-size:18px;color:#fff}table{border-collapse:collapse}td{padding:3px 14px 3px 0;border-bottom:1px solid #222}
.r{text-align:right}.b{display:inline-block;background:#b6f36b;color:#111;padding:6px 12px;border-radius:6px;text-decoration:none;margin-right:12px}
button{font:inherit;background:#b6f36b;color:#111;border:0;padding:8px 14px;border-radius:6px;cursor:pointer}
button:disabled{opacity:.4}#drop{border:2px dashed #555;border-radius:10px;padding:40px;text-align:center;margin:16px 0;max-width:560px}
#drop.on{border-color:#b6f36b}pre{white-space:pre-wrap;background:#1a1a1a;padding:12px;border-radius:8px;max-width:760px}</style></head><body>` + clockJS
}

const updatePage = `<h1>FM-STEP {{VER}} · update</h1>
<p>Drop a release zip (fm-step-…-experimental-mpc-sample-1.3.zip) here, or pick it. FM-STEP checks every file against
the launcher's own list before writing anything, and keeps the files it replaces in FMSTEP/backup.</p>
<div id="drop">drop the zip here<br><br><input type="file" id="pick" accept=".zip"></div>
<p><button id="go" disabled>Install</button> <button id="rs" disabled>Restart FM-STEP</button>
&nbsp; <a href="/">screen</a> · <a href="/logs">logs</a> · <a href="/files">files</a></p>
<pre id="out">waiting for a zip…</pre>
<script>
let file=null;const out=document.getElementById('out'),go=document.getElementById('go'),rs=document.getElementById('rs'),drop=document.getElementById('drop');
function take(f){file=f;out.textContent=f.name+' ('+(f.size/1048576).toFixed(1)+' MB) ready: press Install.';go.disabled=false;}
document.getElementById('pick').onchange=e=>e.target.files[0]&&take(e.target.files[0]);
drop.ondragover=e=>{e.preventDefault();drop.classList.add('on')};drop.ondragleave=()=>drop.classList.remove('on');
drop.ondrop=e=>{e.preventDefault();drop.classList.remove('on');e.dataTransfer.files[0]&&take(e.dataTransfer.files[0])};
go.onclick=async()=>{go.disabled=true;out.textContent='checking and installing…';
 try{const r=await fetch('/update',{method:'POST',body:file});const j=await r.json();
  if(j.ok){out.textContent=(j.changed&&j.changed.length?'Installed '+(j.version||'')+'.\n\nChanged:\n  '+j.changed.join('\n  ')+'\n\nOld files kept in '+j.backup+'.\n\nPress Restart FM-STEP (or SHIFT + STOP, STOP on the MPC).':'Nothing to change: the card already has '+(j.version||'these files')+'.');rs.disabled=!(j.changed&&j.changed.length);}
  else{out.textContent='Not installed: '+j.error+'\n\nNothing on the card was changed'+(j.backup?' (except: see '+j.backup+')':'')+'.';go.disabled=false;}
 }catch(e){out.textContent='Lost the connection: '+e;go.disabled=false;}};
rs.onclick=async()=>{rs.disabled=true;try{await fetch('/restart',{method:'POST'})}catch(e){}
 out.textContent+='\n\nRestarting… pick FM-STEP in the boot menu. This page comes back when SCREEN/USB LINK is on.';};
</script></body></html>`
