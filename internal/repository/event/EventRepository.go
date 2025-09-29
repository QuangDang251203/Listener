package repository

import (
	"context"
	"eth_offchain_lab/internal/dto"
	"eth_offchain_lab/internal/entity"
)

type EventRepository interface {
	InsertEvent(ctx context.Context, e *entity.Event) (int64, error) // returns id
	MarkEventRemoved(ctx context.Context, m dto.MarkRemovedDTO) error
	GetEventByID(ctx context.Context, id int64) (*entity.Event, error)
	QueryEvents(ctx context.Context, f dto.EventFilter) ([]*entity.Event, int, error) // returns list + total (total may be -1 if not computed)
	GetLastProcesedBlock(ctx context.Context, chain string) (int64, error)
	SetLastProcessdBlockIfGreater(ctx context.Context, chain string, blk int64) error
}
