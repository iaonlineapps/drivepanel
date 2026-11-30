package main

// Subida rápida por la red de casa.
// Si el PC está en la misma red que el servidor de DrivePanel (por ejemplo una Raspberry Pi),
// es mucho más rápido subir directo que dar la vuelta por internet (Pangolin, Cloudflare...).
// Nadie tiene que escribir ninguna IP: se pregunta al servidor por internet quién es
// (/api/sync/id) y se busca en la red de casa quién contesta lo mismo.
// Si la red de casa deja de responder (te llevas el portátil), se vuelve solo a internet.

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var (
	lanURL    atomic.Value // string: "http://192.168.1.50:8090" o ""
	lanTried  atomic.Int64 // unix nano de la última búsqueda
	lanServer atomic.Value // string: para qué dirección pública se buscó
	lanPorts  = []int{8090, 80, 8080}
	testNets  []net.IP // solo para probar fuera de Windows (platform_other.go)
)

func currentLAN() string { v, _ := lanURL.Load().(string); return v }

type idReply struct {
	ID  string `json:"id"`
	App string `json:"app"`
}

func getID(ctx context.Context, hc *http.Client, base string) string {
	req, err := http.NewRequestWithContext(ctx, "GET", base+"/api/sync/id", nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", "DrivePanel-Windows/"+Version)
	resp, err := hc.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return ""
	}
	var r idReply
	if json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&r) != nil || r.App != "drivepanel" || len(r.ID) < 16 {
		return ""
	}
	return r.ID
}

// privateNets: las redes de casa del PC (solo direcciones privadas IPv4, como 192.168.x.x).
func privateNets() []net.IP {
	out := append([]net.IP{}, testNets...)
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			n, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip := n.IP.To4()
			if ip == nil || !ip.IsPrivate() {
				continue
			}
			out = append(out, ip)
		}
	}
	if len(out) > 4 {
		out = out[:4]
	}
	return out
}

// findLAN busca el servidor en la red de casa. Tarda uno o dos segundos.
func findLAN(server string) string {
	u, err := url.Parse(server)
	if err != nil {
		return ""
	}
	if ip := net.ParseIP(u.Hostname()); ip != nil && (ip.IsPrivate() || ip.IsLoopback()) {
		return "" // ya se entra por la red de casa
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	want := getID(ctx, &http.Client{Timeout: 15 * time.Second}, server)
	if want == "" {
		return "" // servidor antiguo o sin conexión
	}
	quick := &http.Client{Timeout: 700 * time.Millisecond, Transport: &http.Transport{Proxy: nil,
		DialContext: (&net.Dialer{Timeout: 400 * time.Millisecond}).DialContext, DisableKeepAlives: true}}
	// primero la que funcionó la última vez
	if last := getConfig().LanURL; last != "" && getID(ctx, quick, last) == want {
		return last
	}
	type cand struct{ base string }
	jobs := make(chan string, 64)
	found := make(chan string, 1)
	var wg sync.WaitGroup
	for w := 0; w < 96; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for base := range jobs {
				if ctx.Err() != nil {
					continue
				}
				if getID(ctx, quick, base) == want {
					select {
					case found <- base:
					default:
					}
					cancel()
				}
			}
		}()
	}
	go func() {
		defer close(jobs)
		seen := map[string]bool{}
		for _, port := range lanPorts {
			for _, ip := range privateNets() {
				for h := 1; h < 255; h++ {
					host := net.IPv4(ip[0], ip[1], ip[2], byte(h)).String()
					base := "http://" + host + ":" + strconv.Itoa(port)
					if port == 80 {
						base = "http://" + host
					}
					if seen[base] {
						continue
					}
					seen[base] = true
					select {
					case jobs <- base:
					case <-ctx.Done():
						return
					}
				}
			}
		}
	}()
	wg.Wait()
	select {
	case b := <-found:
		return b
	default:
		return ""
	}
}

// checkLAN decide por dónde subir en esta vuelta. Busca la red de casa al arrancar, cuando
// cambia la dirección y, si no se encontró, cada 10 minutos (por si vuelves a casa).
func checkLAN(server string) string {
	prev, _ := lanServer.Load().(string)
	cur := currentLAN()
	if prev == server && (cur != "" || time.Since(time.Unix(0, lanTried.Load())) < 10*time.Minute) {
		return cur
	}
	lanServer.Store(server)
	lanTried.Store(time.Now().UnixNano())
	found := findLAN(server)
	lanURL.Store(found)
	if found != "" && getConfig().LanURL != found {
		updateConfig(func(c *Config) { c.LanURL = found })
	}
	return found
}

// lanFailed: la red de casa no responde. Se sube por internet y se vuelve a buscar en 2 minutos.
func lanFailed() {
	if currentLAN() == "" {
		return
	}
	lanURL.Store("")
	lanTried.Store(time.Now().Add(-8 * time.Minute).UnixNano())
}

func lanLabel() string {
	l := currentLAN()
	if l == "" {
		return ""
	}
	return strings.TrimPrefix(l, "http://")
}
