package ports

import (
	"complete-indexer/internal/model"
	"context"

	"github.com/ethereum/go-ethereum/common"
)

type StorageI interface {
	GetBlockHashByNumber(context.Context, int64, uint64) ([]byte, error)
	InsertBlock(context.Context, int64, uint64, []byte, []byte, uint64) error
	InsertDecodedEvent(context.Context, int64, model.DecodedEvent) error
	GetLastProcessedBlockState(context.Context, int64, common.Address) (uint64, error)
	UpsertIndexerState(context.Context, int64, common.Address, uint64, []byte) error
	RollbackCanonicalRange(context.Context, int64, uint64, uint64) (model.RollbackResult, error)
	GetCanonicalTip(context.Context, int64) (uint64, error)

	// Query
	GetEventsByOnlyContract(context.Context, int64, []byte) ([]model.DecodedEventRow, error)
	GetEventsByContract(context.Context, int64, []byte, string, int64, int64, []byte, int32, int32) ([]model.DecodedEventRow, error)
	GetEventsByTx(context.Context, int64, []byte, int32, int32,) ([]model.DecodedEventRow, error)
}