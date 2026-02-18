package storage

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

var ErrBlockNotFound = errors.New("block not found")

func (s *Store) GetBlockHashByNumber(ctx context.Context, chainID int64, number uint64) ([]byte, error) {
	var hash []byte
	err := s.pool.QueryRow(ctx, `
		SELECT block_hash FROM indexed_blocks
		WHERE chain_id = $1 AND block_number = $2 AND canonical = true
	`, chainID, number).Scan(&hash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrBlockNotFound
		}
		fmt.Println("Unable to query block hash:", err)
		return  nil, err
	}

	return hash, nil
}