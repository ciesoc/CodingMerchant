package database

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

type DB struct {
	conn *sql.DB
	path string
}

type RunHistoryRecord struct {
	ID         int64  `json:"id"`
	PackageID  string `json:"package_id"`
	UnitID     string `json:"unit_id"`
	LessonID   string `json:"lesson_id"`
	Language   string `json:"language"`
	Status     string `json:"status"`
	Engine     string `json:"engine"`
	StepCount  int    `json:"step_count"`
	DurationMS int64  `json:"duration_ms"`
	InputData  string `json:"input_data"`
	ErrorMsg   string `json:"error_msg"`
	CreatedAt  string `json:"created_at"`
}

type ProgressRecord struct {
	LessonKey string `json:"lesson_key"`
	Completed bool   `json:"completed"`
	RunsCount int    `json:"runs_count"`
	LastRunAt string `json:"last_run_at"`
}

type Stats struct {
	DBPath          string `json:"db_path"`
	SizeBytes       int64  `json:"size_bytes"`
	RunHistoryCount int    `json:"run_history_count"`
	DraftsCount     int    `json:"drafts_count"`
	ProgressCount   int    `json:"progress_count"`
	SettingsCount   int    `json:"settings_count"`
}

// Open initializes SQLite at data/merchant.db with pure-Go modernc.org/sqlite driver.
func Open(rootDir string) (*DB, error) {
	dataDir := filepath.Join(rootDir, "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}
	dbPath := filepath.Join(dataDir, "merchant.db")

	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)", dbPath)
	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	conn.SetMaxOpenConns(1)

	d := &DB{conn: conn, path: dbPath}
	if err := d.migrate(); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return d, nil
}

func (d *DB) Close() error {
	if d == nil || d.conn == nil {
		return nil
	}
	return d.conn.Close()
}

func (d *DB) Path() string {
	return d.path
}

