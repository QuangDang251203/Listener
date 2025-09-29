package repository

import (
	"context"
	"errors"
	"eth_offchain_lab/constant"
	"eth_offchain_lab/internal/dto"
	"eth_offchain_lab/internal/entity"
	"eth_offchain_lab/log"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type EventRepoImpl struct {
	pool   *pgxpool.Pool
	logger *log.LoggerZap
}

func NewEventRepoImpl(pool *pgxpool.Pool, logger *log.LoggerZap) EventRepository {
	return &EventRepoImpl{pool: pool, logger: logger}
}

func (r *EventRepoImpl) InsertEvent(ctx context.Context, e *entity.Event) (int64, error) {
	r.logger.Info("[Begin] Insert event")
	sql := constant.SQL_INSERT_EVENT
	var id int64
	err := r.pool.QueryRow(ctx, sql,
		e.TxHash,
		e.BlockNumber,
		e.LogIndex,
		e.ContractAddr,
		e.Topic0,
		e.IndexedArgs,
		e.Data,
		e.Removed,
	).Scan(&id)
	if err != nil {
		r.logger.Error("Insert event: %w", zap.Error(err))
		return 0, fmt.Errorf("Insert event: %w", err)
	}
	r.logger.Info("[End] Insert successfully")
	return id, nil
}
func (r *EventRepoImpl) MarkEventRemoved(ctx context.Context, m dto.MarkRemovedDTO) error {
	r.logger.Info("[Begin] MarkEventRemoved with data: ", zap.Any("markRemoved: ", m))
	_, err := r.pool.Exec(ctx, constant.SQL_UPDATE_EVENT,
		strings.ToLower(m.TxHash), m.BlockNumber, m.LogIndex)
	r.logger.Info("[End] Mark event removed")
	return err
}
func (r *EventRepoImpl) GetEventByID(ctx context.Context, id int64) (*entity.Event, error) {
	r.logger.Info("[Begin] GetEventBy with :", zap.Int64("id:", id))
	row := r.pool.QueryRow(ctx, constant.SQL_GET_EVENT_BY_ID, id)
	e := &entity.Event{}
	var indexedArgsText, dataText string
	if err := row.Scan(
		&e.ID,
		&e.TxHash,
		&e.BlockNumber,
		&e.LogIndex,
		&e.ContractAddr,
		&e.Topic0,
		&indexedArgsText,
		&dataText,
		&e.Removed,
		&e.CreatedAt); err != nil {
		r.logger.Error("Get Event by Id error")
		return nil, err
	}
	e.IndexedArgs = indexedArgsText
	e.Data = dataText
	r.logger.Info("[End]Get Event succesfully")
	return e, nil
}
func (r *EventRepoImpl) QueryEvents(ctx context.Context, f dto.EventFilter) ([]*entity.Event, int, error) {
	r.logger.Info("[Begin] Query event")
	if f.Limit <= 0 || f.Limit > 100 {
		r.logger.Warn("Valid Limit")
		f.Limit = 20
	}
	if f.Offset < 0 {
		r.logger.Warn("Valid Offset")
		f.Offset = 0
	}
	conds := []string{"1=1"}
	args := []interface{}{}
	idx := 1
	if f.Contract != "" {
		conds = append(conds, fmt.Sprintf("lower(contract_addr) = lower($%d)", idx))
		args = append(args, f.Contract)
		idx++
	}
	if f.Topic0 != "" {
		conds = append(conds, fmt.Sprintf("topic0 = $%d", idx))
		args = append(args, f.Topic0)
		idx++
	}
	if f.TxHash != "" {
		conds = append(conds, fmt.Sprintf("tx_hash = $%d", idx))
		args = append(args, f.TxHash)
		idx++
	}
	if f.FromBlock != nil {
		conds = append(conds, fmt.Sprintf("block_number >= $%d", idx))
		args = append(args, *f.FromBlock)
		idx++
	}
	if f.ToBlock != nil {
		conds = append(conds, fmt.Sprintf("block_number <= $%d", idx))
		args = append(args, *f.ToBlock)
		idx++
	}
	query := fmt.Sprintf(`%s WHERE %s ORDER BY block_number %s, log_index DESC LIMIT $%d OFFSET $%d`,
		constant.SQL_BASE_EVENT_SELECT,
		strings.Join(conds, " AND "),
		map[bool]string{true: "DESC", false: "ASC"}[f.SortDesc],
		idx,
		idx+1,
	)
	args = append(args, f.Limit, f.Offset)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, -1, err
	}
	defer rows.Close()
	var res []*entity.Event
	for rows.Next() {
		e := &entity.Event{}
		var indexedArgsText, dataText string
		if err := rows.Scan(
			&e.ID,
			&e.TxHash,
			&e.BlockNumber,
			&e.LogIndex,
			&e.ContractAddr,
			&e.Topic0,
			&indexedArgsText,
			&dataText,
			&e.Removed,
			&e.CreatedAt); err != nil {
			return nil, -1, err
		}
		e.IndexedArgs = indexedArgsText
		e.Data = dataText
		res = append(res, e)
	}
	// try to get total (optional)
	var total int
	countQuery := constant.SQL_BASE_EVENT_COUNT + " WHERE " + strings.Join(conds, " AND ")
	if err := r.pool.QueryRow(ctx, countQuery, args[:len(args)-2]...).Scan(&total); err != nil {
		r.logger.Error("Query event fail")
		total = -1 // unknown
	}
	r.logger.Info("[End] Total ", zap.Int("total: ", total))
	return res, total, nil
}

func (r *EventRepoImpl) GetLastProcesedBlock(ctx context.Context, chain string) (int64, error) {
	var last int64
	row := r.pool.QueryRow(ctx, `SELECT last_processed_block FROM indexer_state WHERE chain_name=$1`, chain)
	if err := row.Scan(&last); err != nil {
		if strings.Contains(err.Error(), "no rows") || errors.Is(err, context.Canceled) {
			_, _ = r.pool.Exec(ctx, `INSERT INTO indexer_state (chain_name, last_processed_block) VALUES ($1, $2) ON CONFLICT (chain_name) DO NOTHING`, chain, 0)
			return 0, nil
		}
		return 0, err
	}
	return last, nil
}
func (r *EventRepoImpl) SetLastProcessdBlockIfGreater(ctx context.Context, chain string, blk int64) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO indexer_state (chain_name, last_processed_block, updated_at)
		 VALUES ($1, $2, now())
		 ON CONFLICT (chain_name) DO UPDATE
		 SET last_processed_block = GREATEST(indexer_state.last_processed_block, EXCLUDED.last_processed_block),
		     updated_at = now()`,
		chain, blk)
	return err
}
