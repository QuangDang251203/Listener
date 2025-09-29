package entity

import "time"

type Receipt struct {
	ID          int64     `json:"id"`
	TxHash      string    `json:"tx_hash"`
	BlockNumber int64     `json:"block_number"`
	Status      bool      `json:"status_bool"`
	RawReceipt  string    `json:"raw_receipt"`
	CreatedAt   time.Time `json:"created_at"`
}
