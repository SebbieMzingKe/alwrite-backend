package service

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"strings"
)

type EmailService struct {
	host string
	port string
	user string
	pass string
}

func NewEmailService(host, port, user, pass string) *EmailService {
	return &EmailService{host: host, port: port, user: user, pass: pass}
}

func (s *EmailService) send(to, subject, body string) error {
	if s.host == "" || s.user == "" {
		return nil
	}

	addr := net.JoinHostPort(s.host, s.port)
	auth := smtp.PlainAuth("", s.user, s.pass, s.host)
	msg := strings.Join([]string{
		"from: Alwrite <" + s.user + ">",
		"To: " + to,
		"Subject: " + subject,
		"MIME-Version: 1.0",
		"Content-Type: text/html; charset=UTF-8",
		"",
		body,
	}, "\r\n")

	if s.port == "465" {
		return s.sendImplicitTLS(addr, auth, to, msg)
	}
	return s.sendSTARTTLS(addr, auth, to, msg)
}

func (s *EmailService) sendSTARTTLS(addr string, auth smtp.Auth, to, msg string) error {
	client, err := smtp.Dial(addr)
	if err != nil {
		return fmt.Errorf("smtp dial: %w", err)
	}

	defer client.Close()

	if err := client.StartTLS(&tls.Config{ServerName: s.host}); err != nil {
		return fmt.Errorf("starttls: %w", err)
	}

	if err := client.Auth(auth); err != nil {
		return err
	}

	if err := client.Mail(s.user); err != nil {
		return err
	}

	if err := client.Rcpt(to); err != nil {
		return err
	}

	w, err := client.Data()
	if err != nil {
		return err
	}

	if _, err := fmt.Fprintf(w, msg); err != nil {
		return err
	}
	return w.Close()
}

func (s *EmailService) sendImplicitTLS(addr string, auth smtp.Auth, to, msg string) error {
	conn, err := tls.Dial("tcp", addr, &tls.Config{ServerName: s.host})
	if err != nil {
		return fmt.Errorf("tls dial: %w", err)
	}

	client, err := smtp.NewClient(conn, s.host)
	if err != nil {
		return err
	}
	defer client.Close()

	if err := client.Auth(auth); err != nil {
		return err
	}

	if err := client.Mail(s.user); err != nil {
		return err
	}

	if err := client.Rcpt(to); err != nil {
		return err
	}

	w, err := client.Data()
	if err != nil {
		return err
	}

	if _, err := fmt.Fprintf(w, msg); err != nil {
		return err
	}
	return w.Close()
}

func (s *EmailService) SendVerification(to, name, code string) error {
	body := fmt.Sprintf(`<h2>Welcome to Alwrite, %s!</h2>
<p>Your verification code is: <strong style="font-size:24px">%s</strong></p>
<p>This code expires in 15 minutes.</p>`, name, code)
	return s.send(to, "Verify your Alwrite account", body)
}

func (s *EmailService) SendPasswordReset(to, name, code string) error {
	body := fmt.Sprintf(`<h2>Hello %s,</h2>
<p>Your password reset code is: <strong style="font-size:24px">%s</strong></p>
<p>Expires in 15 minutes. If you did not request this, ignore this email.</p>`, name, code)
	return s.send(to, "Reset your Alwrite password", body)
}

func (s *EmailService) SendCompetitionWinner(to, name, topic string) error {
	body := fmt.Sprintf(`<h2>Congratulations %s!</h2>
<p>You won the <strong>%s</strong> competition on Alwrite.</p>
<p>Points have been credited to your writer profile.</p>`, name, topic)
	return s.send(to, "You won the Alwrite competition!", body)
}
