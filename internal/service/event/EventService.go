package service

import (
	"context"
	"eth_offchain_lab/internal/dto"
)

type EventService interface {
	CreateEvent(ctx context.Context, in *dto.CreateEventDTO) (*dto.EventResponseDTO, error)
	GetEvent(ctx context.Context, id int64) (*dto.EventResponseDTO, error)
	// Sửa ngay phần eventfilter
	ListEvents(ctx context.Context, filter dto.EventFilter) ([]*dto.EventResponseDTO, int, error)
	MarkRemoved(ctx context.Context, mark dto.MarkRemovedDTO) error
	GetLastProcessedBlock(ctx context.Context, chain string) (int64, error)
	SetLastProcessedBlockIfGreater(ctx context.Context, chain string, blk int64) error
}
