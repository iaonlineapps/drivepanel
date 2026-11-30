package main

// Motor de sincronización: del PC a DrivePanel, en un solo sentido.
// Cada pocos segundos repasa las carpetas elegidas y sube lo nuevo o cambiado.
// Lo que se borra en el PC va a la papelera de DrivePanel (si la carpeta lo tiene activado).

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type FS struct {
	Size  int64 `json:"s"`
	MTime int64 `json:"m"` // nanosegundos
}

type pairState struct {
	Remote string          `json:"remote"`
	Files  map[string]FS   `json:"files"`
	Dirs   map[string]bool `json:"dirs"`
	fresh  bool
}

type PairStatus struct {
	State      string    `json:"state"` // ok, busy, error, nofolder, confirm, paused, waiting
	Current    string    `json:"current"`
	CurDone    int64     `json:"curDone"`
	CurSize    int64     `json:"curSize"`
	Pending    int       `json:"pending"`
	Active     int       `json:"active"`     // cuántos archivos se suben a la vez ahora
	BytesTotal int64     `json:"bytesTotal"` // lo que hay que subir en esta vuelta
	BytesDone  int64     `json:"bytesDone"`  // lo ya subido de eso (sin contar el archivo actual)
	Files      int       `json:"files"`
	Uploaded   int       `json:"uploaded"`
	LastSync   time.Time `json:"lastSync"`
	Error      string    `json:"error"`
	Confirm    int       `json:"confirm"`
	ErrorFile  string    `json:"errorFile"`
}

var (
	stMu       sync.Mutex
	states     = map[string]*pairState{}
	statuses   = map[string]*PairStatus{}
	confirms   = map[string]string{} // id -> "yes" / "no"
	authFailed atomic.Bool
	quotaFull  atomic.Bool
	offline    atomic.Value         // string con el último error de conexión
	generation atomic.Int64         // sube cuando cambian los ajustes: corta lo que se esté haciendo
	trigger    = make(chan bool, 1) // true = revisar también lo que hay en DrivePanel
	lastRound  atomic.Value         // time.Time
)

func kick(full bool) {
	select {
	case trigger <- full:
	default:
		if full {
			go func() { trigger <- true }()
		}
	}
}

func statusOf(id string) *PairStatus {
	s := statuses[id]
	if s == nil {
		s = &PairStatus{State: "waiting"}
		statuses[id] = s
	}
	return s
}

func setStatus(id string, f func(s *PairStatus)) {
	stMu.Lock()
	f(statusOf(id))
	stMu.Unlock()
}

func snapshotStatus() map[string]PairStatus {
	stMu.Lock()
	defer stMu.Unlock()
	out := map[string]PairStatus{}
	for k, v := range statuses {
		out[k] = *v
	}
	return out
}

func statePath(id string) string { return filepath.Join(dataDir(), "state-"+id+".json") }

func loadState(p Pair) *pairState {
	stMu.Lock()
	st := states[p.ID]
	stMu.Unlock()
	if st == nil {
		st = &pairState{}
		if b, err := os.ReadFile(statePath(p.ID)); err == nil {
			json.Unmarshal(b, st)
		}
	}
	if st.Remote != normRemote(p.Remote) || st.Files == nil {
		st = &pairState{Remote: normRemote(p.Remote), Files: map[string]FS{}, Dirs: map[string]bool{}, fresh: true}
	}
	if st.Dirs == nil {
		st.Dirs = map[string]bool{}
	}
	stMu.Lock()
	states[p.ID] = st
	stMu.Unlock()
	return st
}

func saveState(id string, st *pairState) {
	b, _ := json.Marshal(st)
	p := statePath(id)
	if os.WriteFile(p+".tmp", b, 0o600) == nil {
		os.Rename(p+".tmp", p)
	}
}

func forgetPair(id string) {
	stMu.Lock()
	delete(states, id)
	delete(statuses, id)
	delete(confirms, id)
	stMu.Unlock()
	os.Remove(statePath(id))
}

