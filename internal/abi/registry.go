package abi

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/crypto"
)

type EventSpec struct {
	Name      string
	Signature string
	Topic0    [32]byte
	Event     abi.Event
}

type Registry struct {
	ABI           abi.ABI
	EventsByTopic map[[32]byte]EventSpec
	ABISourceHash string
}

func LoadFromFile(path string) (*Registry, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("unable to read file from path")
		return nil, err
	}

	parsed, err := abi.JSON(strings.NewReader(string(b)))
	if err != nil {
		return nil, err
	}

	h := sha256.Sum256(b)
	events := make(map[[32]byte]EventSpec)

	for _, ev := range parsed.Events {
		topic := crypto.Keccak256Hash([]byte(ev.Sig))
		var t0 [32]byte
		copy(t0[:], topic.Bytes())

		events[t0] = EventSpec{
			Name: ev.Name,
			Signature: ev.Sig,
			Topic0: t0,
			Event: ev,
		}
	}

	return &Registry{
		ABI: parsed,
		EventsByTopic: events,
		ABISourceHash: "sha256:" + hex.EncodeToString(h[:]),
	}, nil
}
