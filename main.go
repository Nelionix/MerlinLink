package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

//go:embed ui/*
var assets embed.FS

func (a *Agent) handler(addr, token string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'; object-src 'none'; style-src 'self' 'unsafe-inline'")
		h.Set("Cache-Control", "no-store")
		if r.Host != addr || r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+addr || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			http.Error(w, "forbidden", 403)
			return
		}
		switch r.URL.Path {
		case "/", "/style.css", "/app.js", "/i18n.js", "/rt-ax88u.png", "/tuf-ax5400.png", "/logo.svg":
			if r.Method != "GET" {
				w.WriteHeader(405)
				return
			}
			path := r.URL.Path
			if path == "/" {
				path = "/index.html"
			}
			b, e := assets.ReadFile("ui" + path)
			if e != nil {
				http.NotFound(w, r)
				return
			}
			h.Set("Content-Type", map[string]string{".js": "text/javascript; charset=utf-8", ".css": "text/css; charset=utf-8", ".html": "text/html; charset=utf-8", ".svg": "image/svg+xml", ".png": "image/png"}[filepath.Ext(path)])
			w.Write(b)
			return
		case "/api/status", "/api/action":
		default:
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("X-Merlin-Link") != "1" || (token != "" && subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+token)) != 1) {
			http.Error(w, "authorization required", 401)
			return
		}
		h.Set("Content-Type", "application/json")
		if r.URL.Path == "/api/status" && r.Method == "GET" {
			b, ok := a.public.Load().([]byte)
			if !ok {
				w.WriteHeader(503)
				io.WriteString(w, "{}")
				return
			}
			w.Write(b)
			return
		}
		if r.URL.Path != "/api/action" || r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Origin") != "http://"+addr {
			w.WriteHeader(403)
			return
		}
		var in Action
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048))
		dec.DisallowUnknownFields()
		if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF {
			w.WriteHeader(400)
			io.WriteString(w, `{"error":"Проверьте параметры запроса"}`)
			return
		}
		req := Request{in, make(chan error, 1)}
		select {
		case a.requests <- req:
		case <-time.After(12 * time.Second):
			w.WriteHeader(503)
			io.WriteString(w, `{"error":"Агент занят"}`)
			return
		case <-r.Context().Done():
			return
		}
		select {
		case err := <-req.ready:
			if err != nil {
				w.WriteHeader(409)
				json.NewEncoder(w).Encode(J{"error": err.Error()})
				return
			}
			io.WriteString(w, `{"ok":true}`)
		case <-r.Context().Done():
			return
		}
	})
}

func adminToken(dir string) (string, error) {
	path := filepath.Join(dir, "ui.key")
	info, e := os.Lstat(path)
	if os.IsNotExist(e) {
		raw := make([]byte, 16)
		if _, e = rand.Read(raw); e != nil {
			return "", e
		}
		key := hex.EncodeToString(raw)
		return key, os.WriteFile(path, []byte(key+"\n"), 0600)
	}
	if e != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
		return "", errors.New("проверьте права ui.key")
	}
	b, e := os.ReadFile(path)
	if e != nil {
		return "", e
	}
	t := strings.TrimSpace(string(b))
	if len(t) != 32 {
		return "", errors.New("повреждён ui.key")
	}
	return t, nil
}

func execute() error {
	demo := flag.Bool("demo", false, "offline simulation with temporary state")
	demoModel := flag.String("demo-model", "RT-AX88U", "router shown in -demo (RT-AX88U or TUF-AX5400)")
	dir := flag.String("dir", "/jffs/addons/merlin-link/state", "private directory")
	write := flag.Bool("write", false, "allow local guest Wi-Fi profile changes")
	check := flag.Bool("check", false, "check model and radio mapping, then exit")
	restore := flag.String("restore", "", "restore guest or iot slot with daemon stopped")
	port := flag.Int("port", 8787, "local WebUI port")
	flag.Parse()
	a := Agent{profiles: Profiles{realRouter(), *dir}, demo: *demo, write: *write}
	if *demo {
		if *demoModel != "RT-AX88U" && *demoModel != "TUF-AX5400" {
			return errors.New("unknown demo model")
		}
		tmp, e := os.MkdirTemp("", "merlin-demo-")
		if e != nil {
			return e
		}
		defer os.RemoveAll(tmp)
		a.profiles = Profiles{simulatedModel(*demoModel), tmp}
		a.write = true
	}
	if *check {
		d, e := a.profiles.A.snapshot()
		if e != nil {
			return e
		}
		fmt.Printf("%s · %s · %d radios · %d BSS\n", d.Model, d.Firmware, len(d.Radios), len(d.Networks))
		for _, msg := range d.Warnings {
			fmt.Println(msg)
		}
		if len(d.Radios) != 2 {
			return errors.New("не найдены оба радиомодуля")
		}
		if *write {
			return a.profiles.compatible()
		}
		return nil
	}
	if e := os.MkdirAll(a.profiles.Dir, 0700); e != nil {
		return e
	}
	stat, e := os.Lstat(a.profiles.Dir)
	if e != nil || !stat.IsDir() || stat.Mode().Perm()&0077 != 0 {
		return errors.New("нужен каталог состояния с правами 0700")
	}
	lock, e := os.Open(a.profiles.Dir)
	if e != nil {
		return e
	}
	defer lock.Close()
	if e = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		return errors.New("каталог состояния уже используется")
	}
	if *restore != "" {
		if !*write || !allowedKind(*restore) {
			return errors.New("используйте -write -restore guest или -write -restore iot")
		}
		if e = a.profiles.recover(); e != nil {
			return e
		}
		return a.profiles.apply(Profile{Kind: *restore}, true)
	}
	token := ""
	if !*demo {
		token, e = adminToken(*dir)
		if e != nil {
			return e
		}
	}
	if e = a.start(); e != nil {
		return e
	}
	addr := fmt.Sprintf("127.0.0.1:%d", *port)
	server := &http.Server{Addr: addr, Handler: a.handler(addr, token), ReadTimeout: 6 * time.Second, WriteTimeout: 150 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	done := make(chan struct{})
	go func() { defer close(done); a.loop(ctx) }()
	go func() { <-ctx.Done(); server.Close() }()
	log.Print("Merlin Link · http://" + addr)
	e = server.ListenAndServe()
	stop()
	<-done
	if e != http.ErrServerClosed {
		return e
	}
	return nil
}
func main() {
	if e := execute(); e != nil {
		log.Fatal(e)
	}
}
