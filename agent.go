package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"
)

type Sample struct {
	T      int64
	RX, TX float64
}
type Action struct {
	Action, URL, Source, Version string
	Profile
}
type Request struct {
	Action
	ready chan error
}
type Agent struct {
	profiles              Profiles
	demo, write, locating bool
	session               Pairing
	device                Device
	nets                  []WLAN
	phase, problem        string
	last, lastDevice      int64
	history               []Sample
	events                []string
	public                atomic.Value
	requests              chan Request
}

func (a *Agent) event(msg string) {
	a.events = append([]string{time.Now().Format("15:04:05") + "  " + msg}, a.events...)
	if len(a.events) > 16 {
		a.events = a.events[:16]
	}
}
func (a *Agent) persist(p Pairing) error {
	if p == a.session {
		return nil
	}
	if !a.demo {
		if err := save(filepath.Join(a.profiles.Dir, "device.json"), p); err != nil {
			return err
		}
	}
	a.session = p
	return nil
}
func (a *Agent) start() error {
	a.phase = "offline"
	a.requests = make(chan Request)
	if a.demo {
		a.session = fresh()
		a.session.MAC = "02:AE:87:10:92:33"
		a.session.URL = "http://192.168.50.10:8080/inform"
		a.phase = "demo"
		now := time.Now().Unix()
		for i := 360; i > 0; i-- {
			a.history = append(a.history, demoSample(now-int64(i*5)))
		}
		a.nets = []WLAN{{"demo", "Studio-IoT", true, false, true, "demo-secret"}}
		a.event("Демонстрационные данные. Все действия выполняются в памяти.")
		return nil
	}
	var p Pairing
	if e := load(filepath.Join(a.profiles.Dir, "device.json"), &p); os.IsNotExist(e) {
		if e = a.persist(fresh()); e != nil {
			return e
		}
	} else if e != nil {
		return e
	} else {
		mac, err := net.ParseMAC(p.MAC)
		if err != nil || len(mac) != 6 || mac[0]&3 != 2 || (p.URL != "" && controllerURL(p.URL) != nil) || (p.paired() && p.URL == "") {
			return errors.New("повреждены параметры привязки")
		}
		if _, err = blockFor(p.Key); err != nil {
			return err
		}
		a.session = p
	}
	if a.write {
		if e := a.profiles.compatible(); e != nil {
			return e
		}
		if e := a.profiles.recover(); e != nil {
			return e
		}
	}
	if !a.write {
		if _, err := os.Lstat(a.profiles.path("rollback")); err == nil {
			a.event("Прервано применение профиля. Включите запись для отката.")
		}
	}
	a.event("Агент запущен")
	return nil
}

func rate(old, new uint64, elapsed int64) float64 {
	if new < old || elapsed <= 0 {
		return 0
	}
	return float64(new-old) * 8 / float64(elapsed) / 1e6
}
func (a *Agent) sample() {
	d, e := a.profiles.A.snapshot()
	if e != nil {
		a.device.Warnings = []string{e.Error()}
		a.lastDevice = 0
		if a.session.URL != "" {
			a.phase = "error"
			a.problem = "Нет свежих данных ASUS"
		}
		return
	}
	now := time.Now().Unix()
	dt := now - a.lastDevice
	if a.demo {
		d.CPU = 14 + int(now/5%8)
		a.history = append(a.history, demoSample(now))
	} else if a.lastDevice != 0 && dt > 0 {
		a.history = append(a.history, Sample{now, rate(a.device.RX, d.RX, dt), rate(a.device.TX, d.TX, dt)})
	}
	if len(a.history) > 361 {
		a.history = a.history[len(a.history)-361:]
	}
	a.lastDevice, a.device = now, d
}
func (a *Agent) publish() {
	data := map[string]string{}
	profileErrors := map[string]string{}
	for _, k := range []string{"guest", "iot"} {
		b, e := a.profiles.backup(k)
		if e != nil {
			profileErrors[k] = "Ошибка резервной копии"
		} else if b != nil {
			data[k] = b.SSID
		}
	}
	b, _ := json.Marshal(J{"Device": a.device, "History": a.history, "Demo": a.demo, "Write": a.write, "Profiles": data, "ProfileErrors": profileErrors,
		"Offers": a.nets, "Events": a.events, "Phase": a.phase, "Problem": a.problem, "Locating": a.locating, "Last": a.last,
		"MAC": a.session.MAC, "Controller": a.session.URL, "Paired": a.session.paired(), "GCM": a.session.GCM, "Version": a.session.Version, "Sampled": a.lastDevice})
	a.public.Store(b)
}
func (a *Agent) inform(ctx context.Context) error {
	s := a.session
	if a.demo || s.URL == "" || a.lastDevice == 0 {
		return nil
	}
	// Re-request the current WLAN list after a restart. PSKs aren't cached on flash.
	payload := s.payload(a.device, a.locating, a.nets)
	if s.paired() && a.nets == nil {
		payload["cfgversion"] = "0"
	}
	r, e := exchange(ctx, s, payload)
	if e != nil {
		return e
	}
	if r == nil {
		a.phase = "pending"
		return nil
	}
	next, e := s.receive(*r)
	if e != nil {
		return e
	}
	if e = a.persist(next); e != nil {
		return e
	}
	a.last = time.Now().Unix()
	switch {
	case !next.paired():
		a.phase = "pending"
		if next.URL == "" {
			a.phase = "offline"
			a.nets = nil
			a.locating = false
		}
	case !s.paired() || r.Type == "setparam" || r.Type == "setstate":
		a.phase = "provisioning"
	default:
		a.phase = "connected"
	}
	if s.paired() && s.GCM && next.paired() {
		if r.Type == "setparam" && r.System != "" {
			a.nets = parseWLAN(r.System)
			a.event(fmt.Sprintf("Получена конфигурация UniFi · сетей %d. Профили применяются вручную.", len(a.nets)))
		}
		if r.Type == "cmd" {
			switch r.Cmd {
			case "set-locate", "locate":
				a.locating = true
			case "unset-locate", "unlocate":
				a.locating = false
			default:
				a.event("Команда вне списка поддерживаемых действий")
			}
		}
	}
	return nil
}

