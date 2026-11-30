package main

// Ventana de ajustes: una página que se abre en el navegador, servida solo en este PC
// (127.0.0.1). Las peticiones llevan un código secreto para que ninguna web de fuera
// pueda cambiar nada.

import (
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

//go:embed ui.html
var uiHTML string

var (
	uiToken string
	uiPort  int
)

func uiURL(extra string) string {
	return fmt.Sprintf("http://127.0.0.1:%d/%s", uiPort, extra)
}

func startUI() error {
	b := make([]byte, 16)
	rand.Read(b)
	uiToken = hex.EncodeToString(b)
	var ln net.Listener
	var err error
	ln, err = net.Listen("tcp", "127.0.0.1:8099")
	if err != nil {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return err
		}
	}
	uiPort = ln.Addr().(*net.TCPAddr).Port
	os.WriteFile(filepath.Join(dataDir(), "ui.txt"), []byte(strconv.Itoa(uiPort)), 0o600)
	mux := http.NewServeMux()
	mux.HandleFunc("/", handlePage)
	mux.HandleFunc("/vincular", handlePage)
	mux.HandleFunc("/icon.png", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Write(iconPNG)
	})
	mux.HandleFunc("/api/", handleAPI)
	srv := &http.Server{Handler: guard(mux), ReadHeaderTimeout: 10 * time.Second}
	go srv.Serve(ln)
	return nil
}

// guard: solo se contesta si la dirección es la de este PC (evita trucos de DNS).
func guard(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if hh, _, err := net.SplitHostPort(host); err == nil {
			host = hh
		}
		if host != "127.0.0.1" && host != "localhost" {
			http.Error(w, "forbidden", 403)
			return
		}
		h.ServeHTTP(w, r)
	})
}

func handlePage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" && r.URL.Path != "/vincular" {
		http.NotFound(w, r)
		return
	}
	page := strings.Replace(uiHTML, "__TOKEN__", uiToken, 1)
	page = strings.Replace(page, "__VERSION__", Version, -1)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Write([]byte(page))
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code string) {
	w.WriteHeader(400)
	writeJSON(w, map[string]string{"error": code})
}

type pairView struct {
	Pair
	Status PairStatus `json:"status"`
}

func stateView() map[string]any {
	c := getConfig()
	st := snapshotStatus()
	pairs := []pairView{}
	for _, p := range c.Pairs {
		s, ok := st[p.ID]
		if !ok {
			s = PairStatus{State: "waiting"}
		}
		pairs = append(pairs, pairView{p, s})
	}
	off, _ := offline.Load().(string)
	return map[string]any{
		"version":   Version,
		"server":    c.Server,
		"user":      c.User,
		"hasPass":   c.PassEnc != "",
		"lang":      c.Lang,
		"paused":    c.Paused,
		"pairs":     pairs,
		"authError": authFailed.Load(),
		"quota":     quotaFull.Load(),
		"offline":   off,
		"lan":       lanLabel(),
		"autostart": getAutostart(),
		"installed": isInstalled(),
	}
}

