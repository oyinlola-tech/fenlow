package realtime

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/messagingdbgen"
)

func presenceKey(workspace, conversation, user uuid.UUID) string {
	return "fenlow:presence:" + workspace.String() + ":" + conversation.String() + ":" + user.String()
}

func (g *Gateway) visiblePresence(ctx context.Context, user uuid.UUID) bool {
	visible, err := messagingdbgen.New(g.Store.Pool).GetMessagingPrivacy(ctx, user)
	return err == nil && visible
}

func (g *Gateway) touchPresence(ctx context.Context, workspace, conversation, user, connection uuid.UUID) {
	if !g.visiblePresence(ctx, user) {
		return
	}
	key := presenceKey(workspace, conversation, user)
	now := time.Now().UTC()
	expires := now.Add(constants.MessageSocketReadTimeout)
	pipe := g.Redis.TxPipeline()
	pipe.ZRemRangeByScore(ctx, key, "-inf", formatMillis(now))
	pipe.ZAdd(ctx, key, redis.Z{Score: float64(expires.UnixMilli()), Member: connection.String()})
	pipe.Expire(ctx, key, 2*constants.MessageSocketReadTimeout)
	pipe.Set(ctx, key+":seen", now.UnixMilli(), 7*24*time.Hour)
	_, err := pipe.Exec(ctx)
	if err == nil {
		g.publishEphemeral(ctx, Event{ID: uuid.New(), Type: "presence.online", WorkspaceID: workspace,
			ConversationID: conversation, UserID: user, ExpiresAt: expires.UnixMilli()})
	}
}

func (g *Gateway) leavePresence(ctx context.Context, workspace, conversation, user, connection uuid.UUID) {
	key := presenceKey(workspace, conversation, user)
	g.Redis.ZRem(ctx, key, connection.String())
	if !g.visiblePresence(ctx, user) {
		return
	}
	n, err := g.Redis.ZCount(ctx, key, formatMillis(time.Now()), "+inf").Result()
	if err == nil && n == 0 {
		g.publishEphemeral(ctx, Event{ID: uuid.New(), Type: "presence.offline", WorkspaceID: workspace,
			ConversationID: conversation, UserID: user, ExpiresAt: time.Now().UnixMilli()})
	}
}

func formatMillis(t time.Time) string {
	return strconv.FormatInt(t.UnixMilli(), 10)
}

type Presence struct {
	UserID   uuid.UUID `json:"userId"`
	Online   bool      `json:"online"`
	LastSeen int64     `json:"lastSeen"`
}

func (g *Gateway) Presence(ctx context.Context, workspace, conversation uuid.UUID) ([]Presence, error) {
	ids, err := messagingdbgen.New(g.Store.Pool).ListVisibleConversationMembers(ctx, messagingdbgen.ListVisibleConversationMembersParams{
		WorkspaceID: workspace, ConversationID: conversation,
	})
	if err != nil {
		return nil, err
	}
	result := make([]Presence, 0, len(ids))
	for _, id := range ids {
		key := presenceKey(workspace, conversation, id)
		count, err := g.Redis.ZCount(ctx, key, formatMillis(time.Now()), "+inf").Result()
		if err != nil {
			return nil, err
		}
		seen, err := g.Redis.Get(ctx, key+":seen").Int64()
		if err != nil && !errors.Is(err, redis.Nil) {
			return nil, err
		}
		result = append(result, Presence{UserID: id, Online: count > 0, LastSeen: seen})
	}
	return result, nil
}
