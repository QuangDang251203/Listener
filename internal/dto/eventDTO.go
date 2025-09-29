package dto

import (
	"encoding/json"
	"eth_offchain_lab/internal/entity"
	"eth_offchain_lab/log"
	"fmt"
	"strings"

	"github.com/ethereum/go-ethereum/common"
)

var logger *log.LoggerZap

func init() {
	logger = log.NewLogger()
}

type CreateEventDTO struct {
	TxHash      string                 `json:"tx_hash"`
	BlockNumber int64                  `json:"block_number"`
	LogIndex    int                    `json:"log_index"`
	Contract    string                 `json:"contract_addr"`
	Topic0      string                 `json:"topic0"`
	IndexedArgs map[string]interface{} `json:"indexed_args"`
	Data        map[string]interface{} `json:"data"`
	Removed     bool                   `json:"removed"`
}

func (d *CreateEventDTO) Validate() error {
	if d.TxHash == "" {
		logger.Error("Tx_hash required")
		return fmt.Errorf("Tx_hash required")
	}
	if !strings.HasPrefix(d.TxHash, "0x") || len(d.TxHash) < 66 {
		logger.Error("Invalid Tx_hash")
		return fmt.Errorf("Invalid Tx_hash")
	}
	if d.Contract == "" {
		logger.Error("Contract_addr required")
		return fmt.Errorf("Contract_addr required")
	}
	if !common.IsHexAddress(d.Contract) {
		logger.Error("Invalid contract_add")
		return fmt.Errorf("Invalid contract_add")
	}
	if d.BlockNumber < 0 {
		logger.Error("Block_number must be >= 0")
		return fmt.Errorf("Block_number must be >= 0")
	}
	if d.LogIndex < 0 {
		logger.Error("Log_index must be >= 0")
		return fmt.Errorf("Log_index must be >= 0")
	}
	return nil
}

func (d *CreateEventDTO) ToEntity() (*entity.Event, error) {
	if err := d.Validate(); err != nil {
		return nil, err
	}
	ia := "{}"
	if d.IndexedArgs != nil {
		b, err := json.Marshal(d.IndexedArgs)
		if err != nil {
			logger.Error("IndexedArgs is error")
			return nil, err
		}
		ia = string(b)
	}
	data := "{}"
	if d.Data != nil {
		b, err := json.Marshal(d.Data)
		if err != nil {
			logger.Error("Data is error")
			return nil, err
		}
		data = string(b)
	}

	ev := &entity.Event{
		TxHash:       strings.ToLower(d.TxHash),
		BlockNumber:  d.BlockNumber,
		LogIndex:     d.LogIndex,
		ContractAddr: strings.ToLower(d.Contract),
		Topic0:       strings.ToLower(d.Topic0),
		IndexedArgs:  ia,
		Data:         data,
		Removed:      d.Removed,
	}
	return ev, nil
}
