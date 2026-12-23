package main

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
)

type J = map[string]any

type Pairing struct {
	URL, MAC, Key, Version string
	GCM                    bool
}

func (s Pairing) paired() bool { return s.Key != bootstrap }
func fresh() Pairing {
	h := make(net.HardwareAddr, 6)
	rand.Read(h)
	h[0] = h[0]&0xfc | 2
	return Pairing{MAC: h.String(), Key: bootstrap, Version: "0"}
}

func load(path string, dst any) error {
	info, e := os.Lstat(path)
	if e != nil {
		return e
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
		return errors.New("требуется обычный файл с правами 0600")
	}
	data, e := os.ReadFile(path)
	if e != nil {
		return e
	}
	if json.Unmarshal(data, dst) != nil {
		return errors.New("повреждён файл " + filepath.Base(path))
	}
	return nil
}
func save(path string, v any) error {
	data, e := json.Marshal(v)
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(path), ".saving-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(data); e == nil {
		e = f.Sync()
	}
	closeErr := f.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	if e = os.Rename(f.Name(), path); e != nil {
		return e
	}
	d, e := os.Open(filepath.Dir(path))
	if e != nil {
		return e
	}
	defer d.Close()
	e = d.Sync()
	if errors.Is(e, syscall.EINVAL) {
		return nil
	} // Some flash filesystems do not support directory fsync.
	return e
}

type Reply struct {
	Type    string `json:"_type"`
	Cmd     string `json:"cmd"`
	Key     string `json:"key"`
	Mgmt    string `json:"mgmt_cfg"`
	System  string `json:"system_cfg"`
	Version string `json:"cfgversion"`
}

func properties(raw string) map[string]string {
	props := make(map[string]string)
	for _, line := range strings.Split(raw, "\n") {
		k, v, ok := strings.Cut(strings.TrimSuffix(line, "\r"), "=")
		if ok && k != "" && len(k) < 160 && len(v) <= 4096 {
			props[k] = v
		}
	}
	return props
}

var versionRE = regexp.MustCompile(`^[a-zA-Z0-9._:-]{1,96}$`)

func (s Pairing) receive(r Reply) (Pairing, error) {
	if r.Type == "setdefault" || r.Type == "cmd" && r.Cmd == "setdefault" {
		if s.paired() && s.GCM {
			return Pairing{MAC: s.MAC, Key: bootstrap, Version: "0"}, nil
		}
		return s, nil
	}
	if r.Type != "setparam" && r.Type != "setstate" && !(r.Type == "cmd" && r.Cmd == "set-adopt") {
		return s, nil
	}
	m := properties(r.Mgmt)
	key := ""
	if r.Type == "cmd" {
		key = r.Key
	} else if !s.paired() {
		key = m["authkey"]
	}
	if key != "" {
		if _, e := blockFor(key); e != nil || strings.EqualFold(key, bootstrap) {
			return s, malformed
		}
		s.Key = strings.ToLower(key)
	}
	if s.paired() {
		s.GCM = s.GCM || m["use_aes_gcm"] == "true" || m["use_aes_gcm"] == "enabled"
		version := r.Version
		if version == "" {
			version = m["cfgversion"]
		}
		if versionRE.MatchString(version) {
			s.Version = version
		}
	}
	return s, nil
}

type Station struct {
	MAC, Name, IP, SSID, Band string
	RSSI                      int
}
type Radio struct {
	Name, Band          string
	Channel, Width, NSS int
	Up                  bool
}
type VAP struct {
	Interface, SSID, MAC, Band string
	RX, TX                     uint64
	Up                         bool
	Clients                    []Station
}
type Tunnel struct {
	Name string
	Age  int64
}
type Device struct {
	Model, Firmware, IP, Host string
	Uptime, Total, Used       int64
	CPU                       int
	RX, TX                    uint64
	Radios                    []Radio
	Networks                  []VAP
	VPN                       []Tunnel
	Warnings                  []string
}

func (s Pairing) payload(d Device, locating bool, nets []WLAN) J {
	state := 1
	if s.paired() {
		state = 4
	}
	p := J{"mac": s.MAC, "serial": strings.ToUpper(strings.ReplaceAll(s.MAC, ":", "")),
		"model": "UAP6MP", "model_display": "U6-Pro", "version": "6.6.77.15402",
		"ip": d.IP, "hostname": d.Host, "inform_url": s.URL, "uptime": d.Uptime,
		"time": time.Now().Unix(), "cfgversion": s.Version,
		"x_authkey": s.Key, "default": !s.paired(), "_default_key": !s.paired(),
		"state": state, "fw_caps": 0, "isolated": false, "locating": locating, "selfrun_beacon": false}
	if !s.paired() {
		return p
	}
	p["bootrom_version"] = "unknown"
	p["sys_stats"] = J{"cpu": d.CPU, "mem_total": d.Total, "mem_used": d.Used, "mem_buffer": 0, "uptime": d.Uptime}
	p["ethernet_table"] = []J{{"mac": s.MAC, "name": "eth0", "num_port": 1}}
	p["port_table"] = []J{{"ifname": "eth0", "name": "Uplink", "port_idx": 1, "media": "GE",
		"is_uplink": true,
		"up":        true,
		"rx_bytes":  d.RX, "tx_bytes": d.TX}}
	radios, stats, vaps := []J{}, []J{}, []J{}
	for _, radio := range d.Radios {
		count := 0
		radios = append(radios, J{"name": radio.Name, "radio": radio.Band,
			"channel": radio.Channel, "ht": radio.Width, "nss": radio.NSS})
		for _, v := range d.Networks {
			if v.Band != radio.Band {
				continue
			}
			clients := []J{}
			for _, sta := range v.Clients {
				c := J{"mac": sta.MAC,
					"ip": sta.IP, "hostname": sta.Name, "essid": v.SSID, "radio": v.Band,
					"channel": radio.Channel, "is_wired": false}
				if sta.RSSI < 0 {
					c["signal"] = sta.RSSI
				}
				clients = append(clients, c)
			}
			count += len(clients)
			vaps = append(vaps, J{"id": wlanID(nets, v), "name": v.Interface, "radio_name": radio.Name, "essid": v.SSID, "bssid": v.MAC, "radio": v.Band,
				"up":      v.Up,
				"channel": radio.Channel, "num_sta": len(clients),
				"usage":    "user",
				"rx_bytes": v.RX, "tx_bytes": v.TX,
				"sta_table": clients})
		}
		stats = append(stats, J{"name": radio.Name, "radio": radio.Band,
			"channel": radio.Channel, "num_sta": count,
			"up": radio.Up})
	}
	p["radio_table"], p["radio_table_stats"], p["vap_table"] = radios, stats, vaps
	return p
}
