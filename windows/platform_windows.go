//go:build windows

package main

import (
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"fyne.io/systray"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	appName  = "DrivePanel para Windows"
	runKey   = `Software\Microsoft\Windows\CurrentVersion\Run`
	runValue = "DrivePanelWindows"
)

func selfExe() string {
	p, _ := os.Executable()
	if r, err := filepath.EvalSymlinks(p); err == nil {
		p = r
	}
	return p
}

// ---- contraseña cifrada con la cuenta de Windows (DPAPI) ----

func protect(s string) (string, error) {
	if s == "" {
		return "", nil
	}
	b := []byte(s)
	in := windows.DataBlob{Size: uint32(len(b)), Data: &b[0]}
	var out windows.DataBlob
	if err := windows.CryptProtectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out); err != nil {
		return "", err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	return base64.StdEncoding.EncodeToString(unsafe.Slice(out.Data, out.Size)), nil
}

func unprotect(s string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(s)
	if err != nil || len(raw) == 0 {
		return "", errors.New("bad")
	}
	in := windows.DataBlob{Size: uint32(len(raw)), Data: &raw[0]}
	var out windows.DataBlob
	if err := windows.CryptUnprotectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out); err != nil {
		return "", err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	return string(unsafe.Slice(out.Data, out.Size)), nil
}

// ---- idioma de Windows ----

func systemLang() string {
	k := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage")
	r, _, _ := k.Call()
	if r&0x3ff == 0x0a { // español
		return "es"
	}
	if r&0x3ff == 0x09 {
		return "en"
	}
	return "es"
}

// deviceKind: «laptop» si tiene batería, si no «desktop» (PC de sobremesa).
func deviceKind() string {
	var st struct {
		ACLineStatus, BatteryFlag, BatteryLifePercent, SystemStatusFlag uint8
		BatteryLifeTime, BatteryFullLifeTime                            uint32
	}
	p := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetSystemPowerStatus")
	if r, _, _ := p.Call(uintptr(unsafe.Pointer(&st))); r != 0 && st.BatteryFlag != 128 && st.BatteryFlag != 255 {
		return "laptop"
	}
	return "desktop"
}

// ---- ventanas y programas ----

// pickFolder abre la ventana de Windows para elegir una carpeta (sin PowerShell ni nada externo).
func pickFolder(lang string) (string, error) {
	title := "Elige la carpeta del PC que quieres sincronizar con DrivePanel"
	if lang == "en" {
		title = "Choose the PC folder you want to sync with DrivePanel"
	}
	type result struct {
		path string
		err  error
	}
	ch := make(chan result, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		ole32 := windows.NewLazySystemDLL("ole32.dll")
		shell32 := windows.NewLazySystemDLL("shell32.dll")
		user32 := windows.NewLazySystemDLL("user32.dll")
		ole32.NewProc("CoInitializeEx").Call(0, 2) // COINIT_APARTMENTTHREADED
		defer ole32.NewProc("CoUninitialize").Call()
		owner, _, _ := user32.NewProc("GetForegroundWindow").Call()
		t, _ := windows.UTF16PtrFromString(title)
		var name [windows.MAX_PATH]uint16
		bi := struct {
			Owner       uintptr
			Root        uintptr
			DisplayName *uint16
			Title       *uint16
			Flags       uint32
			Fn          uintptr
			LParam      uintptr
			Image       int32
		}{Owner: owner, DisplayName: &name[0], Title: t, Flags: 0x0001 | 0x0040 | 0x0010} // solo carpetas, estilo nuevo, con cuadro de texto
		pidl, _, _ := shell32.NewProc("SHBrowseForFolderW").Call(uintptr(unsafe.Pointer(&bi)))
		if pidl == 0 {
			ch <- result{"", nil} // cancelado
			return
		}
		defer ole32.NewProc("CoTaskMemFree").Call(pidl)
		var buf [32768]uint16
		r, _, _ := shell32.NewProc("SHGetPathFromIDListEx").Call(pidl, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0)
		if r == 0 {
			ch <- result{"", errors.New("path")}
			return
		}
		ch <- result{windows.UTF16ToString(buf[:]), nil}
	}()
	res := <-ch
	return res.path, res.err
}

