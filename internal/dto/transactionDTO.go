package dto

import (
	"errors"
	"eth_offchain_lab/internal/entity"
)

type CreateTxDTO struct {
	From     string `json:"from"`
	To       string `json:"to"`
	Value    string `json:"value"`
	Data     string `json:"data,omitempty"`
	GasLimit *int64 `json:"gas_limit,omitempty"`
}

func (d *CreateTxDTO) Validate() error {
	if d.To == "" {
		return errors.New("to required")
	}
	if d.Value == "" {
		d.Value = "0"
	}
	return nil
}

func (d *CreateTxDTO) ToEntity() *entity.Transaction {
	return &entity.Transaction{
		FromAddr: d.From,
		ToAddr:   d.To,
		Value:    d.Value,
		Data:     d.Data,
		Status:   "created",
	}
}
