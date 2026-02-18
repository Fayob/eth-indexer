package reorg

import (
	"bytes"
	"context"
	"fmt"
)

func (d *Dectector) FindCommonAncestor(ctx context.Context, chainID int64, startHeight uint64, maxDepth uint64) (uint64, error) {
	if maxDepth == 0 {
		return 0, fmt.Errorf("max depth must be greater than 0")
	}

	h := startHeight

	for i := uint64(0); i <= maxDepth; i++ {
		dbHash, err := d.Store.GetBlockHashByNumber(ctx, chainID, h)
		if err != nil {
			return 0, fmt.Errorf("db missing block %d: %w", h, err)
		}

		rpcHash, err := d.Chain.GetBlockHashByNumber(ctx, h)
		if err != nil {
			return 0, fmt.Errorf("rpc read block %d: %w", h, err)
		}

		if bytes.Equal(dbHash, rpcHash) {
			return h, nil
		}

		if h == 0 {
			return 0, fmt.Errorf("no commin ancestor found within maxDepth=%d (reached genesis)", maxDepth)
		}
		h--
	}

	return 0, fmt.Errorf("no common ancestor found within maxDepth=%d starting from %d", maxDepth, startHeight)
}
