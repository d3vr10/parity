package mailer

import (
	"context"
	"fmt"
	"log/slog"
	"net/smtp"
	"strings"
)

type Sender interface {
	SendMagicLink(ctx context.Context, to, link string) error
	Configured() bool
}

type Log struct {
	Log *slog.Logger
}

func (l *Log) Configured() bool { return false }

func (l *Log) SendMagicLink(_ context.Context, to, link string) error {
	if l.Log != nil {
		l.Log.Info("email magic link (SMTP not configured)", "to", to, "link", link)
	}
	return nil
}

type SMTP struct {
	Host string
	Port string
	User string
	Pass string
	From string
}

func (s *SMTP) Configured() bool {
	return s.Host != "" && s.From != ""
}

func (s *SMTP) SendMagicLink(_ context.Context, to, link string) error {
	addr := s.Host + ":" + s.Port
	if s.Port == "" {
		addr = s.Host + ":587"
	}
	body := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: Sign in to Parity\r\n\r\nOpen this link to sign in (expires soon):\r\n\r\n%s\r\n", s.From, to, link)
	var auth smtp.Auth
	if s.User != "" {
		auth = smtp.PlainAuth("", s.User, s.Pass, s.Host)
	}
	return smtp.SendMail(addr, auth, s.From, []string{to}, []byte(body))
}

func New(host, port, user, pass, from string, log *slog.Logger) Sender {
	s := &SMTP{Host: strings.TrimSpace(host), Port: strings.TrimSpace(port), User: user, Pass: pass, From: strings.TrimSpace(from)}
	if s.Configured() {
		return s
	}
	return &Log{Log: log}
}
