package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// A mapping is local policy. No controller reply can allocate another VIF,
// change a primary SSID, or select an nvram variable.
type Profile struct {
	Kind, SSID, Password string
	Hours                int
}
type Values map[string]string
type Backup struct {
	Model, SSID   string
	Before, After Values
}
type Journal struct {
	Model    string
	Kind     string
	Original Values
	Previous *Backup
}
type Profiles struct {
	A   *Asus
	Dir string
}

func allowedKind(k string) bool { return k == "guest" || k == "iot" }
func credentials(ssid, pass string) error {
	if !utf8.ValidString(ssid) || len(ssid) > 32 || strings.TrimSpace(ssid) == "" || strings.IndexFunc(ssid, unicode.IsControl) >= 0 {
		return errors.New("SSID должен содержать от 1 до 32 байт без управляющих символов")
	}
	if len(pass) < 8 || len(pass) > 63 || strings.IndexFunc(pass, func(c rune) bool { return c < 32 || c > 126 }) >= 0 {
		return errors.New("пароль WPA2 должен содержать 8–63 печатных символа ASCII")
	}
	return nil
}
func (p Profile) plan() (Values, error) {
	if !allowedKind(p.Kind) {
		return nil, errors.New("неизвестный профиль")
	}
	if e := credentials(p.SSID, p.Password); e != nil {
		return nil, e
	}
	if (p.Kind == "iot" && p.Hours != 0) || p.Hours < 0 || p.Hours > 168 {
		return nil, errors.New("недопустимый срок доступа")
	}
	slots := []string{"wl0.2", "wl1.2"}
	if p.Kind == "iot" {
		slots = []string{"wl0.3"}
	}
	changes := Values{}
	for _, slot := range slots {
		for key, val := range (Values{
			"ssid": p.SSID, "auth_mode_x": "psk2", "crypto": "aes", "wpa_psk": p.Password, "wep_x": "0", "closed": "0",
			"lanaccess": "off", "ap_isolate": "1", "expire": fmt.Sprint(p.Hours * 3600), "expire_tmp": fmt.Sprint(p.Hours * 3600), "bss_enabled": "1",
		}) {
			changes[slot+"_"+key] = val
		}
	}
	return changes, nil
}

// Restoration may only touch the exact same slots and key names as a new profile.
func validLayout(kind string, values Values) bool {
	allowed, err := (Profile{Kind: kind, SSID: "template", Password: "template"}).plan()
	if err != nil || len(allowed) != len(values) {
		return false
	}
	for k := range values {
		if _, ok := allowed[k]; !ok {
			return false
		}
	}
	return true
}
func (p Profiles) path(kind string) string { return filepath.Join(p.Dir, kind+".json") }
func (p Profiles) backup(kind string) (*Backup, error) {
	if !allowedKind(kind) {
		return nil, errors.New("неизвестный профиль")
	}
	var b Backup
	e := load(p.path(kind), &b)
	if os.IsNotExist(e) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	if !validLayout(kind, b.Before) || !validLayout(kind, b.After) {
		return nil, errors.New("неверный список параметров в резервной копии")
	}
	if b.Model != p.A.model() {
		return nil, errors.New("копия от другой модели")
	}
	return &b, nil
}
func (p Profiles) writeBackup(kind string, b *Backup) error {
	if b == nil {
		e := os.Remove(p.path(kind))
		if os.IsNotExist(e) {
			return nil
		}
		return e
	}
	return save(p.path(kind), b)
}

