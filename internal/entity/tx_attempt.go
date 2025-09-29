package entity

import "time"

type TxAttempt struct {
	ID            int64     `json:"id"`
	TxHash        string    `json:"tx_hash"`
	AttemptNumber int64     `json:"attempt_number"`
	RawTx         string    `json:"raw_tx"`
	SubmittedAt   time.Time `json:"submitted_at"`
	NodeResponse  string    `json:"node_response"`
}
