package main

import (
	"complete-indexer/internal/abi"
	"complete-indexer/internal/chain"
	"complete-indexer/internal/config"
	"complete-indexer/internal/indexer"
	"complete-indexer/internal/reorg"
	"context"

	"complete-indexer/internal/storage"

	"log"
)

func main()  {
	cfg := config.LoadConfig()

	client, err := chain.Dial(cfg)
	if err != nil {
		log.Fatal("failed to connect to eth client:", err)
	}
	
	store, err := storage.New(cfg)
	if err != nil {
		log.Fatal("failed to connect to db:", err)
	}

	reg, err := abi.LoadFromFile("./abi/ERC20.json")
	if err != nil {
		log.Fatal("failed to fetch file from path:", err)
	}

	eng := indexer.New(client, store, reg)
	
	reorg := &reorg.Dectector{Chain: client, Store: store}

	r := indexer.NewRunner(eng, store, reorg, cfg)

	err = r.Run(context.Background())
	if err != nil {
		log.Fatal(err)
	}
}
