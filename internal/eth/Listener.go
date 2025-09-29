package eth

import (
	"context"
	"encoding/hex"
	"eth_offchain_lab/internal/dto"
	service "eth_offchain_lab/internal/service/event"
	"eth_offchain_lab/log"
	"math/big"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"go.uber.org/zap"
)

const erc20ABIJSON = `[{"anonymous":false,"inputs":[{"indexed":true,"internalType":"address","name":"from","type":"address"},{"indexed":true,"internalType":"address","name":"to","type":"address"},{"indexed":false,"internalType":"uint256","name":"value","type":"uint256"}],"name":"Transfer","type":"event"}]`

type Listener struct {
	httpCli       *ethclient.Client
	wsCli         *ethclient.Client
	service       service.EventService
	parsedABI     abi.ABI
	transferTopic common.Hash
	chainName     string
	confirmations int64
	logger        *log.LoggerZap
}

func NewListener(ctx context.Context, rpcHTTP, rpcWS, chainName string, confirmations int64, svc service.EventService, logger *log.LoggerZap) (*Listener, error) {
	parsed, err := abi.JSON(strings.NewReader(erc20ABIJSON))
	if err != nil {
		return nil, err
	}
	topic := parsed.Events["Transfer"].ID

	httpCli, err := ethclient.DialContext(ctx, rpcHTTP)
	if err != nil {
		return nil, err
	}
	var wsCli *ethclient.Client
	if rpcWS != "" {
		wsCli, err = ethclient.DialContext(ctx, rpcWS)
		if err != nil {
			logger.Warn("ws dial failed, continuing without ws", zap.Error(err))
			wsCli = nil
		} else {
			logger.Info("ws dial success")
		}
	}
	return &Listener{
		httpCli:       httpCli,
		wsCli:         wsCli,
		service:       svc,
		parsedABI:     parsed,
		transferTopic: topic,
		chainName:     chainName,
		confirmations: confirmations,
		logger:        logger,
	}, nil
}

func (l *Listener) Backfill(ctx context.Context, lastProcessed int64) error {
	// default chunk size: try to be friendly to free providers (Alchemy free ~10)
	// you can override by setting env LOGS_BLOCK_RANGE (string -> int)
	const defaultChunk = int64(10) // safe for Alchemy free tier
	const maxChunk = int64(5000)   // if you upgrade provider you may increase
	chunkSize := defaultChunk

	// try to detect a configured chunk size via env (optional)
	if v := os.Getenv("LOGS_BLOCK_RANGE"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil && n > 0 {
			if n > maxChunk {
				chunkSize = maxChunk
			} else {
				chunkSize = n
			}
		}
	}

	head, err := l.httpCli.BlockNumber(ctx)
	if err != nil {
		return err
	}
	target := int64(head)
	if target > l.confirmations {
		target = target - l.confirmations
	}
	if lastProcessed >= target {
		l.logger.Info("backfill: nothing to do",
			zap.Int64("lastProcessed", lastProcessed),
			zap.Int64("target", target))
		return nil
	}

	from := lastProcessed + 1

	for from <= target {
		to := from + chunkSize - 1
		if to > target {
			to = target
		}

		l.logger.Info("backfill fetching logs chunk",
			zap.Int64("from", from),
			zap.Int64("to", to),
			zap.Int64("chunkSize", chunkSize))

		q := ethereum.FilterQuery{
			FromBlock: big.NewInt(from),
			ToBlock:   big.NewInt(to),
			Topics:    [][]common.Hash{{l.transferTopic}},
		}

		var logs []types.Log
		var lastErr error

		// retries with exponential backoff
		retries := 4
		backoff := time.Second
		for i := 0; i < retries; i++ {
			logs, lastErr = l.httpCli.FilterLogs(ctx, q)
			if lastErr == nil {
				break
			}
			// If provider complains about free tier / block range -> reduce chunk and retry immediately (no long backoff)
			errMsg := lastErr.Error()
			if strings.Contains(errMsg, "Under the Free tier") || strings.Contains(errMsg, "up to a 10 block range") ||
				strings.Contains(errMsg, "block range") && strings.Contains(errMsg, "should work") {
				// reduce to safe minimum and retry once with that
				if chunkSize != defaultChunk {
					l.logger.Warn("provider rejected large block range; reducing chunk and retrying",
						zap.Int64("oldChunk", chunkSize), zap.Int64("newChunk", defaultChunk))
					chunkSize = defaultChunk
				}
				// adjust to smaller to and break to outer loop so we recompute to/cycle again
				to = from + chunkSize - 1
				if to > target {
					to = target
				}
				q.FromBlock = big.NewInt(from)
				q.ToBlock = big.NewInt(to)
				// try one more time quickly
				logs, lastErr = l.httpCli.FilterLogs(ctx, q)
				if lastErr == nil {
					break
				}
			}

			l.logger.Warn("FilterLogs error, will retry",
				zap.Int("attempt", i+1),
				zap.Any("error", lastErr))

			time.Sleep(backoff)
			backoff *= 2
		}

		if lastErr != nil {
			// if after retries still error -> return so caller can decide (or you can skip)
			return lastErr
		}

		// process logs sequentially (or in limited concurrency)
		for _, lg := range logs {
			if err := l.processLog(ctx, lg); err != nil {
				l.logger.Error("process log failed", zap.Any("err", err), zap.String("tx", lg.TxHash.Hex()))
			}
		}

		// update indexer_state only after successfully processing chunk
		if err := l.service.SetLastProcessedBlockIfGreater(ctx, l.chainName, to); err != nil {
			l.logger.Error("failed to update last processed block", zap.Any("err", err))
			// do not return fatal; attempt to continue
		} else {
			l.logger.Info("updated last_processed_block", zap.Int64("value", to))
		}

		// small friendly sleep to avoid provider rate-limits
		time.Sleep(150 * time.Millisecond)

		// advance
		from = to + 1
	}

	l.logger.Info("backfill done", zap.Int64("target", target))
	return nil
}

