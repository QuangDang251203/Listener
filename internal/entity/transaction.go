package entity

import "time"

type Transaction struct {
	ID        int64     `json:"id"`
	TxHash    string    `json:"tx_hash"`
	FromAddr  string    `json:"from_addr"`
	ToAddr    string    `json:"to_addr"`
	Nonce     *int64    `json:"nonce,omitempty"`
	Value     string    `json:"value"`
	Data      string    `json:"data"`
	GasLimit  *int64    `json:"gas_limit,omitempty"`
	GasPrice  *int64    `json:"gas_price,omitempty"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}
