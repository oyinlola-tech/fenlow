package queries

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/activitydbgen"
	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
)

type Event struct {
	ID             string    `json:"id"`
	Action         string    `json:"action"`
	Actor          string    `json:"actor,omitempty"`
	ActorType      string    `json:"actorType,omitempty"`
	Target         string    `json:"target"`
	TargetType     string    `json:"targetType"`
	Outcome        string    `json:"outcome"`
	Device         string    `json:"device,omitempty"`
	Session        string    `json:"session,omitempty"`
	RequestedBytes *int64    `json:"requestedBytes,omitempty"`
	CreatedAt      time.Time `json:"createdAt"`
	Correlation    string    `json:"correlation"`
}

type Page struct {
	Events []Event `json:"events"`
	Next   string  `json:"next,omitempty"`
}

type cursor struct {
	Time time.Time `json:"time"`
	ID   uuid.UUID `json:"id"`
}

type Filters struct {
	Cursor string
	Action string
	Target string
	Share  string
	File   string
	Client bool
}

func List(ctx context.Context, store *repositories.Store, workspace, actor uuid.UUID, filter Filters) (Page, error) {
	member, err := store.Queries.GetMembership(ctx, dbgen.GetMembershipParams{WorkspaceID: workspace, UserID: actor})
	if errors.Is(err, pgx.ErrNoRows) {
		return Page{}, appErrors.ErrForbidden
	}
	if err != nil {
		return Page{}, err
	}
	if member.Role != "owner" && member.Role != "administrator" {
		return Page{}, appErrors.ErrForbidden
	}
	for _, id := range []string{filter.Target, filter.Share, filter.File} {
		if id != "" {
			if _, err := uuid.Parse(id); err != nil {
				return Page{}, appErrors.ErrInvalid
			}
		}
	}
	before := cursor{Time: time.Now().UTC().Add(time.Second), ID: uuid.MustParse("ffffffff-ffff-ffff-ffff-ffffffffffff")}
	if filter.Cursor != "" {
		raw, err := base64.RawURLEncoding.DecodeString(filter.Cursor)
		if err != nil || json.Unmarshal(raw, &before) != nil || before.ID == uuid.Nil || before.Time.IsZero() {
			return Page{}, appErrors.ErrInvalid
		}
	}
	page := Page{Events: []Event{}}
	q := activitydbgen.New(store.Pool)
	if filter.Client {
		rows, err := q.ListClientAccess(ctx, activitydbgen.ListClientAccessParams{
			WorkspaceID: workspace, BeforeTime: before.Time, BeforeID: before.ID, ShareFilter: filter.Share, FileFilter: filter.File,
		})
		if err != nil {
			return Page{}, err
		}
		for _, row := range rows {
			target, kind := row.ShareID.String(), "delivery"
			if row.FileID.Valid {
				target, kind = uuid.UUID(row.FileID.Bytes).String(), "file"
			}
			event := Event{ID: row.ID.String(), Action: row.Action, Target: target, TargetType: kind, Outcome: row.Outcome, Device: row.DeviceType, Session: row.SessionID.String(), CreatedAt: row.CreatedAt, Correlation: row.CorrelationID}
			if row.RequestedBytes.Valid {
				n := row.RequestedBytes.Int64
				event.RequestedBytes = &n
			}
			page.Events = append(page.Events, event)
		}
	} else {
		rows, err := q.ListWorkspaceActivity(ctx, activitydbgen.ListWorkspaceActivityParams{
			WorkspaceID: workspace, BeforeTime: before.Time, BeforeID: before.ID, ActionFilter: filter.Action, TargetFilter: filter.Target,
		})
		if err != nil {
			return Page{}, err
		}
		for _, row := range rows {
			actorID := ""
			if row.ActorID.Valid {
				actorID = uuid.UUID(row.ActorID.Bytes).String()
			}
			page.Events = append(page.Events, Event{ID: row.ID.String(), Action: row.Action, Actor: actorID, ActorType: row.ActorType, Target: row.TargetID.String(), TargetType: row.TargetType, Outcome: row.Outcome, CreatedAt: row.CreatedAt, Correlation: row.CorrelationID})
		}
	}
	if len(page.Events) == 50 {
		last := page.Events[len(page.Events)-1]
		id, _ := uuid.Parse(last.ID)
		raw, err := json.Marshal(cursor{Time: last.CreatedAt, ID: id})
		if err != nil {
			return Page{}, err
		}
		page.Next = base64.RawURLEncoding.EncodeToString(raw)
	}
	return page, nil
}
