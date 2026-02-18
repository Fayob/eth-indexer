package indexer

import (
	"complete-indexer/internal/abi"
	"complete-indexer/internal/chain"
	"complete-indexer/internal/decoder"
	"complete-indexer/internal/metrics"
	"complete-indexer/internal/storage"
	"context"
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/prometheus/client_golang/prometheus"
)

type Engine struct {
	Chain *chain.Client
	Store *storage.Store
	ABI   *abi.Registry
	M *metrics.Metrics
}

func New(chain *chain.Client, store *storage.Store, abi *abi.Registry, m *metrics.Metrics) *Engine {
	return &Engine{
		Chain: chain,
		Store: store,
		ABI:   abi,
		M: m,
	}
}

func (e *Engine) SyncRange(ctx context.Context, chainID int64, contract common.Address, from, to uint64) error {
	for n := from; n <= to; n++ {
		b, err := e.Chain.GetBlockByNumber(ctx, n)
		if err != nil {
			return fmt.Errorf("block %d: %w", n, err)
		}
		if err := e.Store.InsertBlock(ctx, chainID, b.NumberU64(), b.Hash().Bytes(), b.ParentHash().Bytes(), b.Time()); err != nil {
			return fmt.Errorf("store block %d: %w", n, err)
		}
	}
	logs, err := e.Chain.FilterLogs(ctx, contract, from, to)
	if err != nil {
		return fmt.Errorf("filter logs [%d: %d]: %w", from, to, err)
	}

	for _, lg := range logs {
		if len(lg.Topics) == 0 {
			continue
		}

		var t0 [32]byte
		copy(t0[:], lg.Topics[0].Bytes())

		spec, ok := e.ABI.EventsByTopic[t0]
		if !ok {
			continue
		}

		timer := prometheus.NewTimer(e.M.DecodeDuration)
		decoded, err := decoder.DecodeLog(spec.Event, lg)
		timer.ObserveDuration()
		if err != nil {
			e.M.Errors.WithLabelValues("decode", "DecodeLog").Inc()
			return fmt.Errorf("decode tx=%s logIndex=%d: %w", lg.TxHash.Hex(), lg.Index, err)
		}

		if err := e.Store.InsertDecodedEvent(ctx, chainID, decoded); err != nil {
			return fmt.Errorf("upsert sync state: %w", err)
		}
	}

	lastBlock, err := e.Chain.GetBlockByNumber(ctx, to)
	if err != nil {
		return fmt.Errorf("block %d: %w", to, err)
	}
	if err := e.Store.UpsertIndexerState(ctx, chainID, contract, to, lastBlock.TxHash().Bytes()); err != nil {
		return fmt.Errorf("upsert indexer state: %w", err)
	}
	return nil
}
