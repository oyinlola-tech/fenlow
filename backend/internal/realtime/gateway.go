package realtime

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/middleware"
	"fenlow/backend/internal/repositories"
	auth "fenlow/backend/internal/services/auth/queries"
	"fenlow/backend/internal/services/messaging/queries"
)

type Gateway struct {
	Store  *repositories.Store
	Redis  *redis.Client
	Origin string
	slots  chan struct{}
}

func New(store *repositories.Store, cache *redis.Client, origin string) *Gateway {
	return &Gateway{Store: store, Redis: cache, Origin: strings.TrimRight(origin, "/"),
		slots: make(chan struct{}, constants.MessageSocketConnections)}
}

func (g *Gateway) authenticated(ctx context.Context, token string, actor uuid.UUID) bool {
	id, err := auth.SessionUser(ctx, g.Store, token)
	return err == nil && id == actor
}

func (g *Gateway) ServeConversation(w http.ResponseWriter, r *http.Request, workspace, conversation, actor uuid.UUID) {
	origin := r.Header.Get("Origin")
	if (origin != "" && origin != g.Origin) || (origin == "" && !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ")) {
		http.Error(w, "origin denied", http.StatusForbidden)
		return
	}
	token := middleware.SessionToken(r)
	if !g.authenticated(r.Context(), token, actor) || queries.RequireConversation(r.Context(), g.Store, workspace, conversation, actor) != nil {
		http.Error(w, "access denied", http.StatusForbidden)
		return
	}
	select {
	case g.slots <- struct{}{}:
		defer func() { <-g.slots }()
	default:
		http.Error(w, "connection limit reached", http.StatusServiceUnavailable)
		return
	}
	sub := g.Redis.Subscribe(r.Context(), Channel(workspace, conversation))
	defer func() { _ = sub.Close() }()
	if _, err := sub.Receive(r.Context()); err != nil {
		http.Error(w, "realtime unavailable", http.StatusServiceUnavailable)
		return
	}
	upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }, HandshakeTimeout: constants.MessageSocketWriteTimeout}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer func() { _ = conn.Close() }()
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	conn.SetReadLimit(constants.MessageSocketReadLimit)
	_ = conn.SetReadDeadline(time.Now().Add(constants.MessageSocketReadTimeout))
	conn.SetPongHandler(func(string) error { return conn.SetReadDeadline(time.Now().Add(constants.MessageSocketReadTimeout)) })
	incoming := make(chan ClientFrame, 8)
	go readFrames(ctx, cancel, conn, incoming)
	connection := uuid.New()
	g.touchPresence(ctx, workspace, conversation, actor, connection)
	defer g.leavePresence(context.Background(), workspace, conversation, actor, connection)
	g.serve(ctx, conn, sub.Channel(), incoming, workspace, conversation, actor, token, connection)
}

func readFrames(ctx context.Context, cancel context.CancelFunc, conn *websocket.Conn, frames chan<- ClientFrame) {
	defer cancel()
	for {
		var frame ClientFrame
		if err := conn.ReadJSON(&frame); err != nil {
			return
		}
		select {
		case frames <- frame:
		case <-ctx.Done():
			return
		default:
			return
		}
	}
}

func writeFrame(conn *websocket.Conn, value any) error {
	if err := conn.SetWriteDeadline(time.Now().Add(constants.MessageSocketWriteTimeout)); err != nil {
		return err
	}
	return conn.WriteJSON(value)
}

func decodeEvent(payload string, workspace, conversation uuid.UUID) (Event, bool) {
	var event Event
	err := json.Unmarshal([]byte(payload), &event)
	return event, err == nil && event.ID != uuid.Nil && event.WorkspaceID == workspace && event.ConversationID == conversation
}

var errFrame = errors.New("invalid frame")
