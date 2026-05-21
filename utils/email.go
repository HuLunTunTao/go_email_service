package utils

import (
	"fmt"
	"net/smtp"
)

func SendEmail(to string, code string) {
    body, _ := RenderTemplate("verification.html", map[string]string{
        "Name": to,
        "Code": code,
    })

    msg := "MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\n\n" + body

    smtpCfg := AppConfig.SMTP
    smtp.SendMail(
        fmt.Sprintf("%s:%d", smtpCfg.Host, smtpCfg.Port),
        smtp.PlainAuth("", smtpCfg.Email, smtpCfg.Password, smtpCfg.Host),
        smtpCfg.Email,
        []string{to},
        []byte(msg),
    )
}