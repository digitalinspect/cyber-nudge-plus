package service

import (
	"fmt"
	"net/smtp"
	"os"
	"strings"
)

type EmailService struct {
	smtpHost string
	smtpPort string
	from     string
	password string
	enabled  bool
}

func NewEmailService() *EmailService {
	host := os.Getenv("SMTP_HOST")
	port := os.Getenv("SMTP_PORT")
	from := os.Getenv("SMTP_FROM")
	pass := os.Getenv("SMTP_PASSWORD")
	return &EmailService{
		smtpHost: host,
		smtpPort: port,
		from:     from,
		password: pass,
		enabled:  host != "" && port != "" && from != "" && pass != "",
	}
}

func (s *EmailService) SendEmail(to []string, subject, body string) error {
	if !s.enabled {
		fmt.Printf("[EMAIL MOCK] To: %s | Subject: %s\n", strings.Join(to, ", "), subject)
		return nil
	}

	msg := []byte("To: " + strings.Join(to, ", ") + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"Content-Type: text/html; charset=UTF-8\r\n\r\n" +
		body + "\r\n")

	addr := s.smtpHost + ":" + s.smtpPort
	auth := smtp.PlainAuth("", s.from, s.password, s.smtpHost)
	return smtp.SendMail(addr, auth, s.from, to, msg)
}

func (s *EmailService) SendNudgeEmail(to, title, message string) error {
	subject := "Cyber Security Nudge: " + title
	body := fmt.Sprintf("<h2>%s</h2><p>%s</p><p><em>Stay secure!</em></p>", title, message)
	return s.SendEmail([]string{to}, subject, body)
}

func (s *EmailService) SendPolicyReviewReminder(to []string, policyTitle string) error {
	subject := "Policy Review Required: " + policyTitle
	body := fmt.Sprintf("<p>The policy <strong>%s</strong> is due for review. Please log in to the platform to review and update it.</p>", policyTitle)
	return s.SendEmail(to, subject, body)
}

func (s *EmailService) IsEnabled() bool {
	return s.enabled
}
