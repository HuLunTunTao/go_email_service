package utils

import (
	"fmt"
	"log"
	"net/smtp"
)

func SendEmail(to string, code string) {
    body, _ := RenderTemplate("verification.html", map[string]string{
        "Name": to,
        "Code": code,
    })

    msg := "MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\n\n" + body

    smtpCfg := AppConfig.SMTP
    err:=smtp.SendMail(
        fmt.Sprintf("%s:%d", smtpCfg.Host, smtpCfg.Port),
        smtp.PlainAuth("", smtpCfg.Email, smtpCfg.Password, smtpCfg.Host),
        smtpCfg.Email,
        []string{to},
        []byte(msg),
    )
	if err != nil {
		log.Printf("[SMTP] 向 %s 发送邮件验证码失败: %v",to, err)
	} else {
		log.Printf("[SMTP] 向 %s 发送邮件验证码 %s 成功",to,code)
	}
}