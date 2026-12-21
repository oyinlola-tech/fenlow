-- name: GetConversationMembership :one
SELECT cm.* FROM conversation_members cm JOIN conversations c ON c.id = cm.conversation_id
JOIN workspace_members wm ON wm.workspace_id = c.workspace_id AND wm.user_id = cm.user_id
WHERE c.workspace_id = sqlc.arg(workspace_id) AND c.id = sqlc.arg(conversation_id) AND cm.user_id = sqlc.arg(user_id);

-- name: AllocateMessageSequence :one
UPDATE conversations SET next_sequence = next_sequence + 1
WHERE workspace_id = sqlc.arg(workspace_id) AND id = sqlc.arg(conversation_id) RETURNING (next_sequence - 1)::bigint AS sequence;

-- name: InsertMessageEvent :exec
INSERT INTO message_outbox(workspace_id, conversation_id, message_id, event_type)
VALUES ($1, $2, $3, $4);

-- name: GetConversationMessage :one
SELECT * FROM workspace_messages WHERE workspace_id = sqlc.arg(workspace_id) AND conversation_id = sqlc.arg(conversation_id) AND id = sqlc.arg(message_id);

-- name: ListConversationMessages :many
SELECT * FROM workspace_messages WHERE workspace_id = sqlc.arg(workspace_id) AND conversation_id = sqlc.arg(conversation_id) AND sequence > sqlc.arg(after_sequence)
ORDER BY sequence LIMIT 100;

-- name: LockMessageOutbox :many
SELECT * FROM message_outbox WHERE published_at IS NULL
ORDER BY created_at, id LIMIT 100 FOR UPDATE SKIP LOCKED;

-- name: MarkMessageEventPublished :exec
UPDATE message_outbox SET published_at = now() WHERE id = $1;

-- name: UpdateConversationCursor :execrows
INSERT INTO conversation_cursors(conversation_id, user_id, delivered_sequence, read_sequence)
SELECT id, sqlc.arg(user_id), sqlc.arg(delivered_sequence), sqlc.arg(read_sequence) FROM conversations
WHERE id = sqlc.arg(conversation_id) AND workspace_id = sqlc.arg(workspace_id) AND sqlc.arg(delivered_sequence)::bigint < next_sequence AND sqlc.arg(read_sequence)::bigint <= sqlc.arg(delivered_sequence)::bigint
AND sqlc.arg(delivered_sequence)::bigint >= 0 AND sqlc.arg(read_sequence)::bigint >= 0
ON CONFLICT (conversation_id, user_id) DO UPDATE SET
delivered_sequence = GREATEST(conversation_cursors.delivered_sequence, EXCLUDED.delivered_sequence),
read_sequence = GREATEST(conversation_cursors.read_sequence, EXCLUDED.read_sequence), updated_at = now();

-- name: ListConversationCursors :many
SELECT cc.* FROM conversation_cursors cc JOIN conversations c ON c.id = cc.conversation_id
JOIN conversation_members cm ON cm.conversation_id = c.id AND cm.user_id = cc.user_id
WHERE c.workspace_id = $1 AND c.id = $2;

-- name: CreateConversation :one
INSERT INTO conversations(workspace_id, kind, name) VALUES ($1, $2, $3) RETURNING *;

-- name: AddConversationMember :exec
INSERT INTO conversation_members(conversation_id, user_id, role) VALUES ($1, $2, $3)
ON CONFLICT DO NOTHING;

-- name: RemoveConversationMember :execrows
DELETE FROM conversation_members WHERE conversation_id = $1 AND user_id = $2 AND role <> 'owner';

-- name: GetConversation :one
SELECT * FROM conversations WHERE workspace_id = $1 AND id = $2;

-- name: ListUserConversations :many
SELECT c.* FROM conversations c JOIN conversation_members cm ON cm.conversation_id = c.id
JOIN workspace_members wm ON wm.workspace_id = c.workspace_id AND wm.user_id = cm.user_id
WHERE c.workspace_id = $1 AND cm.user_id = $2 ORDER BY c.created_at DESC, c.id;

-- name: CountUnreadMessages :one
SELECT count(*) FROM workspace_messages m
LEFT JOIN conversation_cursors cc ON cc.conversation_id = m.conversation_id AND cc.user_id = sqlc.arg(user_id)
WHERE m.conversation_id = sqlc.arg(conversation_id) AND m.sender_id <> sqlc.arg(user_id)
AND m.sequence > COALESCE(cc.read_sequence, 0);

-- name: GetConversationCursor :one
SELECT * FROM conversation_cursors WHERE conversation_id = $1 AND user_id = $2;

-- name: GetMessagingPrivacy :one
SELECT show_presence FROM messaging_privacy WHERE user_id = $1;

-- name: SetMessagingPrivacy :exec
INSERT INTO messaging_privacy(user_id, show_presence) VALUES ($1, $2)
ON CONFLICT (user_id) DO UPDATE SET show_presence = EXCLUDED.show_presence, updated_at = now();

-- name: ListVisibleConversationMembers :many
SELECT cm.user_id FROM conversation_members cm JOIN messaging_privacy p ON p.user_id = cm.user_id
JOIN conversations c ON c.id = cm.conversation_id
JOIN workspace_members wm ON wm.workspace_id = c.workspace_id AND wm.user_id = cm.user_id
WHERE c.workspace_id = sqlc.arg(workspace_id) AND c.id = sqlc.arg(conversation_id) AND p.show_presence = true;
