package main

// Cliente WebDAV mínimo para hablar con /dav/ de DrivePanel.

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

var (
	errAuth  = errors.New("auth")
	errQuota = errors.New("quota")
)

type HTTPError struct{ Code int }

func (e HTTPError) Error() string { return fmt.Sprintf("HTTP %d", e.Code) }

type Dav struct {
	server, user, pass string
	lan                string // si no está vacío, se sube directo por la red de casa (lan.go)
	hc                 *http.Client
}

func (d *Dav) base() string {
	if d.lan != "" {
		return d.lan
	}
	return d.server
}

func newDav(server, user, pass string) *Dav {
	return &Dav{server: normServer(server), user: user, pass: pass,
		hc: &http.Client{Timeout: 0, Transport: &http.Transport{
			Proxy:                 http.ProxyFromEnvironment,
			ResponseHeaderTimeout: 10 * time.Minute,
			IdleConnTimeout:       90 * time.Second,
			MaxIdleConnsPerHost:   4,
		}}}
}

func escPath(rel string) string {
	parts := strings.Split(strings.Trim(rel, "/"), "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return strings.Join(parts, "/")
}

func (d *Dav) url(rel string, dir bool) string {
	u := d.base() + "/dav/" + escPath(rel)
	if dir && rel != "" && !strings.HasSuffix(u, "/") {
		u += "/"
	}
	return u
}

func (d *Dav) do(method, rel string, dir bool, body io.Reader, size int64, hdr map[string]string) (*http.Response, error) {
	return d.doCtx(context.Background(), method, rel, dir, body, size, hdr)
}

func (d *Dav) doCtx(ctx context.Context, method, rel string, dir bool, body io.Reader, size int64, hdr map[string]string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, d.url(rel, dir), body)
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(d.user, d.pass)
	req.Header.Set("User-Agent", "DrivePanel-Windows/"+Version)
	if body != nil {
		req.ContentLength = size
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := d.hc.Do(req)
	if err != nil {
		return nil, err
	}
	switch resp.StatusCode {
	case 401, 403:
		resp.Body.Close()
		if resp.StatusCode == 401 {
			return nil, errAuth
		}
		return nil, HTTPError{403}
	case 507:
		resp.Body.Close()
		return nil, errQuota
	}
	return resp, nil
}

type Entry struct {
	Rel   string
	Dir   bool
	Size  int64
	MTime time.Time
}

type msResp struct {
	Responses []struct {
		Href  string `xml:"href"`
		Props []struct {
			Status string `xml:"status"`
			Prop   struct {
				ResType struct {
					Coll *struct{} `xml:"collection"`
				} `xml:"resourcetype"`
				Length string `xml:"getcontentlength"`
				Mod    string `xml:"getlastmodified"`
			} `xml:"prop"`
		} `xml:"propstat"`
	} `xml:"response"`
}

const propfindBody = `<?xml version="1.0" encoding="utf-8"?><d:propfind xmlns:d="DAV:"><d:prop><d:resourcetype/><d:getcontentlength/><d:getlastmodified/></d:prop></d:propfind>`

// List devuelve lo que hay dentro de la carpeta rel (sin la propia carpeta).
// Si la carpeta no existe devuelve (nil, nil).
func (d *Dav) List(rel string) ([]Entry, error) {
	resp, err := d.do("PROPFIND", rel, true, strings.NewReader(propfindBody), int64(len(propfindBody)),
		map[string]string{"Depth": "1", "Content-Type": "application/xml; charset=utf-8"})
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 404 {
		return nil, nil
	}
	if resp.StatusCode != 207 {
		return nil, HTTPError{resp.StatusCode}
	}
	var ms msResp
	if err := xml.NewDecoder(resp.Body).Decode(&ms); err != nil {
		return nil, err
	}
	self := strings.Trim(rel, "/")
	var out []Entry
	for _, r := range ms.Responses {
		h := r.Href
		if u, err := url.Parse(h); err == nil {
			h = u.Path
		} else if p, err := url.PathUnescape(h); err == nil {
			h = p
		}
		i := strings.Index(h, "/dav/")
		if i < 0 {
			if strings.HasSuffix(h, "/dav") {
				h = ""
			} else {
				continue
			}
		} else {
			h = h[i+5:]
		}
		h = strings.Trim(h, "/")
		if h == self {
			continue
		}
		e := Entry{Rel: h}
		for _, ps := range r.Props {
			if ps.Status != "" && !strings.Contains(ps.Status, " 200") {
				continue
			}
			if ps.Prop.ResType.Coll != nil {
				e.Dir = true
			}
			if ps.Prop.Length != "" {
				e.Size, _ = strconv.ParseInt(ps.Prop.Length, 10, 64)
			}
			if ps.Prop.Mod != "" {
				e.MTime, _ = http.ParseTime(ps.Prop.Mod)
			}
		}
		out = append(out, e)
	}
	return out, nil
}

// Walk lista recursivamente la carpeta rel: rutas relativas a rel.
func (d *Dav) Walk(rel string, files map[string]int64, dirs map[string]bool) error {
	base := strings.Trim(rel, "/")
	var walk func(r string) error
	walk = func(r string) error {
		ents, err := d.List(r)
		if err != nil {
			return err
		}
		for _, e := range ents {
			sub := strings.TrimPrefix(strings.TrimPrefix(e.Rel, base), "/")
			if e.Dir {
				dirs[sub] = true
				if err := walk(e.Rel); err != nil {
					return err
				}
			} else {
				files[sub] = e.Size
			}
		}
		return nil
	}
	return walk(base)
}

// Check prueba la conexión y el usuario.
func (d *Dav) Check() error {
	resp, err := d.do("PROPFIND", "", true, strings.NewReader(propfindBody), int64(len(propfindBody)),
		map[string]string{"Depth": "0", "Content-Type": "application/xml; charset=utf-8"})
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode != 207 {
		return HTTPError{resp.StatusCode}
	}
	return nil
}

// Mkdir crea la carpeta (y las de encima si faltan). Si ya existe no pasa nada.
func (d *Dav) Mkdir(rel string) error {
	rel = strings.Trim(rel, "/")
	if rel == "" {
		return nil
	}
	resp, err := d.do("MKCOL", rel, true, nil, 0, nil)
	if err != nil {
		return err
	}
	resp.Body.Close()
	switch resp.StatusCode {
	case 201, 405: // creada, o ya existía
		return nil
	case 409: // falta la de arriba
		if i := strings.LastIndex(rel, "/"); i > 0 {
			if err := d.Mkdir(rel[:i]); err != nil {
				return err
			}
			return d.Mkdir(rel)
		}
	}
	return HTTPError{resp.StatusCode}
}

func (d *Dav) Put(ctx context.Context, rel string, body io.Reader, size int64) error {
	resp, err := d.doCtx(ctx, "PUT", rel, false, body, size, map[string]string{"Content-Type": "application/octet-stream"})
	if err != nil {
		return err
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return HTTPError{resp.StatusCode}
	}
	return nil
}

func (d *Dav) Delete(rel string, dir bool) error {
	resp, err := d.do("DELETE", rel, dir, nil, 0, nil)
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode/100 == 2 || resp.StatusCode == 404 {
		return nil
	}
	return HTTPError{resp.StatusCode}
}

// Report avisa a DrivePanel de qué carpetas sincroniza este PC (sale en la web).
func (d *Dav) Report(body []byte) error {
	req, err := http.NewRequest("POST", d.base()+"/api/sync/report", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.SetBasicAuth(d.user, d.pass)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "DrivePanel-Windows/"+Version)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	resp, err := d.hc.Do(req.WithContext(ctx))
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}
