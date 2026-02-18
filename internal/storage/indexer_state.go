package storage

import (
	"context"
	"errors"

	"github.com/ethereum/go-ethereum/common"
	"github.com/jackc/pgx/v5"
)

func (s *Store) GetLastProcessedBlockState(ctx context.Context, chainID int64, contract common.Address) (uint64, error) {
	var blockNumber int64

	err := s.pool.QueryRow(ctx, `
	SELECT last_processed_block FROM indexer_state
	WHERE chain_id=$1 AND contract_address=$2
	`, chainID, contract).Scan(&blockNumber)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}
		return 0, err
	}

	return uint64(blockNumber), nil
}

func (s *Store) UpsertIndexerState(
	ctx context.Context,
	chainID int64,
	contract common.Address,
	lastProcessed uint64,
	lastHash []byte) error {

	_, err := s.pool.Exec(ctx, `
			INSERT INTO indexer_state(chain_id, contract_address, last_processed_block, last_block_hash)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (chain_id, contract_address)
			DO UPDATE SET
				last_processed_block = EXCLUDED.last_processed_block,
				last_block_hash = EXCLUDED.last_block_hash,
				updated_at = now()
		`, chainID, contract.Bytes(), int64(lastProcessed), lastHash)

	return err
}
