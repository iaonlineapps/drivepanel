//go:build !windows

package main

// Solo para probar el motor fuera de Windows (en Linux): sin icono ni registro.

import (
	"encoding/base64"
	"fmt"
	"net"
	"os"
	"os/signal"
)

func protect(s string) (string, error) { return base64.StdEncoding.EncodeToString([]byte(s)), nil }
func unprotect(s string) (string, error) {
	b, err := base64.StdEncoding.DecodeString(s)
	return string(b), err
}
func systemLang() string { return "es" }
func pickFolder(lang string) (string, error) {
	return os.Getenv("DP_TEST_PICK"), nil
}
func openURL(u string)   { fmt.Println("abrir:", u) }
func openPath(p string)  { fmt.Println("abrir carpeta:", p) }
func getAutostart() bool { return false }
func setAutostart(bool)  {}
func isInstalled() bool  { return true }
func uninstall(all bool) { quit() }
func updateTray()        {}
func deviceKind() string { return "desktop" }
func quit()              { os.Exit(0) }

func main() {
	if v := os.Getenv("DP_TEST_NET"); v != "" { // p. ej. 127.0.0.1: simula la red de casa
		testNets = append(testNets, net.ParseIP(v).To4())
	}
	loadConfig()
	if err := startUI(); err != nil {
		panic(err)
	}
	fmt.Println("ajustes en", uiURL(""), "token", uiToken)
	go runSync()
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	<-c
}
