package workers

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"

	"fenlow/backend/internal/databases/messagingdbgen"
	"fenlow/backend/internal/realtime"
	"fenlow/backend/internal/repositories"
)

func RunMessageOutbox(ctx context.Context, store *repositories.Store, cache *redis.Client) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		if err := dispatchMessages(ctx, store, cache); err != nil && ctx.Err() == nil {
			slog.Error("message outbox dispatch failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func dispatchMessages(ctx context.Context, store *repositories.Store, cache *redis.Client) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	tx, err := store.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	return dispatchLocked(ctx, tx, cache)
}

func dispatchLocked(ctx context.Context, tx pgx.Tx, cache *redis.Client) error {
	q := messagingdbgen.New(tx)
	rows, err := q.LockMessageOutbox(ctx)
	if err != nil {
		return err
	}
	for _, row := range rows {
		event := realtime.Event{ID: row.ID, Type: row.EventType, WorkspaceID: row.WorkspaceID,
			ConversationID: row.ConversationID, MessageID: row.MessageID}
		data, err := realtime.Encode(event)
		if err != nil {
			return err
		}
		if err := cache.Publish(ctx, realtime.Channel(row.WorkspaceID, row.ConversationID), data).Err(); err != nil {
			return err
		}
		if row.EventType == "message.created" {
			recipients, err := repositories.MessageNotificationRecipients(ctx, tx, row.MessageID)
			if err != nil {
				return err
			}
			notification, err := realtime.Encode(realtime.Event{ID: row.ID, Type: "notification.created",
				WorkspaceID: row.WorkspaceID, ConversationID: row.ConversationID, MessageID: row.MessageID})
			if err != nil {
				return err
			}
			if len(recipients) > 0 {
				pipeline := cache.Pipeline()
				for _, recipient := range recipients {
					pipeline.Publish(ctx, realtime.NotificationChannel(recipient), notification)
				}
				if _, err := pipeline.Exec(ctx); err != nil {
					return err
				}
			}
		}
		if err := q.MarkMessageEventPublished(ctx, row.ID); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
