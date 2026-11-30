package main

// Ajustes de DrivePanel para Windows: se guardan en %APPDATA%\DrivePanelSync\config.json.
// La contraseña va cifrada con la cuenta de Windows (DPAPI): solo este usuario de
// este PC puede leerla.

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type Pair struct {
	ID      string `json:"id"`
	Local   string `json:"local"`   // carpeta del PC
	Remote  string `json:"remote"`  // carpeta dentro de «Mi unidad», p. ej. "PC/Documentos"
	Deletes bool   `json:"deletes"` // borrar en el PC manda a la papelera de DrivePanel
}

type Config struct {
	Server  string `json:"server"`
	User    string `json:"user"`
	PassEnc string `json:"pass"`
	Lang    string `json:"lang"`
	Paused  bool   `json:"paused"`
	Pairs   []Pair `json:"pairs"`
	Device  string `json:"device"`        // identificador de este PC para la lista de dispositivos
	LanURL  string `json:"lan,omitempty"` // dónde se encontró el servidor en la red de casa la última vez
}

// updateConfig cambia algo de los ajustes y lo guarda (sin cortar lo que se esté subiendo).
func updateConfig(f func(c *Config)) {
	cfgMu.Lock()
	defer cfgMu.Unlock()
	f(&cfg)
	saveConfigLocked()
}

var (
	cfgMu sync.Mutex
	cfg   Config
)

func dataDir() string {
	base := os.Getenv("APPDATA")
	if base == "" {
		base, _ = os.UserConfigDir()
	}
	d := filepath.Join(base, "DrivePanelSync")
	os.MkdirAll(d, 0o700)
	return d
}

func loadConfig() {
	cfgMu.Lock()
	defer cfgMu.Unlock()
	b, err := os.ReadFile(filepath.Join(dataDir(), "config.json"))
	if err == nil {
		json.Unmarshal(b, &cfg)
	}
	if cfg.Lang == "" {
		cfg.Lang = systemLang()
	}
	if cfg.Device == "" {
		cfg.Device = newID() + newID()
		saveConfigLocked()
	}
}

// saveConfig guarda una copia de cfg (llamar con cfgMu cogido).
func saveConfigLocked() error {
	b, _ := json.MarshalIndent(cfg, "", "  ")
	p := filepath.Join(dataDir(), "config.json")
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

func getConfig() Config {
	cfgMu.Lock()
	defer cfgMu.Unlock()
	c := cfg
	c.Pairs = append([]Pair(nil), cfg.Pairs...)
	return c
}

func password(c Config) string {
	if c.PassEnc == "" {
		return ""
	}
	p, err := unprotect(c.PassEnc)
	if err != nil {
		return ""
	}
	return p
}

func newID() string {
	b := make([]byte, 6)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// normServer deja la dirección como "https://drive.ejemplo.com" o "http://192.168.1.x:8090".
func normServer(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if !strings.Contains(s, "://") {
		s = "http://" + s
	}
	s = strings.TrimRight(s, "/")
	s = strings.TrimSuffix(s, "/dav")
	return strings.TrimRight(s, "/")
}

// normRemote limpia la carpeta de destino: "PC/Documentos" (sin barras al principio ni al final).
func normRemote(s string) string {
	s = strings.ReplaceAll(strings.TrimSpace(s), "\\", "/")
	parts := []string{}
	for _, p := range strings.Split(s, "/") {
		p = strings.TrimSpace(p)
		if p == "" || p == "." || p == ".." {
			continue
		}
		parts = append(parts, p)
	}
	return strings.Join(parts, "/")
}
