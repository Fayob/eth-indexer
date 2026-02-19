package storage

import (
	"complete-indexer/internal/model"
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)


func (s *Store) RollbackCanonicalRange(ctx context.Context, chainID int64, fromBlock uint64, toBlock uint64) (model.RollbackResult, error) {
	if fromBlock > toBlock {
		return model.RollbackResult{}, fmt.Errorf("invalid rollback range: toBlock must be greater than fromBlock")
	}

	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		fmt.Println("unable to begin tx")
		return model.RollbackResult{}, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()
	
	tag1, err := tx.Exec(ctx, `
		UPDATE indexed_blocks SET canonical = false
		WHERE chain_id = $1 
			AND canonical = true 
			AND block_number BETWEEN $2 AND $3
	`, chainID, int64(fromBlock), int64(toBlock))
	if err != nil {
		return model.RollbackResult{}, fmt.Errorf("rollback events: %w", err)
	}

	tag2, err := tx.Exec(ctx, `
		UPDATE decoded_events
		SET canonical = false
		WHERE chain_id = $1
		  AND canonical = true
		  AND block_number BETWEEN $2 AND $3
	`, chainID, int64(fromBlock), int64(toBlock))
	if err != nil {
		return model.RollbackResult{}, fmt.Errorf("rollback events: %w", err)
	}

	tag3, err := tx.Exec(ctx, `
		UPDATE indexer_state
		SET last_processed_block = LEAST(last_processed_block, $2),
		    last_block_hash = NULL,
		    updated_at = now()
		WHERE chain_id = $1
		  AND last_processed_block >= $3
	`, chainID, int64(fromBlock-1), int64(fromBlock))
	if err != nil {
		return model.RollbackResult{}, fmt.Errorf("rewind cursors: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		fmt.Println("unable to commit tx")
		return model.RollbackResult{}, err
	}

	return model.RollbackResult{
		BlocksAffected: tag1.RowsAffected(),
		EventsAffected: tag2.RowsAffected(),
		CursorsRewound: tag3.RowsAffected(),
	}, nil
}
