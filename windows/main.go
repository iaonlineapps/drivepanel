// DrivePanel para Windows: sincroniza carpetas del PC con DrivePanel (del PC al servidor).
// Se compila con build.sh. Licencia: la misma que DrivePanel.
package main

import (
	_ "embed"
	"time"
)

const Version = "1.0.1"

//go:embed icon.png
var iconPNG []byte

//go:embed icon.ico
var iconICO []byte

// trayText: lo que se ve al pasar el ratón por el icono y en la primera línea del menú.
func trayText() string {
	c := getConfig()
	es := c.Lang != "en"
	tr := func(a, b string) string {
		if es {
			return a
		}
		return b
	}
	if c.PassEnc == "" {
		return tr("Sin configurar: ábreme para empezar", "Not set up: open me to start")
	}
	if authFailed.Load() {
		return tr("Revisa tu usuario y contraseña", "Check your username and password")
	}
	if len(c.Pairs) == 0 {
		return tr("Sin carpetas: ábreme para elegir una", "No folders: open me to choose one")
	}
	if c.Paused {
		return tr("En pausa", "Paused")
	}
	if off, _ := offline.Load().(string); off != "" {
		return tr("Sin conexión con DrivePanel", "No connection to DrivePanel")
	}
	if quotaFull.Load() {
		return tr("Tu espacio en DrivePanel está lleno", "Your DrivePanel space is full")
	}
	busy, pending, problem := false, 0, false
	for _, s := range snapshotStatus() {
		switch s.State {
		case "busy":
			busy = true
			pending += s.Pending
		case "error", "nofolder", "confirm":
			problem = true
		}
	}
	if busy && pending > 0 {
		return tr("Subiendo… ", "Uploading… ") + itoa(pending) + tr(" pendientes", " pending")
	}
	if problem {
		return tr("Hay algo que revisar", "Something needs your attention")
	}
	if t, ok := lastRound.Load().(time.Time); ok && !t.IsZero() {
		return tr("Todo al día", "All up to date")
	}
	return tr("Preparando…", "Preparing…")
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}
