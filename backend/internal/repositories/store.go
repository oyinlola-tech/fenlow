package repositories

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/lib"
)

type Store struct {
	MessageKey  []byte
	MessageKeys *lib.MessageKeys
	Pool        *pgxpool.Pool
	Queries     *dbgen.Queries
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{Pool: pool, Queries: dbgen.New(pool)}
}

func (s *Store) Transaction(ctx context.Context, run func(*dbgen.Queries, pgx.Tx) error) error {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := run(s.Queries.WithTx(tx), tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) ConversationKeys() *lib.MessageKeys {
	if s.MessageKeys != nil {
		return s.MessageKeys
	}
	return lib.LegacyMessageKeys(s.MessageKey)
}
