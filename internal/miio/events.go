package miio

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"strconv"
	"time"
)

var occupied = errors.New("Подписка M40 уже занята. Другой сервер оставлен подключённым.")
var noEvents = errors.New("M40 не подтвердил локальную подписку.")

func subscription(b []byte) (uint32, error) {
	if len(b) != 32 || string(b[16:20]) != "MSUB" || string(b[24:27]) != "PUB" || b[28] != 254 || b[27] != 0 && b[27] != 1 && b[27] != 4 {
		return 0, noEvents
	}
	return be.Uint32(b[20:24]), nil
}

type feed struct {
	*Client
	probe  []byte
	params map[string]any
	frame  func(string)
	buf    []byte
}

func (f *feed) send(m any) error {
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	f.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	_, err = f.conn.Write(f.key.encode(f.ID, f.stamp+uint32(time.Since(f.start)/time.Second)+1, data))
	return err
}
func (f *feed) receive(until time.Time, check bool, request uint32) (uint32, error) {
	f.conn.SetReadDeadline(until)
	for time.Now().Before(until) {
		n, err := f.conn.Read(f.buf)
		if err != nil {
			break
		}
		if n == 32 && check && string(f.buf[16:20]) == "MSUB" {
			return subscription(f.buf[:n])
		}
		if n <= 32 {
			continue
		}
		raw, err := f.key.decode(f.ID, f.buf[:n])
		if err != nil {
			continue
		}
		var msg struct {
			ID     *int64
			Method string
			Result struct{ Code *int }
			Params json.RawMessage
		}
		if json.Unmarshal(raw, &msg) != nil || msg.ID == nil {
			continue
		}
		if msg.Method == "" {
			if request != 0 && *msg.ID == int64(request) {
				if msg.Result.Code != nil && *msg.Result.Code == 0 {
					return 0, nil
				}
				return 0, noEvents
			}
			continue
		}
		f.send(map[string]any{"id": *msg.ID, "result": map[string]int{"code": 0}})
		if msg.Method == "properties_changed" {
			var rows []struct {
				Siid, Piid int
				Value      json.RawMessage
			}
			if json.Unmarshal(msg.Params, &rows) == nil {
				for _, r := range rows {
					var value string
					if r.Siid == 6 && r.Piid == 1 && json.Unmarshal(r.Value, &value) == nil && value != "" {
						f.frame(value)
					}
				}
			}
		}
	}
	return 0, noEvents
}
func (f *feed) check() (uint32, error) {
	f.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	if _, err := f.conn.Write(f.probe); err != nil {
		return 0, noEvents
	}
	return f.receive(time.Now().Add(3*time.Second), true, 0)
}
func (f *feed) change(method string) error {
	var rnd [4]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return err
	}
	id := be.Uint32(rnd[:])%999999 + 1
	if err := f.send(map[string]any{"id": id, "method": method, "params": f.params}); err != nil {
		return noEvents
	}
	_, err := f.receive(time.Now().Add(3*time.Second), false, id)
	return err
}

// Listen owns a dedicated socket. Never take over or cancel a foreign subscription.
func (c *Client) Listen(ctx context.Context, ready func(), frame func(string)) error {
	var client [8]byte
	if _, err := rand.Read(client[:]); err != nil {
		return err
	}
	probe := hello()
	copy(probe[16:], "MDID")
	copy(probe[20:], client[:])
	clear(probe[28:])
	f := feed{c, probe, nil, frame, make([]byte, 65535)}
	stamp, err := f.check()
	if err != nil {
		return err
	}
	if stamp != 0 && stamp != 0xffffffff {
		return occupied
	}
	own := uint32(time.Now().Unix())
	f.params = map[string]any{"version": "2.0", "did": strconv.FormatUint(be.Uint64(client[:]), 10), "update_ts": own, "sub_method": "."}
	if err = f.change("miIO.sub"); err != nil {
		return err
	}
	defer func() {
		if s, e := f.check(); e == nil && s == own {
			f.change("miIO.unsub")
		}
	}()
	for ctx.Err() == nil {
		s, e := f.check()
		// A lost reply to the heartbeat is not proof of lost ownership.
		// Keep receiving events, but never take over another subscriber.
		for retry := 0; e != nil && retry < 2 && ctx.Err() == nil; retry++ {
			s, e = f.check()
		}
		if e != nil || s != own {
			return noEvents
		}
		if ready != nil {
			ready()
			ready = nil
		}
		until := time.Now().Add(10 * time.Second)
		for time.Now().Before(until) && ctx.Err() == nil {
			f.receive(time.Now().Add(time.Second), false, 0)
		}
	}
	return nil
}
