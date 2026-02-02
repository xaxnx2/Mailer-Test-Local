package service

import (
	"fmt"
	"net/smtp"
)

type Mailer interface {
	SendVerification(to, link string) error
}

type mailtrapMailer struct {
	auth smtp.Auth
}

func NewMailtrapMailer(user, pass string) Mailer {
	return &mailtrapMailer{
		auth: smtp.PlainAuth("", user, pass, "sandbox.smtp.mailtrap.io"),
	}
}

func (m *mailtrapMailer) SendVerification(to, link string) error {
	from := "noreply@myapp.com"
	subject := "Subject: Verify Your Account\n"
	mime := "MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\n\n"
	body := fmt.Sprintf("<html><body><h1>Welcome!</h1><a href='%s'>Click here to verify</a></body></html>", link)

	msg := []byte(subject + mime + body)
	return smtp.SendMail("sandbox.smtp.mailtrap.io:2525", m.auth, from, []string{to}, msg)
}
