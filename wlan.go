package main

import (
	"regexp"
	"sort"
	"strconv"
)

// These are the only fields of system_cfg retained in memory. An ID is
// necessary for Network to attribute an associated client to a WLAN.
type WLAN struct {
	ID, SSID          string
	Two, Five, Import bool
	password          string
}

var objectID = regexp.MustCompile(`^[a-fA-F0-9]{24}$`)

func parseWLAN(config string) []WLAN {
	m := properties(config)
	byID := map[string]WLAN{}
	for i := 1; i <= 64; i++ {
		w := "wireless." + strconv.Itoa(i) + "."
		a := "aaa." + strconv.Itoa(i) + "."
		id, ssid := m[w+"id"], m[w+"ssid"]
		if !objectID.MatchString(id) || m[w+"status"] != "enabled" || ssid == "" || m[w+"mode"] != "master" {
			continue
		}
		band := m[w+"parent"]
		if band != "wifi0" && band != "wifi1" {
			continue
		}
		value, seen := byID[id]
		if !seen {
			value = WLAN{ID: id, SSID: ssid, Import: true}
		}
		value.Two = value.Two || band == "wifi0"
		value.Five = value.Five || band == "wifi1"
		psk := m[a+"wpa.psk"]
		// Only a plain, visible WPA2 Personal network can be imported.
		// Never silently downgrade security, a VLAN, a portal or a schedule.
		if value.SSID != ssid || seen && value.password != psk ||
			m[a+"id"] != id || m[a+"ssid"] != ssid || m[a+"status"] != "enabled" || m[a+"wpa"] != "2" ||
			m[a+"wpa.key.2.mgmt"] != "" || m[a+"wpa.key.1.mgmt"] != "WPA-PSK" || m[a+"wpa.1.pairwise"] != "CCMP" || m[a+"br.devname"] != "br0" ||
			m[w+"is_guest"] != "false" || m[w+"hide_ssid"] != "false" || m[w+"schedule_enabled"] != "disabled" ||
			m[a+"pmf.mode"] != "0" || m[w+"usage"] != "user" || m[w+"vlan"] != "" || credentials(ssid, psk) != nil {
			value.Import = false
		}
		if value.Import {
			value.password = psk
		} else {
			value.password = ""
		}
		byID[id] = value
	}
	out := []WLAN{}
	for _, v := range byID {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
func wlanID(nets []WLAN, v VAP) string {
	id := ""
	for _, w := range nets {
		if w.SSID == v.SSID && (v.Band == "ng" && w.Two || v.Band == "na" && w.Five) {
			if id != "" {
				return ""
			}
			id = w.ID
		}
	}
	return id
}

func (w WLAN) importProfile(in Profile) (Profile, error) {
	if !w.Import || !w.Two || (in.Kind == "guest" && !w.Five) || in.SSID != w.SSID {
		return Profile{}, malformed
	}
	in.SSID, in.Password = w.SSID, w.password
	return in, nil
}
