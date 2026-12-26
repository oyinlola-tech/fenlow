package jobs

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"net/smtp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"fenlow/backend/internal/configs"
	"fenlow/backend/internal/lib"
)

type EmailWorker struct {
	river.WorkerDefaults[EmailArgs]
	Config configs.Config
	Pool   *pgxpool.Pool
}

func (w *EmailWorker) Work(ctx context.Context, job *river.Job[EmailArgs]) error {
	raw, err := lib.Open(w.Config.JobKey, job.Args.Payload)
	if err != nil {
		return err
	}
	var message EmailMessage
	if err := json.Unmarshal(raw, &message); err != nil {
		return err
	}
	if message.VerificationUserID == "" {
		return sendEmail(ctx, w.Config, message)
	}
	user, err := uuid.Parse(message.VerificationUserID)
	if err != nil {
		return err
	}
	if w.Pool == nil {
		return fmt.Errorf("verification delivery audit database unavailable")
	}
	var delivered bool
	if err := w.Pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM signup_security_events WHERE delivery_job_id=$1)", job.ID).Scan(&delivered); err != nil {
		return err
	}
	if delivered {
		return nil
	}
	if err := sendEmail(ctx, w.Config, message); err != nil {
		return err
	}
	_, err = w.Pool.Exec(ctx, `INSERT INTO signup_security_events(outcome,user_id,correlation_id,delivery_job_id)
		VALUES ('verification_email_sent',$1,$2,$3) ON CONFLICT (delivery_job_id) DO NOTHING`,
		user, message.CorrelationID, job.ID)
	return err
}

func sendEmail(ctx context.Context, config configs.Config, message EmailMessage) error {
	if config.SMTPAddress == "" || config.MailFrom == "" {
		return fmt.Errorf("SMTP configuration missing")
	}
	if strings.ContainsAny(message.To+message.Subject+config.MailFrom, "\r\n") {
		return fmt.Errorf("invalid email headers")
	}
	host, _, err := net.SplitHostPort(config.SMTPAddress)
	if err != nil {
		return err
	}
	conn, err := (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, "tcp", config.SMTPAddress)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	deadline := time.Now().Add(30 * time.Second)
	if limit, ok := ctx.Deadline(); ok && limit.Before(deadline) {
		deadline = limit
	}
	if err := conn.SetDeadline(deadline); err != nil {
		return err
	}
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	defer func() { _ = client.Close() }()
	if err := client.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
		return err
	}
	if config.SMTPUser != "" {
		if err := client.Auth(smtp.PlainAuth("", config.SMTPUser, config.SMTPPassword, host)); err != nil {
			return err
		}
	}
	if err := client.Mail(config.MailFrom); err != nil {
		return err
	}
	if err := client.Rcpt(message.To); err != nil {
		return err
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	body, contentType, err := emailMIME(message, config.WebURL)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(writer, "From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: %s\r\n\r\n%s", config.MailFrom, message.To, emailSubject(message.Subject), contentType, body)
	if err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	return client.Quit()
}