// isJunk: archivos temporales y de sistema que no se suben (igual que el servidor).
func isJunk(name string) bool {
	n := strings.ToLower(name)
	if strings.HasPrefix(n, ".") || strings.HasPrefix(n, "~$") || strings.HasPrefix(n, "~wr") {
		return true
	}
	for _, s := range []string{".tmp", ".crdownload", ".part", ".partial", ".download"} {
		if strings.HasSuffix(n, s) {
			return true
		}
	}
	switch n {
	case "thumbs.db", "desktop.ini", "$recycle.bin", "system volume information", "ehthumbs.db":
		return true
	}
	return false
}

func joinRemote(base, rel string) string {
	if rel == "" {
		return base
	}
	if base == "" {
		return rel
	}
	return base + "/" + rel
}

// scanLocal recorre la carpeta del PC. ok=false si alguna subcarpeta no se pudo leer
// (entonces no se borra nada en esta vuelta, por si acaso).
func scanLocal(root string) (files map[string]FS, dirs map[string]bool, ok bool) {
	files, dirs, ok = map[string]FS{}, map[string]bool{}, true
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			ok = false
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if p == root {
			return nil
		}
		if isJunk(d.Name()) || d.Type()&fs.ModeSymlink != 0 {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			dirs[rel] = true
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			ok = false
			return nil
		}
		files[rel] = FS{info.Size(), info.ModTime().UnixNano()}
		return nil
	})
	return
}

type progressReader struct {
	r    io.Reader
	done *int64
	last *atomic.Int64
	fn   func(int64)
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	if n > 0 {
		*p.done += int64(n)
		p.last.Store(time.Now().UnixNano())
		p.fn(*p.done)
	}
	return n, err
}

var errStop = errors.New("stop")

func isNetErr(err error) bool {
	var ue *url.Error
	return errors.As(err, &ue)
}

// prev guarda lo que se vio en la vuelta anterior: un archivo solo se sube si no ha
// cambiado entre dos vueltas (así no se sube a medias mientras se copia).
var prev = map[string]map[string]FS{}