func (d *DB) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS settings (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL,
			updated_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS run_history (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			package_id TEXT NOT NULL,
			unit_id TEXT NOT NULL,
			lesson_id TEXT NOT NULL,
			language TEXT NOT NULL,
			status TEXT NOT NULL,
			engine TEXT NOT NULL,
			step_count INTEGER NOT NULL DEFAULT 0,
			duration_ms INTEGER NOT NULL DEFAULT 0,
			input_data TEXT NOT NULL DEFAULT '',
			error_msg TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS code_drafts (
			lesson_key TEXT PRIMARY KEY,
			code TEXT NOT NULL,
			updated_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS lesson_progress (
			lesson_key TEXT PRIMARY KEY,
			completed INTEGER NOT NULL DEFAULT 0,
			runs_count INTEGER NOT NULL DEFAULT 0,
			last_run_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS extension_storage (
			ext_id TEXT NOT NULL,
			k TEXT NOT NULL,
			v TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			PRIMARY KEY (ext_id, k)
		);`,
	}

	for _, s := range stmts {
		if _, err := d.conn.Exec(s); err != nil {
			return fmt.Errorf("migrate sqlite: %w", err)
		}
	}
	return nil
}

func nowISO() string {
	return time.Now().UTC().Format(time.RFC3339)
}

func (d *DB) RecordRun(rec RunHistoryRecord) error {
	ts := nowISO()
	_, err := d.conn.Exec(
		`INSERT INTO run_history (package_id, unit_id, lesson_id, language, status, engine, step_count, duration_ms, input_data, error_msg, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		rec.PackageID, rec.UnitID, rec.LessonID, rec.Language, rec.Status, rec.Engine,
		rec.StepCount, rec.DurationMS, rec.InputData, rec.ErrorMsg, ts,
	)
	if err != nil {
		return err
	}

	if rec.PackageID != "" && rec.UnitID != "" && rec.LessonID != "" {
		key := fmt.Sprintf("%s/%s/%s", rec.PackageID, rec.UnitID, rec.LessonID)
		completed := 0
		if rec.Status == "ok" && rec.StepCount > 0 {
			completed = 1
		}
		_, err = d.conn.Exec(
			`INSERT INTO lesson_progress (lesson_key, completed, runs_count, last_run_at)
			 VALUES (?, ?, 1, ?)
			 ON CONFLICT(lesson_key) DO UPDATE SET
			   completed = MAX(lesson_progress.completed, excluded.completed),
			   runs_count = lesson_progress.runs_count + 1,
			   last_run_at = excluded.last_run_at`,
			key, completed, ts,
		)
	}
	return err
}

func (d *DB) ListRunHistory(limit int) ([]RunHistoryRecord, error) {
	if limit <= 0 || limit > 200 {
		limit = 30
	}
	rows, err := d.conn.Query(
		`SELECT id, package_id, unit_id, lesson_id, language, status, engine, step_count, duration_ms, input_data, error_msg, created_at
		 FROM run_history ORDER BY id DESC LIMIT ?`, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []RunHistoryRecord
	for rows.Next() {
		var r RunHistoryRecord
		if err := rows.Scan(&r.ID, &r.PackageID, &r.UnitID, &r.LessonID, &r.Language, &r.Status, &r.Engine, &r.StepCount, &r.DurationMS, &r.InputData, &r.ErrorMsg, &r.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	if list == nil {
		list = []RunHistoryRecord{}
	}
	return list, rows.Err()
}

func (d *DB) ClearRunHistory() error {
	_, err := d.conn.Exec(`DELETE FROM run_history`)
	return err
}

func (d *DB) SaveDraft(lessonKey, code string) error {
	_, err := d.conn.Exec(
		`INSERT INTO code_drafts (lesson_key, code, updated_at) VALUES (?, ?, ?)
		 ON CONFLICT(lesson_key) DO UPDATE SET code = excluded.code, updated_at = excluded.updated_at`,
		lessonKey, code, nowISO(),
	)
	return err
}

func (d *DB) GetDraft(lessonKey string) (string, bool, error) {
	var code string
	err := d.conn.QueryRow(`SELECT code FROM code_drafts WHERE lesson_key = ?`, lessonKey).Scan(&code)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return code, true, nil
}

func (d *DB) DeleteDraft(lessonKey string) error {
	_, err := d.conn.Exec(`DELETE FROM code_drafts WHERE lesson_key = ?`, lessonKey)
	return err
}

func (d *DB) ListProgress() ([]ProgressRecord, error) {
	rows, err := d.conn.Query(`SELECT lesson_key, completed, runs_count, last_run_at FROM lesson_progress ORDER BY last_run_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ProgressRecord
	for rows.Next() {
		var p ProgressRecord
		var comp int
		if err := rows.Scan(&p.LessonKey, &comp, &p.RunsCount, &p.LastRunAt); err != nil {
			return nil, err
		}
		p.Completed = comp != 0
		out = append(out, p)
	}
	if out == nil {
		out = []ProgressRecord{}
	}
	return out, rows.Err()
}

func (d *DB) GetSetting(key string) (string, bool, error) {
	var val string
	err := d.conn.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&val)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return val, true, nil
}

func (d *DB) SetSetting(key, value string) error {
	_, err := d.conn.Exec(
		`INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		key, value, nowISO(),
	)
	return err
}

func (d *DB) ListSettings() (map[string]string, error) {
	rows, err := d.conn.Query(`SELECT key, value FROM settings ORDER BY key`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, rows.Err()
}

func (d *DB) GetExtKV(extID, key string) (string, bool, error) {
	var val string
	err := d.conn.QueryRow(`SELECT v FROM extension_storage WHERE ext_id = ? AND k = ?`, extID, key).Scan(&val)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return val, true, nil
}

func (d *DB) SetExtKV(extID, key, val string) error {
	_, err := d.conn.Exec(
		`INSERT INTO extension_storage (ext_id, k, v, updated_at) VALUES (?, ?, ?, ?)
		 ON CONFLICT(ext_id, k) DO UPDATE SET v = excluded.v, updated_at = excluded.updated_at`,
		extID, key, val, nowISO(),
	)
	return err
}

func (d *DB) Stats() (Stats, error) {
	st := Stats{DBPath: d.path}
	if info, err := os.Stat(d.path); err == nil {
		st.SizeBytes = info.Size()
	}
	_ = d.conn.QueryRow(`SELECT COUNT(*) FROM run_history`).Scan(&st.RunHistoryCount)
	_ = d.conn.QueryRow(`SELECT COUNT(*) FROM code_drafts`).Scan(&st.DraftsCount)
	_ = d.conn.QueryRow(`SELECT COUNT(*) FROM lesson_progress`).Scan(&st.ProgressCount)
	_ = d.conn.QueryRow(`SELECT COUNT(*) FROM settings`).Scan(&st.SettingsCount)
	return st, nil
}
