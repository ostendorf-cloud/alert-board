// SPDX-License-Identifier: Elastic-2.0

// Package mail delivers the account messages through an operator's SMTP relay.
package mail

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"time"

	accounts "github.com/ostendorf-cloud/accounts-go"

	"github.com/ostendorf-cloud/alert-board/internal/config"
)

// Relay bounds the number of messages waiting or in flight.
type Relay struct {
	settings config.SMTP
	origin   string
	logger   *slog.Logger
	jobs     chan func(context.Context)
	roots    *x509.CertPool
}

// New builds a relay without starting any workers.
func New(settings config.SMTP, origin string, logger *slog.Logger) *Relay {
	return &Relay{settings: settings, origin: origin, logger: logger, jobs: make(chan func(context.Context), 32)}
}

// Config leaves password recovery disabled.
func (r *Relay) Config() *accounts.MailConfig {
	if r.settings.Host == "" {
		return nil
	}
	return &accounts.MailConfig{Mail: r, Submit: r.submit}
}

func (r *Relay) submit(job func(context.Context)) bool {
	select {
	case r.jobs <- job:
		return true
	default:
		return false
	}
}

// Run handles queued jobs until shutdown.
func (r *Relay) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case job := <-r.jobs:
			attempt, cancel := context.WithTimeout(ctx, 20*time.Second)
			job(attempt)
			cancel()
		}
	}
}

func (r *Relay) render(m accounts.Message) (string, string) {
	expiry := m.ExpiresAt.UTC().Format("2006-01-02 15:04 UTC")
	switch m.Purpose {
	case accounts.Confirmation:
		return "Alert Board · Confirm email / E-Mail-Adresse bestätigen", fmt.Sprintf("Confirm your email address before requesting account deletion.\nBestätige deine E-Mail-Adresse, bevor du die Löschung deines Kontos beantragst.\n\n%s/account/confirm-email#%s\n\nValid until / Gültig bis %s", r.origin, m.Token, expiry)
	case accounts.DeletionConfirmation:
		return "Alert Board · Delete account? / Konto löschen?", fmt.Sprintf("Open the link and confirm to delete your account. Nothing changes without your confirmation. If someone else requested deletion, withdraw the request in Settings and secure your account.\n\nÖffne den Link und bestätige die Löschung deines Kontos. Ohne deine Bestätigung bleibt alles erhalten. Hast du die Löschung nicht beantragt, ziehe den Antrag in den Einstellungen zurück und sichere dein Konto.\n\n%s/account/deletion#%s\n\nValid until / Gültig bis %s", r.origin, m.Token, expiry)
	case accounts.DeletionCompleted:
		return "Alert Board · Account deleted / Konto gelöscht", "Your Alert Board account has been deleted.\nDein Konto bei Alert Board wurde gelöscht."
	case accounts.NewSignIn, accounts.PasswordReset, accounts.EmailSignIn, accounts.InvitationMail, accounts.InvitationConfirmation:
		return "", ""
	default:
		return "", ""
	}
}

// Send reports only the stage. A relay response may contain the message or address.
func (r *Relay) Send(ctx context.Context, m accounts.Message) error {
	if m.Purpose == accounts.NewSignIn {
		return nil
	}
	stage := "compose"
	subject, body := r.render(m)
	if subject != "" {
		var buf bytes.Buffer
		fmt.Fprintf(&buf, "From: %s\r\nTo: %s\r\nDate: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: quoted-printable\r\nAuto-Submitted: auto-generated\r\n\r\n", r.settings.From.String(), (&mail.Address{Address: m.Recipient}).String(), time.Now().UTC().Format(time.RFC1123Z), mime.QEncoding.Encode("utf-8", subject))
		enc := quotedprintable.NewWriter(&buf)
		if _, err := enc.Write([]byte(body)); err == nil && enc.Close() == nil {
			stage = r.deliver(ctx, m.Recipient, buf.Bytes())
		}
	}
	if stage == "" {
		return nil
	}
	r.logger.ErrorContext(ctx, "account mail failed", "purpose", m.Purpose, "stage", stage)
	return errors.New("account mail failed at " + stage)
}

func (r *Relay) deliver(ctx context.Context, to string, data []byte) string {
	s := r.settings
	var dialer net.Dialer
	raw, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(s.Host, s.Port))
	if err != nil {
		return "connect"
	}
	defer func() { _ = raw.Close() }()
	stop := context.AfterFunc(ctx, func() { _ = raw.Close() })
	defer stop()
	if end, ok := ctx.Deadline(); ok && raw.SetDeadline(end) != nil {
		return "deadline"
	}
	cfg := &tls.Config{ServerName: s.Host, RootCAs: r.roots, MinVersion: tls.VersionTLS12}
	conn := raw
	if s.TLS == "tls" {
		secure := tls.Client(raw, cfg)
		if secure.HandshakeContext(ctx) != nil {
			return "TLS"
		}
		conn = secure
	}
	client, err := smtp.NewClient(conn, s.Host)
	if err != nil || client.Hello("localhost") != nil {
		return "greeting"
	}
	if s.TLS != "tls" {
		if ok, _ := client.Extension("STARTTLS"); !ok || client.StartTLS(cfg) != nil {
			return "STARTTLS"
		}
	}
	if s.User != "" && client.Auth(smtp.PlainAuth("", string(s.User), string(s.Password), s.Host)) != nil {
		return "login"
	}
	if client.Mail(s.From.Address) != nil || client.Rcpt(to) != nil {
		return "envelope"
	}
	w, err := client.Data()
	if err != nil {
		return "data"
	}
	if _, err = w.Write(data); err != nil || w.Close() != nil {
		return "send"
	}
	_ = client.Quit()
	return ""
}
