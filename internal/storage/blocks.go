package storage

import (
	"complete-indexer/internal/config"
	"complete-indexer/internal/metrics"
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	pool *pgxpool.Pool
	cfg *config.Config
	m *metrics.Metrics
}

func New(cfg *config.Config, m *metrics.Metrics) (*Store, error) {
	pool, err := pgxpool.New(context.Background(), cfg.DBURL)
	if err != nil {
		fmt.Println("Unable to connect to pgx pool:", err)
		return nil, err
	}

	return &Store{pool: pool, cfg: cfg, m: m}, nil
}

func (s *Store) InsertBlock(
	ctx context.Context,
	chainID int64,
	number uint64,
	hash []byte,
	parentHash []byte,
	timestamp uint64) error {
	_, err := s.pool.Exec(
		ctx, `
			INSERT INTO indexed_blocks (chain_id, block_number, block_hash, parent_hash, timestamp, canonical)
			VALUES ($1, $2, $3, $4, $5, true)
			ON CONFLICT (chain_id, block_number)
			DO UPDATE SET 
			block_hash = EXCLUDED.block_hash,
			parent_hash = EXCLUDED.parent_hash,
			timestamp = EXCLUDED.timestamp,
			canonical = true
			`,
		chainID, number, hash, parentHash, timestamp,
	)

	return err
}
