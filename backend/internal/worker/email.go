package worker

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"os"
	"strings"

	"github.com/rs/zerolog/log"
)

type NoopEmailSender struct{}

func (s *NoopEmailSender) SendEmail(ctx context.Context, to string, subject string, body string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	log.Info().Str("to", to).Str("subject", subject).Msg("[DEV] email would be sent")
	return nil
}

type SMTPEmailSender struct {
	host     string
	port     string
	username string
	password string
	from     string
	useTLS   bool
}

func NewEmailSenderFromEnv() EmailSender {
	host := os.Getenv("EP_SMTP_HOST")
	if host == "" {
		return &NoopEmailSender{}
	}
	port := os.Getenv("EP_SMTP_PORT")
	if port == "" {
		port = "587"
	}
	return &SMTPEmailSender{
		host:     host,
		port:     port,
		username: os.Getenv("EP_SMTP_USERNAME"),
		password: os.Getenv("EP_SMTP_PASSWORD"),
		from:     envOrDefault("EP_SMTP_FROM", os.Getenv("EP_SMTP_USERNAME")),
		useTLS:   strings.EqualFold(os.Getenv("EP_SMTP_TLS"), "true"),
	}
}

func (s *SMTPEmailSender) SendEmail(ctx context.Context, to string, subject string, body string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	address := net.JoinHostPort(s.host, s.port)
	auth := smtp.PlainAuth("", s.username, s.password, s.host)
	message := []byte("From: " + s.from + "\r\n" +
		"To: " + to + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"Content-Type: text/plain; charset=UTF-8\r\n\r\n" +
		body)

	if s.useTLS {
		return s.sendWithTLS(address, auth, to, message)
	}
	return smtp.SendMail(address, auth, s.from, []string{to}, message)
}

func (s *SMTPEmailSender) sendWithTLS(address string, auth smtp.Auth, to string, message []byte) error {
	conn, err := tls.Dial("tcp", address, &tls.Config{ServerName: s.host, MinVersion: tls.VersionTLS12})
	if err != nil {
		return fmt.Errorf("connecting to SMTP over TLS: %w", err)
	}
	defer conn.Close()

	client, err := smtp.NewClient(conn, s.host)
	if err != nil {
		return fmt.Errorf("creating SMTP client: %w", err)
	}
	defer client.Close()

	if auth != nil {
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("authenticating SMTP client: %w", err)
		}
	}
	if err := client.Mail(s.from); err != nil {
		return fmt.Errorf("setting SMTP sender: %w", err)
	}
	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("setting SMTP recipient: %w", err)
	}
	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("opening SMTP data writer: %w", err)
	}
	if _, err := writer.Write(message); err != nil {
		_ = writer.Close()
		return fmt.Errorf("writing SMTP message: %w", err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("closing SMTP data writer: %w", err)
	}
	return client.Quit()
}

func envOrDefault(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
