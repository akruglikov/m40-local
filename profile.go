package main

import (
	"encoding/json"
	"errors"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/akruglikov/m40-local/internal/miio"
	"github.com/akruglikov/m40-local/internal/robot"
)

var errProfileBusy = errors.New("Профиль уже открыт. Используйте работающий сервер M40 Local или остановите его перед повторным запуском.")

// Keep a stable inode. Unlinking a lock file can let a second owner in.
func lockProfile(dir string) (*os.File, error) {
	return lockFile(filepath.Join(dir, ".m40.lock"))
}

type profile struct {
	IP       string
	ID       uint32
	Token    string
	Verified bool // Plan was checked for this robot.
	PlanHash string
	Map      string
}

func store(path string, v any) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".m40-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(v)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
func load(path string) (profile, error) { return loadProfile(path, nil) }
func loadProfile(path string, ph *phone) (profile, error) {
	var p profile
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	if json.Unmarshal(b, &p) != nil || p.ID == 0 || p.Map != "" && (!filepath.IsLocal(p.Map) || filepath.Base(p.Map) != p.Map || len(p.Map) != 36) {
		return profile{}, errors.New("Повреждён профиль устройства.")
	}
	if ph != nil {
		raw, e := unseal(ph.box, "robot", p.Token)
		if e != nil {
			return profile{}, e
		}
		p.Token = string(raw)
	}
	_, err = miio.Parse(p.Token)
	return p, err
}
func connect(ip string, token string, id uint32) (*miio.Client, error) {
	addr, err := netip.ParseAddr(ip)
	if err != nil || !miio.Local(addr) {
		return nil, errors.New("Введите IPv4 робота из подключённой частной сети.")
	}
	key, err := miio.Parse(token)
	if err != nil {
		return nil, err
	}
	return miio.Dial(addr, key, id)
}
func checked(ip, token string, id uint32) (profile, robot.State, error) {
	token = strings.TrimSpace(token)
	var s robot.State
	c, err := connect(ip, token, id)
	if err != nil {
		return profile{}, s, err
	}
	defer c.Close()
	if err = robot.Verify(c); err != nil {
		return profile{}, s, err
	}
	s, err = robot.Read(c)
	return profile{IP: ip, ID: c.ID, Token: token}, s, err
}
func (a *app) save(p profile) error {
	disk := p
	if a.phone != nil {
		v, e := seal(a.phone.box, "robot", []byte(p.Token))
		if e != nil {
			return e
		}
		disk.Token = v
	}
	if err := store(filepath.Join(a.dir, "profile.json"), disk); err != nil {
		return errors.New("Не удалось записать профиль. Проверьте права на каталог данных.")
	}
	a.p = p
	return nil
}

// Only follow an address change after matching the device ID and validating
// the saved credential. Never send control commands to a discovery candidate.
func (a *app) open() (*miio.Client, error) {
	p := a.p
	c, err := connect(p.IP, p.Token, p.ID)
	if err == nil {
		return c, nil
	}
	if time.Since(a.search) < 30*time.Second {
		return nil, err
	}
	a.search = time.Now()
	for _, f := range miio.Discover() {
		if f.ID != p.ID || f.IP == p.IP {
			continue
		}
		c, e := connect(f.IP, p.Token, p.ID)
		if e != nil {
			continue
		}
		if robot.Verify(c) != nil {
			c.Close()
			continue
		}
		p.IP = f.IP
		if e = a.save(p); e != nil {
			c.Close()
			return nil, e
		}
		return c, nil
	}
	return nil, err
}
