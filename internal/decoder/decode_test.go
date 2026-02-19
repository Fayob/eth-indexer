package decoder

import (
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

func TestDecodeLog(t *testing.T)  {
	abiJSON := `[
	  {"anonymous":false,"inputs":[
		{"indexed":true,"name":"from","type":"address"},
		{"indexed":true,"name":"to","type":"address"},
		{"indexed":false,"name":"value","type":"uint256"}
	  ],"name":"Transfer","type":"event"}
	]`

	parsedAbi, err := abi.JSON(strings.NewReader(abiJSON))
	if err != nil { t.Fatal(err) }

	ev := parsedAbi.Events["Transfer"]

	from := common.HexToAddress("0x1111111111111111111111111111111111111111")
	to := common.HexToAddress("0x2222222222222222222222222222222222222222")
	value := big.NewInt(12345)

	topic0 := common.BytesToHash(common.FromHex(common.Bytes2Hex(ev.ID.Bytes())))
	// topic0 := ev.ID

	lg := types.Log{
		Address: common.HexToAddress("0x9999999999999999999999999999999999999999"),
		Topics: []common.Hash{
			ev.ID,
			common.BytesToHash(common.LeftPadBytes(from.Bytes(), 32)),
			common.BytesToHash(common.LeftPadBytes(to.Bytes(), 32)),
		},
		Data: mustPack(t, ev.Inputs.NonIndexed(), value),
		BlockNumber: 100,
	}
	out, err := DecodeLog(ev, lg)
	if err != nil { t.Fatal(err) }

	if out.EventName != "Transfer" { t.Fatalf("expected Transfer, got %s", out.EventName)}
	if out.Topic0 != topic0 && out.Topic0 != ev.ID { t.Fatalf("topic0 mismatch: %v != %v", out.Args["to"].Value, topic0.Hex())}
	if out.Args["from"].Value != from.Hex() { t.Fatalf("from mismatch: %v != %v", out.Args["from"].Value, from.Hex()) }
	if out.Args["to"].Value != to.Hex() { t.Fatalf("to mismatch: %v != %v", out.Args["to"].Value, to.Hex()) }
	if out.Args["value"].Value != value.String() { t.Fatalf("value mismatch: %v != %v", out.Args["to"].Value, value.String()) }
}

func mustPack(t *testing.T, args abi.Arguments, values ...any) []byte {
	t.Helper()
	b, err := args.Pack(values...)
	if err != nil { t.Fatal(err) }
	return b
}