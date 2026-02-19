package indexer

import (
	"complete-indexer/internal/ports"
	"complete-indexer/internal/reorg"
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

type Manager struct {
	Engine     *Engine
	Store      ports.StorageI
	Reorg      *reorg.Dectector
	ChainID    int64
	Contracts  []common.Address
	BatchSize  uint64
	SleepDelay time.Duration

	Workers int
}

func (m *Manager) RunSequential(ctx context.Context) error {
	for _, c := range m.Contracts {
		fmt.Printf("starting contract=%s", c.Hex())

		r := &Runner{
			Engine:     m.Engine,
			Store:      m.Store,
			Reorg:      m.Reorg,
			ChainID:    m.ChainID,
			Contract:   c,
			BatchSize:  m.BatchSize,
			SleepDelay: m.SleepDelay,
		}

		if err := r.Run(ctx); err != nil {
			return err
		}
	}

	return nil
}

func (m *Manager) RunConcurrent(ctx context.Context) error {
	if m.Workers <= 0 {
		m.Workers = 1
	}

	jobs := make(chan common.Address)

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, 1)

	var wg sync.WaitGroup

	for i := 0; i < m.Workers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			fmt.Printf("[worker %d] started", workerID)

			for contract := range jobs {
				if m.Engine.M != nil {
					m.Engine.M.ActiveWorkers.Inc()
				}

				r := &Runner{
					Engine:     m.Engine,
					Store:      m.Store,
					Reorg:      m.Reorg,
					ChainID:    m.ChainID,
					Contract:   contract,
					BatchSize:  m.BatchSize,
					SleepDelay: m.SleepDelay,
				}

				if err := r.Run(ctx); err != nil {
					select {
					case errCh <- fmt.Errorf("[worker %d] contract %s: %w", workerID, contract.Hex(), err):
					default:
					}
					cancel()
				}
				if m.Engine.M != nil {
					m.Engine.M.ActiveWorkers.Dec()
				}

				select {
				case <-ctx.Done():
					return
				default:
				}
			}
		}(i + 1)
	}

	go func() {
		defer close(jobs)
		for _, c := range m.Contracts {
			select {
			case <-ctx.Done():
				return
			case jobs <- c:
			}
		}
	}()

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case err := <-errCh:
		<-done
		return err
	case <-done:
		return nil
	case <-ctx.Done():
		<-done
		return ctx.Err()
	}
}
