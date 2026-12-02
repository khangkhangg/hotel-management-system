package invoices

import (
	"errors"
	"net"
	"net/http"
	"syscall"
	"time"
)

var cgnat = &net.IPNet{IP: net.IPv4(100, 64, 0, 0), Mask: net.CIDRMask(10, 32)}

// privateIP reports whether an address is on the hotel's own network or the server's (loopback, LAN, link-local, carrier-grade NAT).
func privateIP(s string) bool {
	ip := net.ParseIP(s)
	return ip == nil || ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsUnspecified() || cgnat.Contains(ip)
}

// PublicClient is publicClient for other packages that fetch an address a hotel typed in.
func PublicClient() *http.Client { return publicClient() }

// publicClient only connects to public addresses. It checks the address actually dialled, so a name that points inside is refused too.
func publicClient() *http.Client {
	d := &net.Dialer{Timeout: 10 * time.Second, Control: func(_, address string, _ syscall.RawConn) error {
		host, _, err := net.SplitHostPort(address)
		if err != nil || privateIP(host) {
			return errors.New("the address is on a private network")
		}
		return nil
	}}
	return &http.Client{Timeout: 30 * time.Second, Transport: &http.Transport{DialContext: d.DialContext}}
}
