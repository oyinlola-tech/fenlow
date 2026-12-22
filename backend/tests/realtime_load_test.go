package tests

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/realtime"
	"fenlow/backend/internal/services/messaging/queries"
	"fenlow/backend/internal/workers"
)

type loadFrame struct {
	index    int
	Type     string `json:"type"`
	ClientID string `json:"clientId"`
	Message  *struct {
		Body string `json:"body"`
	} `json:"message"`
	err error
}

func TestRealtimeLoad(t *testing.T) {
	n, err := strconv.Atoi(os.Getenv("FENLOW_WS_LOAD_CONNECTIONS"))
	if err != nil || n == 0 {
		t.Skip("FENLOW_WS_LOAD_CONNECTIONS is not configured")
	}
	if n < 2 || n > 2000 {
		t.Fatal("connection count must be between 2 and 2000")
	}
	store := testStore(t)
	store.MessageKey = []byte("01234567890123456789012345678901")
	options, err := redis.ParseURL(os.Getenv("REDIS_URL"))
	if err != nil {
		t.Fatal(err)
	}
	cache := redis.NewClient(options)
	defer func() { _ = cache.Close() }()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	user, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{
		Email: "realtime-load@example.test", PasswordHash: "unused", DisplayName: "Load",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Queries.VerifyUser(ctx, user.ID); err != nil {
		t.Fatal(err)
	}
	ws, err := createTrialWorkspace(ctx, store, user.ID, "Load workspace")
	if err != nil {
		t.Fatal(err)
	}
	token, hash, err := lib.NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Queries.CreateSession(ctx, dbgen.CreateSessionParams{
		TokenHash: hash, UserID: user.ID, ExpiresAt: time.Now().Add(time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	gateways := make([]*httptest.Server, 2)
	for i := range gateways {
		gateway := realtime.New(store, cache, "http://localhost")
		gateways[i] = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gateway.ServeConversation(w, r, ws.ID, ws.ID, user.ID)
		}))
		defer gateways[i].Close()
	}
	go workers.RunMessageOutbox(ctx, store, cache)
	conns := make([]*websocket.Conn, 0, n)
	defer func() {
		for _, conn := range conns {
			_ = conn.Close()
		}
	}()
	dial := func(index int) (*websocket.Conn, time.Duration) {
		start := time.Now()
		url := "ws" + strings.TrimPrefix(gateways[index%2].URL, "http")
		headers := http.Header{"Authorization": []string{"Bearer " + token}}
		conn, _, err := websocket.DefaultDialer.DialContext(ctx, url, headers)
		if err != nil {
			t.Fatal(err)
		}
		_ = conn.SetReadDeadline(time.Now().Add(30 * time.Second))
		var frame loadFrame
		if err := conn.ReadJSON(&frame); err != nil || frame.Type != "connected" {
			_ = conn.Close()
			t.Fatal("connection did not become ready", err)
		}
		_ = conn.SetReadDeadline(time.Time{})
		return conn, time.Since(start)
	}
	var connectTimes []time.Duration
	for i := range n {
		conn, elapsed := dial(i)
		conns = append(conns, conn)
		connectTimes = append(connectTimes, elapsed)
	}
	frames := make(chan loadFrame, n*12)
	for i, conn := range conns {
		go readLoadFrames(ctx, conn, i, frames)
	}
	const sends = 4
	started := make(map[string]time.Time)
	for i := range sends {
		body := fmt.Sprintf("load-%d", i)
		started[body] = time.Now()
		if err := conns[i%n].WriteJSON(map[string]any{"type": "message.send", "clientId": uuid.NewString(), "body": body}); err != nil {
			t.Fatal(err)
		}
	}
	var persistence, delivery []time.Duration
	seen := make(map[string]bool)
	for len(seen) < n*sends {
		select {
		case <-ctx.Done():
			t.Fatal("delivery timed out", len(seen), ctx.Err())
		case frame := <-frames:
			if frame.err != nil {
				t.Fatal(frame.err)
			}
			if frame.Type == "message.failed" {
				t.Fatal("message rejected")
			}
			if frame.Message == nil {
				continue
			}
			at, ok := started[frame.Message.Body]
			if !ok {
				continue
			}
			switch frame.Type {
			case "message.sent":
				persistence = append(persistence, time.Since(at))
			case "message.created":
				key := fmt.Sprintf("%d/%s", frame.index, frame.Message.Body)
				if !seen[key] {
					seen[key] = true
					delivery = append(delivery, time.Since(at))
				}
			}
		}
	}
	rows, err := queries.ListMessages(ctx, store, ws.ID, user.ID)
	if err != nil || len(rows) != sends {
		t.Fatal("persisted history mismatch", err)
	}
	reconnected, elapsed := dial(1)
	_ = reconnected.Close()
	t.Logf("connections=%d success=%d connect_p95=%s persistence_p95=%s delivery_p95=%s reconnect=%s delivered=%d",
		n, len(connectTimes), percentile95(connectTimes), percentile95(persistence), percentile95(delivery), elapsed, len(seen))
}

func readLoadFrames(ctx context.Context, conn *websocket.Conn, index int, frames chan<- loadFrame) {
	for {
		frame := loadFrame{index: index}
		frame.err = conn.ReadJSON(&frame)
		select {
		case frames <- frame:
		case <-ctx.Done():
			return
		}
		if frame.err != nil {
			return
		}
	}
}

func percentile95(values []time.Duration) time.Duration {
	if len(values) == 0 {
		return 0
	}
	sort.Slice(values, func(i, j int) bool { return values[i] < values[j] })
	return values[(len(values)-1)*95/100]
}
