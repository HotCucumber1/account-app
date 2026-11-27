package mailer

import (
	"context"
	"crypto/tls"
	"fmt"
	"mime"
	"net"
	"net/smtp"
	"time"

	"notification/internal/notification/app"
)

type Config struct {
	Host     string
	Port     int
	From     string
	Username string
	Password string
	Timeout  time.Duration
}

func New(conf Config) app.Mailer {
	return &smtpMailer{
		conf: conf,
	}
}

type smtpMailer struct {
	conf Config
}

func (m *smtpMailer) Send(ctx context.Context, recipient, subject, body string) error {
	connection, err := m.connect(ctx)
	if err != nil {
		return err
	}
	defer func() {
		_ = connection.Close()
	}()

	client, err := m.secure(connection)
	if err != nil {
		return err
	}
	defer func() {
		_ = client.Close()
	}()

	return m.deliver(client, m.message(recipient, subject, body), recipient)
}

func (m *smtpMailer) connect(ctx context.Context) (net.Conn, error) {
	dialer := net.Dialer{Timeout: m.conf.Timeout}
	connection, err := dialer.DialContext(ctx, "tcp", m.address())
	if err != nil {
		return nil, fmt.Errorf("connect to SMTP server: %w", err)
	}

	deadline := time.Now().Add(m.conf.Timeout)
	if ctxDeadline, ok := ctx.Deadline(); ok && ctxDeadline.Before(deadline) {
		deadline = ctxDeadline
	}
	_ = connection.SetDeadline(deadline)
	return connection, nil
}

func (m *smtpMailer) secure(connection net.Conn) (*smtp.Client, error) {
	client, err := smtp.NewClient(connection, m.conf.Host)
	if err != nil {
		return nil, fmt.Errorf("create SMTP client: %w", err)
	}
	if ok, _ := client.Extension("STARTTLS"); ok {
		if err = client.StartTLS(&tls.Config{ServerName: m.conf.Host}); err != nil {
			_ = client.Close()
			return nil, fmt.Errorf("start TLS: %w", err)
		}
	}
	if m.conf.Username != "" {
		auth := smtp.PlainAuth("", m.conf.Username, m.conf.Password, m.conf.Host)
		if err = client.Auth(auth); err != nil {
			_ = client.Close()
			return nil, fmt.Errorf("authenticate: %w", err)
		}
	}
	return client, nil
}

func (m *smtpMailer) deliver(client *smtp.Client, message, recipient string) error {
	if err := client.Mail(m.conf.From); err != nil {
		return fmt.Errorf("set sender: %w", err)
	}
	if err := client.Rcpt(recipient); err != nil {
		return fmt.Errorf("set recipient: %w", err)
	}

	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("start message: %w", err)
	}
	if _, err = writer.Write([]byte(message)); err != nil {
		_ = writer.Close()
		return fmt.Errorf("write message: %w", err)
	}
	if err = writer.Close(); err != nil {
		return fmt.Errorf("finish message: %w", err)
	}
	if err = client.Quit(); err != nil {
		return fmt.Errorf("close SMTP session: %w", err)
	}
	return nil
}

func (m *smtpMailer) message(recipient, subject, body string) string {
	return fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n%s\r\n",
		m.conf.From, recipient, mime.QEncoding.Encode("utf-8", subject), body,
	)
}

func (m *smtpMailer) address() string {
	return fmt.Sprintf("%s:%d", m.conf.Host, m.conf.Port)
}
