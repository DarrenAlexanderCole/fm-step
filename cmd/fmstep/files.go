package main

// files.go (0.12.7): FILES over USB LINK. On the computer at the other end of
// the cable, http://192.168.155.1:8080/files browses the card: open folders,
// download a file or a whole folder (as a zip), drop files or whole folders
// in to copy them to the card, make a folder. A real "hard drive mode" (the
// card showing up as a disk) can't happen while FM-STEP runs from the card:
// two computers writing one card at once would damage it. This does the same
// job safely through FM-STEP.
//
// Writes never touch FM-STEP's own program files (FMSTEP/bin, autorun) and
// never replace a file: a name already there gets " 2", " 3"...

import (
	"archive/zip"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const filesMaxFile = 2 << 30 // 2 GB a file

func (d *devlink) fileRoutes(m *http.ServeMux) {
	m.HandleFunc("/files", d.serveFiles)
	m.HandleFunc("/files/get", d.serveFileGet)
	m.HandleFunc("/files/put", d.serveFilePut)
	m.HandleFunc("/files/mkdir", d.serveFileMkdir)
}

// cardPath: a path on the card from a card-relative one ("" = the top), or false
func (d *devlink) cardPath(rel string) (string, bool) {
	if d.cardRoot == "" {
		return "", false
	}
	rel = filepath.ToSlash(strings.TrimSpace(rel))
	for _, part := range strings.Split(rel, "/") {
		if part == ".." {
			return "", false
		}
	}
	p := filepath.Join(d.cardRoot, filepath.FromSlash(rel))
	r, err := filepath.Rel(d.cardRoot, p)
	if err != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
		return "", false
	}
	return p, true
}

// writable: FM-STEP's own program files stay off limits
func (d *devlink) writable(p string) bool {
	r, err := filepath.Rel(d.cardRoot, p)
	if err != nil {
		return false
	}
	r = filepath.ToSlash(r)
	for _, part := range strings.Split(r, "/") {
		if strings.HasPrefix(part, ".") && part != "." {
			return false
		}
	}
	low := strings.ToLower(r)
	for _, no := range []string{"fmstep/bin", "autorun"} {
		if low == no || strings.HasPrefix(low, no+"/") {
			return false
		}
	}
	return true
}

func freeName(p string) string {
	if _, err := os.Stat(p); err != nil {
		return p
	}
	ext := filepath.Ext(p)
	base := strings.TrimSuffix(p, ext)
	for n := 2; n < 10000; n++ {
		q := fmt.Sprintf("%s %d%s", base, n, ext)
		if _, err := os.Stat(q); err != nil {
			return q
		}
	}
	return p
}

func (d *devlink) serveFiles(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	rel := strings.Trim(r.URL.Query().Get("d"), "/")
	dir, ok := d.cardPath(rel)
	if !ok {
		http.NotFound(w, r)
		return
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		http.Error(w, err.Error(), 404)
		return
	}
	sort.Slice(ents, func(i, j int) bool {
		if ents[i].IsDir() != ents[j].IsDir() {
			return ents[i].IsDir()
		}
		return strings.ToLower(ents[i].Name()) < strings.ToLower(ents[j].Name())
	})
	var sb strings.Builder
	sb.WriteString(pageHead("FM-STEP files"))
	sb.WriteString(`<h1>FM-STEP · files on the card</h1><p>`)
	// where we are: CARD / FMSTEP / samples
	sb.WriteString(`<a href="/files">CARD</a>`)
	acc := ""
	if rel != "" {
		for _, part := range strings.Split(rel, "/") {
			acc = strings.TrimPrefix(acc+"/"+part, "/")
			sb.WriteString(` / <a href="/files?d=` + url.QueryEscape(acc) + `">` + html.EscapeString(part) + `</a>`)
		}
	}
	sb.WriteString(` &nbsp; <a href="/">screen</a> · <a href="/logs">logs</a> · <a href="/update">update</a></p>`)
	canWrite := d.writable(dir)
	if canWrite {
		sb.WriteString(`<div id="drop">drop files or whole folders here to copy them into this folder<br><br>
<input type="file" id="pf" multiple> &nbsp; <input type="file" id="pd" webkitdirectory multiple><br><br>
<button id="mk">New folder</button></div><pre id="out" style="display:none"></pre>`)
	} else {
		sb.WriteString(`<p>(FM-STEP's own program files: read only here)</p>`)
	}
	sb.WriteString(`<table>`)
	if rel != "" {
		up := filepath.ToSlash(filepath.Dir(rel))
		if up == "." {
			up = ""
		}
		sb.WriteString(`<tr><td><a href="/files?d=` + url.QueryEscape(up) + `">../</a></td><td></td><td></td><td></td></tr>`)
	}
	for _, e := range ents {
		n := e.Name()
		if strings.HasPrefix(n, ".") {
			continue
		}
		er := strings.TrimPrefix(rel+"/"+n, "/")
		q := url.QueryEscape(er)
		isDir := e.IsDir()
		if e.Type()&os.ModeSymlink != 0 {
			if st, err := os.Stat(filepath.Join(dir, n)); err == nil && st.IsDir() {
				isDir = true
			}
		}
		if isDir {
			sb.WriteString(`<tr><td><a href="/files?d=` + q + `">` + html.EscapeString(n) + `/</a></td><td class="r"></td><td></td><td><a href="/files/get?f=` + q + `">zip</a></td></tr>`)
			continue
		}
		size, when := "", ""
		if fi, err := e.Info(); err == nil {
			size = fmtBytes(fi.Size())
			when = fi.ModTime().Format("2006-01-02 15:04")
		}
		sb.WriteString(`<tr><td>` + html.EscapeString(n) + `</td><td class="r">` + size + `</td><td>` + when + `</td><td><a href="/files/get?f=` + q + `">download</a></td></tr>`)
	}
	sb.WriteString(`</table>`)
	if canWrite {
		sb.WriteString(`<script>const DIR=` + jsString(rel) + `;` + filesJS + `</script>`)
	}
	sb.WriteString(`</body></html>`)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	io.WriteString(w, sb.String())
}

