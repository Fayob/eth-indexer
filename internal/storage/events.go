package storage

import (
	"complete-indexer/internal/decoder"
	"context"
	"encoding/json"
	"fmt"

	"github.com/prometheus/client_golang/prometheus"
)

func (s *Store) InsertDecodedEvent(ctx context.Context, chainID int64, ev decoder.DecodedEvent) error {
	argsJSON, _ := json.Marshal(ev.Args)
	idxJSON, _ := json.Marshal(ev.IndexedArgs)

	timer := prometheus.NewTimer(s.m.DBDuration.WithLabelValues("insert_event"))
	defer timer.ObserveDuration()

	_, err := s.pool.Exec(ctx, `
		INSERT INTO decoded_events(
			chain_id, contract_address, block_number, 
			block_hash, tx_hash, tx_index, log_index, 
			topic0, event_name, event_signature, 
			args, indexed_args, canonical
		) VALUES (
		 	$1, $2, $3, $4, $5, $6, $7, $8, $9, 
			$10, $11::jsonb, $12::jsonb, true
		) ON CONFLICT (chain_id, tx_hash, log_index) DO NOTHING
	`, chainID, ev.ContractAddress, ev.BlockNumber, ev.BlockHash, ev.TxHash,
		ev.TxIndex, ev.LogIndex, ev.Topic0, ev.EventName, ev.EventSignature,
		string(argsJSON), string(idxJSON),
	)
	if err != nil {
		s.m.Errors.WithLabelValues("db", "insert_event").Inc()
		return fmt.Errorf("insert decoded event: %w", err)
	}
	return nil
}
