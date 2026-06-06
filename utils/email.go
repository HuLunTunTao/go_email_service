package utils

import (
	"crypto/tls"
	"fmt"
	"log"
	"net/smtp"
)

func SendEmail(to string, code string) {
	body, _ := RenderTemplate("verification.html", map[string]string{
		"Name": to,
		"Code": code,
	})

	msg := []byte("MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\n\n" + body)

	smtpCfg := AppConfig.SMTP
	err := sendMail(smtpCfg.Host, smtpCfg.Port, smtpCfg.Email, smtpCfg.Password, to, msg)
	if err != nil {
		log.Printf("[SMTP] 向 %s 发送邮件验证码失败: %v", to, err)
	} else {
		log.Printf("[SMTP] 向 %s 发送邮件验证码 %s 成功", to, code)
	}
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
