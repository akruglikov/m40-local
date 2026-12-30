package miio

import (
	"net"
	"net/netip"
	"sort"
	"time"
)

type Found struct {
	IP string
	ID uint32
}

// Set once before starting the embedded server. Android supplies the Wi-Fi
// interface through ConnectivityManager, including on networks without WAN.
var phoneNetwork *netip.Prefix

func SetPhoneNetwork(p netip.Prefix)      { phoneNetwork = &p }
func Broadcast(p netip.Prefix) netip.Addr { return broadcast(p) }
func networks() []netip.Prefix {
	if phoneNetwork != nil {
		if !phoneNetwork.IsValid() {
			return nil
		}
		return []netip.Prefix{*phoneNetwork}
	}
	var out []netip.Prefix
	list, _ := net.Interfaces()
	for _, i := range list {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagBroadcast == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			p, err := netip.ParsePrefix(a.String())
			if err == nil && p.Addr().Is4() && p.Addr().IsPrivate() && p.Bits() >= 8 && p.Bits() < 31 {
				out = append(out, p)
			}
		}
	}
	return out
}
func Local(ip netip.Addr) bool {
	for _, p := range networks() {
		if valid(p, ip) {
			return true
		}
	}
	return false
}
func broadcast(p netip.Prefix) netip.Addr {
	a := p.Addr().As4()
	be.PutUint32(a[:], be.Uint32(a[:])|(^uint32(0)>>p.Bits()))
	return netip.AddrFrom4(a)
}
func valid(p netip.Prefix, ip netip.Addr) bool {
	return ip.IsPrivate() && p.Contains(ip) && ip != p.Addr() && ip != p.Masked().Addr() && ip != broadcast(p)
}

// Discovery only broadcasts the standard miIO hello. A reply is not proof of model or ownership.
func Discover() []Found {
	nets := networks()
	results := make(chan []Found, len(nets))
	for _, p := range nets {
		go func() {
			var found []Found
			defer func() { results <- found }()
			c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: p.Addr().AsSlice()})
			if err != nil {
				return
			}
			defer c.Close()
			c.SetDeadline(time.Now().Add(1700 * time.Millisecond))
			if _, err = c.WriteToUDPAddrPort(hello(), netip.AddrPortFrom(broadcast(p), port)); err != nil {
				return
			}
			var buf [64]byte
			for len(found) < 128 {
				n, from, err := c.ReadFromUDPAddrPort(buf[:])
				if err != nil {
					break
				}
				ip := from.Addr().Unmap()
				if id := identity(buf[:n]); id != 0 && from.Port() == port && valid(p, ip) {
					found = append(found, Found{ip.String(), id})
				}
			}
		}()
	}
	out := []Found{}
	seen := map[string]bool{}
	for range nets {
		for _, f := range <-results {
			if !seen[f.IP] {
				out = append(out, f)
				seen[f.IP] = true
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].IP < out[j].IP })
	return out
}
