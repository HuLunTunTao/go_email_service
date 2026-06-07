package utils

import (
	"crypto/tls"
	"fmt"
	"log"
	"mime"
	"net/smtp"
	"strings"
)

const defaultVerificationSubject = "【禾易遗】校园邮箱验证码"

func SendEmail(to string, code string) {
	body, _ := RenderTemplate("verification.html", map[string]string{
		"Name": to,
		"Code": code,
	})

	smtpCfg := AppConfig.SMTP
	subject := smtpCfg.Subject
	if strings.TrimSpace(subject) == "" {
		subject = defaultVerificationSubject
	}
	msg := buildHTMLMessage(smtpCfg.Email, to, subject, body)

	err := sendMail(smtpCfg.Host, smtpCfg.Port, smtpCfg.Email, smtpCfg.Password, to, msg)
	if err != nil {
		log.Printf("[SMTP] 向 %s 发送邮件验证码失败: %v", to, err)
	} else {
		log.Printf("[SMTP] 向 %s 发送邮件验证码 %s 成功", to, code)
	}
}

func buildHTMLMessage(from string, to string, subject string, body string) []byte {
	encodedSubject := mime.QEncoding.Encode("UTF-8", sanitizeHeaderValue(subject))
	encodedFromName := mime.QEncoding.Encode("UTF-8", "禾易遗")
	headers := []string{
		"From: " + encodedFromName + " <" + sanitizeHeaderValue(from) + ">",
		"To: " + sanitizeHeaderValue(to),
		"Subject: " + encodedSubject,
		"MIME-Version: 1.0",
		"Content-Type: text/html; charset=UTF-8",
		"Content-Transfer-Encoding: 8bit",
	}
	return []byte(strings.Join(headers, "\r\n") + "\r\n\r\n" + body)
}

func sanitizeHeaderValue(value string) string {
	return strings.NewReplacer("\r", "", "\n", "").Replace(value)
}

func sendMail(host string, port int, from string, password string, to string, msg []byte) error {
	addr := fmt.Sprintf("%s:%d", host, port)
	auth := smtp.PlainAuth("", from, password, host)

	if port == 465 {
		return sendMailWithImplicitTLS(addr, host, auth, from, []string{to}, msg)
	}

	return smtp.SendMail(addr, auth, from, []string{to}, msg)
}

func sendMailWithImplicitTLS(addr string, host string, auth smtp.Auth, from string, to []string, msg []byte) error {
	conn, err := tls.Dial("tcp", addr, &tls.Config{ServerName: host})
	if err != nil {
		return err
	}
	defer conn.Close()

	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	defer client.Quit()

	if err := client.Auth(auth); err != nil {
		return err
	}
	if err := client.Mail(from); err != nil {
		return err
	}
	for _, recipient := range to {
		if err := client.Rcpt(recipient); err != nil {
			return err
		}
	}

	writer, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := writer.Write(msg); err != nil {
		writer.Close()
		return err
	}
	return writer.Close()
}