func syncPair(p Pair, d *Dav, full bool, gen int64) error {
	id := p.ID
	remote := normRemote(p.Remote)
	info, err := os.Stat(p.Local)
	if err != nil || !info.IsDir() {
		setStatus(id, func(s *PairStatus) { s.State = "nofolder"; s.Pending = 0; s.Current = "" })
		return nil
	}
	st := loadState(p)
	files, dirs, scanOK := scanLocal(p.Local)
	before := prev[id]
	prev[id] = files

	if st.fresh || full {
		if err := d.Mkdir(remote); err != nil {
			return err
		}
		rf, rd := map[string]int64{}, map[string]bool{}
		if err := d.Walk(remote, rf, rd); err != nil {
			return err
		}
		for rel := range st.Dirs {
			if !rd[rel] {
				delete(st.Dirs, rel)
			}
		}
		for rel := range rd {
			if dirs[rel] {
				st.Dirs[rel] = true
			}
		}
		for rel, fsz := range files {
			sz, there := rf[rel]
			if !there {
				delete(st.Files, rel) // falta en DrivePanel: se vuelve a subir
			} else if _, known := st.Files[rel]; !known && sz == fsz.Size {
				st.Files[rel] = fsz // ya estaba igual en DrivePanel: no hace falta subirlo
			}
		}
		st.fresh = false
		saveState(id, st)
	}

	// carpetas nuevas
	var newDirs []string
	for rel := range dirs {
		if !st.Dirs[rel] {
			newDirs = append(newDirs, rel)
		}
	}
	sort.Slice(newDirs, func(i, j int) bool {
		return strings.Count(newDirs[i], "/") < strings.Count(newDirs[j], "/") || (strings.Count(newDirs[i], "/") == strings.Count(newDirs[j], "/") && newDirs[i] < newDirs[j])
	})
	for _, rel := range newDirs {
		if generation.Load() != gen {
			return errStop
		}
		if err := d.Mkdir(joinRemote(remote, rel)); err != nil {
			return err
		}
		st.Dirs[rel] = true
	}

	// archivos nuevos o cambiados
	now := time.Now().UnixNano()
	var todo []string
	waiting := 0
	for rel, f := range files {
		if old, ok := st.Files[rel]; ok && old == f {
			continue
		}
		stable := false
		if b, ok := before[rel]; ok && b == f {
			stable = true
		} else if before == nil && now-f.MTime > int64(30*time.Second) {
			stable = true // primera vuelta: lo que no se ha tocado hace rato ya está listo
		}
		if stable {
			todo = append(todo, rel)
		} else {
			waiting++
		}
	}
	sort.Strings(todo)
	var total int64
	for _, rel := range todo {
		total += files[rel].Size
	}
	setStatus(id, func(s *PairStatus) {
		s.BytesTotal, s.BytesDone = total, 0
		s.Pending = len(todo) + waiting
		s.Files = len(files)
		if len(todo) > 0 {
			s.State = "busy"
		}
	})
	// se suben varios archivos a la vez: por internet (Pangolin, Cloudflare...) una sola
	// conexión no llena la línea; con varias, sí
	lastSave := time.Now()
	failed := 0
	var mu sync.Mutex // st.Files, failed, lastSave
	var fatal error
	jobs := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < parallelUploads; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				rel := todo[i]
				err := uploadOne(p, d, remote, rel, len(todo)-i+waiting)
				mu.Lock()
				if err != nil {
					if errors.Is(err, errAuth) || errors.Is(err, errQuota) || isNetErr(err) {
						if fatal == nil {
							fatal = err
						}
					} else if !errors.Is(err, fs.ErrNotExist) {
						failed++
						e := err.Error()
						setStatus(id, func(s *PairStatus) { s.ErrorFile = rel; s.Error = e })
					}
					mu.Unlock()
					continue
				}
				if f, err := os.Stat(filepath.Join(p.Local, filepath.FromSlash(rel))); err == nil {
					nf := FS{f.Size(), f.ModTime().UnixNano()}
					if nf == files[rel] {
						st.Files[rel] = nf
					}
				}
				sz := files[rel].Size
				setStatus(id, func(s *PairStatus) { s.Uploaded++; s.BytesDone += sz })
				if time.Since(lastSave) > 10*time.Second {
					saveState(id, st)
					lastSave = time.Now()
				}
				mu.Unlock()
			}
		}()
	}
