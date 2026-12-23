package main

import (
	"errors"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestAsusModels(t *testing.T) {
	for _, model := range []string{"RT-AX88U", "TUF-AX5400", "RT-AX88U_PRO"} {
		a := simulated()
		a.call("nvram", "set", "productid="+model)
		d, e := a.snapshot()
		if model == "RT-AX88U_PRO" {
			if e == nil {
				t.Error("wrong model accepted")
			}
			continue
		}
		if e != nil || d.Model != model || len(d.Radios) != 2 || len(d.Networks) != 3 || d.Networks[0].Clients[0].Name != "HomePod-mini" || d.Radios[1].Width != 80 {
			t.Fatal(model, e)
		}
		if model == "TUF-AX5400" && d.Radios[0].NSS != 2 {
			t.Error("wrong chain count")
		}
	}
	for raw, want := range map[string][2]int{"36/80 (0xe02a)": {36, 80}, "6u": {6, 40}, "5g100/160": {100, 160}, "bad": {0, 0}} {
		ch, bw := channel(raw)
		if [2]int{ch, bw} != want {
			t.Error(raw)
		}
	}
	if rate(4, 1, 1) != 0 || rate(0, 125000, 1) != 1 {
		t.Error("counter reset")
	}
}
func TestProfileRoundTrip(t *testing.T) {
	p := Profiles{simulated(), t.TempDir()}
	guest := Profile{"guest", "Guest & Friends", "test=wifi!", 4}
	if e := p.apply(guest, false); e != nil {
		t.Fatal(e)
	}
	for _, k := range []string{"wl0.2", "wl1.2"} {
		if p.A.get(k+"_lanaccess") != "off" || p.A.get(k+"_expire_tmp") != "14400" || p.A.get(k+"_ssid") != guest.SSID {
			t.Fatal(k)
		}
	}
	if p.A.get("wl0_ssid") != "Home" || p.A.get("wl0.1_ssid") != "Studio" {
		t.Fatal("other network touched")
	}
	p.A.call("nvram", "set", "wl0.2_expire_tmp=900")
	p.A.call("nvram", "set", "wl0.2_bss_enabled=0")
	if e := p.apply(guest, true); e != nil {
		t.Fatal(e)
	}
	if p.A.get("wl1.2_bss_enabled") != "0" || p.A.get("wl0.2_ssid") != "" {
		t.Fatal("incomplete restore")
	}
	if e := p.apply(Profile{"iot", "Thermo", "long-password", 0}, false); e != nil {
		t.Fatal(e)
	}
	if p.A.get("wl0.3_ssid") != "Thermo" || p.A.get("wl1.3_ssid") != "" {
		t.Fatal("wrong bands")
	}
	p.A.call("nvram", "set", "wl0.3_ssid=Other")
	if e := p.apply(Profile{Kind: "iot"}, true); e == nil {
		t.Error("manual change overwritten")
	}
}
func TestNoWrite(t *testing.T) {
	p := Profiles{simulated(), t.TempDir()}
	a := &Agent{profiles: p}
	in := Profile{"iot", "Unique", "longpassword", 0}
	if a.action(Action{Action: "apply", Profile: in}) == nil {
		t.Error("read-only")
	}
	for _, invalid := range []Profile{{Kind: "wl0"}, {"guest", "bad\nname", "longpassword", 2}, {"guest", "ok", "abc", 10}, {"iot", "Home", "longpassword", 0}, {"guest", "Studio", "longpassword", 0}, {"guest", "ok", "longpassword", -1}} {
		if p.apply(invalid, false) == nil {
			t.Error("invalid profile")
		}
	}
	for _, key := range []string{"sw_mode=3", "buildno=102", "wl0_nband=0", "wl0.3_bss_enabled=1", "wl0.3_lanaccess=", "productid=RT-AX88U_PRO"} {
		p.A = simulated()
		p.A.call("nvram", "set", key)
		if p.apply(in, false) == nil {
			t.Error(key)
		}
	}
}
func TestRollbackAndPowerLoss(t *testing.T) {
	p := Profiles{simulated(), t.TempDir()}
	run := p.A.call
	fail := true
	p.A.call = func(cmd string, args ...string) (string, error) {
		if fail && cmd == "service" {
			fail = false
			return "", errors.New("mock restart failure")
		}
		return run(cmd, args...)
	}
	if p.apply(Profile{"iot", "HomeIoT", "keep-secret", 0}, false) == nil {
		t.Fatal("failure ignored")
	}
	if p.A.get("wl0.3_bss_enabled") != "0" || p.A.get("wl0.3_wpa_psk") != "" {
		t.Fatal("incomplete rollback")
	}
	orig, _ := (Profile{"iot", "Old", "previous", 0}).plan()
	j := Journal{p.A.model(), "iot", orig, nil}
	if e := save(p.path("rollback"), j); e != nil {
		t.Fatal(e)
	}
	if e := p.recover(); e != nil || p.A.get("wl0.3_ssid") != "Old" {
		t.Fatal("failed to resume restore", e)
	}
	if _, e := os.Stat(p.path("rollback")); !os.IsNotExist(e) {
		t.Fatal("journal not cleared")
	}
	orig["wl0_ssid"] = "never"
	if e := save(p.path("rollback"), j); e != nil {
		t.Fatal(e)
	}
	if p.recover() == nil || p.A.get("wl0_ssid") != "Home" {
		t.Fatal("unauthorized key in journal")
	}
}
func TestAPI(t *testing.T) {
	a := &Agent{profiles: Profiles{simulated(), t.TempDir()}}
	if e := a.start(); e != nil {
		t.Fatal(e)
	}
	a.sample()
	a.publish()
	host := "127.0.0.1:8787"
	h := a.handler(host, "testtoken")
	for _, row := range []struct {
		method, path, host, origin, key string
		want                            int
	}{
		{"GET", "/api/status", host, "", "", 401},
		{"GET", "/api/status", host, "", "testtoken", 200},
		{"GET", "/api/status", "other.test", "", "testtoken", 403},
		{"POST", "/api/action", host, "https://other.test", "testtoken", 403},
		{"POST", "/api/action", host, "", "testtoken", 403},
		{"POST", "/api/action", host, "http://" + host, "testtoken", 400},
		{"GET", "/device.json", host, "", "testtoken", 404},
	} {
		r := httptest.NewRequest(row.method, "http://"+row.host+row.path, strings.NewReader(`{"extra":true}`))
		r.Header.Set("X-Merlin-Link", "1")
		r.Header.Set("Authorization", "Bearer "+row.key)
		r.Header.Set("Origin", row.origin)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != row.want {
			t.Error(row, w.Code)
		}
	}
}

func TestEmbeddedPanel(t *testing.T) {
	host := "127.0.0.1:8787"
	h := new(Agent).handler(host, "testtoken")
	for path, want := range map[string]string{
		"/i18n.js":        "text/javascript; charset=utf-8",
		"/tuf-ax5400.svg": "image/svg+xml",
		"/rt-ax88u.svg":   "image/svg+xml",
	} {
		r := httptest.NewRequest("GET", "http://"+host+path, nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 || w.Header().Get("Content-Type") != want || w.Body.Len() == 0 {
			t.Errorf("%s unexpected asset response %d", path, w.Code)
		}
	}
}

func TestModelDetectionForPanel(t *testing.T) {
	for name, want := range map[string]string{"RT-AX88U": "RT-AX88U", "TUF Gaming AX5400": "TUF-AX5400", "TUF-AX5400": "TUF-AX5400"} {
		d, e := simulatedModel(name).snapshot()
		if e != nil || d.Model != want {
			t.Errorf("model %q: got %q (%v)", name, d.Model, e)
		}
	}
}
