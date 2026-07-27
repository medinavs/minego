package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"minego/internal/core"
)

// ServerRepo is the SQLite implementation of core.ServerRepository.
type ServerRepo struct{ db *sql.DB }

func NewServerRepo(db *sql.DB) *ServerRepo { return &ServerRepo{db: db} }

func (r *ServerRepo) Save(ctx context.Context, s core.Server) error {
	if s.CreatedAt.IsZero() {
		s.CreatedAt = time.Now()
	}
	launch, err := json.Marshal(s.LaunchArgs)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, `
INSERT INTO servers (id, name, dir, type, mc_version, memory_mb, java_path, jar_name, launch_args, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
	name=excluded.name, dir=excluded.dir, type=excluded.type,
	mc_version=excluded.mc_version, memory_mb=excluded.memory_mb,
	java_path=excluded.java_path, jar_name=excluded.jar_name,
	launch_args=excluded.launch_args`,
		s.ID, s.Name, s.Dir, string(s.Type), s.MCVersion, s.MemoryMB,
		s.JavaPath, s.JarName, string(launch), s.CreatedAt.Unix())
	return err
}

func (r *ServerRepo) Get(ctx context.Context, id string) (core.Server, error) {
	row := r.db.QueryRowContext(ctx, selectCols+` WHERE id = ?`, id)
	s, err := scanServer(row)
	if errors.Is(err, sql.ErrNoRows) {
		return core.Server{}, core.ErrNotFound
	}
	return s, err
}

func (r *ServerRepo) List(ctx context.Context) ([]core.Server, error) {
	rows, err := r.db.QueryContext(ctx, selectCols+` ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []core.Server
	for rows.Next() {
		s, err := scanServer(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *ServerRepo) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM servers WHERE id = ?`, id)
	return err
}

const selectCols = `SELECT id, name, dir, type, mc_version, memory_mb, java_path, jar_name, launch_args, created_at FROM servers`

// scanner is satisfied by both *sql.Row and *sql.Rows.
type scanner interface{ Scan(dest ...any) error }

func scanServer(sc scanner) (core.Server, error) {
	var s core.Server
	var typ, launch string
	var created int64
	err := sc.Scan(&s.ID, &s.Name, &s.Dir, &typ, &s.MCVersion, &s.MemoryMB,
		&s.JavaPath, &s.JarName, &launch, &created)
	if err != nil {
		return core.Server{}, err
	}
	s.Type = core.ServerType(typ)
	if launch != "" {
		_ = json.Unmarshal([]byte(launch), &s.LaunchArgs)
	}
	s.CreatedAt = time.Unix(created, 0)
	return s, nil
}
