package dto

type ReceiptDTO struct {
	TxHash      string `json:"tx_hash"`
	BlockNumber int64  `json:"block_number"`
	Status      bool   `json:"status_bool"`
	RawReceipt  string `json:"raw_receipt"`
}
