package transaction

import (
	"context"
	"eth_offchain_lab/internal/entity"
)

type TransactionRepository interface {
	InsertTransaction(ctx context.Context, t *entity.Transaction) (int64, error)
	UpdateTransactionStatus(ctx context.Context, txHash, status string) error
	GetTransactionByHash(ctx context.Context, txHash string) (*entity.Transaction, error)
	InsertTxAttempt(ctx context.Context, txHash string, attempt int, rawTx string, nodeResp string) error
	InsertReceipt(ctx context.Context, txHash string, blockNumber int64, status bool, rawReceipt string)
}