// Subscribe: realtime listen via WS
// Subscribe: subscribe new heads via WS, then fetch logs per block with http client
func (l *Listener) Subscribe(ctx context.Context) error {
	if l.wsCli == nil {
		l.logger.Warn("WS is nil - no websocket configured")
		return nil
	}

	headersCh := make(chan *types.Header)
	sub, err := l.wsCli.SubscribeNewHead(ctx, headersCh)
	if err != nil {
		return err
	}
	l.logger.Info("ws subscribe newHeads success")

	for {
		select {
		case hdr := <-headersCh:
			// for safety, fetch logs for header.Number - confirmations .. header.Number -  (we'll read only final blocks)
			blkNum := hdr.Number.Int64()
			// we want to process blkNum - confirmations (if confirmations>0)
			targetBlk := blkNum - l.confirmations
			if targetBlk < 0 {
				targetBlk = blkNum
			}

			// Only fetch logs for that single block (or for a small window)
			q := ethereum.FilterQuery{
				FromBlock: big.NewInt(targetBlk),
				ToBlock:   big.NewInt(targetBlk),
				Topics:    [][]common.Hash{{l.transferTopic}},
			}
			// If you want to watch only one contract, set Address:
			// q.Addresses = []common.Address{common.HexToAddress(WATCH_CONTRACT)}

			logs, err := l.httpCli.FilterLogs(ctx, q)
			if err != nil {
				l.logger.Error("FilterLogs on new head failed", zap.Any("err", err), zap.Int64("block", targetBlk))
				continue
			}
			for _, lg := range logs {
				if err := l.processLog(ctx, lg); err != nil {
					l.logger.Error("process log from new head failed", zap.Any("err", err))
				}
			}

		case err := <-sub.Err():
			l.logger.Error("newHeads subscription error", zap.Any("err", err))
			return err
		case <-ctx.Done():
			sub.Unsubscribe()
			return ctx.Err()
		}
	}
}

func (l *Listener) processLog(ctx context.Context, lg types.Log) error {
	// decode Transfer (indexed from,to ; data value)
	from := ""
	to := ""
	if len(lg.Topics) >= 3 {
		from = common.HexToAddress(lg.Topics[1].Hex()).Hex()
		to = common.HexToAddress(lg.Topics[2].Hex()).Hex()
	}
	// try unpack
	var valueStr string
	out, err := l.parsedABI.Unpack("Transfer", lg.Data)
	if err == nil && len(out) == 1 {
		if bi, ok := out[0].(*big.Int); ok {
			valueStr = bi.String()
		}
	} else {
		// fallback: raw hex
		valueStr = "0x" + hex.EncodeToString(lg.Data)
	}

	indexedArgs := map[string]interface{}{
		"from": from,
		"to":   to,
	}
	dataMap := map[string]interface{}{
		"value": valueStr,
	}

	dtoIn := dto.CreateEventDTO{
		TxHash:      strings.ToLower(lg.TxHash.Hex()),
		BlockNumber: int64(lg.BlockNumber),
		LogIndex:    int(lg.Index),
		Contract:    strings.ToLower(lg.Address.Hex()),
		Topic0:      strings.ToLower(lg.Topics[0].Hex()),
		IndexedArgs: indexedArgs,
		Data:        dataMap,
		Removed:     lg.Removed,
	}

	// call service (this will call repo.InsertEvent and upsert)
	_, serr := l.service.CreateEvent(ctx, &dtoIn)
	return serr
}
