package storage

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func (s *Store) GetCanonicalTip(ctx context.Context, chainID int64) (uint64, error) {
	var tip int64
	err := s.pool.QueryRow(ctx, `
		SELECT block_number FROM indexed_blocks
		WHERE chain_id = $1 and canonical = true
		ORDER BY block_number DESC LIMIT 1
	`, chainID).Scan(&tip)
	if err != nil {
		if err == pgx.ErrNoRows {
			return 0, errors.New("no canonical block found")
		}
		fmt.Println("Error from storage's GetCanonicalTip", err)
		return 0, err
	}

	return uint64(tip), nil
}