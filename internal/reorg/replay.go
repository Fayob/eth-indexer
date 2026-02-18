package reorg

import (
	"context"
	"fmt"
)

func (d *Dectector) ReplayBlocks(ctx context.Context, chainID int64, fromBlock uint64, toBlock uint64) error {
	if fromBlock > toBlock {
		return fmt.Errorf("invalid replay range")
	}
	for n := fromBlock; n <= toBlock; n++ {
		b, err := d.Chain.GetBlockByNumber(ctx, n)
		if err != nil {
			return fmt.Errorf("rpc block %d: %w", n, err)
		}

		err = d.Store.InsertBlock(ctx, chainID, b.NumberU64(), b.Hash().Bytes(), b.ParentHash().Bytes(), b.Time())
		if err != nil {
			return fmt.Errorf("store block %d: %w", n, err)
		}
	}

	return nil
}