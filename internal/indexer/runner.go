package indexer

import (
	"complete-indexer/internal/config"
	"complete-indexer/internal/reorg"
	"complete-indexer/internal/storage"
	"context"
	"fmt"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

type Runner struct {
	Engine *Engine
	Store *storage.Store
	Reorg *reorg.Dectector
	ChainID int64
	Contract common.Address
	BatchSize uint64
	SleepDelay time.Duration
	cfg *config.Config
}

func NewRunner(engine *Engine, store *storage.Store, reorg *reorg.Dectector, cfg *config.Config) *Runner {
	fmt.Printf("cfg %+v", cfg)
	return &Runner{
		Engine: engine,
		Store: store,
		Reorg: reorg,
		ChainID: cfg.CHAINID,
		Contract: cfg.CONTRACT,
		BatchSize: cfg.BATCH_SIZE,
		SleepDelay: time.Second * time.Duration(cfg.SLEEPDELAY),
		cfg: cfg,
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
				
				_, err = r.Store.RollbackCanonicalRange(ctx, r.ChainID, from, to)
				if err != nil {
					fmt.Println("Unable to roll canonical range")
					return err
				}
				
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

		if err := r.Engine.SyncRange(ctx, r.ChainID, r.Contract, from, to); err != nil {
			fmt.Println("Unable to sync range")
			return err
		}
	}
}