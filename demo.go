package main

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// Offline interactive demo. Even its NVRAM and service calls are in memory.
func simulated() *Asus { return simulatedModel("RT-AX88U") }

func simulatedModel(model string) *Asus {
	m := Values{"productid": model, "lan_ipaddr": "192.168.50.1", "lan_hostname": "merlin-home", "sw_mode": "1", "firmver": "3.0.0.4", "buildno": "388", "extendno": "13_2", "wl0_ifname": "eth6", "wl1_ifname": "eth7", "wl0_nband": "2", "wl1_nband": "1", "wl0_radio": "1", "wl1_radio": "1", "wl0_ssid": "Home", "wl1_ssid": "Home", "wl0.1_ssid": "Studio", "wl0.1_bss_enabled": "1"}
	for i, k := range []string{"wl0", "wl1", "wl0.1", "wl0.2", "wl1.2", "wl0.3"} {
		m[k+"_hwaddr"] = fmt.Sprintf("02:fe:35:12:ab:%02x", 16+i)
		if i > 2 {
			m[k+"_bss_enabled"] = "0"
			m[k+"_lanaccess"] = "off"
		}
	}
	names := []string{"HomePod-mini", "Aqara-Hub", "Kindle", "Pixel-9", "MacBook-Pro", "Studio-TV", "iPhone-16", "iPad-Air", "Synology", "Nintendo-Switch", "Air-Purifier", "Desk-Lamp"}
	dhcp := ""
	for i, n := range names {
		dhcp += fmt.Sprintf("0 02:27:da:9e:a7:%02d 192.168.50.%d %s *\n", i, i+21, n)
	}
	return &Asus{call: func(cmd string, args ...string) (string, error) {
		switch cmd {
		case "nvram":
			switch args[0] {
			case "get":
				return m[args[1]], nil
			case "set":
				k, v, _ := strings.Cut(args[1], "=")
				m[k] = v
			}
		case "wg":
			return fmt.Sprintf("wgc1 peer %d", time.Now().Unix()-42), nil
		case "wl":
			switch args[2] {
			case "chanspec":
				if args[1] == "eth6" {
					return "6", nil
				}
				return "36/80", nil
			case "rssi":
				return fmt.Sprint(-42 - int(num(args[3][15:]))*3), nil
			case "assoclist":
				ids := map[string][]int{"eth6": {0, 1, 2}, "eth7": {3, 4, 5, 6, 7, 8, 9}, "wl0.1": {10, 11}}
				list := ""
				for _, i := range ids[args[1]] {
					list += fmt.Sprintf("assoclist 02:27:da:9e:a7:%02d\n", i)
				}
				return list, nil
			}
		}
		return "", nil
	}, read: func(file string) string {
		switch file {
		case "/proc/uptime":
			return "530700.83 224"
		case "/proc/meminfo":
			if model == "TUF-AX5400" {
				return "MemTotal: 524288 kB\nMemAvailable: 246415 kB"
			}
			return "MemTotal: 1048576 kB\nMemAvailable: 611240 kB"
		case "/proc/stat":
			return "cpu 12 0 6 82 0"
		case "/var/lib/misc/dnsmasq.leases":
			return dhcp
		}
		return ""
	}}
}

func demoSample(t int64) Sample {
	x := float64(t%86400) / 31
	a := math.Abs(math.Sin(x*.79)*math.Cos(x*.47) + .25*math.Sin(x*3.1) + .08*math.Cos(x*9))
	return Sample{t, 27 + 116*a + 16*math.Sin(x*.6), 9 + 23*a + 7*math.Sin(1.7*x)}
}
