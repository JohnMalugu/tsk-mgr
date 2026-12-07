package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

var (
	ErrVSStageNotFound     = errors.New("value stream stage not found")
	ErrVSStageCodeConflict = errors.New("value stream stage with this code already exists")
)

// ValueStreamRepository defines persistence operations for ITIL 4 Value Stream Mapping
type ValueStreamRepository interface {
	CreateStage(ctx context.Context, st *model.ValueStreamStage) error
	GetStageByID(ctx context.Context, id string) (*model.ValueStreamStage, error)
	UpdateStage(ctx context.Context, st *model.ValueStreamStage) error
	DeleteStage(ctx context.Context, id string) error
	ListStages(ctx context.Context, filter model.ValueStreamStageFilter) ([]model.ValueStreamStage, int, error)
	GetValueStreamAnalytics(ctx context.Context, workspaceID string) (*model.ValueStreamAnalytics, error)
}

type valueStreamRepository struct {
	db *sql.DB
}

// NewValueStreamRepository creates a SQLite-backed ValueStreamRepository
func NewValueStreamRepository(db *sql.DB) ValueStreamRepository {
	return &valueStreamRepository{db: db}
}

func (r *valueStreamRepository) CreateStage(ctx context.Context, st *model.ValueStreamStage) error {
	query := `
		INSERT INTO value_stream_stages (
			id, workspace_id, stream_name, code, name, stage_type, sequence_order,
			process_hours, wait_hours, percent_ca, is_bottleneck, owner_id, status,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		st.ID, st.WorkspaceID, st.StreamName, st.Code, st.Name, st.StageType, st.SequenceOrder,
		st.ProcessHours, st.WaitHours, st.PercentCA, st.IsBottleneck, st.OwnerID, st.Status,
		st.CreatedAt, st.UpdatedAt,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return ErrVSStageCodeConflict
		}
		return err
	}
	return nil
}

func scanVSStage(row interface{ Scan(dest ...any) error }) (*model.ValueStreamStage, error) {
	var st model.ValueStreamStage
	var owner sql.NullString
	if err := row.Scan(
		&st.ID, &st.WorkspaceID, &st.StreamName, &st.Code, &st.Name, &st.StageType, &st.SequenceOrder,
		&st.ProcessHours, &st.WaitHours, &st.PercentCA, &st.IsBottleneck, &owner, &st.Status,
		&st.CreatedAt, &st.UpdatedAt,
	); err != nil {
		return nil, err
	}
	st.OwnerID = owner.String
	return &st, nil
}

func (r *valueStreamRepository) GetStageByID(ctx context.Context, id string) (*model.ValueStreamStage, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, stream_name, code, name, stage_type, sequence_order,
		       process_hours, wait_hours, percent_ca, is_bottleneck, owner_id, status,
		       created_at, updated_at
		FROM value_stream_stages WHERE id = ?
	`, id)
	st, err := scanVSStage(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrVSStageNotFound
	}
	return st, err
}

