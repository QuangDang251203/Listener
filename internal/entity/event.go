package entity

import "time"

type Event struct {
	ID           int64     `json:"id"`
	TxHash       string    `json:"tx_hash"`
	BlockNumber  int64     `json:"block_number"`
	LogIndex     int       `json:"log_index"`
	ContractAddr string    `json:"contract_addr"`
	Topic0       string    `json:"topic0"`
	IndexedArgs  string    `json:"indexed_args"`
	Data         string    `json:"data"`
	Removed      bool      `json:"removed"`
	CreatedAt    time.Time `json:"created_at"`
}
