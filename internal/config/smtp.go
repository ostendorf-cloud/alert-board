// SPDX-License-Identifier: Elastic-2.0

package config

import (
	"cmp"
	"net/mail"
	"os"
	"strconv"
	"strings"
	"unicode"

	"github.com/ostendorf-cloud/alert-board/internal/product"
	"github.com/ostendorf-cloud/alert-board/internal/secret"
)

// SMTP configures the optional relay for account confirmations.
type SMTP struct {
	Host, Port, TLS string
	User, Password  secret.String
	From            mail.Address
}

func (r *reader) smtp() SMTP {
	host := r.value("SMTP_HOST")
	if host == "" {
		for _, key := range []string{"PORT", "TLS", "FROM", "USER", "PASSWORD", "PASSWORD_FILE"} {
			if r.value("SMTP_"+key) != "" {
				r.fail("SMTP_HOST", "is required with other mail settings")
				break
			}
		}
		return SMTP{}
	}
	s := SMTP{Host: host, Port: cmp.Or(r.value("SMTP_PORT"), "587"), TLS: cmp.Or(r.value("SMTP_TLS"), "starttls"), User: secret.String(r.value("SMTP_USER")), Password: secret.String(r.value("SMTP_PASSWORD"))}
	if len(host) > 253 {
		r.fail("SMTP_HOST", "needs a host name")
	}
	for label := range strings.SplitSeq(host, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' || strings.Trim(label, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-") != "" {
			r.fail("SMTP_HOST", "needs a host name without a port")
			break
		}
	}
	if port, err := strconv.ParseUint(s.Port, 10, 16); err != nil || port == 0 {
		r.fail("SMTP_PORT", "must be between 1 and 65535")
	}
	if s.TLS != "starttls" && s.TLS != "tls" {
		r.fail("SMTP_TLS", "must be starttls or tls")
	}
	if file := r.value("SMTP_PASSWORD_FILE"); file != "" {
		if s.Password != "" {
			r.fail("SMTP_PASSWORD", "set only one password source")
		} else {
			data, err := os.ReadFile(file) //nolint:gosec // The operator names the file.
			if err != nil {
				r.fail("SMTP_PASSWORD_FILE", "cannot read the password file")
			}
			s.Password = secret.String(strings.TrimRight(string(data), "\r\n"))
			if s.Password == "" {
				r.fail("SMTP_PASSWORD_FILE", "needs a password")
			}
		}
	}
	if (s.User == "") != (s.Password == "") {
		r.fail("SMTP_USER", "set both user and password or neither")
	}
	raw := r.value("SMTP_FROM")
	from, err := mail.ParseAddress(raw)
	if err != nil || strings.ContainsFunc(raw+from.Address+from.Name, unicode.IsControl) {
		r.fail("SMTP_FROM", "needs one sender address")
	} else {
		s.From = *from
		if strings.TrimSpace(s.From.Name) == "" {
			s.From.Name = product.DisplayName
		}
	}
	return s
}
