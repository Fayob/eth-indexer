package indexer

import (
	"complete-indexer/internal/config"
	"complete-indexer/internal/ports"
	"complete-indexer/internal/reorg"
	"context"
	"fmt"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/prometheus/client_golang/prometheus"
)

type Runner struct {
	Engine     *Engine
	Store      ports.StorageI
	Reorg      *reorg.Dectector
	ChainID    int64
	Contract   common.Address
	BatchSize  uint64
	SleepDelay time.Duration
	cfg        *config.Config
}

func NewRunner(engine *Engine, store ports.StorageI, reorg *reorg.Dectector, cfg *config.Config) *Runner {
	fmt.Printf("cfg %+v", cfg)
	return &Runner{
		Engine:     engine,
		Store:      store,
		Reorg:      reorg,
		ChainID:    cfg.CHAINID,
		Contract:   cfg.CONTRACT,
		BatchSize:  cfg.BATCH_SIZE,
		SleepDelay: time.Second * time.Duration(cfg.SLEEPDELAY),
		cfg:        cfg,
	}
}

func (r *Runner) Run(ctx context.Context) error {
	for {
		lastProcessed, err := r.Store.GetLastProcessedBlockState(ctx, r.ChainID, r.Contract)
		if err != nil {
			fmt.Println("Unable to get last processed block state")
			return err
		}

		if lastProcessed == 0 {
			lastProcessed = r.cfg.BLOCKNUMBER
		}

		head, err := r.Engine.Chain.GetLatestBlockNumber(ctx)
		if err != nil {
			fmt.Println("Unable to get last block number")
			return err
		}

		if lastProcessed > r.cfg.BLOCKNUMBER {
			res, err := r.Reorg.CheckAt(ctx, r.ChainID, lastProcessed)
			if err != nil {
				fmt.Println("Unable to check reorg at lastprocessed block")
				return err
			}

			if res.Reorg {
				fmt.Println("Reorg detected!")
				r.Engine.M.ReorgsDetected.Inc()

				ancestor, err := r.Reorg.FindCommonAncestor(ctx, r.ChainID, lastProcessed, 1000)
				if err != nil {
					fmt.Println("Unable to find common ancestor")
					return err
				}

				tip, err := r.Store.GetCanonicalTip(ctx, r.ChainID)
				if err != nil {
					fmt.Println("Unable to get canonical tip")
					return err
				}

				from := ancestor + 1
				to := tip

				rb, err := r.Store.RollbackCanonicalRange(ctx, r.ChainID, from, to)
				if err != nil {
					fmt.Println("Unable to roll canonical range")
					return err
				}
				r.Engine.M.RollbackBlocks.Add(float64(rb.BlocksAffected))
				r.Engine.M.RollbackEvents.Add(float64(rb.EventsAffected))

				fmt.Printf("Rollback completed from %d to %d", from, to)
				continue
			}
		}

		from := lastProcessed + 1

		if lastProcessed == r.cfg.BLOCKNUMBER {
			from = lastProcessed
		}

		if from > head {
			time.Sleep(r.SleepDelay)
			continue
		}

		to := from + r.BatchSize - 1
		if to > head {
			to = head
		}

		fmt.Printf("syncing from [%d-%d]", from, to)
		contractLabel := r.Contract.Hex()
		timer := prometheus.NewTimer(r.Engine.M.BatchDuration.WithLabelValues(contractLabel))
		if err := r.Engine.SyncRange(ctx, r.ChainID, r.Contract, from, to); err != nil {
			fmt.Println("Unable to sync range")
			return err
		}
		timer.ObserveDuration()
		// r.Engine.M.ChainHeadBlock.Set(float64(latest))

		// if r.Engine.M.SyncLagBlocks != nil {
		// 	r.Engine.M.SyncLagBlocks.WithLabelValues(contractLabel).Set(float64(lag))
		// }
		// if r.Engine.M.LastProcessedBlock != nil {
		// 	r.Engine.M.LastProcessedBlock.WithLabelValues(contractLabel).Set(float64(lastProcessed))
		// }
	}
}
