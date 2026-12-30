package jobs

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"fenlow/backend/internal/lib"
)

type EmailArgs struct {
	Payload []byte `json:"payload"`
}

func (EmailArgs) Kind() string { return "send_email" }

type EmailMessage struct {
	To                 string `json:"to"`
	Subject            string `json:"subject"`
	Body               string `json:"body"`
	VerificationUserID string `json:"verificationUserId,omitempty"`
	CorrelationID      string `json:"correlationId,omitempty"`
}

type EmailQueue struct {
	Client *river.Client[pgx.Tx]
	Key    []byte
}

func (q *EmailQueue) Enqueue(ctx context.Context, tx pgx.Tx, message EmailMessage) error {
	raw, err := json.Marshal(message)
	if err != nil {
		return err
	}
	encrypted, err := lib.Seal(q.Key, raw)
	if err != nil {
		return err
	}
	_, err = q.Client.InsertTx(ctx, tx, EmailArgs{Payload: encrypted}, nil)
	if err != nil {
		return fmt.Errorf("enqueue email: %w", err)
	}
	return nil
}

type EmailSender interface {
	Enqueue(context.Context, pgx.Tx, EmailMessage) error
}