func handleAPI(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("X-Token") != uiToken || r.Method != "POST" {
		http.Error(w, "forbidden", 403)
		return
	}
	var in map[string]any
	json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in)
	str := func(k string) string { s, _ := in[k].(string); return strings.TrimSpace(s) }
	boolean := func(k string) bool { b, _ := in[k].(bool); return b }

	switch strings.TrimPrefix(r.URL.Path, "/api/") {
	case "state":
		writeJSON(w, stateView())

	case "account":
		server, user, pass := normServer(str("server")), str("user"), str("pass")
		c := getConfig()
		if pass == "" && user == c.User && server == c.Server {
			pass = password(c)
		}
		if server == "" || user == "" || pass == "" {
			fail(w, "missing")
			return
		}
		err := newDav(server, user, pass).Check()
		if err != nil {
			switch {
			case errors.Is(err, errAuth):
				fail(w, "auth")
			case isNetErr(err):
				fail(w, "net")
			default:
				fail(w, "server")
			}
			return
		}
		enc, err := protect(pass)
		if err != nil {
			fail(w, "server")
			return
		}
		cfgMu.Lock()
		if cfg.Server != server || !strings.EqualFold(cfg.User, user) {
			// otra cuenta: hay que volver a comparar todo
			for _, p := range cfg.Pairs {
				forgetPair(p.ID)
			}
		}
		cfg.Server, cfg.User, cfg.PassEnc = server, user, enc
		saveConfigLocked()
		cfgMu.Unlock()
		authFailed.Store(false)
		generation.Add(1)
		kick(true)
		writeJSON(w, stateView())

	case "pick":
		p, err := pickFolder(str("lang"))
		if err != nil {
			fail(w, "pick")
			return
		}
		host, _ := os.Hostname()
		if host == "" {
			host = "Mi PC"
		}
		writeJSON(w, map[string]string{"path": p, "name": filepath.Base(p), "computer": host})

	case "remote-dirs":
		c := getConfig()
		d := newDav(c.Server, c.User, password(c))
		ents, err := d.List(normRemote(str("path")))
		if err != nil {
			fail(w, "net")
			return
		}
		dirs := []string{}
		for _, e := range ents {
			if e.Dir {
				dirs = append(dirs, e.Rel)
			}
		}
		writeJSON(w, map[string]any{"dirs": dirs})

	case "pair/add":
		local := filepath.Clean(str("local"))
		remote := normRemote(str("remote"))
		if info, err := os.Stat(local); err != nil || !info.IsDir() {
			fail(w, "nolocal")
			return
		}
		if remote == "" {
			fail(w, "noremote")
			return
		}
		cfgMu.Lock()
		for _, p := range cfg.Pairs {
			a, b := strings.ToLower(p.Local), strings.ToLower(local)
			if a == b || strings.HasPrefix(b, a+string(os.PathSeparator)) || strings.HasPrefix(a, b+string(os.PathSeparator)) {
				cfgMu.Unlock()
				fail(w, "dup")
				return
			}
		}
		cfg.Pairs = append(cfg.Pairs, Pair{ID: newID(), Local: local, Remote: remote, Deletes: boolean("deletes")})
		saveConfigLocked()
		cfgMu.Unlock()
		generation.Add(1)
		kick(false)
		writeJSON(w, stateView())

	case "pair/remove":
		id := str("id")
		cfgMu.Lock()
		out := cfg.Pairs[:0]
		for _, p := range cfg.Pairs {
			if p.ID != id {
				out = append(out, p)
			}
		}
		cfg.Pairs = out
		saveConfigLocked()
		cfgMu.Unlock()
		generation.Add(1)
		forgetPair(id)
		writeJSON(w, stateView())

	case "pair/deletes":
		id := str("id")
		cfgMu.Lock()
		for i := range cfg.Pairs {
			if cfg.Pairs[i].ID == id {
				cfg.Pairs[i].Deletes = boolean("on")
			}
		}
		saveConfigLocked()
		cfgMu.Unlock()
		writeJSON(w, stateView())

	case "confirm":
		a := str("answer")
		if a != "yes" && a != "no" {
			fail(w, "bad")
			return
		}
		stMu.Lock()
		confirms[str("id")] = a
		stMu.Unlock()
		kick(false)
		writeJSON(w, stateView())

	case "pause":
		cfgMu.Lock()
		cfg.Paused = boolean("on")
		saveConfigLocked()
		cfgMu.Unlock()
		generation.Add(1)
		kick(false)
		writeJSON(w, stateView())

	case "now":
		authFailed.Store(false)
		kick(true)
		writeJSON(w, stateView())

	case "lang":
		l := str("lang")
		if l != "es" && l != "en" {
			l = "es"
		}
		cfgMu.Lock()
		cfg.Lang = l
		saveConfigLocked()
		cfgMu.Unlock()
		updateTray()
		writeJSON(w, stateView())

	case "autostart":
		setAutostart(boolean("on"))
		writeJSON(w, stateView())

	case "open":
		c := getConfig()
		switch str("what") {
		case "drive":
			if c.Server != "" {
				openURL(c.Server)
			}
		case "folder":
			for _, p := range c.Pairs {
				if p.ID == str("id") {
					openPath(p.Local)
				}
			}
		case "remote":
			for _, p := range c.Pairs {
				if p.ID == str("id") && c.Server != "" {
					openURL(c.Server + "/#/drive/" + escPath(normRemote(p.Remote)))
				}
			}
		}
		writeJSON(w, map[string]bool{"ok": true})

	case "uninstall":
		writeJSON(w, map[string]bool{"ok": true})
		go func() {
			time.Sleep(500 * time.Millisecond)
			uninstall(boolean("all"))
		}()

	case "quit":
		writeJSON(w, map[string]bool{"ok": true})
		go func() {
			time.Sleep(300 * time.Millisecond)
			quit()
		}()

	default:
		http.NotFound(w, r)
	}
}
