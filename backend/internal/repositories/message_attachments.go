package repositories

import (
	"context"

	"fenlow/backend/internal/dtos"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func SetMessageAttachments(ctx context.Context, tx pgx.Tx, workspace, message uuid.UUID, files []uuid.UUID) (bool, error) {
	for index, file := range files {
		tag, err := tx.Exec(ctx, `INSERT INTO message_attachments(message_id, media_id, position)
			SELECT $1, f.id, $4 FROM media_files f
			JOIN storage_reservations r ON r.id = f.id AND r.workspace_id = f.workspace_id
			WHERE f.workspace_id = $2 AND f.id = $3 AND r.status = 'completed' `,
			message, workspace, file, index)
		if err != nil {
			return false, err
		}
		if tag.RowsAffected() != 1 {
			return false, nil
		}
	}
	return true, nil
}

func MessageAttachmentsMatch(ctx context.Context, tx pgx.Tx, message uuid.UUID, files []uuid.UUID) (bool, error) {
	rows, err := tx.Query(ctx, `SELECT media_id FROM message_attachments WHERE message_id = $1 ORDER BY position`, message)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	index := 0
	for rows.Next() {
		var file uuid.UUID
		if err := rows.Scan(&file); err != nil {
			return false, err
		}
		if index >= len(files) || files[index] != file {
			return false, nil
		}
		index++
	}
	return index == len(files), rows.Err()
}

func MessageAttachments(ctx context.Context, store *Store, workspace, conversation uuid.UUID, messages []uuid.UUID) (map[uuid.UUID][]dtos.Attachment, error) {
	result := make(map[uuid.UUID][]dtos.Attachment)
	if len(messages) == 0 {
		return result, nil
	}
	rows, err := store.Pool.Query(ctx, `SELECT a.message_id, f.id, f.filename, f.content_type, f.size_bytes
		FROM message_attachments a JOIN media_files f ON f.id = a.media_id
		JOIN workspace_messages m ON m.id = a.message_id
		WHERE m.workspace_id = $1 AND f.workspace_id = $1 AND m.conversation_id = $2
		AND m.id = ANY($3) AND m.deleted_at IS NULL ORDER BY a.position`, workspace, conversation, messages)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id uuid.UUID
		var file dtos.Attachment
		if err := rows.Scan(&id, &file.ID, &file.Filename, &file.ContentType, &file.SizeBytes); err != nil {
			return nil, err
		}
		result[id] = append(result[id], file)
	}
	return result, rows.Err()
}
