package abi

import (
	"os"
	"testing"

	"github.com/ethereum/go-ethereum/crypto"
)

func TestRegistry(t *testing.T)  {
	abiJSON := `[
		{"anonymous":false,"inputs":[
		{"indexed":true,"name":"from","type":"address"},
		{"indexed":true,"name":"to","type":"address"},
		{"indexed":false,"name":"value","type":"uint256"}
	  ],"name":"Transfer","type":"event"}
	]`

	tmp, err := os.CreateTemp("", "abi-*.json")
	if err != nil { t.Fatal(err)}
	defer os.Remove(tmp.Name())

	if _, err := tmp.WriteString(abiJSON); err != nil { t.Fatal(err) }
	_ = tmp.Close()

	reg, err := LoadFromFile(tmp.Name())
	if err != nil { t.Fatal(err) }

	sig := "Transfer(address,address,uint256)"
	want := crypto.Keccak256Hash([]byte(sig)).Bytes()

	found := false
	for topic := range reg.EventsByTopic {
		if string(topic[:]) == string(want) {
			found = true
			break
		}
	}

	if !found {
		t.Fatalf("expected Transfer topic0 to exist in registry map")
	}
}