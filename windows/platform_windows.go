//go:build windows

package main

import (
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"fyne.io/systray"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	appName  = "DrivePanel para Windows"
	runKey   = `Software\Microsoft\Windows\CurrentVersion\Run`
	uninKey  = `Software\Microsoft\Windows\CurrentVersion\Uninstall\DrivePanelWindows`
	runValue = "DrivePanelWindows"
	exeName  = "DrivePanelWindows.exe"
)

func installDir() string {
	base := os.Getenv("LOCALAPPDATA")
	return filepath.Join(base, "Programs", "DrivePanel")
}

func iconPath() string { return filepath.Join(installDir(), "DrivePanel.ico") }

func installedExe() string { return filepath.Join(installDir(), exeName) }

func selfExe() string {
	p, _ := os.Executable()
	if r, err := filepath.EvalSymlinks(p); err == nil {
		p = r
	}
	return p
}

func isInstalled() bool { return strings.EqualFold(selfExe(), installedExe()) }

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

func hidden(cmd *exec.Cmd) *exec.Cmd {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	return cmd
}

func powershell(script string, env ...string) ([]byte, error) {
	cmd := hidden(exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-STA", "-ExecutionPolicy", "Bypass", "-Command", script))
	cmd.Env = append(os.Environ(), env...)
	return cmd.Output()
}

func pickFolder(lang string) (string, error) {
	desc := "Elige la carpeta del PC que quieres sincronizar con DrivePanel"
	if lang == "en" {
		desc = "Choose the PC folder you want to sync with DrivePanel"
	}
	script := `Add-Type -AssemblyName System.Windows.Forms
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$f = New-Object System.Windows.Forms.Form
$f.TopMost = $true
$d = New-Object System.Windows.Forms.FolderBrowserDialog
$d.Description = $env:DP_DESC
$d.ShowNewFolderButton = $true
$d.RootFolder = [System.Environment+SpecialFolder]::MyComputer
$d.SelectedPath = [Environment]::GetFolderPath('MyDocuments')
if ($d.ShowDialog($f) -eq [System.Windows.Forms.DialogResult]::OK) { Write-Output $d.SelectedPath }`
	out, err := powershell(script, "DP_DESC="+desc)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(strings.TrimPrefix(string(out), "\ufeff")), nil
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

// ---- instalar / desinstalar ----

func shortcutPaths() []string {
	return []string{
		filepath.Join(os.Getenv("APPDATA"), `Microsoft\Windows\Start Menu\Programs`, "DrivePanel.lnk"),
		filepath.Join(os.Getenv("USERPROFILE"), "Desktop", "DrivePanel.lnk"),
	}
}

func makeShortcuts(exe string) {
	script := `$s = New-Object -ComObject WScript.Shell
foreach ($p in @($env:DP_L1, $env:DP_L2)) {
  $dir = Split-Path $p
  if (Test-Path $dir) { $l = $s.CreateShortcut($p); $l.TargetPath = $env:DP_EXE; $l.WorkingDirectory = Split-Path $env:DP_EXE; $l.Description = $env:DP_DESC; $l.IconLocation = $env:DP_ICO + ',0'; $l.Save() }
}`
	sp := shortcutPaths()
	desk := filepath.Join(os.Getenv("USERPROFILE"), "Desktop")
	// si el escritorio está en OneDrive, usar ese
	if p, err := windows.KnownFolderPath(windows.FOLDERID_Desktop, 0); err == nil {
		desk = p
	}
	sp[1] = filepath.Join(desk, "DrivePanel.lnk")
	powershell(script, "DP_L1="+sp[0], "DP_L2="+sp[1], "DP_EXE="+exe, "DP_ICO="+iconPath(), "DP_DESC=Sincronizar carpetas del PC con DrivePanel")
}

func registerUninstall(exe string) {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, uninKey, registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	k.SetStringValue("DisplayName", appName)
	k.SetStringValue("DisplayVersion", Version)
	k.SetStringValue("Publisher", "IA Online Apps")
	k.SetStringValue("DisplayIcon", iconPath())
	k.SetStringValue("InstallLocation", filepath.Dir(exe))
	k.SetStringValue("UninstallString", `"`+exe+`" --uninstall`)
	k.SetDWordValue("NoModify", 1)
	k.SetDWordValue("NoRepair", 1)
	if fi, err := os.Stat(exe); err == nil {
		k.SetDWordValue("EstimatedSize", uint32(fi.Size()/1024))
	}
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".new"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	out.Close()
	os.Remove(dst)
	return os.Rename(tmp, dst)
}

// installSelf copia el programa a %LOCALAPPDATA%\Programs\DrivePanel, crea los accesos
// directos y lo pone a arrancar con Windows. Devuelve true si ha lanzado la copia instalada.
func installSelf() bool {
	if isInstalled() {
		return false
	}
	os.MkdirAll(installDir(), 0o755)
	dst := installedExe()
	var err error
	for i := 0; i < 20; i++ { // la versión vieja puede tardar un poco en cerrarse
		if err = copyFile(selfExe(), dst); err == nil {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	if err != nil {
		return false
	}
	os.WriteFile(iconPath(), iconICO, 0o644)
	makeShortcuts(dst)
	registerUninstall(dst)
	k, _, kerr := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if kerr == nil {
		k.SetStringValue(runValue, `"`+dst+`" --background`)
		k.Close()
	}
	cmd := exec.Command(dst, "--installed")
	if cmd.Start() == nil {
		return true
	}
	return false
}

func uninstall(all bool) {
	if k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.SET_VALUE); err == nil {
		k.DeleteValue(runValue)
		k.Close()
	}
	registry.DeleteKey(registry.CURRENT_USER, uninKey)
	for _, p := range shortcutPaths() {
		os.Remove(p)
	}
	if p, err := windows.KnownFolderPath(windows.FOLDERID_Desktop, 0); err == nil {
		os.Remove(filepath.Join(p, "DrivePanel.lnk"))
	}
	if all {
		os.RemoveAll(dataDir())
	}
	// el .exe no se puede borrar a sí mismo mientras funciona: lo borra cmd un momento después
	exe := installedExe()
	hidden(exec.Command("cmd.exe", "/c", "ping 127.0.0.1 -n 3 > nul & del /f /q \""+exe+"\" \""+iconPath()+"\" & rmdir \""+installDir()+"\"")).Start()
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

	if strings.Contains(args, "--uninstall") {
		loadConfig()
		if !messageBox(L("¿Quitar DrivePanel para Windows de este PC?\n\nTus archivos no se tocan: ni los del PC ni los que ya están en DrivePanel.",
			"Remove DrivePanel for Windows from this PC?\n\nYour files are not touched: neither those on the PC nor those already in DrivePanel."), true) {
			return
		}
		askOtherToQuit()
		waitLock()
		uninstall(true)
		return
	}

	if !lockInstance() {
		// ya hay uno funcionando: si este es más nuevo, lo sustituye; si no, abre sus ajustes
		if !isInstalled() && otherVersion() != Version {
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

	if !isInstalled() {
		windows.CloseHandle(mutex)
		if installSelf() {
			return
		}
		lockInstance() // no se pudo instalar: funciona desde donde está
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
