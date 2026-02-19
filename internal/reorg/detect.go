package reorg

import (
	"bytes"
	"complete-indexer/internal/ports"
	"context"
	"fmt"
)


type Dectector struct {
	Chain ports.ChainI
	Store ports.StorageI
}

type Result struct {
	BlockNumber uint64
	DBHash []byte
	RPCHash []byte
	Reorg bool
}

func (d *Dectector) CheckAt(ctx context.Context, chainID int64, blockNumber uint64) (Result, error) {
	fmt.Println("Block Number:", blockNumber)
	dbHash, err := d.Store.GetBlockHashByNumber(ctx, chainID, blockNumber)
	if err != nil {
		return Result{}, fmt.Errorf("db read: %w", err)
	}
	
	rpcHash, err := d.Chain.GetBlockHashByNumber(ctx, blockNumber)
	if err != nil {
		return Result{}, fmt.Errorf("db read: %w", err)
	}
	
	reorg := !bytes.Equal(dbHash, rpcHash)

	return Result{
		BlockNumber: blockNumber,
		DBHash: dbHash,
		RPCHash: rpcHash,
		Reorg: reorg,
	}, nil
}