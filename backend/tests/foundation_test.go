package tests

import (
	"context"
	"errors"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fenlow/backend/database"
	"fenlow/backend/internal/enums"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/jobs"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/repositories"
	auth "fenlow/backend/internal/services/auth/commands"
	workspace "fenlow/backend/internal/services/workspaces/commands"
	workspaceQueries "fenlow/backend/internal/services/workspaces/queries"
)

type emailRecorder struct {
	mu       sync.Mutex
	messages []jobs.EmailMessage
}

func (r *emailRecorder) Enqueue(_ context.Context, _ pgx.Tx, message jobs.EmailMessage) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.messages = append(r.messages, message)
	return nil
}
func (r *emailRecorder) token(t *testing.T) string {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	fields := strings.Fields(r.messages[len(r.messages)-1].Body)
	link, err := url.Parse(fields[len(fields)-1])
	if err != nil {
		t.Fatal(err)
	}
	return link.Query().Get("token")
}

func testStore(t *testing.T) *repositories.Store {
	t.Helper()
	dsn := os.Getenv("FENLOW_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("FENLOW_TEST_DATABASE_URL is required for PostgreSQL integration tests")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	schema := "test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	config.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		if _, err := admin.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
		admin.Close()
	})
	if err := database.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if err := database.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	store := repositories.New(pool)
	store.MessageKey = make([]byte, 32)
	return store
}

func TestWorkspaceIsolationAndInvitations(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	emails := &emailRecorder{}
	dummy, err := lib.HashPassword("dummy-password-123")
	if err != nil {
		t.Fatal(err)
	}
	service := &auth.Auth{Store: store, Emails: emails, WebURL: "https://example.test", DummyHash: dummy}
	createUser := func(email string) {
		t.Helper()
		if err := service.Register(ctx, email, "Test User", "a-long-password-123"); err != nil {
			t.Fatal(err)
		}
		if err := service.Verify(ctx, emails.token(t)); err != nil {
			t.Fatal(err)
		}
	}
	createUser("owner@example.test")
	createUser("guest@example.test")
	owner, err := store.Queries.GetUserByEmail(ctx, "owner@example.test")
	if err != nil {
		t.Fatal(err)
	}
	guest, err := store.Queries.GetUserByEmail(ctx, "guest@example.test")
	if err != nil {
		t.Fatal(err)
	}
	session, err := service.Login(ctx, owner.Email, "a-long-password-123")
	if err != nil || session == "" {
		t.Fatalf("login failed: %v", err)
	}
	if _, err := service.Login(ctx, owner.Email, "wrong"); !errors.Is(err, appErrors.ErrUnauthenticated) {
		t.Fatalf("unexpected login: %v", err)
	}
	created, err := createTrialWorkspace(ctx, store, owner.ID, "Studio")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := workspaceQueries.ListMembers(ctx, store, created.ID, guest.ID); !errors.Is(err, appErrors.ErrForbidden) {
		t.Fatalf("cross-workspace access: %v", err)
	}
	if err := workspace.InviteMember(ctx, store, emails, "https://example.test", created.ID, guest.ID, guest.Email, enums.Editor); !errors.Is(err, appErrors.ErrForbidden) {
		t.Fatalf("unauthorized invite: %v", err)
	}
	if err := workspace.InviteMember(ctx, store, emails, "https://example.test", created.ID, owner.ID, guest.Email, enums.Editor); err != nil {
		t.Fatal(err)
	}
	token := emails.token(t)
	if err := workspace.AcceptInvitation(ctx, store, owner.ID, token); !errors.Is(err, appErrors.ErrForbidden) {
		t.Fatalf("wrong recipient: %v", err)
	}
	if err := workspace.AcceptInvitation(ctx, store, guest.ID, token); err != nil {
		t.Fatal(err)
	}
	if err := workspace.AcceptInvitation(ctx, store, guest.ID, token); err == nil {
		t.Fatal("invitation replay accepted")
	}
	members, err := workspaceQueries.ListMembers(ctx, store, created.ID, guest.ID)
	if err != nil || len(members) != 2 {
		t.Fatalf("members: %v %v", members, err)
	}
	if err := workspace.ManageMember(ctx, store, created.ID, guest.ID, owner.ID, nil); !errors.Is(err, appErrors.ErrForbidden) {
		t.Fatalf("editor removed owner: %v", err)
	}
	if err := workspace.ManageMember(ctx, store, created.ID, owner.ID, owner.ID, nil); !errors.Is(err, appErrors.ErrForbidden) {
		t.Fatalf("owner removed: %v", err)
	}
	if err := workspace.ManageMember(ctx, store, created.ID, owner.ID, guest.ID, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := workspaceQueries.ListMembers(ctx, store, created.ID, guest.ID); !errors.Is(err, appErrors.ErrForbidden) {
		t.Fatalf("removed member still authorized: %v", err)
	}
	if err := service.Logout(ctx, session); err != nil {
		t.Fatal(err)
	}
}
