package chain

import (
	"complete-indexer/internal/config"
	"context"
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

type Client struct {
	eth *ethclient.Client
	cfg *config.Config
}

func Dial(cfg *config.Config,) (*Client, error) {
	c, err := ethclient.Dial(cfg.RPCURL)
	if err != nil {
		return nil, err
	}

	return &Client{eth: c, cfg: cfg}, nil
}

func (c *Client) GetBlockByNumber(ctx context.Context, number uint64) (*types.Block, error) {
	
	block, err := c.eth.BlockByNumber(ctx, new(big.Int).SetUint64(number))
	if err != nil {
		return nil, err
	}

	return block, nil
}

func (c *Client) GetBlockHashByNumber(ctx context.Context, number uint64) ([]byte, error) {
	b, err := c.GetBlockByNumber(ctx, number)
	if err != nil {
		log.Println("Get block hash by number", err)
		return  nil, err
	}
	return b.Hash().Bytes(), nil
}

func (c *Client) GetLatestBlockNumber(ctx context.Context) (uint64, error) {

	blockNumber, err := c.eth.BlockNumber(ctx)
	if err != nil {
		return 0, err
	}

	return blockNumber, nil
}

func (c *Client) FilterLogs(
	ctx context.Context, 
	addr common.Address,
	from uint64,
	to uint64,
	) ([]types.Log, error) {
	q := ethereum.FilterQuery{
		Addresses: []common.Address{addr},
		FromBlock: new(big.Int).SetUint64(from),
		ToBlock: new(big.Int).SetUint64(to),
	}

	logs, err := c.eth.FilterLogs(ctx, q)
	if err != nil {
		return nil, err
	}

	return logs, err
}
