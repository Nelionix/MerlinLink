package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

const sampleKey = "0102030405060708090a0b0c0d0e0f10"
const sampleID = "0123456789ab0123456789ab"
const sampleConfig = `wireless.1.id=0123456789ab0123456789ab
wireless.1.ssid=Home
wireless.1.mode=master
wireless.1.status=enabled
wireless.1.parent=wifi0
wireless.1.is_guest=false
wireless.1.hide_ssid=false
wireless.1.schedule_enabled=disabled
wireless.1.usage=user
aaa.1.id=0123456789ab0123456789ab
aaa.1.ssid=Home
aaa.1.status=enabled
aaa.1.wpa=2
aaa.1.wpa.psk=not=a real PSK
aaa.1.wpa.key.1.mgmt=WPA-PSK
aaa.1.wpa.1.pairwise=CCMP
aaa.1.br.devname=br0
aaa.1.pmf.mode=0
`

func TestFrames(t *testing.T) {
	for _, gcm := range []bool{false, true} {
		id := fresh().MAC
		f, e := encodeFrame(id, sampleKey, gcm, J{"sample": true})
		if e != nil {
			t.Fatal(e)
		}
		raw, e := decodeFrame(f, id, sampleKey, gcm)
		if e != nil || !json.Valid(raw) {
			t.Fatal(e)
		}
		if _, e = decodeFrame(f[:len(f)-1], id, sampleKey, gcm); e == nil {
			t.Fatal("truncated packet")
		}
		if _, e = decodeFrame(f, fresh().MAC, sampleKey, gcm); e == nil {
			t.Fatal("different MAC")
		}
		if !gcm {
			if _, e = decodeFrame(f, id, sampleKey, true); e == nil {
				t.Fatal("downgrade")
			}
		} else {
			f[len(f)-1] ^= 1
			if _, e = decodeFrame(f, id, sampleKey, true); e == nil {
				t.Fatal("modified packet")
			}
		}
		large, e := encodeFrame(id, sampleKey, gcm, strings.Repeat("x", maxBody+1))
		if e != nil {
			t.Fatal(e)
		}
		if _, e = decodeFrame(large, id, sampleKey, gcm); e == nil {
			t.Fatal("oversized message")
		}
	}
}