func (p Profiles) compatible() error {
	a := p.A
	if a.model() == "" || a.get("sw_mode") != "1" || a.get("buildno") != "388" || a.get("sdn_rl") != "" {
		return errors.New("для записи нужен режим роутера на ветке 388 без SDN")
	}
	if a.get("wl0_nband") != "2" || a.get("wl1_nband") != "1" {
		return errors.New("не подтверждена раскладка диапазонов ASUS")
	}
	return nil
}
func (p Profiles) apply(in Profile, remove bool) error {
	if e := p.compatible(); e != nil {
		return e
	}
	if _, e := os.Lstat(p.path("rollback")); !os.IsNotExist(e) {
		return errors.New("нужно завершить восстановление при запуске")
	}
	prev, e := p.backup(in.Kind)
	if e != nil {
		return e
	}
	var plan Values
	if remove {
		if prev == nil {
			return errors.New("нет сохранённого профиля")
		}
		plan = prev.Before
	} else {
		plan, e = in.plan()
		if e != nil {
			return e
		}
		if prev != nil && prev.SSID != in.SSID {
			return errors.New("сначала удалите существующий профиль")
		}
		for _, prefix := range []string{"wl0", "wl1", "wl0.1", "wl1.1", "wl0.2", "wl1.2", "wl0.3", "wl1.3"} {
			if _, ours := plan[prefix+"_ssid"]; !ours && p.A.get(prefix+"_ssid") == in.SSID && (!strings.Contains(prefix, ".") || p.A.get(prefix+"_bss_enabled") == "1") {
				return errors.New("SSID уже используется")
			}
		}
	}
	now := Values{}
	for k := range plan {
		v, e := p.A.call("nvram", "get", k)
		if e != nil {
			return e
		}
		now[k] = v
		if prev == nil {
			if strings.HasSuffix(k, "_bss_enabled") && v != "0" {
				return errors.New("слот занят или отсутствует: " + k)
			}
			if strings.HasSuffix(k, "_lanaccess") && v != "on" && v != "off" {
				return errors.New("не подтверждена поддержка lanaccess")
			}
		} else if v != prev.After[k] && !strings.HasSuffix(k, "_expire_tmp") {
			// Merlin may disable an expired guest network itself.
			if !(in.Kind == "guest" && prev.After["wl0.2_expire"] != "0" && strings.HasSuffix(k, "_bss_enabled") && v == "0" && remove) {
				return errors.New("параметр изменён вручную: " + k)
			}
		}
	}
	if prev != nil && !remove {
		same := true
		for k, v := range plan {
			if v != now[k] {
				same = false
				break
			}
		}
		if same {
			return nil
		}
	}
	var next *Backup
	if !remove {
		base := now
		if prev != nil {
			base = prev.Before
		}
		next = &Backup{p.A.model(), in.SSID, base, plan}
	}
	j := Journal{p.A.model(), in.Kind, now, prev}
	if e = save(p.path("rollback"), j); e != nil {
		return e
	}
	if e = p.write(plan); e == nil {
		e = p.writeBackup(in.Kind, next)
	}
	if e != nil {
		if re := p.recover(); re != nil {
			return fmt.Errorf("%w, откат не завершён: %v", e, re)
		}
		return fmt.Errorf("%w, исходные значения восстановлены", e)
	}
	return os.Remove(p.path("rollback"))
}

func (p Profiles) write(plan Values) error {
	keys := make([]string, 0, len(plan))
	for k := range plan {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if _, e := p.A.call("nvram", "set", k+"="+plan[k]); e != nil {
			return e
		}
	}
	for k, v := range plan {
		actual, e := p.A.call("nvram", "get", k)
		if e != nil || v != actual {
			return errors.New("ошибка проверки " + k)
		}
	}
	if _, e := p.A.call("nvram", "commit"); e != nil {
		return e
	}
	for _, action := range []string{"restart_wireless", "restart_firewall"} {
		if _, e := p.A.call("service", action); e != nil {
			return e
		}
	}
	return nil
}
func (p Profiles) recover() error {
	var j Journal
	path := p.path("rollback")
	e := load(path, &j)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	if j.Model != p.A.model() || !validLayout(j.Kind, j.Original) {
		return errors.New("журнал не соответствует модели или профилю")
	}
	if e = p.compatible(); e != nil {
		return e
	}
	if e = p.write(j.Original); e != nil {
		return e
	}
	if e = p.writeBackup(j.Kind, j.Previous); e != nil {
		return e
	}
	return os.Remove(path)
}
