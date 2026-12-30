// Package miio implements the local UDP transport for an already paired device.
package miio

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5" // Required by the existing miIO wire format.
	"crypto/rand"
	"crypto/subtle"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/netip"
	"time"
)

const port = 54321

var be = binary.BigEndian
var invalid = errors.New("M40 не подтвердил ответ. Проверьте устройство и токен.")
var offline = errors.New("Нет ответа M40. Проверьте адрес и подключение к локальной сети.")

type Token [16]byte

func Parse(s string) (Token, error) {
	var t Token
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != 16 || bytes.Equal(b, make([]byte, 16)) || bytes.Equal(b, bytes.Repeat([]byte{255}, 16)) {
		return t, errors.New("Нужен токен miIO из 32 шестнадцатеричных символов.")
	}
	copy(t[:], b)
	return t, nil
}

func (t Token) block() (cipher.Block, []byte) {
	key := md5.Sum(t[:])
	iv := md5.Sum(append(key[:], t[:]...))
	block, _ := aes.NewCipher(key[:])
	return block, iv[:]
}
func (t Token) digest(p []byte) []byte {
	h := md5.New()
	h.Write(p[:16])
	h.Write(t[:])
	h.Write(p[32:])
	return h.Sum(nil)
}
func (t Token) encode(id, stamp uint32, body []byte) []byte {
	n := aes.BlockSize - len(body)%aes.BlockSize
	p := make([]byte, 32+len(body)+n)
	be.PutUint16(p, 0x2131)
	be.PutUint16(p[2:], uint16(len(p)))
	be.PutUint32(p[8:], id)
	be.PutUint32(p[12:], stamp)
	copy(p[32:], body)
	copy(p[32+len(body):], bytes.Repeat([]byte{byte(n)}, n))
	block, iv := t.block()
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(p[32:], p[32:])
	copy(p[16:32], t.digest(p))
	return p
}
func header(p []byte) bool {
	return len(p) >= 32 && be.Uint16(p) == 0x2131 && int(be.Uint16(p[2:])) == len(p)
}
func (t Token) decode(id uint32, p []byte) ([]byte, error) {
	if !header(p) || len(p) < 48 || len(p)%16 != 0 || be.Uint32(p[8:]) != id || subtle.ConstantTimeCompare(t.digest(p), p[16:32]) != 1 {
		return nil, invalid
	}
	block, iv := t.block()
	data := p[32:]
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(data, data)
	n := int(data[len(data)-1])
	if n < 1 || n > 16 || !bytes.Equal(data[len(data)-n:], bytes.Repeat([]byte{byte(n)}, n)) {
		return nil, invalid
	}
	return bytes.TrimRight(data[:len(data)-n], "\x00"), nil
}
func hello() []byte { return append([]byte{0x21, 0x31, 0, 32}, bytes.Repeat([]byte{255}, 28)...) }
func identity(p []byte) uint32 {
	if len(p) != 32 || !header(p) {
		return 0
	}
	id := be.Uint32(p[8:])
	if id == 0xffffffff {
		return 0
	}
	return id
}

type Client struct {
	conn  *net.UDPConn
	key   Token
	ID    uint32
	stamp uint32
	start time.Time
}

func Dial(addr netip.Addr, key Token, expected uint32) (*Client, error) {
	return dial(netip.AddrPortFrom(addr, port), key, expected)
}
func dial(addr netip.AddrPort, key Token, expected uint32) (*Client, error) {
	c, err := net.DialUDP("udp4", nil, net.UDPAddrFromAddrPort(addr))
	if err != nil {
		return nil, offline
	}
	c.SetDeadline(time.Now().Add(1800 * time.Millisecond))
	if _, err = c.Write(hello()); err != nil {
		c.Close()
		return nil, offline
	}
	var b [64]byte
	n, err := c.Read(b[:])
	id := identity(b[:n])
	if err != nil || id == 0 {
		c.Close()
		return nil, offline
	}
	if expected != 0 && expected != id {
		c.Close()
		return nil, errors.New("По этому адресу другое устройство.")
	}
	return &Client{c, key, id, be.Uint32(b[12:]), time.Now()}, nil
}
func (c *Client) Close() { c.conn.Close() }

// Each request is sent once. A lost acknowledgement must never replay an action.
func (c *Client) Call(method string, params, out any) error {
	var rnd [4]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return invalid
	}
	id := be.Uint32(rnd[:])%999999 + 1
	data, err := json.Marshal(map[string]any{"id": id, "method": method, "params": params})
	if err != nil || len(data) > 60000 {
		return invalid
	}
	p := c.key.encode(c.ID, c.stamp+uint32(time.Since(c.start)/time.Second)+1, data)
	c.conn.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err := c.conn.Write(p); err != nil {
		return offline
	}
	buf := make([]byte, 65535)
	for {
		n, err := c.conn.Read(buf)
		if err != nil {
			return offline
		}
		raw, err := c.key.decode(c.ID, buf[:n])
		if err != nil {
			return err
		}
		var r struct {
			ID     uint32
			Result json.RawMessage
			Error  json.RawMessage
		}
		if json.Unmarshal(raw, &r) != nil {
			return invalid
		}
		if r.ID != id {
			continue
		}
		if len(r.Error) > 0 && string(r.Error) != "null" {
			return errors.New("Устройство отклонило запрос.")
		}
		if len(r.Result) == 0 || string(r.Result) == "null" || json.Unmarshal(r.Result, out) != nil {
			return invalid
		}
		return nil
	}
}