func TestControllerOrigin(t *testing.T) {
	for _, s := range []string{"http://192.168.1.9:8080/inform", "http://10.12.0.4:80/inform", "http://127.0.0.1:8080/inform"} {
		if controllerURL(s) != nil {
			t.Error(s)
		}
	}
	for _, s := range []string{"http://host:8080/inform", "http://192.168.1.1:80/inform?x", "http://10.0.0.2:8080/other", "https://10.1.2.3:8080/inform", "http://user@192.168.1.1:8080/inform", "http://8.8.8.8:8080/inform", "http://169.254.169.254:80/inform", "http://10.0.0.2:0/inform"} {
		if controllerURL(s) == nil {
			t.Error(s)
		}
	}
}
func TestAdoptReprovisionAndRestart(t *testing.T) {
	a := &Agent{profiles: Profiles{simulated(), t.TempDir()}}
	if e := a.start(); e != nil {
		t.Fatal(e)
	}
	mac := a.session.MAC
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		i := calls.Add(1)
		if r.URL.Path != "/inform" || r.Method != "POST" || r.Header.Get("Content-Type") != "application/x-binary" {
			t.Error("wrong request")
		}
		raw, _ := io.ReadAll(r.Body)
		key := bootstrap
		if i > 2 {
			key = sampleKey
		}
		msg, e := decodeFrame(raw, mac, key, i > 2)
		if e != nil {
			t.Error(e)
			return
		}
		var data J
		if e = json.Unmarshal(msg, &data); e != nil {
			t.Error(e)
			return
		}
		if data["default"] != (i <= 2) || data["model"] != "UAP6MP" {
			t.Error("wrong identity")
		}
		reply := Reply{Type: "noop"}
		switch i {
		case 1:
			w.WriteHeader(404)
			return
		case 2:
			reply = Reply{Type: "setparam", Mgmt: "authkey=" + sampleKey + "\nuse_aes_gcm=true"}
		case 3, 5:
			if data["cfgversion"] != "0" {
				t.Error("expected config resync")
			}
			reply = Reply{Type: "setparam", Mgmt: "authkey=" + bootstrap, System: sampleConfig, Version: "rev-1"}
		case 4:
			if data["cfgversion"] != "rev-1" || !bytes.Contains(msg, []byte(sampleID)) {
				t.Error("missing WLAN id or config")
			}
			reply = Reply{Type: "cmd", Cmd: "set-locate"}
		case 6:
			reply = Reply{Type: "cmd", Cmd: "setdefault"}
		}
		frame, e := encodeFrame(mac, key, i > 2, reply)
		if e != nil {
			t.Error(e)
			return
		}
		w.Write(frame)
	}))
	defer srv.Close()
	if e := a.action(Action{Action: "connect", URL: srv.URL + "/inform"}); e != nil {
		t.Fatal(e)
	}
	for i := 1; i <= 6; i++ {
		if i == 5 {
			a = &Agent{profiles: a.profiles}
			if e := a.start(); e != nil || a.session.MAC != mac || !a.session.GCM {
				t.Fatal("lost pairing", e)
			}
		}
		a.sample()
		if e := a.inform(context.Background()); e != nil {
			t.Fatal(e)
		}
		if i == 4 {
			if !a.locating || a.phase != "connected" || len(a.nets) != 1 || !a.nets[0].Import || a.nets[0].password != "not=a real PSK" {
				t.Fatal("incomplete provisioning")
			}
			a.publish()
			pub := string(a.public.Load().([]byte))
			if strings.Contains(pub, "not=a real") || strings.Contains(pub, sampleKey) {
				t.Fatal("status disclosed a secret")
			}
			info, err := os.Stat(filepath.Join(a.profiles.Dir, "device.json"))
			if err != nil || info.Mode().Perm() != 0600 {
				t.Fatal("state permissions", err)
			}
			if e := a.action(Action{Action: "connect", URL: srv.URL + "/inform"}); e == nil {
				t.Fatal("binding must be explicit")
			}
		}
	}
	if a.session.paired() || a.session.URL != "" || a.nets != nil {
		t.Fatal("reset failed")
	}
}

func TestWLANImportLimits(t *testing.T) {
	for _, extra := range []string{"aaa.1.wpa.key.1.mgmt=SAE", "aaa.1.wpa=1", "aaa.1.br.devname=br23", "wireless.1.hide_ssid=true", "wireless.1.is_guest=true", "wireless.1.schedule_enabled=enabled", "aaa.1.pmf.mode=2", "aaa.1.wpa.key.2.mgmt=SAE"} {
		w := parseWLAN(sampleConfig + extra)
		if len(w) != 1 || w[0].Import || w[0].password != "" {
			t.Error(extra)
		}
	}
	p := parseWLAN(sampleConfig)[0]
	if _, err := p.importProfile(Profile{Kind: "guest", SSID: "Home"}); err == nil {
		t.Error("guest needs both bands")
	}
	if _, err := p.importProfile(Profile{Kind: "iot", SSID: "Home"}); err != nil {
		t.Error(err)
	}
}
func TestCommandPolicy(t *testing.T) {
	s := fresh()
	p, e := s.receive(Reply{Type: "cmd", Cmd: "set-adopt", Key: sampleKey})
	if e != nil || !p.paired() {
		t.Fatal(e)
	}
	for _, cmd := range []string{"upgrade", "reboot", "shell", "unknown"} {
		next, e := p.receive(Reply{Type: "cmd", Cmd: cmd, Key: bootstrap})
		if e != nil || next != p {
			t.Error(cmd)
		}
	}
}
