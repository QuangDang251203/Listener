package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"eth_offchain_lab/internal/eth"
	repository "eth_offchain_lab/internal/repository/event"
	"eth_offchain_lab/internal/server"
	evservice "eth_offchain_lab/internal/service/event"
	mylog "eth_offchain_lab/log"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

func main() {
	// 1) init zap logger
	zl, err := zap.NewProduction()
	if err != nil {
		fmt.Fprintf(os.Stderr, "cannot init zap logger: %v\n", err)
		os.Exit(1)
	}
	defer zl.Sync()
	zap.ReplaceGlobals(zl) // now zap.L() works globally

	logger := zl.Sugar() // or use your own wrapper if you have
	logger.Info("starting service")

	ctx := context.Background()

	// 2) load envs with sensible defaults
	rpcHTTP := os.Getenv("RPC_HTTP")
	if rpcHTTP == "" {
		zap.L().Fatal("RPC_HTTP env missing. Set RPC_HTTP to your provider URL (e.g. https://eth-sepolia.g.alchemy.com/v2/YOUR_KEY)")
	}
	rpcWS := os.Getenv("RPC_WS")
	chain := os.Getenv("CHAIN_NAME")
	if chain == "" {
		chain = "sepolia"
	}

	confirmations := int64(6) // default
	if s := os.Getenv("CONFIRMATIONS"); s != "" {
		if n, err := strconv.ParseInt(s, 10, 64); err == nil && n >= 0 {
			confirmations = n
		} else {
			logger.Warnf("invalid CONFIRMATIONS value %q, using default %d", s, confirmations)
		}
	} else {
		logger.Infof("CONFIRMATIONS not set, using default %d", confirmations)
	}

	// 3) pg connect (use env or fallback)
	dsn := os.Getenv("POSTGRES_DSN")
	if dsn == "" {
		dsn = "postgres://postgres:123456@localhost:5432/offchain?sslmode=disable"
		logger.Infof("POSTGRES_DSN not set, using fallback: %s", dsn)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		logger.Fatalf("pg connect failed: %v", err)
	}
	defer pool.Close()
	logger.Info("connected to postgres")

	// 4) repo + service (replace logger usage with your wrapper if required)
	// If your NewEventRepoImpl expects your custom logger, adapt accordingly.
	repo := repository.NewEventRepoImpl(pool, mylog.NewLogger()) // adjust if signature differs
	svc := evservice.NewEventServiceImpl(repo, mylog.NewLogger())

	// 5) start http server wrapper
	srv := server.New(svc, ":8080")
	srv.StartAsync()
	logger.Info("http server started on :8080")

	// 6) create listener
	listener, err := eth.NewListener(ctx, rpcHTTP, rpcWS, chain, confirmations, svc, mylog.NewLogger())
	if err != nil {
		logger.Fatalf("new listener failed: %v", err)
	}
	logger.Info("listener created")

	// 7) get last processed block (handle error)
	last, err := svc.GetLastProcessedBlock(ctx, chain)
	if err != nil {
		logger.Warnf("GetLastProcessedBlock failed, starting from 0: %v", err)
		last = 0
	}
	logger.Infof("last processed block = %d", last)

	// 8) start backfill (background)
	go func() {
		logger.Info("starting backfill")
		if err := listener.Backfill(context.Background(), last); err != nil {
			logger.Errorf("backfill error: %v", err)
		} else {
			logger.Info("backfill finished")
		}
	}()

	// 9) start subscribe with reconnect loop
	go func() {
		for {
			logger.Info("starting subscribe loop")
			if err := listener.Subscribe(context.Background()); err != nil {
				logger.Errorf("subscribe failed: %v, reconnecting in 5s", err)
				time.Sleep(5 * time.Second)
				continue
			}
			logger.Info("subscribe returned without error (exiting loop)")
			return
		}
	}()

	// 10) wait for shutdown signal
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	sig := <-stop
	logger.Infof("received signal %v, shutting down...", sig)

	// 11) graceful shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Errorf("server shutdown error: %v", err)
	} else {
		logger.Info("server shutdown complete")
	}
	logger.Info("exiting main")
}
