// SPDX-License-Identifier: Elastic-2.0

package windkraft

import (
	"context"
	"crypto/x509"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/ostendorf-cloud/alert-board/internal/secret"
)

func TestAddresses(t *testing.T) {
	t.Parallel()
	for _, s := range strings.Fields("0.1.1.1 127.0.0.1 10.1.1.1 172.16.0.1 192.168.0.1 169.254.1.1 100.64.0.0 100.127.255.255 192.0.0.1 192.0.2.1 192.88.99.1 198.18.0.1 198.51.100.1 203.0.113.1 224.1.1.1 240.0.0.1 :: ::1 fe80::1 fc00::1 ff02::1 2001::1 2001:db8::1 2002::1 3fff::1 64:ff9b::1 64:ff9b:1::1 2606:4700::1%eth0") {
		ip := netip.MustParseAddr(s)
		if public(ip) || ip.Is4() && public(netip.MustParseAddr("::ffff:"+s)) {
			t.Error(s)
		}
	}
	for _, s := range strings.Fields("100.63.255.255 100.128.0.0 8.8.8.8 ::ffff:8.8.8.8 2606:4700::1") {
		if !public(netip.MustParseAddr(s)) {
			t.Error(s)
		}
	}
	for _, s := range []string{"http://example.org", "https://u@host", "https://host?", "https://host#", "https://:443"} {
		if _, ok := Server(s, "wkp_test"); ok {
			t.Error(s)
		}
	}
	if got, ok := Server("https://EXAMPLE.org:443/Case/", "wkp_test"); !ok || got != "https://example.org/Case" {
		t.Error(got)
	}
	if _, ok := Server("https://example.org", "wkp_ bad"); ok {
		t.Error("accepted a malformed token")
	}
}

func TestCalls(t *testing.T) {
	t.Setenv("HTTPS_PROXY", "http://127.0.0.1:1")
	const token secret.String = "wkp_test"
	for _, tc := range []struct {
		status             int
		body, reason, link string
	}{
		{201, `{"number":1,"web_url":"https://example.org"}`, "", "https://example.org"},
		{201, `{"number":1,"web_url":"http://example.org"}`, "", "http://example.org"},
		{201, `{"number":1,"web_url":"javascript:alert(1)"}`, "", ""},
		{201, `{"number":1,"web_url":"/tasks"}`, "", ""},
		{201, `{"number":1,"web_url":false}`, "", ""},
		{201, `{"number":1}`, "", ""},
		{201, "{}", "unclear", ""},
		{201, "bad", "unclear", ""},
		{302, "", "unclear", ""},
		{500, "", "unclear", ""},
		{401, "", "invalid", ""},
		{403, "", "forbidden", ""},
		{422, "", "refused", ""},
		{429, "", "limited", ""},
	} {
		t.Run(fmt.Sprint(tc.status), func(t *testing.T) {
			srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/v1/tasks" {
					t.Error("followed a redirect")
				}
				w.Header().Set("Location", "/other")
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			t.Cleanup(srv.Close)
			roots := x509.NewCertPool()
			roots.AddCert(srv.Certificate())
			o := Options{Roots: roots}
			if _, err := New(o).Create(t.Context(), srv.URL, token, Draft{}); err == nil || err.Error() != "unreachable" {
				t.Fatal(err)
			}
			o.Allow = netip.Addr.IsLoopback
			task, err := New(o).Create(t.Context(), srv.URL, token, Draft{})
			if (err == nil) != (tc.reason == "") || err != nil && err.Error() != tc.reason || task.URL != tc.link {
				t.Errorf("task %v error %v", task, err)
			}
		})
	}
}

// A lookup before dialing cannot establish which IP the next lookup will return.
func TestChangedAddress(t *testing.T) {
	t.Parallel()
	var lookups, requests atomic.Int32
	srv := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { requests.Add(1) }))
	t.Cleanup(srv.Close)
	roots := x509.NewCertPool()
	roots.AddCert(srv.Certificate())
	resolver := &net.Resolver{PreferGo: true, Dial: func(context.Context, string, string) (net.Conn, error) {
		client, server := net.Pipe()
		go func() {
			defer func() { _ = server.Close() }()
			var size [2]byte
			if _, err := io.ReadFull(server, size[:]); err != nil {
				return
			}
			query := make([]byte, binary.BigEndian.Uint16(size[:]))
			if _, err := io.ReadFull(server, query); err != nil {
				return
			}
			// Keep the question, drop EDNS and add one answer for IPv4.
			end := 12
			for query[end] != 0 {
				end += 1 + int(query[end])
			}
			end += 5
			answer := query[:end]
			answer[2], answer[3], answer[11] = 0x81, 0x80, 0
			if binary.BigEndian.Uint16(answer[end-4:]) == 1 {
				ip := []byte{127, 0, 0, 1}
				if lookups.Add(1) == 1 {
					ip = []byte{8, 8, 8, 8}
				}
				answer[7] = 1
				answer = append(answer, 0xc0, 12, 0, 1, 0, 1, 0, 0, 0, 0, 0, 4)
				answer = append(answer, ip...)
			}
			if len(answer) > 65535 {
				return
			}
			binary.BigEndian.PutUint16(size[:], uint16(len(answer))) //nolint:gosec // The length is checked above.
			_, _ = server.Write(append(size[:], answer...))
		}()
		return client, nil
	}}
	const name = "example.com"
	first, err := resolver.LookupHost(t.Context(), name)
	if err != nil || len(first) != 1 || first[0] != "8.8.8.8" {
		t.Fatalf("first lookup %v %v", first, err)
	}
	c := New(Options{Resolver: resolver, Roots: roots})
	for _, host := range []string{name, name, "127.0.0.1", "[::1]", "[::ffff:10.0.0.1]"} {
		_, err := c.Projects(t.Context(), strings.Replace(srv.URL, "127.0.0.1", host, 1), "wkp_test")
		if err == nil || err.Error() != "unreachable" {
			t.Errorf("address %s: %v", host, err)
		}
	}
	if lookups.Load() < 3 || requests.Load() != 0 {
		t.Error("expected fresh resolution and no requests")
	}
}
