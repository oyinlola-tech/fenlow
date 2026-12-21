package realtime

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/middleware"
	"fenlow/backend/internal/services/messaging/queries"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

func NotificationChannel(user uuid.UUID) string {
	return "fenlow:notifications:" + user.String()
}

func (g *Gateway) ServeNotifications(w http.ResponseWriter, r *http.Request, actor uuid.UUID) {
	origin := r.Header.Get("Origin")
	if (origin != "" && origin != g.Origin) || (origin == "" && !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ")) {
		http.Error(w, "origin denied", http.StatusForbidden)
		return
	}
	token := middleware.SessionToken(r)
	if !g.authenticated(r.Context(), token, actor) {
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
	sub := g.Redis.Subscribe(r.Context(), NotificationChannel(actor))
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
	go func() {
		defer cancel()
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()
	ticker := time.NewTicker(constants.MessageSocketHeartbeat)
	defer ticker.Stop()
	if writeFrame(conn, ServerFrame{Type: "connected"}) != nil {
		return
	}
	events := sub.Channel()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if !g.authenticated(ctx, token, actor) {
				return
			}
			if conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(constants.MessageSocketWriteTimeout)) != nil {
				return
			}
		case item, ok := <-events:
			if !ok || !g.authenticated(ctx, token, actor) {
				return
			}
			var event Event
			if json.Unmarshal([]byte(item.Payload), &event) != nil || event.Type != "notification.created" || event.ID == uuid.Nil {
				continue
			}
			if queries.RequireConversation(ctx, g.Store, event.WorkspaceID, event.ConversationID, actor) != nil {
				continue
			}
			if writeFrame(conn, ServerFrame{Type: event.Type, Event: &event}) != nil {
				return
			}
		}
	}
}
