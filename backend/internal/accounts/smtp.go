// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package accounts

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"mime"
	"net"
	"net/smtp"
	"strings"
	"time"
)

type SMTPConfig struct {
	Address, Mode, Username, Password, From string
}

// NewSMTP returns a sender that requires verified TLS before authentication.
func NewSMTP(cfg SMTPConfig) (func(context.Context, string, string) error, error) {
	host, port, err := net.SplitHostPort(cfg.Address)
	if err != nil || host == "" || port == "" ||
		(cfg.Mode != "starttls" && cfg.Mode != "tls") || cfg.Username == "" || cfg.Password == "" {
		return nil, errors.New("configure SMTP address, TLS mode, username and password")
	}
	from, err := emailAddress(cfg.From)
	if err != nil {
		return nil, errors.New("configure QQG_SMTP_FROM as a single sender address")
	}
	config := &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}
	dialer := &net.Dialer{Timeout: 3 * time.Second}
	return func(ctx context.Context, to, code string) error {
		ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		var conn net.Conn
		var err error
		if cfg.Mode == "tls" {
			conn, err = (&tls.Dialer{NetDialer: dialer, Config: config}).DialContext(ctx, "tcp", cfg.Address)
		} else {
			conn, err = dialer.DialContext(ctx, "tcp", cfg.Address)
		}
		if err != nil {
			return err
		}
		defer conn.Close()
		deadline, _ := ctx.Deadline()
		if err := conn.SetDeadline(deadline); err != nil {
			return err
		}
		stop := context.AfterFunc(ctx, func() { conn.Close() })
		defer stop()
		client, err := smtp.NewClient(conn, host)
		if err != nil {
			return err
		}
		if cfg.Mode == "starttls" {
			if ok, _ := client.Extension("STARTTLS"); !ok {
				return errors.New("SMTP submission requires STARTTLS")
			}
			if err := client.StartTLS(config); err != nil {
				return err
			}
		}
		if err := client.Auth(smtp.PlainAuth("", cfg.Username, cfg.Password, host)); err != nil {
			return err
		}
		if err := client.Mail(from); err != nil {
			return err
		}
		if err := client.Rcpt(to); err != nil {
			return err
		}
		writer, err := client.Data()
		if err != nil {
			return err
		}
		body := "Код входа в QueerQueerGo: " + code + "\r\nКод действует 10 минут.\r\n" +
			"Если код был запрошен без твоего участия, просто проигнорируй это письмо.\r\n"
		encoded := base64.StdEncoding.EncodeToString([]byte(body))
		var lines strings.Builder
		for len(encoded) > 76 {
			lines.WriteString(encoded[:76] + "\r\n")
			encoded = encoded[76:]
		}
		lines.WriteString(encoded + "\r\n")
		if _, err := fmt.Fprintf(writer, "From: %s\r\nTo: %s\r\nDate: %s\r\nMessage-ID: <%s@%s>\r\n"+
			"Subject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n"+
			"Content-Transfer-Encoding: base64\r\n\r\n%s", from, to, time.Now().UTC().Format(time.RFC1123Z),
			secret(), from[strings.LastIndexByte(from, '@')+1:], mime.BEncoding.Encode("UTF-8", "Код входа в QueerQueerGo"),
			lines.String()); err != nil {
			return err
		}
		if err := writer.Close(); err != nil {
			return err
		}
		// DATA was acknowledged. QUIT does not change delivery status.
		_ = client.Quit()
		return nil
	}, nil
}
