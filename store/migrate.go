package store

import (
	"database/sql"
	"fmt"
)

func migrate(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS meta (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS tasks (
			id TEXT PRIMARY KEY,
			title TEXT NOT NULL,
			due_date TEXT NOT NULL,
			due_time TEXT,
			priority TEXT NOT NULL CHECK (priority IN ('low','normal','high')),
			recurrence TEXT NOT NULL CHECK (recurrence IN ('none','daily','weekly')),
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS task_done (
			task_id TEXT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
			on_date TEXT NOT NULL,
			PRIMARY KEY (task_id, on_date)
		)`,
		`CREATE TABLE IF NOT EXISTS subjects (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			teacher TEXT NOT NULL DEFAULT '',
			color TEXT NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS assignments (
			id TEXT PRIMARY KEY,
			subject_id TEXT NOT NULL REFERENCES subjects(id),
			title TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			deadline_date TEXT NOT NULL,
			deadline_time TEXT,
			priority TEXT NOT NULL CHECK (priority IN ('low','normal','high')),
			status TEXT NOT NULL CHECK (status IN ('open','in_progress','done')),
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS categories (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			kind TEXT NOT NULL CHECK (kind IN ('income','expense')),
			color TEXT NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS transactions (
			id TEXT PRIMARY KEY,
			category_id TEXT NOT NULL REFERENCES categories(id),
			amount_kop INTEGER NOT NULL CHECK (amount_kop > 0),
			occurred_on TEXT NOT NULL,
			note TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS budgets (
			category_id TEXT NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
			month TEXT NOT NULL,
			limit_kop INTEGER NOT NULL CHECK (limit_kop > 0),
			PRIMARY KEY (category_id, month)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_tasks_due ON tasks(due_date)`,
		`CREATE INDEX IF NOT EXISTS idx_asg_deadline ON assignments(deadline_date, status)`,
		`CREATE INDEX IF NOT EXISTS idx_tx_date ON transactions(occurred_on)`,
		`CREATE INDEX IF NOT EXISTS idx_tx_cat ON transactions(category_id)`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("схема базы: %w", err)
		}
	}
	return nil
}
