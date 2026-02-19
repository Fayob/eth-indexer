package reorg

import (
	"complete-indexer/internal/model"
	"context"
	"fmt"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// fake chain
type fakeChain struct {
	hashes map[uint64][]byte
}

func (f *fakeChain) GetBlockHashByNumber(ctx context.Context, n uint64) ([]byte, error) {
	return f.hashes[n], nil
}

func (f *fakeChain) GetBlockByNumber(context.Context, uint64) (*types.Block, error){return &types.Block{}, nil}
func (f *fakeChain)	GetLatestBlockNumber(context.Context) (uint64, error){return 0, nil}
func (f *fakeChain) FilterLogs(context.Context, common.Address, uint64, uint64) ([]types.Log, error){return nil, nil}


// fake db
type fakeDB struct {
	hashes map[uint64][]byte
}

func (f *fakeDB) GetBlockHashByNumber(ctx context.Context, chainID int64, n uint64) ([]byte, error) {
	return f.hashes[n], nil
}

func (f *fakeDB) InsertBlock(context.Context, int64, uint64, []byte, []byte, uint64) error { return nil }
func (f *fakeDB) InsertDecodedEvent(context.Context, int64, model.DecodedEvent) error { return nil }
func (f *fakeDB) GetLastProcessedBlockState(context.Context, int64, common.Address) (uint64, error) { return 0, nil }
func (f *fakeDB) UpsertIndexerState(context.Context, int64, common.Address, uint64, []byte) error { return nil }
func (f *fakeDB) RollbackCanonicalRange(context.Context, int64, uint64, uint64) (model.RollbackResult, error) { return model.RollbackResult{}, nil }
func (f *fakeDB) GetCanonicalTip(context.Context, int64) (uint64, error) { return 0, nil }

// Query
func (f *fakeDB) GetEventsByOnlyContract(context.Context, int64, []byte) ([]model.DecodedEventRow, error){ return nil, nil }
func (f *fakeDB) GetEventsByContract(context.Context, int64, []byte, string, int64, int64, []byte, int32, int32) ([]model.DecodedEventRow, error) { return nil, nil }
func (f *fakeDB) GetEventsByTx(context.Context, int64, []byte, int32, int32,) ([]model.DecodedEventRow, error) { return nil, nil }


func TestFindCommonAncestor(t *testing.T)  {
	dbHashes := map[uint64][]byte{
		10: []byte("A"),
		11: []byte("B"),
		12: []byte("C"),
		13: []byte("D"),
		14: []byte("E"),
	}

	rpc := &fakeChain{
		hashes: map[uint64][]byte{
			10: []byte("A"),
			11: []byte("B"),
			12: []byte("X"),
			13: []byte("Y"),
			14: []byte("Z"),
		},
	}

	db := &fakeDB{
		hashes: dbHashes,
	}

	d := &Dectector{Chain: rpc, Store: db}

	ancestor, err := d.FindCommonAncestor(context.Background(), 1, 14, 5)
	if err != nil { 
		fmt.Println("Print error: ", err)
		t.Fatal(err) 
	}
	if ancestor != 11 {
		t.Fatalf("expected ancestor 11, got %d", ancestor)
	}
}