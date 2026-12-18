package service

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"log"
	"net"
	"net/mail"
	"net/smtp"
	"strconv"
	"strings"
	"time"
)

// DevLogMailer logs verification and password reset URLs in development mode instead of sending real emails.
type DevLogMailer struct {
	appURL string
}

func NewDevLogMailer(appURL string) *DevLogMailer {
	return &DevLogMailer{appURL: strings.TrimRight(appURL, "/")}
}

func (m *DevLogMailer) SendVerification(_ context.Context, address, name, token string) error {
	log.Printf("[DEV MAILER] Verification email for %s (%s): %s", safeBodyValue(name), address, VerificationURL(m.appURL, token))
	return nil
}

func (m *DevLogMailer) SendPasswordReset(_ context.Context, address, name, token string) error {
	log.Printf("[DEV MAILER] Password reset email for %s (%s): %s", safeBodyValue(name), address, PasswordResetURL(m.appURL, token))
	return nil
}

type SMTPMailer struct {
	host     string
	port     int
	username string
	password string
	from     mail.Address
	appURL   string
}

func NewSMTPMailer(host string, port int, username, password, from, appURL string) (*SMTPMailer, error) {
	sender, err := mail.ParseAddress(from)
	if err != nil || sender.Address == "" || strings.ContainsAny(from, "\r\n") {
		return nil, fmt.Errorf("invalid SMTP sender address")
	}
	return &SMTPMailer{
		host:     host,
		port:     port,
		username: username,
		password: password,
		from:     *sender,
		appURL:   strings.TrimRight(appURL, "/"),
	}, nil
}

func (m *SMTPMailer) SendVerification(ctx context.Context, address, name, token string) error {
	body := fmt.Sprintf("Hello %s,\r\n\r\nVerify your RentSync email address using this link:\r\n%s\r\n\r\nThis link expires in 24 hours. If you did not create this account, you can ignore this message.\r\n",
		safeBodyValue(name), VerificationURL(m.appURL, token))
	return m.send(ctx, address, "Verify your RentSync email", body)
}

func (m *SMTPMailer) SendPasswordReset(ctx context.Context, address, name, token string) error {
	body := fmt.Sprintf("Hello %s,\r\n\r\nReset your RentSync password using this link:\r\n%s\r\n\r\nThis link expires in one hour. If you did not request a reset, you can ignore this message.\r\n",
		safeBodyValue(name), PasswordResetURL(m.appURL, token))
	return m.send(ctx, address, "Reset your RentSync password", body)
}

func (m *SMTPMailer) send(ctx context.Context, recipient, subject, body string) error {
	to, err := mail.ParseAddress(recipient)
	if err != nil || to.Address != recipient || strings.ContainsAny(recipient, "\r\n") {
		return fmt.Errorf("invalid recipient address")
	}
	address := net.JoinHostPort(m.host, strconv.Itoa(m.port))
	dialer := &net.Dialer{Timeout: 8 * time.Second}
	var conn net.Conn
	if m.port == 465 {
		tlsDialer := &tls.Dialer{
			NetDialer: dialer,
			Config:    &tls.Config{ServerName: m.host, MinVersion: tls.VersionTLS12},
		}
		conn, err = tlsDialer.DialContext(ctx, "tcp4", address)
		if err != nil {
			conn, err = tlsDialer.DialContext(ctx, "tcp", address)
		}
	} else {
		conn, err = dialer.DialContext(ctx, "tcp4", address)
		if err != nil {
			conn, err = dialer.DialContext(ctx, "tcp", address)
		}
	}
	if err != nil {
		return fmt.Errorf("connect to SMTP server: %w", err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(15 * time.Second)); err != nil {
		return err
	}
	stopCancellation := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stopCancellation()

	client, err := smtp.NewClient(conn, m.host)
	if err != nil {
		return fmt.Errorf("initialize SMTP client: %w", err)
	}
	defer client.Close()

	if m.port != 465 {
		if ok, _ := client.Extension("STARTTLS"); !ok {
			return fmt.Errorf("SMTP server does not support required STARTTLS")
		}
		if err := client.StartTLS(&tls.Config{ServerName: m.host, MinVersion: tls.VersionTLS12}); err != nil {
			return fmt.Errorf("start SMTP TLS: %w", err)
		}
	}
	if m.username != "" {
		if err := client.Auth(smtp.PlainAuth("", m.username, m.password, m.host)); err != nil {
			return fmt.Errorf("authenticate to SMTP server: %w", err)
		}
	}
	if err := client.Mail(m.from.Address); err != nil {
		return fmt.Errorf("set SMTP sender: %w", err)
	}
	if err := client.Rcpt(to.Address); err != nil {
		return fmt.Errorf("set SMTP recipient: %w", err)
	}
	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("open SMTP message: %w", err)
	}
	message := "From: " + m.from.String() + "\r\n" +
		"To: " + to.String() + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/plain; charset=UTF-8\r\n\r\n" +
		body
	if _, err := io.WriteString(writer, message); err != nil {
		_ = writer.Close()
		return fmt.Errorf("write SMTP message: %w", err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("send SMTP message: %w", err)
	}
	if err := client.Quit(); err != nil {
		return fmt.Errorf("finish SMTP session: %w", err)
	}
	return nil
}

func safeBodyValue(value string) string {
	return strings.Map(func(r rune) rune {
		if r == '\r' || r == '\n' {
			return ' '
		}
		return r
	}, value)
}
