package main

import (
	"complete-indexer/api"
	"complete-indexer/internal/abi"
	"complete-indexer/internal/chain"
	"complete-indexer/internal/config"
	"complete-indexer/internal/indexer"
	"complete-indexer/internal/metrics"
	"complete-indexer/internal/reorg"
	"context"

	"complete-indexer/internal/storage"

	"log"
)

func main()  {
	cfg := config.LoadConfig()

	opt := metrics.Options{
		Namespace: "eth-indexer",
		EnablePerContract: true,
	}

	m := metrics.New(opt)

	client, err := chain.Dial(cfg, m)
	if err != nil {
		log.Fatal("failed to connect to eth client:", err)
	}
	
	store, err := storage.New(cfg, m)
	if err != nil {
		log.Fatal("failed to connect to db:", err)
	}
	
	reg, err := abi.LoadFromFile("./abi/ERC20.json")
	if err != nil {
		log.Fatal("failed to fetch file from path:", err)
	}
	
	eng := indexer.New(client, store, reg, m)
	
	reorg := &reorg.Dectector{Chain: client, Store: store}
	
	r := indexer.NewRunner(eng, store, reorg, cfg)
	
	s := api.New(store, reg, cfg)
	go s.Start(":8080")

	err = r.Run(context.Background())
	if err != nil {
		log.Fatal(err)
	}
}
