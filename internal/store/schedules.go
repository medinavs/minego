package store

import (
	"context"
	"database/sql"

	"minego/internal/core"
)

// ScheduleRepo is the SQLite implementation of core.ScheduleRepository.
type ScheduleRepo struct{ db *sql.DB }

func NewScheduleRepo(db *sql.DB) *ScheduleRepo { return &ScheduleRepo{db: db} }

func (r *ScheduleRepo) Add(ctx context.Context, s core.Schedule) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO schedules (server_id, cron, action, command, enabled) VALUES (?, ?, ?, ?, ?)`,
		s.ServerID, s.Cron, s.Action, s.Command, boolToInt(s.Enabled))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *ScheduleRepo) List(ctx context.Context) ([]core.Schedule, error) {
	return r.query(ctx, `SELECT id, server_id, cron, action, command, enabled FROM schedules ORDER BY id`)
}

func (r *ScheduleRepo) ListForServer(ctx context.Context, serverID string) ([]core.Schedule, error) {
	return r.query(ctx, `SELECT id, server_id, cron, action, command, enabled FROM schedules WHERE server_id = ? ORDER BY id`, serverID)
}

func (r *ScheduleRepo) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM schedules WHERE id = ?`, id)
	return err
}

func (r *ScheduleRepo) query(ctx context.Context, q string, args ...any) ([]core.Schedule, error) {
	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []core.Schedule
	for rows.Next() {
		var s core.Schedule
		var enabled int
		if err := rows.Scan(&s.ID, &s.ServerID, &s.Cron, &s.Action, &s.Command, &enabled); err != nil {
			return nil, err
		}
		s.Enabled = enabled != 0
		out = append(out, s)
	}
	return out, rows.Err()
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
