package indexer

import (
	"complete-indexer/internal/reorg"
	"complete-indexer/internal/storage"
	"context"
	"fmt"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

type Manager struct {
	Engine     *Engine
	Store      *storage.Store
	Reorg      *reorg.Dectector
	ChainID    int64
	Contracts  []common.Address
	BatchSize  uint64
	SleepDelay time.Duration
}

func (m *Manager) RunSequential(ctx context.Context) error {
	for _, c := range m.Contracts {
		fmt.Printf("starting contract=%s", c.Hex())

		r := &Runner{
			Engine: m.Engine,
			Store: m.Store,
			Reorg: m.Reorg,
			ChainID: m.ChainID,
			Contract: c,
			BatchSize: m.BatchSize,
			SleepDelay: m.SleepDelay,
		}

		if err := r.Run(ctx); err != nil {
			return err
		}
	}

	return  nil
}
