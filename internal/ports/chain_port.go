package ports

import (
	"context"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type ChainI interface {
	GetBlockByNumber(context.Context, uint64) (*types.Block, error)
	GetBlockHashByNumber(context.Context, uint64) ([]byte, error)
	GetLatestBlockNumber(context.Context) (uint64, error)
	FilterLogs(context.Context, common.Address, uint64, uint64) ([]types.Log, error)
}