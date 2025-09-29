package dto

type MarkRemovedDTO struct {
	TxHash      string `json:"tx_hash"`
	BlockNumber int64  `json:"block_number"`
	LogIndex    int    `json:"log_index"`
}
