package decoder

import (
	"encoding/hex"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type ArgValue struct {
	Type  string `json:"type"`
	Value any    `json:"value"`
	Note  string `json:"note,omitempty"`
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

func DecodeLog(ev abi.Event, lg types.Log) (DecodedEvent, error) {
	if len(lg.Topics) == 0 {
		return DecodedEvent{}, fmt.Errorf("Log gas no topics")
	}

	out := DecodedEvent{
		ContractAddress: lg.Address,
		BlockNumber:     lg.BlockNumber,
		BlockHash:       lg.BlockHash,
		TxHash:          lg.TxHash,
		TxIndex:         lg.TxIndex,
		LogIndex:        lg.Index,
		Topic0:          lg.Topics[0],
		EventName:       ev.Name,
		EventSignature:  ev.Sig,
		Args:            map[string]ArgValue{},
		IndexedArgs:     map[string]ArgValue{},
	}

	nonIdx := ev.Inputs.NonIndexed()
	if len(nonIdx) > 0 {
		vals, err := nonIdx.Unpack(lg.Data)
		if err != nil {
			return DecodedEvent{}, fmt.Errorf("unpack non-indexed: %w", err)
		}
		for i, input := range nonIdx {
			out.Args[input.Name] = toArgValue(input.Type, vals[i])
		}
	}

	idx := indexedArgs(ev.Inputs)
	if len(idx) > 0 {
		if len(lg.Topics)-1 < len(idx) {
			return DecodedEvent{}, fmt.Errorf("not enough topics for indexed inputs")
		}
		for i, input := range idx {
			topic := lg.Topics[i+1]
			if isDynamicIndexed(input.Type) {
				out.IndexedArgs[input.Name] = ArgValue{
					Type:  input.Type.String(),
					Value: "0x" + hex.EncodeToString(topic.Bytes()),
					Note:  "dynamic indexed value stored as keccak256 hash",
				}
				continue
			}
			v, err := decodeTopicValue(input.Type, topic)
			if err != nil {
				return DecodedEvent{}, fmt.Errorf("decode indexed %s: %w", input.Name, err)
			}
			out.IndexedArgs[input.Name] = toArgValue(input.Type, v)
		}
	}

	// merge indexed into args
	for k, v := range out.IndexedArgs {
		out.Args[k] = v
	}

	return out, nil
}

func indexedArgs(args abi.Arguments) abi.Arguments {
	out := make(abi.Arguments, 0)
	for _, a := range args {
		if a.Indexed {
			out = append(out, a)
		}
	}
	return out
}

func isDynamicIndexed(t abi.Type) bool {
	switch t.T {
	case abi.StringTy, abi.SliceTy, abi.BytesTy:
		return true
	}
	return false
}

func decodeTopicValue(t abi.Type, topic common.Hash) (any, error) {
	b := topic.Bytes()

	switch t.T {
	case abi.AddressTy:
		return common.BytesToAddress(b[12:]), nil
	case abi.BoolTy:
		return new(big.Int).SetBytes(b).Cmp(big.NewInt(0)) != 0, nil
	case abi.IntTy, abi.UintTy:
		return new(big.Int).SetBytes(b), nil
	case abi.HashTy:
		return common.BytesToHash(b), nil
	case abi.FixedBytesTy:
		return "0x" + hex.EncodeToString(b), nil
	default:
		return "0x" + hex.EncodeToString(b), nil
	}
}

func toArgValue(t abi.Type, v any) ArgValue {
	switch vv := v.(type) {
	case common.Address:
		return ArgValue{Type: t.String(), Value: vv.Hex()}
	case common.Hash:
		return ArgValue{Type: t.String(), Value: vv.Hex()}
	case *big.Int:
		return ArgValue{Type: t.String(), Value: vv.String()}
	case []byte:
		return ArgValue{Type: t.String(), Value: "0x" + hex.EncodeToString(vv)}
	default:
		return ArgValue{Type: t.String(), Value: v}
	}
}