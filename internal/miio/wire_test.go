package miio

import (
	"bytes"
	"encoding/json"
	"net"
	"net/netip"
	"testing"
	"time"
)

func TestWire(t *testing.T) {
	var tok Token
	for i := range tok {
		tok[i] = byte(i)
	}
	for i := 0; i <= 36; i++ {
		data := bytes.Repeat([]byte{42}, i)
		p := tok.encode(123, 456, data)
		fake := bytes.Clone(p)
		fake[20] ^= 1
		if _, err := tok.decode(123, fake); err == nil {
			t.Fatal("accepted bad checksum")
		}
		if _, err := tok.decode(321, p); err == nil {
			t.Fatal("accepted wrong ID")
		}
		b, err := tok.decode(123, p)
		if err != nil || !bytes.Equal(b, data) {
			t.Fatal("roundtrip", i, err)
		}
	}
}
func TestLAN(t *testing.T) {
	p := netip.MustParsePrefix("10.22.3.15/23")
	if broadcast(p).String() != "10.22.3.255" {
		t.Fatal("wrong broadcast")
	}
	for _, ip := range []string{"10.22.2.0", "10.22.3.15", "10.22.3.255", "10.22.4.10", "127.0.0.1", "1.1.1.1"} {
		if valid(p, netip.MustParseAddr(ip)) {
			t.Fatal(ip)
		}
	}
	if !valid(p, netip.MustParseAddr("10.22.2.30")) {
		t.Fatal("private IP")
	}
	if identity(hello()) != 0 {
		t.Fatal("own echo treated as device")
	}
}
func TestUDP(t *testing.T) {
	s, e := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	s.SetDeadline(time.Now().Add(4 * time.Second))
	key := Token{7}
	go func() {
		b := make([]byte, 4096)
		n, from, err := s.ReadFromUDP(b)
		if err != nil || !bytes.Equal(b[:n], hello()) {
			return
		}
		be.PutUint32(b[8:], 20)
		s.WriteToUDP(b[:n], from)
		n, from, err = s.ReadFromUDP(b)
		if err != nil {
			return
		}
		raw, err := key.decode(20, b[:n])
		if err != nil {
			return
		}
		var msg struct {
			ID     uint32
			Method string
		}
		if json.Unmarshal(raw, &msg) != nil || msg.Method != "miIO.info" {
			return
		}
		for _, id := range []uint32{msg.ID + 1, msg.ID} {
			resp, _ := json.Marshal(map[string]any{"id": id, "result": map[string]any{"value": id == msg.ID}})
			s.WriteToUDP(key.encode(20, 12, resp), from)
		}
	}()
	c, e := dial(s.LocalAddr().(*net.UDPAddr).AddrPort(), key, 20)
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	var result struct{ Value bool }
	if c.Call("miIO.info", []int{}, &result) != nil || !result.Value {
		t.Fatal("response mismatch")
	}
}
