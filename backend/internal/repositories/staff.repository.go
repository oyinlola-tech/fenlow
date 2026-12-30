package repositories

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fenlow/backend/internal/databases/admindbgen"
	"fenlow/backend/internal/databases/dbgen"
)

type StaffStore struct {
	Pool    *pgxpool.Pool
	Queries *admindbgen.Queries
}

func NewStaffStore(pool *pgxpool.Pool) *StaffStore {
	return &StaffStore{Pool: pool, Queries: admindbgen.New(pool)}
}

func (s *StaffStore) Transaction(ctx context.Context, run func(*admindbgen.Queries, *dbgen.Queries, pgx.Tx) error) error {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := run(s.Queries.WithTx(tx), dbgen.New(tx), tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
