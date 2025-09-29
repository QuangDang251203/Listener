package config

import (
	"eth_offchain_lab/log"
	"os"
	"strconv"

	"go.uber.org/zap"
)

type Config struct {
	DBHost        string
	DBPort        string
	DBUser        string
	DBPassword    string
	DBName        string
	RPCWS         string
	RPCHTTP       string
	PostgresDSN   string
	ChainName     string
	Confirmations int
	logger        *log.LoggerZap
}

func (c *Config) log() *zap.Logger {
	if c.logger == nil {
		return zap.NewNop()
	}
	return c.logger.Logger
}

func Load() *Config {
	confirmations := 6
	if v := os.Getenv("CONFIRMATIONS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			confirmations = n
		}
	}

	cfg := &Config{
		DBHost:        os.Getenv("DB_HOST"),
		DBPort:        os.Getenv("DB_PORT"),
		DBName:        os.Getenv("DB_DATABASE"),
		DBUser:        os.Getenv("DB_USERNAME"),
		DBPassword:    os.Getenv("DB_PASSWORD"),
		RPCWS:         os.Getenv("RPC_WS"),
		RPCHTTP:       os.Getenv("RPC_HTTP"),
		PostgresDSN:   os.Getenv("POSTGRESDSN"),
		ChainName:     os.Getenv("CHAIN_NAME"),
		Confirmations: confirmations,
	}

	cfg.logger = log.NewLogger()
	if cfg.DBHost == "" ||
		cfg.DBName == "" ||
		cfg.DBPort == "" ||
		cfg.DBUser == "" ||
		cfg.DBPassword == "" {
		cfg.log().Error("Information incorrect")
	}
	if cfg.RPCWS == "" || cfg.RPCHTTP == "" {
		cfg.log().Error("RPC_WS and RPC_HTTP must be set")
	}
	if cfg.PostgresDSN == "" {
		cfg.log().Error("Postgres_DNS is incorrect")
	}
	if cfg.ChainName == "" {
		cfg.ChainName = "sepolia"
	}
	return cfg
}
