package queries

import (
	"context"

	"fenlow/backend/internal/dtos"
	"fenlow/backend/internal/repositories"

	"github.com/google/uuid"
)

func AttachMessageDetails(ctx context.Context, store *repositories.Store, workspace, conversation uuid.UUID, messages []dtos.Message) error {
	ids := make([]uuid.UUID, 0, len(messages))
	for _, message := range messages {
		ids = append(ids, message.ID)
	}
	reactions, err := repositories.MessageReactions(ctx, store, workspace, conversation, ids)
	if err != nil {
		return err
	}
	attachments, err := repositories.MessageAttachments(ctx, store, workspace, conversation, ids)
	if err != nil {
		return err
	}
	for i := range messages {
		messages[i].Reactions = reactions[messages[i].ID]
		messages[i].Attachments = attachments[messages[i].ID]
	}
	return nil
}
