// SPDX-License-Identifier: Elastic-2.0

package mail

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log/slog"
	"net"
	"net/http/httptest"
	"net/mail"
	"net/textproto"
	"strings"
	"testing"
	"time"

	accounts "github.com/ostendorf-cloud/accounts-go"

	"github.com/ostendorf-cloud/alert-board/internal/config"
)

// serve accepts one connection. It never echoes client data to the test log.
func serve(listener net.Listener, cert tls.Certificate, mode string) string {
	conn, err := listener.Accept()
	if err != nil {
		return ""
	}
	defer func() { _ = conn.Close() }()
	if conn.SetDeadline(time.Now().Add(5*time.Second)) != nil {
		return ""
	}
	secure := func() {
		conn = tls.Server(conn, &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12})
	}
	if mode == "tls" {
		secure()
	}
	c := textproto.NewConn(conn)
	if mode == "hang" {
		_, _ = c.ReadLine()
		return ""
	}
	exchange := func(reply, prefix string) bool {
		if c.PrintfLine("%s", reply) != nil {
			return false
		}
		line, err := c.ReadLine()
		return err == nil && strings.HasPrefix(line, prefix)
	}
	if !exchange("220 relay", "EHLO") {
		return ""
	}
	if mode == "plain" {
		_ = c.PrintfLine("250 AUTH PLAIN")
		return ""
	}
	if mode == "starttls" {
		if !exchange("250-hello\r\n250 STARTTLS", "STARTTLS") || c.PrintfLine("220 go") != nil {
			return ""
		}
		secure()
		c = textproto.NewConn(conn)
		if line, err := c.ReadLine(); err != nil || !strings.HasPrefix(line, "EHLO") {
			return ""
		}
	}
	if !exchange("250-hello\r\n250 AUTH PLAIN", "AUTH PLAIN ") || !exchange("235 OK", "MAIL FROM:<sender@example.org>") || !exchange("250 OK", "RCPT TO:<reader@example.org>") || !exchange("250 OK", "DATA") || c.PrintfLine("354 send") != nil {
		return ""
	}
	data, err := c.ReadDotBytes()
	if err != nil || !exchange("250 accepted", "QUIT") {
		return ""
	}
	_ = c.PrintfLine("221 bye")
	return string(data)
}

func TestDelivery(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"tls", "starttls", "plain", "hang"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			server := httptest.NewTLSServer(nil)
			t.Cleanup(server.Close)
			listener, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = listener.Close() })
			result := make(chan string, 1)
			go func() { result <- serve(listener, server.TLS.Certificates[0], mode) }()
			host, port, err := net.SplitHostPort(listener.Addr().String())
			if err != nil {
				t.Fatal(err)
			}
			var logs bytes.Buffer
			relay := New(config.SMTP{Host: host, Port: port, TLS: mode, User: "user", Password: "sample", From: mail.Address{Name: "Büro", Address: "sender@example.org"}}, "https://app.example.org", slog.New(slog.NewTextHandler(&logs, nil)))
			relay.roots = x509.NewCertPool()
			relay.roots.AddCert(server.Certificate())
			timeout := 3 * time.Second
			if mode == "hang" {
				timeout = 200 * time.Millisecond
			}
			ctx, cancel := context.WithTimeout(t.Context(), timeout)
			defer cancel()
			msg := accounts.Message{Purpose: accounts.DeletionConfirmation, Recipient: "reader@example.org", Token: "sample-proof"}
			err = relay.Send(ctx, msg)
			data := <-result
			if mode == "plain" || mode == "hang" {
				if err == nil || logs.Len() == 0 || strings.ContainsAny(logs.String()+fmt.Sprint(err), "@") || strings.Contains(logs.String()+fmt.Sprint(err), msg.Token) {
					t.Fatal("unsafe or missing failure")
				}
				return
			}
			if err != nil || !strings.Contains(data, "From: =?utf-8?") || !strings.Contains(data, "/account/deletion#sample-proof") || !strings.Contains(data, "G=C3=BCltig") {
				t.Errorf("delivery failed: %v", err)
			}
		})
	}
}

func TestMailPolicy(t *testing.T) {
	t.Parallel()
	relay := New(config.SMTP{Host: "relay.example.org"}, "https://app.example.org", slog.New(slog.DiscardHandler))
	if err := relay.Send(t.Context(), accounts.Message{Purpose: accounts.NewSignIn}); err != nil {
		t.Error(err)
	}
	if err := relay.Send(t.Context(), accounts.Message{Purpose: accounts.PasswordReset}); err == nil {
		t.Error("unexpected mail purpose accepted")
	}
	for range cap(relay.jobs) {
		if !relay.submit(func(context.Context) {}) {
			t.Fatal("queue full too early")
		}
	}
	if relay.submit(func(context.Context) {}) {
		t.Fatal("overfilled queue")
	}
}