func shellOpen(target string) {
	verb, _ := windows.UTF16PtrFromString("open")
	t, _ := windows.UTF16PtrFromString(target)
	windows.ShellExecute(0, verb, t, nil, nil, windows.SW_SHOWNORMAL)
}

func openURL(u string)  { shellOpen(u) }
func openPath(p string) { shellOpen(p) }

func messageBox(text string, yesNo bool) bool {
	flags := uint32(windows.MB_ICONINFORMATION | windows.MB_OK)
	if yesNo {
		flags = windows.MB_ICONQUESTION | windows.MB_YESNO
	}
	t, _ := windows.UTF16PtrFromString(text)
	c, _ := windows.UTF16PtrFromString(appName)
	r, _ := windows.MessageBox(0, t, c, flags|windows.MB_SETFOREGROUND|windows.MB_TOPMOST)
	return r == 6 || r == 1 // IDYES / IDOK
}

// ---- arrancar con Windows ----

func getAutostart() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue(runValue)
	return err == nil
}

func setAutostart(on bool) {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	if on {
		k.SetStringValue(runValue, `"`+selfExe()+`" --background`)
	} else {
		k.DeleteValue(runValue)
	}
}

// ---- desinstalar ----
// El instalador (hecho con NSIS) pone el programa, los accesos directos y el desinstalador.
// Desde los ajustes, «Desinstalar» abre ese desinstalador.

func uninstaller() string { return filepath.Join(filepath.Dir(selfExe()), "Desinstalar.exe") }

func isInstalled() bool {
	_, err := os.Stat(uninstaller())
	return err == nil
}

func uninstall(all bool) {
	if all {
		os.RemoveAll(dataDir())
	}
	if isInstalled() {
		shellOpen(uninstaller())
	} else {
		setAutostart(false)
	}
	quit()
}

// ---- una sola copia funcionando ----

func otherInstance() (port, token string) {
	b, err := os.ReadFile(filepath.Join(dataDir(), "ui.txt"))
	if err != nil {
		return "", ""
	}
	parts := strings.Fields(string(b))
	if len(parts) >= 2 {
		return parts[0], parts[1]
	}
	if len(parts) == 1 {
		return parts[0], ""
	}
	return "", ""
}

func askOtherToQuit() {
	port, token := otherInstance()
	if port == "" || token == "" {
		return
	}
	req, _ := http.NewRequest("POST", "http://127.0.0.1:"+port+"/api/quit", strings.NewReader("{}"))
	req.Header.Set("X-Token", token)
	c := &http.Client{Timeout: 5 * time.Second}
	if r, err := c.Do(req); err == nil {
		r.Body.Close()
	}
}

func otherVersion() string {
	port, token := otherInstance()
	if port == "" || token == "" {
		return ""
	}
	req, _ := http.NewRequest("POST", "http://127.0.0.1:"+port+"/api/state", strings.NewReader("{}"))
	req.Header.Set("X-Token", token)
	c := &http.Client{Timeout: 5 * time.Second}
	r, err := c.Do(req)
	if err != nil {
		return ""
	}
	defer r.Body.Close()
	b, _ := io.ReadAll(r.Body)
	s := string(b)
	i := strings.Index(s, `"version":"`)
	if i < 0 {
		return ""
	}
	s = s[i+11:]
	if j := strings.Index(s, `"`); j >= 0 {
		return s[:j]
	}
	return ""
}

var mutex windows.Handle

func lockInstance() bool {
	name, _ := windows.UTF16PtrFromString(`Local\DrivePanelWindowsSync`)
	h, err := windows.CreateMutex(nil, false, name)
	if err == windows.ERROR_ALREADY_EXISTS {
		windows.CloseHandle(h)
		return false
	}
	mutex = h
	return true
}

