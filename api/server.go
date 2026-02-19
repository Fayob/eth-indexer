package api

import (
	"complete-indexer/internal/abi"
	"complete-indexer/internal/config"
	"complete-indexer/internal/ports"

	"log"
	"net/http"
)

type Server struct {
	Store ports.StorageI
	Abi *abi.Registry
	ChainID int64
	cfg *config.Config
}

func New(store ports.StorageI, abi *abi.Registry, cfg *config.Config) *Server {
	return  &Server{
		Store: store,
		Abi: abi,
		ChainID: cfg.CHAINID,
		cfg: cfg,
	}
}

func (s *Server) Start(port string)  {
	log.Printf("API listening on %s...", port)
	log.Fatal(http.ListenAndServe(port, s.Routes()))
}