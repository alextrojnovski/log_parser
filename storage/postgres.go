package storage

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
)

type LogEntry struct {
	ID        int
	Timestamp string
	Level     string
	Message   string
	Source    string
	Raw       string
	CreatedAt time.Time
}

type PostgresStorage struct {
	db *sql.DB
}

func NewPostgresStorage(host, port, user, password, dbname string) (*PostgresStorage, error) {
	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname,
	)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}

	// Проверяем соединение
	if err := db.Ping(); err != nil {
		return nil, err
	}

	// Создаем таблицы
	if err := createTables(db); err != nil {
		return nil, err
	}

	return &PostgresStorage{db: db}, nil
}

func createTables(db *sql.DB) error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS logs (
            id SERIAL PRIMARY KEY,
            timestamp TIMESTAMP,
            level VARCHAR(20),
            message TEXT,
            source VARCHAR(255),
            raw TEXT,
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        )`,

		`CREATE INDEX IF NOT EXISTS idx_logs_level ON logs(level)`,
		`CREATE INDEX IF NOT EXISTS idx_logs_timestamp ON logs(timestamp)`,
		`CREATE INDEX IF NOT EXISTS idx_logs_created_at ON logs(created_at)`,

		`CREATE TABLE IF NOT EXISTS files (
            id SERIAL PRIMARY KEY,
            filename VARCHAR(255) UNIQUE,
            size_bytes BIGINT,
            lines_processed INT,
            status VARCHAR(50),
            processed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        )`,
	}

	for _, query := range queries {
		if _, err := db.Exec(query); err != nil {
			return err
		}
	}

	return nil
}

func (s *PostgresStorage) SaveLog(entry LogEntry) error {
	query := `
        INSERT INTO logs (timestamp, level, message, source, raw)
        VALUES ($1, $2, $3, $4, $5)
    `
	_, err := s.db.Exec(query, entry.Timestamp, entry.Level, entry.Message, entry.Source, entry.Raw)
	return err
}

func (s *PostgresStorage) SaveFileInfo(filename string, size int64, lines int) error {
	query := `
        INSERT INTO files (filename, size_bytes, lines_processed, status)
        VALUES ($1, $2, $3, $4)
        ON CONFLICT (filename) DO UPDATE SET
            size_bytes = EXCLUDED.size_bytes,
            lines_processed = EXCLUDED.lines_processed,
            status = EXCLUDED.status,
            processed_at = CURRENT_TIMESTAMP
    `
	_, err := s.db.Exec(query, filename, size, lines, "completed")
	return err
}

func (s *PostgresStorage) GetLogs(level string, limit int, offset int) ([]LogEntry, error) {
	query := `SELECT id, timestamp, level, message, source, raw, created_at FROM logs`
	args := []interface{}{}

	if level != "" {
		query += " WHERE level = $1"
		args = append(args, level)
	}

	query += " ORDER BY timestamp DESC LIMIT $? OFFSET $?"
	args = append(args, limit, offset)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []LogEntry
	for rows.Next() {
		var entry LogEntry
		err := rows.Scan(&entry.ID, &entry.Timestamp, &entry.Level, &entry.Message, &entry.Source, &entry.Raw, &entry.CreatedAt)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}

	return entries, nil
}

func (s *PostgresStorage) GetStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Общее количество логов
	var total int
	s.db.QueryRow("SELECT COUNT(*) FROM logs").Scan(&total)
	stats["total_logs"] = total

	// Количество по уровням
	rows, err := s.db.Query("SELECT level, COUNT(*) FROM logs GROUP BY level")
	if err == nil {
		defer rows.Close()
		levels := make(map[string]int)
		for rows.Next() {
			var level string
			var count int
			rows.Scan(&level, &count)
			levels[level] = count
		}
		stats["by_level"] = levels
	}

	return stats, nil
}

func (s *PostgresStorage) Close() error {
	return s.db.Close()
}