func waitLock() bool {
	for i := 0; i < 40; i++ {
		if lockInstance() {
			return true
		}
		time.Sleep(250 * time.Millisecond)
	}
	return false
}

// ---- icono junto al reloj ----

var (
	trayReady                                   bool
	mStatus, mOpen, mDrive, mNow, mPause, mQuit *systray.MenuItem
)

func L(es, en string) string {
	if getConfig().Lang == "en" {
		return en
	}
	return es
}

func updateTray() {
	if !trayReady {
		return
	}
	txt := trayText()
	systray.SetTooltip("DrivePanel · " + txt)
	mStatus.SetTitle(txt)
	mOpen.SetTitle(L("Abrir ajustes y estado", "Open settings and status"))
	mDrive.SetTitle(L("Abrir DrivePanel en el navegador", "Open DrivePanel in the browser"))
	mNow.SetTitle(L("Sincronizar ahora", "Sync now"))
	if getConfig().Paused {
		mPause.SetTitle(L("Reanudar", "Resume"))
	} else {
		mPause.SetTitle(L("Pausar", "Pause"))
	}
	mQuit.SetTitle(L("Salir", "Exit"))
}

func quit() {
	systray.Quit()
	time.Sleep(2 * time.Second)
	os.Exit(0)
}

func onReady() {
	systray.SetIcon(iconICO)
	systray.SetTitle("DrivePanel")
	mStatus = systray.AddMenuItem("…", "")
	mStatus.Disable()
	systray.AddSeparator()
	mOpen = systray.AddMenuItem("", "")
	mDrive = systray.AddMenuItem("", "")
	mNow = systray.AddMenuItem("", "")
	mPause = systray.AddMenuItem("", "")
	systray.AddSeparator()
	mQuit = systray.AddMenuItem("", "")
	trayReady = true
	updateTray()
	systray.SetOnTapped(func() { openURL(uiURL("")) })
	go func() {
		t := time.NewTicker(2 * time.Second)
		for {
			select {
			case <-mOpen.ClickedCh:
				openURL(uiURL(""))
			case <-mDrive.ClickedCh:
				if c := getConfig(); c.Server != "" {
					openURL(c.Server)
				} else {
					openURL(uiURL(""))
				}
			case <-mNow.ClickedCh:
				authFailed.Store(false)
				kick(true)
			case <-mPause.ClickedCh:
				cfgMu.Lock()
				cfg.Paused = !cfg.Paused
				saveConfigLocked()
				cfgMu.Unlock()
				generation.Add(1)
				kick(false)
				updateTray()
			case <-mQuit.ClickedCh:
				quit()
			case <-t.C:
				updateTray()
			}
		}
	}()
}

func main() {
	args := strings.Join(os.Args[1:], " ")
	background := strings.Contains(args, "--background")

	if strings.Contains(args, "--quit") { // lo usa el instalador para cerrar la versión vieja
		askOtherToQuit()
		return
	}

	if !lockInstance() {
		// ya hay uno funcionando: si este es otra versión, lo sustituye; si no, abre sus ajustes
		if otherVersion() != Version {
			askOtherToQuit()
			if !waitLock() {
				return
			}
		} else {
			if port, _ := otherInstance(); port != "" {
				openURL("http://127.0.0.1:" + port + "/")
			}
			return
		}
	}

	loadConfig()
	if err := startUI(); err != nil {
		messageBox("No se pudo arrancar: "+err.Error(), false)
		return
	}
	os.WriteFile(filepath.Join(dataDir(), "ui.txt"), []byte(strconv.Itoa(uiPort)+" "+uiToken), 0o600)
	go runSync()
	c := getConfig()
	if !background || c.PassEnc == "" || len(c.Pairs) == 0 {
		go func() {
			time.Sleep(300 * time.Millisecond)
			openURL(uiURL(""))
		}()
	}
	systray.Run(onReady, func() {})
}
