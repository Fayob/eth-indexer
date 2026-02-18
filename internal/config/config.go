package config

import (
	"log"
	"os"
	"strconv"

	"github.com/ethereum/go-ethereum/common"
	"github.com/joho/godotenv"
)

type Config struct {
	RPCURL string
	DBURL string
	PATH string
	CONTRACT common.Address
	BLOCKNUMBER uint64
	CHAINID int64
	BATCH_SIZE uint64
	CONFIRMATIONS uint64
	SLEEPDELAY int64
}


func LoadConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file:", err)
	}

	rpcUrl := os.Getenv("RPC_URL")
	dbUrl := os.Getenv("DATABASE_URL")
	path := os.Getenv("ABI_PATH")
	contract := common.HexToAddress(os.Getenv("CONTRACT"))

	blockNumber, _ := strconv.ParseUint(os.Getenv("BLOCK_NUM"), 10, 64)
	chainID, _ := strconv.ParseInt(os.Getenv("CHAIN_ID"), 10, 64)
	batchSize, _ := strconv.ParseUint(os.Getenv("BATCH_SIZE"), 10, 64)
	confirmations, _ := strconv.ParseUint(os.Getenv("CONFIRMATIONS"), 10, 64)
	sleepDelay, _ := strconv.ParseInt(os.Getenv("SLEEP_DELAY"), 10, 64)

	return &Config{
		RPCURL: rpcUrl,
		DBURL: dbUrl,
		PATH: path,
		BLOCKNUMBER: blockNumber,
		CHAINID: chainID,
		CONTRACT: contract,
		BATCH_SIZE: batchSize,
		CONFIRMATIONS: confirmations,
		SLEEPDELAY: sleepDelay,
	}
}