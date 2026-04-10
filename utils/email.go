package utils

import (
	"os"
	"strconv"

	"gopkg.in/gomail.v2"
)

func SendOTPEmail(to string, otp string) error {

	host := os.Getenv("SMTP_HOST")
	portStr := os.Getenv("SMTP_PORT")
	email := os.Getenv("SMTP_EMAIL")
	password := os.Getenv("SMTP_PASSWORD")

	port, err := strconv.Atoi(portStr)
	if err != nil {
		return err
	}

	m := gomail.NewMessage()

	m.SetHeader("From", email)
	m.SetHeader("To", to)
	m.SetHeader("Subject", "Your OTP Code")
	m.SetBody("text/plain", "Your OTP is: "+otp)

	d := gomail.NewDialer(
		host,
		port,
		email,
		password,
	)

	return d.DialAndSend(m)
}
