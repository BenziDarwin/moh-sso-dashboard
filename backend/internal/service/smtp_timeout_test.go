package service

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/moh-sso-dashboard/internal/config"
	logger "github.com/moh-sso-dashboard/internal/log"
	"github.com/moh-sso-dashboard/internal/model"
)

// An SMTP server that accepts the connection but never answers must not hold
// the worker: SMTP_CONNECT_TIMEOUT bounds the wait.
func TestSMTPServiceAppliesConfiguredTimeouts(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			defer conn.Close() // hold the connection open without a greeting
		}
	}()

	cfg := &config.Config{}
	cfg.SMTP.Host = "127.0.0.1"
	cfg.SMTP.Port = listener.Addr().(*net.TCPAddr).Port
	cfg.SMTP.FromEmail = "noreply@example.org"
	cfg.SMTP.FromName = "Portal"
	cfg.SMTP.ConnectTimeout = 200 * time.Millisecond
	cfg.SMTP.SendTimeout = 200 * time.Millisecond
	smtp, err := NewSMTPService(cfg, nil, logger.NewLogger())
	if err != nil {
		t.Fatal(err)
	}

	started := time.Now()
	err = smtp.Send(context.Background(), model.Message{
		To:       []model.Address{{Email: "user@example.org"}},
		Subject:  "Hello",
		TextBody: "Hello",
	})
	if err == nil {
		t.Fatal("send to a silent server succeeded")
	}
	if elapsed := time.Since(started); elapsed > 3*time.Second {
		t.Fatalf("send waited %s; the configured timeouts were not applied", elapsed)
	}
}

func TestSMTPTimeoutsFallBackToDefaults(t *testing.T) {
	connect, send := smtpTimeouts(0, -time.Second)
	if connect != 10*time.Second || send != 15*time.Second {
		t.Fatalf("defaults = %s, %s; want 10s, 15s", connect, send)
	}
}
