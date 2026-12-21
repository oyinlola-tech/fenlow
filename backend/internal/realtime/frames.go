package realtime

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/dtos"
	"fenlow/backend/internal/services/messaging/commands"
	"fenlow/backend/internal/services/messaging/queries"
)

type ClientFrame struct {
	Files     []uuid.UUID `json:"files"`
	Reaction  string      `json:"reaction"`
	Add       bool        `json:"add"`
	ReplyTo   uuid.UUID   `json:"replyTo"`
	MessageID uuid.UUID   `json:"messageId"`
	Type      string      `json:"type"`
	ClientID  uuid.UUID   `json:"clientId"`
	Body      string      `json:"body"`
	Delivered int64       `json:"deliveredSequence"`
	Read      int64       `json:"readSequence"`
}

type ServerFrame struct {
	UserID   string        `json:"userId,omitempty"`
	Type     string        `json:"type"`
	ClientID uuid.UUID     `json:"clientId,omitempty"`
	Message  *dtos.Message `json:"message,omitempty"`
	Event    *Event        `json:"event,omitempty"`
	Error    string        `json:"error,omitempty"`
}

func (g *Gateway) serve(ctx context.Context, conn *websocket.Conn, events <-chan *redis.Message, incoming <-chan ClientFrame, workspace, conversation, actor uuid.UUID, token string, connection uuid.UUID) {
	ticker := time.NewTicker(constants.MessageSocketHeartbeat)
	defer ticker.Stop()
	window := time.Now()
	count := 0
	authorized := func() bool {
		return g.authenticated(ctx, token, actor) && queries.RequireConversation(ctx, g.Store, workspace, conversation, actor) == nil
	}
	if writeFrame(conn, ServerFrame{Type: "connected", UserID: actor.String()}) != nil {
		return
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if !authorized() {
				return
			}
			g.touchPresence(ctx, workspace, conversation, actor, connection)
			if conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(constants.MessageSocketWriteTimeout)) != nil {
				return
			}
		case frame := <-incoming:
			if time.Since(window) >= time.Second {
				window, count = time.Now(), 0
			}
			count++
			if count > constants.MessageSocketRate || !authorized() {
				return
			}
			response := g.handleFrame(ctx, frame, workspace, conversation, actor)
			if response != nil && writeFrame(conn, response) != nil {
				return
			}
		case item, ok := <-events:
			if !ok || !authorized() {
				return
			}
			event, valid := decodeEvent(item.Payload, workspace, conversation)
			if !valid {
				continue
			}
			frame := ServerFrame{Type: event.Type, Event: &event}
			if event.Type == "message.created" || event.Type == "message.edited" || event.Type == "message.deleted" || event.Type == "message.reactions" {
				row, err := queries.ConversationMessage(ctx, g.Store, workspace, conversation, actor, event.MessageID)
				if err != nil {
					continue
				}
				message := dtos.MessageFrom(row)
				messages := []dtos.Message{message}
				if err := queries.AttachMessageDetails(ctx, g.Store, workspace, conversation, messages); err != nil {
					continue
				}
				frame.Message = &messages[0]
			}
			if writeFrame(conn, frame) != nil {
				return
			}
		}
	}
}

func (g *Gateway) handleFrame(ctx context.Context, frame ClientFrame, workspace, conversation, actor uuid.UUID) *ServerFrame {
	switch frame.Type {
	case "message.send":
		row, err := commands.SendMessageWithAttachments(ctx, g.Store, workspace, conversation, actor, frame.ClientID, frame.Body, []uuid.UUID{frame.ReplyTo}, frame.Files)
		if err != nil {
			return &ServerFrame{Type: "message.failed", ClientID: frame.ClientID, Error: "Message could not be sent"}
		}
		message := dtos.MessageFrom(row)
		messages := []dtos.Message{message}
		if err := queries.AttachMessageDetails(ctx, g.Store, workspace, conversation, messages); err != nil {
			return &ServerFrame{Type: "message.failed", ClientID: frame.ClientID, Error: "Message details unavailable"}
		}
		return &ServerFrame{Type: "message.sent", ClientID: frame.ClientID, Message: &messages[0]}
	case "reaction.set":
		if err := commands.SetMessageReaction(ctx, g.Store, workspace, conversation, actor, frame.MessageID, frame.Reaction, frame.Add); err != nil {
			return &ServerFrame{Type: "mutation.failed", Error: "Reaction could not be updated"}
		}
		return nil
	case "message.edit", "message.delete":
		err := commands.MutateMessage(ctx, g.Store, workspace, conversation, actor, frame.MessageID, frame.Body, frame.Type == "message.delete")
		if err != nil {
			return &ServerFrame{Type: "mutation.failed", Error: "Message could not be updated"}
		}
		return nil
	case "cursor.update":
		if err := commands.UpdateCursor(ctx, g.Store, workspace, conversation, actor, frame.Delivered, frame.Read); err != nil {
			return &ServerFrame{Type: "cursor.failed", Error: "Cursor could not be updated"}
		}
		g.publishEphemeral(ctx, Event{ID: uuid.New(), Type: "cursor.updated", WorkspaceID: workspace,
			ConversationID: conversation, UserID: actor, Sequence: frame.Delivered, ReadSequence: frame.Read})
		return nil
	case "typing.start", "typing.stop":
		g.publishEphemeral(ctx, Event{ID: uuid.New(), Type: frame.Type, WorkspaceID: workspace, ConversationID: conversation, UserID: actor})
		return nil
	default:
		return &ServerFrame{Type: "error", Error: errFrame.Error()}
	}
}

func (g *Gateway) publishEphemeral(ctx context.Context, event Event) {
	data, err := json.Marshal(event)
	if err == nil {
		_ = g.Redis.Publish(ctx, Channel(event.WorkspaceID, event.ConversationID), data).Err()
	}
}