feed:
	for i := range todo {
		mu.Lock()
		stop := fatal != nil
		mu.Unlock()
		if stop || generation.Load() != gen {
			break feed
		}
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	if fatal != nil {
		saveState(id, st)
		return fatal
	}
	if generation.Load() != gen {
		saveState(id, st)
		return errStop
	}
	setStatus(id, func(s *PairStatus) { s.Current = ""; s.CurDone = 0; s.CurSize = 0; s.BytesTotal = 0; s.BytesDone = 0 })

	// lo que ya no está en el PC
	var goneDirs, goneFiles []string
	for rel := range st.Dirs {
		if !dirs[rel] {
			goneDirs = append(goneDirs, rel)
		}
	}
	sort.Strings(goneDirs)
	top := []string{}
	for _, rel := range goneDirs {
		if len(top) > 0 && strings.HasPrefix(rel, top[len(top)-1]+"/") {
			continue
		}
		top = append(top, rel)
	}
	under := func(rel string) bool {
		for _, t := range top {
			if strings.HasPrefix(rel, t+"/") {
				return true
			}
		}
		return false
	}
	count := 0
	for rel := range st.Files {
		if _, ok := files[rel]; !ok {
			count++
			if !under(rel) {
				goneFiles = append(goneFiles, rel)
			}
		}
	}
	dropGone := func() {
		for _, rel := range top {
			delete(st.Dirs, rel)
		}
		for _, rel := range goneDirs {
			delete(st.Dirs, rel)
		}
		for rel := range st.Files {
			if _, ok := files[rel]; !ok {
				delete(st.Files, rel)
			}
		}
	}
	if (count > 0 || len(top) > 0) && scanOK {
		if !p.Deletes {
			dropGone()
		} else {
			stMu.Lock()
			answer := confirms[id]
			stMu.Unlock()
			big := count > 20 && count*2 > len(st.Files)
			switch {
			case big && answer == "":
				setStatus(id, func(s *PairStatus) { s.State = "confirm"; s.Confirm = count })
				saveState(id, st)
				return nil
			case answer == "no":
				dropGone()
			default:
				for _, rel := range top {
					if err := d.Delete(joinRemote(remote, rel), true); err != nil {
						saveState(id, st)
						return err
					}
				}
				for _, rel := range goneFiles {
					if err := d.Delete(joinRemote(remote, rel), false); err != nil {
						saveState(id, st)
						return err
					}
				}
				dropGone()
			}
			stMu.Lock()
			delete(confirms, id)
			stMu.Unlock()
		}
	}
	saveState(id, st)
	setStatus(id, func(s *PairStatus) {
		s.Confirm = 0
		s.Pending = waiting
		s.Files = len(files)
		if failed == 0 {
			s.Error, s.ErrorFile = "", ""
			s.State = "ok"
		} else {
			s.State = "error"
		}
		if waiting > 0 {
			s.State = "busy"
		}
		s.LastSync = time.Now()
	})
	return nil
}

func uploadOne(p Pair, d *Dav, remote, rel string, left int) error {
	f, err := os.Open(filepath.Join(p.Local, filepath.FromSlash(rel)))
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	size := info.Size()
	cur := activeAdd(p.ID, rel, size, left)
	defer activeDel(p.ID, rel)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var last atomic.Int64
	last.Store(time.Now().UnixNano())
	done := make(chan struct{})
	defer close(done)
	go func() { // si en 2 minutos no avanza nada, se corta y se reintenta más tarde
		t := time.NewTicker(5 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case <-t.C:
				if time.Since(time.Unix(0, last.Load())) > 2*time.Minute {
					cancel()
					return
				}
			}
		}
	}()
	var n int64
	tick := time.Now()
	pr := &progressReader{r: io.LimitReader(f, size), done: &n, last: &last, fn: func(v int64) {
		if time.Since(tick) > 200*time.Millisecond || v == size {
			tick = time.Now()
			cur.Store(v)
			activeShow(p.ID)
		}
	}}
	return d.Put(ctx, joinRemote(remote, rel), pr, size)
}

