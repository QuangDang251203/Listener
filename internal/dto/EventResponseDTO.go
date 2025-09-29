package dto

import (
	"encoding/json"
	"eth_offchain_lab/internal/entity"
	"time"
)

type EventResponseDTO struct {
	ID           int64                  `json:"id"`
	TxHash       string                 `json:"tx_hash"`
	BlockNumber  int64                  `json:"block_number"`
	LogIndex     int                    `json:"log_index"`
	ContractAddr string                 `json:"contract_addr"`
	Topic0       string                 `json:"topic0"`
	IndexedArgs  map[string]interface{} `json:"indexed_args"`
	Data         map[string]interface{} `json:"data"`
	Removed      bool                   `json:"removed"`
	CreatedAt    time.Time              `json:"created_at"`
}

func FromEntityToResponse(e *entity.Event) (*EventResponseDTO, error) {
	var ia map[string]interface{}
	var data map[string]interface{}
	if err := json.Unmarshal([]byte(e.IndexedArgs), &ia); err != nil {
		ia = map[string]interface{}{"raw": e.IndexedArgs}
	}
	if err := json.Unmarshal([]byte(e.Data), &data); err != nil {
		data = map[string]interface{}{"raw": e.Data}
	}
	return &EventResponseDTO{
		ID:           e.ID,
		TxHash:       e.TxHash,
		BlockNumber:  e.BlockNumber,
		LogIndex:     e.LogIndex,
		ContractAddr: e.ContractAddr,
		Topic0:       e.Topic0,
		IndexedArgs:  ia,
		Data:         data,
		Removed:      e.Removed,
		CreatedAt:    e.CreatedAt,
	}, nil
}
