package api

import "net/http"

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/contract/schema", s.handleSchema)
	mux.HandleFunc("/contract/{address}/events", s.handleContractEvents)
	mux.HandleFunc("/contract/{txhash}", s.handleContractEventsByTxHash)

	return mux
}