package configs

import (
	"encoding/base64"
	"fmt"
	"os"
)

type Config struct {
	DatabaseURL   string
	RedisURL      string
	Address       string
	WebURL        string
	JobKey        []byte
	SMTPAddress   string
	SMTPUser      string
	SMTPPassword  string
	MailFrom      string
	SecureCookies bool
}

func Load() (Config, error) {
	key, err := base64.StdEncoding.DecodeString(os.Getenv("FENLOW_JOB_KEY"))
	if err != nil || len(key) != 32 {
		return Config{}, fmt.Errorf("FENLOW_JOB_KEY must be a base64 encoded 32 byte key")
	}
	c := Config{
		DatabaseURL: os.Getenv("DATABASE_URL"), RedisURL: os.Getenv("REDIS_URL"),
		Address: os.Getenv("API_ADDRESS"), WebURL: os.Getenv("WEB_URL"), JobKey: key,
		SMTPAddress: os.Getenv("SMTP_ADDRESS"), SMTPUser: os.Getenv("SMTP_USER"),
		SMTPPassword: os.Getenv("SMTP_PASSWORD"), MailFrom: os.Getenv("MAIL_FROM"),
		SecureCookies: os.Getenv("COOKIE_SECURE") != "false",
	}
	if c.DatabaseURL == "" || c.RedisURL == "" || c.WebURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL, REDIS_URL and WEB_URL are required")
	}
	if c.Address == "" {
		c.Address = "127.0.0.1:8080"
	}
	return c, nil
}