func (r *valueStreamRepository) UpdateStage(ctx context.Context, st *model.ValueStreamStage) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE value_stream_stages
		SET name = ?, sequence_order = ?, process_hours = ?, wait_hours = ?,
		    percent_ca = ?, is_bottleneck = ?, owner_id = ?, status = ?, updated_at = ?
		WHERE id = ?
	`, st.Name, st.SequenceOrder, st.ProcessHours, st.WaitHours,
		st.PercentCA, st.IsBottleneck, st.OwnerID, st.Status, st.UpdatedAt, st.ID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrVSStageNotFound
	}
	return nil
}

func (r *valueStreamRepository) DeleteStage(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM value_stream_stages WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrVSStageNotFound
	}
	return nil
}

func (r *valueStreamRepository) ListStages(ctx context.Context, filter model.ValueStreamStageFilter) ([]model.ValueStreamStage, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}

	if filter.WorkspaceID != "" {
		where = append(where, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.StreamName != "" {
		where = append(where, "LOWER(stream_name) = ?")
		args = append(args, strings.ToLower(filter.StreamName))
	}
	if filter.StageType != "" {
		where = append(where, "stage_type = ?")
		args = append(args, filter.StageType)
	}
	if filter.Status != "" {
		where = append(where, "status = ?")
		args = append(args, filter.Status)
	}
	if filter.BottleneckOnly {
		where = append(where, "is_bottleneck = 1")
	}

	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM value_stream_stages WHERE %s", whereSQL), args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query := fmt.Sprintf(`
		SELECT id, workspace_id, stream_name, code, name, stage_type, sequence_order,
		       process_hours, wait_hours, percent_ca, is_bottleneck, owner_id, status,
		       created_at, updated_at
		FROM value_stream_stages WHERE %s
		ORDER BY stream_name ASC, sequence_order ASC LIMIT ? OFFSET ?
	`, whereSQL)
	queryArgs := append(args, limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result := make([]model.ValueStreamStage, 0)
	for rows.Next() {
		st, err := scanVSStage(rows)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, *st)
	}
	return result, total, rows.Err()
}

func (r *valueStreamRepository) GetValueStreamAnalytics(ctx context.Context, workspaceID string) (*model.ValueStreamAnalytics, error) {
	stats := &model.ValueStreamAnalytics{
		StageTypeDistribution: make(map[string]int),
	}

	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM value_stream_stages WHERE workspace_id = ?`, workspaceID).Scan(&stats.TotalStages)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM value_stream_stages WHERE workspace_id = ? AND status = ?`, workspaceID, model.VSStatusActive).Scan(&stats.ActiveStages)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM value_stream_stages WHERE workspace_id = ? AND is_bottleneck = 1`, workspaceID).Scan(&stats.BottleneckStages)

	var sumProc, sumWait, avgCA sql.NullFloat64
	_ = r.db.QueryRowContext(ctx, `
		SELECT SUM(process_hours), SUM(wait_hours), AVG(percent_ca)
		FROM value_stream_stages WHERE workspace_id = ?
	`, workspaceID).Scan(&sumProc, &sumWait, &avgCA)
	if sumProc.Valid {
		stats.TotalProcessHours = math.Round(sumProc.Float64*100) / 100
	}
	if sumWait.Valid {
		stats.TotalWaitHours = math.Round(sumWait.Float64*100) / 100
	}
	stats.TotalLeadTimeHours = math.Round((stats.TotalProcessHours+stats.TotalWaitHours)*100) / 100
	if stats.TotalLeadTimeHours > 0 {
		stats.FlowEfficiencyPct = math.Round((stats.TotalProcessHours/stats.TotalLeadTimeHours)*10000) / 100
	}
	if avgCA.Valid {
		stats.AvgPercentCA = math.Round(avgCA.Float64*100) / 100
	}

	typeRows, err := r.db.QueryContext(ctx, `SELECT stage_type, COUNT(*) FROM value_stream_stages WHERE workspace_id = ? GROUP BY stage_type`, workspaceID)
	if err == nil {
		defer typeRows.Close()
		for typeRows.Next() {
			var st string
			var cnt int
			if scanErr := typeRows.Scan(&st, &cnt); scanErr == nil {
				stats.StageTypeDistribution[st] = cnt
			}
		}
	}

	// Composite Value Stream Efficiency Index (0-100)
	// Weighted: 50% Flow Efficiency, 35% Avg %C&A, 15% non-bottleneck ratio
	flowPart := stats.FlowEfficiencyPct
	caPart := stats.AvgPercentCA
	bnPart := 100.0
	if stats.TotalStages == 0 {
		flowPart = 100.0
		caPart = 100.0
	} else {
		bnPart = (float64(stats.TotalStages-stats.BottleneckStages) / float64(stats.TotalStages)) * 100.0
	}
	index := 0.50*flowPart + 0.35*caPart + 0.15*bnPart
	if index < 0 {
		index = 0
	}
	if index > 100 {
		index = 100
	}
	stats.ValueStreamEfficiencyIndex = math.Round(index*100) / 100

	return stats, nil
}