// runSync es el bucle principal: no termina nunca.
func runSync() {
	interval := 5 * time.Second
	lastFull := time.Now()
	full := true
	for {
		c := getConfig()
		gen := generation.Load()
		pass := password(c)
		if c.Server == "" || c.User == "" || pass == "" || len(c.Pairs) == 0 {
			// sin configurar todavía
		} else if c.Paused {
			for _, p := range c.Pairs {
				setStatus(p.ID, func(s *PairStatus) { s.State = "paused"; s.Current = "" })
			}
		} else if !authFailed.Load() {
			d := newDav(c.Server, c.User, pass)
			d.lan = checkLAN(normServer(c.Server))
			start := time.Now()
			netErr := ""
			quotaFull.Store(false)
			for _, p := range c.Pairs {
				err := syncPair(p, d, full, gen)
				switch {
				case err == nil, errors.Is(err, errStop):
				case errors.Is(err, errAuth):
					authFailed.Store(true)
				case errors.Is(err, errQuota):
					quotaFull.Store(true)
					setStatus(p.ID, func(s *PairStatus) { s.State = "error"; s.Error = "quota"; s.Current = "" })
				default:
					e := err.Error()
					st := "error"
					if isNetErr(err) {
						netErr, st = e, "offline"
					}
					setStatus(p.ID, func(s *PairStatus) { s.State = st; s.Error = e; s.Current = "" })
				}
				if authFailed.Load() || generation.Load() != gen {
					break
				}
			}
			if netErr != "" && d.lan != "" {
				// la red de casa no responde: la próxima vuelta va por internet, sin esperar
				lanFailed()
				netErr = ""
				for _, p := range c.Pairs {
					setStatus(p.ID, func(s *PairStatus) {
						if s.State == "offline" {
							s.State = "waiting"
						}
					})
				}
			}
			offline.Store(netErr)
			if netErr == "" && !authFailed.Load() {
				reportDevice(d, c)
			}
			lastRound.Store(time.Now())
			full = false
			if time.Since(lastFull) > 6*time.Hour {
				full, lastFull = true, time.Now()
			}
			// en carpetas muy grandes se repasa menos a menudo
			interval = time.Since(start) * 10
			if interval < 5*time.Second {
				interval = 5 * time.Second
			}
			if interval > time.Minute {
				interval = time.Minute
			}
			if netErr != "" {
				interval = 30 * time.Second
			}
		}
		updateTray()
		select {
		case f := <-trigger:
			if f {
				full, lastFull = true, time.Now()
			}
		case <-time.After(interval):
		}
	}
}

var lastReport time.Time
var lastReportBody string

// reportDevice manda a DrivePanel el nombre del PC y sus carpetas (cada 5 minutos o si cambia algo).
func reportDevice(d *Dav, c Config) {
	host, _ := os.Hostname()
	st := snapshotStatus()
	folders := []map[string]any{}
	for _, p := range c.Pairs {
		s := st[p.ID]
		folders = append(folders, map[string]any{"local": p.Local, "remote": normRemote(p.Remote), "state": s.State, "files": s.Files})
	}
	body, _ := json.Marshal(map[string]any{"id": c.Device, "name": host, "kind": deviceKind(), "app": "windows", "version": Version, "folders": folders})
	key := string(body)
	if key == lastReportBody && time.Since(lastReport) < 5*time.Minute {
		return
	}
	if d.Report(body) == nil {
		lastReport, lastReportBody = time.Now(), key
	}
}

// archivos que se están subiendo ahora mismo (varios a la vez), para enseñar el progreso
const parallelUploads = 3

type activeFile struct {
	size int64
	done *atomic.Int64
	at   time.Time
}

var (
	actMu  sync.Mutex
	active = map[string]map[string]*activeFile{}
)

func activeAdd(id, rel string, size int64, left int) *atomic.Int64 {
	v := &atomic.Int64{}
	actMu.Lock()
	if active[id] == nil {
		active[id] = map[string]*activeFile{}
	}
	active[id][rel] = &activeFile{size: size, done: v, at: time.Now()}
	actMu.Unlock()
	setStatus(id, func(s *PairStatus) { s.Pending = left; s.State = "busy" })
	activeShow(id)
	return v
}

func activeDel(id, rel string) {
	actMu.Lock()
	delete(active[id], rel)
	actMu.Unlock()
	activeShow(id)
}

// activeShow junta lo que se sube a la vez: el más antiguo da el nombre y se suman los bytes
func activeShow(id string) {
	actMu.Lock()
	var name string
	var first time.Time
	var done, size int64
	for rel, a := range active[id] {
		done += a.done.Load()
		size += a.size
		if name == "" || a.at.Before(first) {
			name, first = rel, a.at
		}
	}
	n := len(active[id])
	actMu.Unlock()
	setStatus(id, func(s *PairStatus) {
		s.Current, s.CurDone, s.CurSize, s.Active = name, done, size, n
	})
}
