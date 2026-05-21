package utils

import (
	"net/smtp"
)

func SendEmail(to string,code string){
	body,_:=RenderTemplate("verfication.html",map[string]string{
		"Name":to,
		"Code":code,
	})

	msg := "MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\n\n" + body

    smtp.SendMail(
        "smtp.example.com:587",
        smtp.PlainAuth("", "your@email.com", "password", "smtp.example.com"),
        "your@email.com",
        []string{to},
        []byte(msg),
    )
}