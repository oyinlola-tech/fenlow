package repositories

import (
	"context"
)

func (s *Store) SaveIOSKey(ctx context.Context, id, publicKey, receipt []byte) (bool, error) {
	result, err := s.Pool.Exec(ctx, `INSERT INTO ios_attestation_keys(key_id,public_key,receipt)
		VALUES ($1,$2,$3) ON CONFLICT DO NOTHING`, id, publicKey, receipt)
	return err == nil && result.RowsAffected() == 1, err
}

func (s *Store) IOSKey(ctx context.Context, id []byte) ([]byte, uint32, error) {
	var key []byte
	var counter int64
	err := s.Pool.QueryRow(ctx, "SELECT public_key,counter FROM ios_attestation_keys WHERE key_id=$1", id).Scan(&key, &counter)
	return key, uint32(counter), err
}

func (s *Store) AdvanceIOSCounter(ctx context.Context, id []byte, previous, next uint32) (bool, error) {
	result, err := s.Pool.Exec(ctx, `UPDATE ios_attestation_keys SET counter=$3
		WHERE key_id=$1 AND counter=$2 AND $3 > counter`, id, int64(previous), int64(next))
	return err == nil && result.RowsAffected() == 1, err
}