func jsString(s string) string {
	b := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "<", `<`).Replace(s)
	return `"` + b + `"`
}

func fmtBytes(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.1f GB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.0f KB", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%d B", n)
}

// serveFileGet: a file, or a folder as a zip
func (d *devlink) serveFileGet(w http.ResponseWriter, r *http.Request) {
	p, ok := d.cardPath(r.URL.Query().Get("f"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	st, err := os.Stat(p)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if !st.IsDir() {
		w.Header().Set("Content-Disposition", "attachment; filename="+strqName(filepath.Base(p)))
		http.ServeFile(w, r, p)
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", "attachment; filename="+strqName(filepath.Base(p)+".zip"))
	zw := zip.NewWriter(w)
	base := filepath.Dir(p)
	n := 0
	filepath.Walk(p, func(q string, fi os.FileInfo, err error) error {
		if err != nil || fi.IsDir() || strings.HasPrefix(fi.Name(), ".") {
			return nil
		}
		rel, _ := filepath.Rel(base, q)
		h, _ := zip.FileInfoHeader(fi)
		h.Name = filepath.ToSlash(rel)
		h.Method = zip.Store // WAVs don't shrink: send them as they are
		f, err := os.Open(q)
		if err != nil {
			return nil
		}
		defer f.Close()
		if zf, err := zw.CreateHeader(h); err == nil {
			io.Copy(zf, f)
			n++
		}
		return nil
	})
	zw.Close()
	d.logf("USB_LINK_FILES_ZIP %s files=%d", p, n)
}

func strqName(n string) string { return `"` + strings.NewReplacer(`"`, "", "\n", "").Replace(n) + `"` }

// serveFilePut: POST the file's bytes; d = the folder (card-relative), p = its
// path inside (a dropped folder keeps its own folders)
func (d *devlink) serveFilePut(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST", 405)
		return
	}
	q := r.URL.Query()
	sub := filepath.ToSlash(q.Get("p"))
	if sub == "" || strings.HasSuffix(sub, "/") {
		http.Error(w, "no name", 400)
		return
	}
	p, ok := d.cardPath(strings.Trim(q.Get("d"), "/") + "/" + sub)
	if !ok || !d.writable(p) {
		http.Error(w, "not allowed here", 403)
		return
	}
	if r.ContentLength > filesMaxFile {
		http.Error(w, "too big (2 GB a file)", 413)
		return
	}
	if free := cardFree(d.cardRoot); free > 0 && r.ContentLength > 0 && uint64(r.ContentLength)+mtCardSpare > free {
		http.Error(w, "the card is too full for this file", 507)
		return
	}
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	dst := freeName(p)
	tmp := dst + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	n, err := io.Copy(f, io.LimitReader(r.Body, filesMaxFile+1))
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil || n > filesMaxFile || (r.ContentLength >= 0 && n != r.ContentLength) {
		os.Remove(tmp)
		if err == nil {
			err = fmt.Errorf("got %d of %d bytes", n, r.ContentLength)
		}
		d.logf("USB_LINK_FILES_PUT_FAILED %s %v", dst, err)
		http.Error(w, err.Error(), 500)
		return
	}
	if err := os.Rename(tmp, dst); err != nil {
		os.Remove(tmp)
		http.Error(w, err.Error(), 500)
		return
	}
	cio.Invalidate(filepath.Dir(dst))
	rel, _ := filepath.Rel(d.cardRoot, dst)
	d.logf("USB_LINK_FILES_PUT %s bytes=%d", rel, n)
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"ok":true,"name":%s}`, jsString(filepath.ToSlash(rel)))
}

func (d *devlink) serveFileMkdir(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST", 405)
		return
	}
	q := r.URL.Query()
	n := strings.TrimSpace(q.Get("n"))
	if n == "" || strings.ContainsAny(n, `/\`) || strings.HasPrefix(n, ".") {
		http.Error(w, "bad name", 400)
		return
	}
	p, ok := d.cardPath(strings.Trim(q.Get("d"), "/") + "/" + n)
	if !ok || !d.writable(p) {
		http.Error(w, "not allowed here", 403)
		return
	}
	if err := os.MkdirAll(p, 0755); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	cio.Invalidate(filepath.Dir(p))
	d.logf("USB_LINK_FILES_MKDIR %s", p)
	w.Write([]byte(`{"ok":true}`))
}

const filesJS = `
const out=document.getElementById('out'),drop=document.getElementById('drop');
function say(t){out.style.display='block';out.textContent=t;}
async function send(list){ // list: [{file, path}]
  let done=0,bytes=0,fail=[];const total=list.reduce((a,x)=>a+x.file.size,0);const t0=Date.now();
  for(const x of list){
    say('copying '+(done+1)+' of '+list.length+': '+x.path+'\n'+(bytes/1048576).toFixed(1)+' of '+(total/1048576).toFixed(1)+' MB');
    try{const r=await fetch('/files/put?d='+encodeURIComponent(DIR)+'&p='+encodeURIComponent(x.path),{method:'POST',body:x.file});
      if(!r.ok)fail.push(x.path+': '+(await r.text()).trim());}catch(e){fail.push(x.path+': '+e);}
    done++;bytes+=x.file.size;}
  const s=((Date.now()-t0)/1000).toFixed(1);
  say('copied '+(list.length-fail.length)+' of '+list.length+' files ('+(total/1048576).toFixed(1)+' MB in '+s+' s)'+(fail.length?'\n\nnot copied:\n  '+fail.join('\n  '):'')+'\n\nreloading…');
  setTimeout(()=>location.reload(),fail.length?6000:1200);
}
function walk(entry,pre,acc){return new Promise(res=>{
  if(entry.isFile){entry.file(f=>{acc.push({file:f,path:pre+f.name});res();},()=>res());}
  else if(entry.isDirectory){const rd=entry.createReader();const all=[];
    const more=()=>rd.readEntries(async es=>{if(!es.length){for(const e of all)await walk(e,pre+entry.name+'/',acc);res();}else{all.push(...es);more();}},()=>res());more();}
  else res();});}
drop.ondragover=e=>{e.preventDefault();drop.classList.add('on')};drop.ondragleave=()=>drop.classList.remove('on');
drop.ondrop=async e=>{e.preventDefault();drop.classList.remove('on');const acc=[];
  const items=[...e.dataTransfer.items].map(i=>i.webkitGetAsEntry&&i.webkitGetAsEntry()).filter(Boolean);
  if(items.length){say('reading what you dropped…');for(const it of items)await walk(it,'',acc);}
  else for(const f of e.dataTransfer.files)acc.push({file:f,path:f.name});
  const list=acc.filter(x=>!x.file.name.startsWith('.'));if(list.length)send(list);};
document.getElementById('pf').onchange=e=>send([...e.target.files].map(f=>({file:f,path:f.name})));
document.getElementById('pd').onchange=e=>send([...e.target.files].filter(f=>!f.name.startsWith('.')).map(f=>({file:f,path:f.webkitRelativePath||f.name})));
document.getElementById('mk').onclick=async()=>{const n=prompt('New folder name');if(!n)return;
  const r=await fetch('/files/mkdir?d='+encodeURIComponent(DIR)+'&n='+encodeURIComponent(n),{method:'POST'});
  if(r.ok)location.reload();else say('could not make it: '+(await r.text()));};
`
