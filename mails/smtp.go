package mails

import (
	"context"
	"crypto/tls"
	"fmt"
	"go.laravel.com/mail"
	"net"
	"net/smtp"
	"strings"
	"time"
)

type SMTP struct {
	Host, Port, Username, Password string
	Local                          bool
}

func (s SMTP) Send(ctx context.Context, email *mail.Email) error {
	data, err := email.MIME(ctx)
	if err != nil {
		return err
	}
	connection, err := (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, "tcp", net.JoinHostPort(s.Host, s.Port))
	if err != nil {
		return err
	}
	defer connection.Close()
	deadline := time.Now().Add(15 * time.Second)
	if limit, ok := ctx.Deadline(); ok && limit.Before(deadline) {
		deadline = limit
	}
	_ = connection.SetDeadline(deadline)
	stop := context.AfterFunc(ctx, func() { _ = connection.Close() })
	defer stop()
	client, err := smtp.NewClient(connection, s.Host)
	if err != nil {
		return err
	}
	defer client.Close()
	if ok, _ := client.Extension("STARTTLS"); ok {
		if err := client.StartTLS(&tls.Config{ServerName: s.Host, MinVersion: tls.VersionTLS12}); err != nil {
			return err
		}
	} else if !s.Local {
		return fmt.Errorf("SMTP server must support STARTTLS")
	}
	if s.Username != "" {
		if err := client.Auth(smtp.PlainAuth("", s.Username, s.Password, s.Host)); err != nil {
			return err
		}
	}
	if err := client.Mail(email.From.Email); err != nil {
		return err
	}
	for _, group := range [][]mail.Address{email.To, email.CC, email.BCC} {
		for _, address := range group {
			if err := client.Rcpt(address.Email); err != nil {
				return err
			}
		}
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := writer.Write(data); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	if err := client.Quit(); err != nil && !strings.Contains(err.Error(), "closed") {
		return err
	}
	return nil
}
