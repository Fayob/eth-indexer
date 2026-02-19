package model

import "github.com/ethereum/go-ethereum/common"


type ArgValue struct {
	Type  string `json:"type"`
	Value any    `json:"value"`
	Note  string `json:"note,omitempty"`
}

type RollbackResult struct {
	BlocksAffected int64
	EventsAffected int64
	CursorsRewound int64
}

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

type DecodedEvent struct {
	ContractAddress common.Address
	BlockNumber     uint64
	BlockHash       common.Hash
	TxHash          common.Hash
	TxIndex         uint
	LogIndex        uint
	Topic0          common.Hash

	EventName      string
	EventSignature string

	Args        map[string]ArgValue
	IndexedArgs map[string]ArgValue
}