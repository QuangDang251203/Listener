package dto

type TxAttemptDTO struct {
	TxHash   string `json:"tx_hash"`
	Attempt  int    `json:"attempt_number"`
	RawTx    string `json:"raw_tx"`
	NodeResp string `json:"node_response"`
}
