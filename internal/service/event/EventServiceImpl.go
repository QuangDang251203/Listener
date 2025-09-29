package service

import (
	"context"
	"eth_offchain_lab/internal/dto"
	repository "eth_offchain_lab/internal/repository/event"
	"eth_offchain_lab/log"
	"fmt"

	"go.uber.org/zap"
)

type EventServiceImpl struct {
	repo   repository.EventRepository
	logger *log.LoggerZap
}

func NewEventServiceImpl(repo repository.EventRepository, logger *log.LoggerZap) EventService {
	return &EventServiceImpl{
		repo:   repo,
		logger: logger,
	}
}
func (s *EventServiceImpl) CreateEvent(ctx context.Context, in *dto.CreateEventDTO) (*dto.EventResponseDTO, error) {
	s.logger.Info("[Begin] Create Event with", zap.Any("data", in))
	ev, err := in.ToEntity()
	if err != nil {
		s.logger.Error("Map fail", zap.Any("error:", err))
		return nil, err
	}
	id, err := s.repo.InsertEvent(ctx, ev)
	if err != nil {
		s.logger.Error("Create Event fail", zap.Any("error:", err))
		return nil, fmt.Errorf("repo insert: %w", err)
	}
	ev.ID = id
	resp, err := dto.FromEntityToResponse(ev)
	if err != nil {
		s.logger.Error("Fail map to DTOResponse", zap.Any("error", err))
		return nil, err
	}
	s.logger.Info("[End]Create event successfully")
	return resp, nil
}

func (s *EventServiceImpl) GetEvent(ctx context.Context, id int64) (*dto.EventResponseDTO, error) {
	s.logger.Info("[Begin]Get event with", zap.Int64("id:", id))
	e, err := s.repo.GetEventByID(ctx, id)
	if err != nil {
		s.logger.Error("Get event fail")
		return nil, err
	}
	s.logger.Info("[End]Get event successfully")
	return dto.FromEntityToResponse(e)
}

func (s *EventServiceImpl) ListEvents(ctx context.Context, filter dto.EventFilter) ([]*dto.EventResponseDTO, int, error) {
	s.logger.Info("[Begin] ListEvents with request :", zap.Any("filter:", filter))
	ents, total, err := s.repo.QueryEvents(ctx, filter)
	if err != nil {
		s.logger.Error("Get List Event fail", zap.Any("error:", err))
		return nil, 0, err
	}
	out := make([]*dto.EventResponseDTO, 0, len(ents))
	for _, e := range ents {
		m, _ := dto.FromEntityToResponse(e)
		out = append(out, m)
	}
	s.logger.Info("[End]Get list successfully with", zap.Int("total:", total))
	return out, total, nil
}

func (s *EventServiceImpl) MarkRemoved(ctx context.Context, mark dto.MarkRemovedDTO) error {
	s.logger.Info("[Begin] Mark Removed with", zap.Any("mark: ", mark))
	return s.repo.MarkEventRemoved(ctx, mark)
}

func (s *EventServiceImpl) GetLastProcessedBlock(ctx context.Context, chain string) (int64, error) {
	s.logger.Info("GetLastProcessedBlock", zap.String("chain", chain))
	return s.repo.GetLastProcesedBlock(ctx, chain)
}

func (s *EventServiceImpl) SetLastProcessedBlockIfGreater(ctx context.Context, chain string, blk int64) error {
	s.logger.Info("SetLastProcessedBlockIfGreater", zap.String("chain", chain), zap.Int64("block", blk))
	return s.repo.SetLastProcessdBlockIfGreater(ctx, chain, blk)
}
