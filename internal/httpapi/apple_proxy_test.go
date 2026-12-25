package httpapi

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"slices"
	"testing"
)

func TestApplePushProxyAnswers(t *testing.T) {
	const apple = "web.push.apple.com"
	const v4 = "198.18.3.250"
	const v6 = "2001:2::299"
	for _, tc := range []struct {
		name, host, network string
		ips, want           []string
	}{
		{"v4-first", apple, "tcp", []string{v4, v6}, []string{v4}},
		{"v6-first", apple, "tcp", []string{v6, v4}, []string{v4}},
		{"multiple", apple, "tcp", []string{v6, v4, "198.19.1.1"}, []string{v4, "198.19.1.1"}},
		{"only-v6", apple, "tcp", []string{v6}, nil},
		{"v6-required", apple, "tcp6", []string{v4, v6}, nil},
		{"other-host", "fcm.googleapis.com", "tcp", []string{v4, v6}, nil},
		{"mixed-private", apple, "tcp", []string{v6, v4, "10.0.0.1"}, nil},
		{"mixed-loopback", apple, "tcp", []string{v4, v6, "::1"}, nil},
		{"mixed-ordinary", apple, "tcp", []string{"17.1.1.1", v6}, nil},
		{"normal", apple, "tcp", []string{"17.1.1.1", "2606:4700::1111"}, []string{"17.1.1.1", "2606:4700::1111"}},
		{"v4-alone", apple, "tcp", []string{v4}, []string{v4}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var tried []string
			resolve := func(_ context.Context, netw, q string) ([]netip.Addr, error) {
				if q != tc.host+"." || netw != "ip" {
					t.Fatal("unexpected lookup")
				}
				var addrs []netip.Addr
				for _, ip := range tc.ips {
					addrs = append(addrs, netip.MustParseAddr(ip))
				}
				return addrs, nil
			}
			dial := func(_ context.Context, network, addr string) (net.Conn, error) {
				host, port, err := net.SplitHostPort(addr)
				if err != nil || port != "443" || network != tc.network {
					t.Fatal("unexpected destination")
				}
				tried = append(tried, host)
				return nil, errors.New("simulated connection error")
			}
			_, err := dialPush(context.Background(), tc.network, tc.host+":443", resolve, dial)
			if err == nil || !slices.Equal(tried, tc.want) {
				t.Fatalf("dialed %v, want %v, error=%v", tried, tc.want, err)
			}
		})
	}
}
