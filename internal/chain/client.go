package chain

import (
	"complete-indexer/internal/config"
	"complete-indexer/internal/metrics"
	"context"
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/prometheus/client_golang/prometheus"
)

type Client struct {
	eth *ethclient.Client
	cfg *config.Config
	m *metrics.Metrics
}

func Dial(cfg *config.Config, m *metrics.Metrics) (*Client, error) {
	c, err := ethclient.Dial(cfg.RPCURL)
	if err != nil {
		return nil, err
	}

	return &Client{eth: c, cfg: cfg, m: m}, nil
}

func (c *Client) GetBlockByNumber(ctx context.Context, number uint64) (*types.Block, error) {
	timer := prometheus.NewTimer(c.m.RPCDuration.WithLabelValues("BlockByNumber"))
	defer func() {timer.ObserveDuration()}()

	block, err := c.eth.BlockByNumber(ctx, new(big.Int).SetUint64(number))
	if err != nil {
		c.m.Errors.WithLabelValues("rpc", "BlockByNumber").Inc()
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
	timer := prometheus.NewTimer(c.m.RPCDuration.WithLabelValues("BlockNumber"))
	defer func()  {
		timer.ObserveDuration()	
	}()
	blockNumber, err := c.eth.BlockNumber(ctx)
	if err != nil {
		c.m.Errors.WithLabelValues("rpc", "BlockNumber").Inc()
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

	timer := prometheus.NewTimer(c.m.RPCDuration.WithLabelValues("FilterLogs"))
	defer func(){timer.ObserveDuration()}()
	logs, err := c.eth.FilterLogs(ctx, q)
	if err != nil {
		c.m.Errors.WithLabelValues("rpc", "FilterLogs").Inc()
		return nil, err
	}

	return logs, err
}