func (a *Agent) action(in Action) error {
	switch in.Action {
	case "connect", "forget":
		if a.demo {
			return errors.New("в деморежиме контроллер отключён")
		}
		var p Pairing
		if in.Action == "forget" {
			p = fresh()
		} else {
			if a.session.paired() {
				return errors.New("сначала отвяжите контроллер")
			}
			if e := controllerURL(in.URL); e != nil {
				return e
			}
			p = a.session
			p.URL = in.URL
		}
		if e := a.persist(p); e != nil {
			return e
		}
		a.nets = nil
		a.locating = false
		a.last = 0
		a.phase = "offline"
		a.problem = ""
		if p.URL != "" {
			a.phase = "pending"
			a.event("Настроен адрес inform")
		} else {
			a.event("Привязка удалена локально")
		}
	case "apply", "remove":
		if !a.write {
			return errors.New("запись в NVRAM выключена")
		}
		if in.Action == "apply" && in.Source != "" {
			ok := false
			if in.Version != a.session.Version || (!a.demo && (a.phase != "connected" || time.Now().Unix()-a.last > 60)) {
				return errors.New("обновите данные контроллера")
			}
			for _, w := range a.nets {
				if w.ID == in.Source {
					p, e := w.importProfile(in.Profile)
					if e != nil {
						return errors.New("этот профиль не поддерживается")
					}
					in.Profile = p
					ok = true
					break
				}
			}
			if !ok {
				return errors.New("сеть больше недоступна")
			}
		}
		if e := a.profiles.apply(in.Profile, in.Action == "remove"); e != nil {
			return e
		}
		a.event("Изменены параметры дополнительной Wi-Fi сети")
	default:
		return errors.New("неизвестное действие")
	}
	return nil
}

func (a *Agent) loop(ctx context.Context) {
	var due time.Time
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case req := <-a.requests:
			e := a.action(req.Action)
			if e == nil {
				due = time.Time{}
				a.sample()
				a.publish()
			}
			req.ready <- e
		case <-timer.C:
			a.sample()
			if !time.Now().Before(due) && !a.demo && a.session.URL != "" && a.lastDevice > 0 {
				prev := a.phase
				if e := a.inform(ctx); e != nil {
					a.phase = "error"
					a.problem = e.Error()
					if prev != "error" {
						a.event(a.problem)
						log.Println(a.problem)
					}
				} else {
					a.problem = ""
					if prev != a.phase {
						a.event("UniFi · " + map[string]string{"offline": "отключено", "pending": "ожидание Adopt", "provisioning": "настройка", "connected": "подключено"}[a.phase])
					}
				}
				interval := 5 * time.Second
				if a.phase == "connected" {
					interval = 15 * time.Second
				}
				due = time.Now().Add(interval)
			}
			a.publish()
			timer.Reset(5 * time.Second)
		}
	}
}
