package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// All commands use fixed executables and argument boundaries. Never pass
// secrets to logs or execute controller-provided commands.
type Runner func(string, ...string) (string, error)

func run(cmd string, args ...string) (string, error) {
	timeout := 2 * time.Second
	if cmd == "service" || cmd == "nvram" && args[0] == "commit" {
		timeout = 30 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	out, e := exec.CommandContext(ctx, cmd, args...).Output()
	if e != nil {
		return "", errors.New("ошибка " + cmd)
	}
	return strings.TrimSuffix(string(out), "\n"), nil
}

type Asus struct {
	call        Runner
	read        func(string) string
	total, idle uint64
}

func realRouter() *Asus {
	return &Asus{call: run, read: func(path string) string { b, _ := os.ReadFile(path); return string(b) }}
}
func (a *Asus) get(k string) string { v, _ := a.call("nvram", "get", k); return v }
func (a *Asus) model() string {
	for _, key := range []string{"odmpid", "productid"} {
		id := strings.ToUpper(a.get(key))
		switch strings.NewReplacer("-", "", " ", "", "_", "").Replace(id) {
		case "RTAX88U":
			return "RT-AX88U"
		case "TUFAX5400", "TUFGAMINGAX5400":
			return "TUF-AX5400"
		}
	}
	return ""
}

var ifname = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,14}$`)

func num(s string) int64 { v, _ := strconv.ParseInt(strings.TrimSpace(s), 10, 64); return v }
func (a *Asus) counter(iface, stat string) uint64 {
	if !ifname.MatchString(iface) {
		return 0
	}
	return uint64(num(a.read("/sys/class/net/" + iface + "/statistics/" + stat)))
}
func (a *Asus) system(d *Device) {
	uptime, _, _ := strings.Cut(a.read("/proc/uptime"), ".")
	d.Uptime = num(uptime)
	m := map[string]int64{}
	for _, line := range strings.Split(a.read("/proc/meminfo"), "\n") {
		f := strings.Fields(line)
		if len(f) > 1 {
			m[f[0]] = num(f[1]) * 1024
		}
	}
	d.Total = m["MemTotal:"]
	free, ok := m["MemAvailable:"]
	if !ok {
		free = m["MemFree:"] + m["Buffers:"] + m["Cached:"]
	}
	d.Used = max(int64(0), d.Total-free)
	cpu, _, _ := strings.Cut(a.read("/proc/stat"), "\n")
	f := strings.Fields(cpu)
	if len(f) > 5 {
		var total uint64
		for _, v := range f[1:min(len(f), 9)] {
			total += uint64(num(v))
		}
		idle := uint64(num(f[4]) + num(f[5]))
		if total > a.total && idle >= a.idle {
			d.CPU = max(0, 100-int(100*(idle-a.idle)/(total-a.total)))
		}
		a.total, a.idle = total, idle
	}
	lan := a.get("lan_ifname")
	if lan == "" {
		lan = "br0"
	}
	d.RX, d.TX = a.counter(lan, "rx_bytes"), a.counter(lan, "tx_bytes")
}

func leases(raw string) map[string]Station {
	result := map[string]Station{}
	for _, line := range strings.Split(raw, "\n") {
		f := strings.Fields(line)
		if len(f) < 4 {
			continue
		}
		mac, e := net.ParseMAC(f[1])
		if e != nil || len(mac) != 6 {
			continue
		}
		name := f[3]
		if name == "*" {
			name = ""
		}
		result[mac.String()] = Station{MAC: mac.String(), Name: name, IP: f[2]}
	}
	return result
}

var chanRE = regexp.MustCompile(`(?i)^(?:[25]g)?([0-9]{1,3})(?:/(20|40|80|160)|([ul]))?`)

func channel(raw string) (int, int) {
	m := chanRE.FindStringSubmatch(strings.TrimSpace(raw))
	if len(m) == 0 {
		return 0, 0
	}
	width := int(num(m[2]))
	if m[3] != "" {
		width = 40
	} else if width == 0 {
		width = 20
	}
	return int(num(m[1])), width
}
func tunnels(raw string, now int64) []Tunnel {
	ages := map[string]int64{}
	for _, line := range strings.Split(raw, "\n") {
		f := strings.Fields(line)
		if len(f) != 3 || !ifname.MatchString(f[0]) {
			continue
		}
		ages[f[0]] = max(ages[f[0]], num(f[2]))
	}
	out := []Tunnel{}
	for name, t := range ages {
		age := int64(-1)
		if t > 0 && now >= t {
			age = now - t
		}
		out = append(out, Tunnel{name, age})
	}
	return out
}

func (a *Asus) snapshot() (Device, error) {
	d := Device{Model: a.model(), IP: a.get("lan_ipaddr"), Host: a.get("lan_hostname")}
	if d.Model == "" {
		return d, errors.New("ожидается RT-AX88U или TUF-AX5400")
	}
	if d.Host == "" {
		d.Host = d.Model
	}
	ip, err := netip.ParseAddr(d.IP)
	if err != nil || !ip.Is4() || ip.IsUnspecified() {
		return d, errors.New("LAN IPv4 пока недоступен")
	}
	d.Firmware = a.get("firmver") + "." + a.get("buildno") + "_" + a.get("extendno")
	a.system(&d)
	lease := leases(a.read("/var/lib/misc/dnsmasq.leases"))
	if len(lease) == 0 {
		lease = leases(a.read("/tmp/dnsmasq.leases"))
	}
	if raw, e := a.call("wg", "show", "all", "latest-handshakes"); e == nil {
		d.VPN = tunnels(raw, time.Now().Unix())
	}
	rssiBudget := 24
	for n := 0; n < 2; n++ {
		prefix := "wl" + strconv.Itoa(n)
		iface := a.get(prefix + "_ifname")
		if !ifname.MatchString(iface) {
			d.Warnings = append(d.Warnings, prefix+" недоступен")
			continue
		}
		band := []string{"ng", "na"}[n]
		if b := a.get(prefix + "_nband"); b == "1" {
			band = "na"
		} else if b == "2" {
			band = "ng"
		}
		spec, e := a.call("wl", "-i", iface, "chanspec")
		if e != nil {
			d.Warnings = append(d.Warnings, "Нет данных о канале "+iface)
		}
		ch, width := channel(spec)
		nss := 4
		if d.Model == "TUF-AX5400" && band == "ng" {
			nss = 2
		}
		radio := Radio{"wifi" + strconv.Itoa(n), band, ch, width, nss, a.get(prefix+"_radio") == "1"}
		d.Radios = append(d.Radios, radio)
		for slot := 0; slot <= 3; slot++ {
			key, name := prefix, iface
			if slot != 0 {
				key = fmt.Sprintf("%s.%d", prefix, slot)
				if a.get(key+"_bss_enabled") != "1" {
					continue
				}
				name = a.get(key + "_ifname")
				if !ifname.MatchString(name) {
					name = key
				}
			}
			rawMAC := strings.TrimSpace(a.read("/sys/class/net/" + name + "/address"))
			if rawMAC == "" {
				rawMAC = a.get(key + "_hwaddr")
			}
			mac, err := net.ParseMAC(rawMAC)
			if err != nil || len(mac) != 6 {
				d.Warnings = append(d.Warnings, "Неизвестен BSSID "+name)
				continue
			}
			v := VAP{Interface: name, SSID: a.get(key + "_ssid"), MAC: mac.String(), Band: band, Up: radio.Up, RX: a.counter(name, "rx_bytes"), TX: a.counter(name, "tx_bytes")}
			if v.Up {
				list, e := a.call("wl", "-i", name, "assoclist")
				if e != nil {
					d.Warnings = append(d.Warnings, "Нет списка клиентов "+name)
				}
				for _, field := range strings.Fields(list) {
					hw, e := net.ParseMAC(field)
					if e != nil || len(hw) != 6 {
						continue
					}
					s := lease[hw.String()]
					s.MAC, s.Band, s.SSID = hw.String(), band, v.SSID
					if rssiBudget > 0 {
						signal, _ := a.call("wl", "-i", name, "rssi", s.MAC)
						if r := num(signal); r < 0 && r >= -120 {
							s.RSSI = int(r)
						}
						rssiBudget--
					}
					v.Clients = append(v.Clients, s)
				}
			}
			d.Networks = append(d.Networks, v)
		}
	}
	return d, nil
}
