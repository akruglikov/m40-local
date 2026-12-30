package miio

import (
	"context"
	"encoding/json"
	"net"
	"testing"
	"time"
)

func TestEvents(t *testing.T) {
	for _, busy := range []bool{true, false} {
		s, e := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
		if e != nil {
			t.Fatal(e)
		}
		defer s.Close()
		s.SetDeadline(time.Now().Add(6 * time.Second))
		key := Token{4}
		unsub := make(chan bool, 1)
		go func() {
			b := make([]byte, 4096)
			var stamp uint32
			if busy {
				stamp = 1
			}
			sent := false
			for {
				n, from, err := s.ReadFromUDP(b)
				if err != nil {
					return
				}
				if n == 32 {
					if string(b[16:20]) == "MDID" {
						copy(b[16:], "MSUB")
						be.PutUint32(b[20:], stamp)
						copy(b[24:], "PUB")
						b[27] = 1
						b[28] = 254
					}
					be.PutUint32(b[8:], 12)
					s.WriteToUDP(b[:n], from)
					if !busy && stamp != 0 && !sent {
						sent = true
						s.WriteToUDP(key.encode(12, 1, []byte(`{"id":9,"method":"properties_changed","params":[{"siid":6,"piid":1,"value":"sample"}]}`)), from)
					}
					continue
				}
				raw, err := key.decode(12, b[:n])
				if err != nil {
					return
				}
				var msg struct {
					ID     int
					Method string
					Params struct {
						Stamp uint32 `json:"update_ts"`
					}
				}
				if json.Unmarshal(raw, &msg) != nil {
					return
				}
				if msg.Method == "" {
					continue
				}
				if busy {
					return
				}
				stamp = msg.Params.Stamp
				answer, _ := json.Marshal(map[string]any{"id": msg.ID, "result": map[string]int{"code": 0}})
				s.WriteToUDP(key.encode(12, 1, answer), from)
				if msg.Method == "miIO.unsub" {
					unsub <- true
					return
				}
			}
		}()
		c, err := dial(s.LocalAddr().(*net.UDPAddr).AddrPort(), key, 12)
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		got := ""
		err = c.Listen(ctx, nil, func(v string) { got = v; cancel() })
		cancel()
		c.Close()
		if busy {
			if err != occupied {
				t.Fatal(err)
			}
		} else if err != nil || got != "sample" {
			t.Fatal(err, got)
		} else {
			select {
			case <-unsub:
			case <-time.After(time.Second):
				t.Fatal("subscription left open")
			}
		}
	}
}
