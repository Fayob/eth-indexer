package storage

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type DecodedEventRow struct {
	ChainID         int64
	ContractAddress string
	BlockNumber     int64
	BlockHash       string
	TxHash          string
	TxIndex         int32
	LogIndex        int32
	Topic0          string
	EventName       string
	EventSignature  string
	Args            map[string]any
	IndexedArgs     map[string]any
	Canonical       bool
}

func (s *Store) GetEventsByOnlyContract(ctx context.Context, chainID int64, contract []byte) ([]DecodedEventRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT
			chain_id, encode(contract_address, 'hex') as contract_address,
			block_number, encode(block_hash, 'hex') as block_hash,
			encode(tx_hash, 'hex') as tx_hash, tx_index, log_index,
			encode(topic0, 'hex') as topic0, event_name, event_signature, 
			args, indexed_args, canonical
		FROM decoded_events
		WHERE chain_id = $1 AND contract_address = $2 AND canonical = true
	`, chainID, contract)
	if err != nil {
		return nil, err
	}
	
	return scanDecodedEventRows(rows)
}

func (s *Store) GetEventsByContract(
	ctx context.Context,
	chainID int64,
	contractBytes []byte,
	eventName string,
	fromBlock, toBlock int64,
	txHashBytes []byte,
	limit, offset int32,
) ([]DecodedEventRow, error) {
	base := `
		SELECT
			chain_id, encode(contract_address, 'hex') as contract_address,
			block_number, encode(block_hash, 'hex') as block_hash,
			encode(tx_hash, 'hex') as tx_hash, tx_index, log_index,
			encode(topic0, 'hex') as topic0, event_name, event_signature, 
			args, indexed_args, canonical
		FROM decoded_events
		WHERE chain_id = $1 AND contract_address = $2 AND canonical = true
	`

	args := []any{chainID, contractBytes}
	argPos := 3

	if eventName != "" {
		base += " AND event_name = $" + itoa(argPos)
		args = append(args, eventName)
	}

	if fromBlock >= 0 {
		base += " AND block_number = $" + itoa(argPos)
		args = append(args, fromBlock)
	}

	if toBlock >= 0 {
		base += " AND block_number <= $" + itoa(argPos)
		args = append(args, toBlock)
		argPos++
	}

	if txHashBytes != nil {
		base += " AND tx_hash = $" + itoa(argPos)
		args = append(args, txHashBytes)
		argPos++
	}

	base += " ORDER BY block_number DESC, log_index DESC"
	base += " LIMIT $" + itoa(argPos) + " OFFSET $" + itoa(argPos+1)
	args = append(args, limit, offset)

	rows, err := s.pool.Query(ctx, base, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanDecodedEventRows(rows)
}

func (s *Store) GetEventsByTx(
	ctx context.Context,
	chainID int64,
	txHashBytes []byte,
	limit, offset int32,
) ([]DecodedEventRow, error) {

	rows, err := s.pool.Query(ctx, `
		SELECT
			chain_id,
			encode(contract_address, 'hex') as contract_address,
			block_number,
			encode(block_hash, 'hex') as block_hash,
			encode(tx_hash, 'hex') as tx_hash,
			tx_index,
			log_index,
			encode(topic0, 'hex') as topic0,
			event_name,
			event_signature,
			args,
			indexed_args,
			canonical
		FROM decoded_events
		WHERE chain_id = $1
		  AND tx_hash = $2
		  AND canonical = true
		ORDER BY log_index ASC
		LIMIT $3 OFFSET $4
	`, chainID, txHashBytes, limit, offset)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanDecodedEventRows(rows)
}

func scanDecodedEventRows(rows pgx.Rows) ([]DecodedEventRow, error) {
	out := make([]DecodedEventRow, 0)
	for rows.Next() {
		var r DecodedEventRow
		var contractHex, blockHashHex, txHashHex, topic0Hex string
		var args map[string]any
		var indexed map[string]any

		err := rows.Scan(
			&r.ChainID,
			&contractHex,
			&r.BlockNumber,
			&blockHashHex,
			&txHashHex,
			&r.TxIndex,
			&r.LogIndex,
			&topic0Hex,
			&r.EventName,
			&r.EventSignature,
			&args,
			&indexed,
			&r.Canonical,
		)
		if err != nil {
			return nil, err
		}

		r.ContractAddress = "0x" + contractHex
		r.BlockHash = "0x" + blockHashHex
		r.TxHash = "0x" + txHashHex
		r.Topic0 = "0x" + topic0Hex
		r.Args = args
		r.IndexedArgs = indexed

		out = append(out, r)
	}
	return out, rows.Err()
}

func itoa(i int) string {
	// i will never be huge here; simple conversion
	if i == 0 {
		return "0"
	}
	buf := make([]byte, 0, 12)
	n := i
	for n > 0 {
		d := n % 10
		buf = append([]byte{byte('0' + d)}, buf...)
		n /= 10
	}
	return string(buf)
}