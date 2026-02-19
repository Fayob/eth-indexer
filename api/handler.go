package api

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"net/http"

	"github.com/ethereum/go-ethereum/common"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	res := map[string]any{
		"ok": true,
		"service": "ethindexer",
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleSchema(w http.ResponseWriter, r *http.Request) {
	type input struct {
		Name string `json:"name"`
		Type string `json:"type"`
		Indexed bool `json:"indexed"`
	}

	type event struct {
		Name      string  `json:"name"`
		Signature string  `json:"signature"`
		Topic0    string  `json:"topic0"`
		Inputs    []input `json:"inputs"`
	}

	events := make([]event, 0, len(s.Abi.ABI.Events))
	for _, spec := range s.Abi.EventsByTopic {
		inp := make([]input, 0, len(spec.Event.Inputs))
		for _, a := range spec.Event.Inputs {

			inp = append(inp, input{
				Name: a.Name,
				Type: a.Type.String(),
				Indexed: a.Indexed,
			})
		}
		events = append(events, event{
			Name: spec.Name,
			Signature: spec.Signature,
			Topic0: "0x" + hex.EncodeToString(spec.Topic0[:]),
			Inputs: inp,
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"chain_id": s.ChainID,
		"events": events,
	})
}

func (s *Server) handleContractEvents(w http.ResponseWriter, r *http.Request) {
	addr := r.PathValue("address")
	contractAddress := common.HexToAddress(addr).Bytes()
	res, err := s.Store.GetEventsByOnlyContract(context.Background(), s.ChainID, contractAddress)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error:": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"contract": contractAddress,
		"response": res,
	})
}

func (s *Server) handleContractEventsByTxHash(w http.ResponseWriter, r *http.Request) {
	txhashStr := r.PathValue("txhash")
	txhash := common.HexToHash(txhashStr).Bytes()
	res, err := s.Store.GetEventsByTx(context.Background(), s.ChainID, txhash, 50, 0)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err})
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"tx_hash": txhashStr,
		"result": res,
	})
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
